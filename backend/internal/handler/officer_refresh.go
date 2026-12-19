package handler

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// OfficerRefreshEvery is how often the officer roster is re-read.
const OfficerRefreshEvery = 7 * 24 * time.Hour

// OfficerRefresher re-reads who holds which post from the official public
// pages every week (police roster, collectors, secretaries and department
// officers, heads of department, constitutional heads) and records what
// changed for staff to check at /admin/officer-updates.
type OfficerRefresher struct {
	police  *PoliceHandler
	dir     *DirectoryHandler
	st      *store.OfficerRefreshStore
	running sync.Mutex
	now     func() time.Time
}

func NewOfficerRefresher(police *PoliceHandler, dir *DirectoryHandler, st *store.OfficerRefreshStore) *OfficerRefresher {
	return &OfficerRefresher{police: police, dir: dir, st: st, now: time.Now}
}

// ErrRefreshBusy means a refresh is already running.
var ErrRefreshBusy = errors.New("an officer refresh is already running")

// Run does one refresh: snapshot, re-read every source, snapshot again, and
// store the differences. A source that cannot be read keeps what it had.
func (o *OfficerRefresher) Run(ctx context.Context, trigger string) (int, error) {
	if !o.running.TryLock() {
		return 0, ErrRefreshBusy
	}
	defer o.running.Unlock()

	id, err := o.st.StartRun(ctx, trigger)
	if err != nil {
		return 0, err
	}
	finish := func(status string, summary map[string]any, msg string, changes []store.OfficerChange) {
		fctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := o.st.FinishRun(fctx, id, status, summary, msg, changes); err != nil {
			slog.Error("officer refresh: save run", "run", id, "err", err)
		}
	}
	before, err := o.st.RosterSnapshot(ctx)
	if err != nil {
		finish("failed", map[string]any{}, "could not read the current roster", nil)
		return id, err
	}

	summary := map[string]any{}
	var problems []string
	if o.police != nil {
		if ps, err := o.police.refreshRoster(ctx); err != nil {
			problems = append(problems, "police: "+err.Error())
		} else {
			summary["police"] = ps
			if n, _ := ps["unitsPublicPageUnavailable"].(int); n > 0 {
				problems = append(problems, strconv.Itoa(n)+" police offices' pages could not be read (kept as they were)")
			}
		}
	}
	if o.dir != nil {
		ds := o.dir.runDirectorySync(ctx)
		if len(ds) == 0 {
			problems = append(problems, "tn.gov.in: no directory page could be read")
		} else {
			summary["directory"] = ds
			for _, part := range []string{"secretaries", "collectors", "heads", "hods", "officers"} {
				if _, ok := ds[part]; !ok {
					problems = append(problems, "tn.gov.in: "+part+" page could not be read (kept as it was)")
				}
			}
		}
	}

	after, err := o.st.RosterSnapshot(ctx)
	if err != nil {
		finish("failed", summary, "could not read the roster after the refresh", nil)
		return id, err
	}
	changes := store.DiffRoster(before, after)
	summary["before"] = len(before)
	summary["after"] = len(after)

	status, msg := "ok", ""
	switch {
	case len(problems) > 0 && summary["police"] == nil && summary["directory"] == nil:
		status = "failed"
	case len(problems) > 0:
		status = "partial"
	}
	if len(problems) > 0 {
		summary["problems"] = problems
		msg = problems[0]
	}
	finish(status, summary, msg, changes)
	slog.Info("officer refresh", "run", id, "trigger", trigger, "status", status, "changes", len(changes))
	return id, nil
}

// Schedule runs a refresh when the last completed one is a week old, checking
// hourly from a few minutes after boot.
func (o *OfficerRefresher) Schedule(ctx context.Context) {
	if err := o.st.AbandonRunning(ctx); err != nil {
		slog.Warn("officer refresh: clear interrupted runs", "err", err)
	}
	timer := time.NewTimer(10 * time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
		}
		last, err := o.st.LastCompleted(ctx)
		if err == nil && o.now().Sub(last) >= OfficerRefreshEvery {
			rctx, cancel := context.WithTimeout(ctx, 30*time.Minute)
			if _, err := o.Run(rctx, "weekly"); err != nil && !errors.Is(err, ErrRefreshBusy) {
				slog.Warn("officer refresh failed", "err", err)
			}
			cancel()
		}
		timer.Reset(time.Hour)
	}
}

// ── Admin API ────────────────────────────────────────────────────────────────

type officerUpdatesResponse struct {
	Runs        []store.OfficerRefreshRun `json:"runs"`
	RunID       int                       `json:"runId"`
	Changes     []store.OfficerChange     `json:"changes"`
	NextRefresh *time.Time                `json:"nextRefresh,omitempty"`
	Running     bool                      `json:"running"`
}

// Updates (admin) lists recent refreshes and one run's changes (?run=, default
// the newest finished run).
func (o *OfficerRefresher) Updates(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	runs, err := o.st.Runs(ctx, 12)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load officer refreshes")
		return
	}
	res := officerUpdatesResponse{Runs: runs, Changes: []store.OfficerChange{}}
	if v := r.URL.Query().Get("run"); v != "" {
		res.RunID, _ = strconv.Atoi(v)
	} else {
		for _, run := range runs {
			if run.Status != "running" {
				res.RunID = run.ID
				break
			}
		}
	}
	if res.RunID > 0 {
		if res.Changes, err = o.st.Changes(ctx, res.RunID); err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load the changes")
			return
		}
	}
	if last, err := o.st.LastCompleted(ctx); err == nil && !last.IsZero() {
		next := last.Add(OfficerRefreshEvery)
		res.NextRefresh = &next
	}
	if o.running.TryLock() {
		o.running.Unlock()
	} else {
		res.Running = true
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

// RunNow (admin) starts a refresh in the background.
func (o *OfficerRefresher) RunNow(w http.ResponseWriter, r *http.Request) {
	if !o.running.TryLock() {
		httputil.WriteError(w, http.StatusConflict, ErrRefreshBusy.Error())
		return
	}
	o.running.Unlock()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Minute)
		defer cancel()
		if _, err := o.Run(ctx, "manual"); err != nil && !errors.Is(err, ErrRefreshBusy) {
			slog.Warn("officer refresh (manual) failed", "err", err)
		}
	}()
	httputil.WriteJSON(w, http.StatusAccepted, map[string]any{"started": true})
}

// MarkReviewed (admin) records that a run's changes were checked.
func (o *OfficerRefresher) MarkReviewed(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid run id")
		return
	}
	userID := ""
	if c, ok := auth.ClaimsFromContext(r.Context()); ok {
		userID = c.UserID
	}
	if err := o.st.MarkReviewed(r.Context(), id, userID); err != nil {
		if errors.Is(err, store.ErrRunNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "refresh run not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not mark the run reviewed")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"reviewed": true})
}
