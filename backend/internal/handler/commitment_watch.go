package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/commitwatch"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// CommitmentWatchHandler serves the staff review queue for official documents
// the daily watcher matched to a pledge, and the public freshness of the
// watched listings. Approving a document is the only way it becomes public
// evidence.
type CommitmentWatchHandler struct {
	progress *store.ProgressStore
	running  atomic.Bool
}

func NewCommitmentWatchHandler(progress *store.ProgressStore) *CommitmentWatchHandler {
	return &CommitmentWatchHandler{progress: progress}
}

// Sources (GET /announcements/watch-sources, public): the watched listings and when each was last read.
func (h *CommitmentWatchHandler) Sources(w http.ResponseWriter, r *http.Request) {
	src, err := h.progress.WatchSources(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load sources")
		return
	}
	for i := range src {
		src[i].LastError = "" // internal detail; the public page shows freshness only
	}
	httputil.WriteJSON(w, http.StatusOK, src)
}

// Candidates (GET /admin/commitment-candidates?status=pending|approved|rejected, admin).
func (h *CommitmentWatchHandler) Candidates(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "pending"
	}
	if status != "pending" && status != "approved" && status != "rejected" {
		httputil.WriteError(w, http.StatusBadRequest, "status must be pending, approved or rejected")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.progress.ListCandidates(r.Context(), status, limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the review queue")
		return
	}
	sources, err := h.progress.WatchSources(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load sources")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "sources": sources})
}

func candidateID(r *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	return id, err == nil && id > 0
}

func reviewer(r *http.Request) string {
	id, _ := auth.UserIDFromContext(r.Context())
	return id
}

// Approve (POST /admin/commitment-candidates/{id}/approve, admin): publish as evidence.
func (h *CommitmentWatchHandler) Approve(w http.ResponseWriter, r *http.Request) {
	id, ok := candidateID(r)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in store.ApproveInput
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16<<10)).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if err := in.Validate(); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	e, err := h.progress.ApproveCandidate(r.Context(), id, in, reviewer(r))
	switch {
	case errors.Is(err, store.ErrCandidateNotPending):
		httputil.WriteError(w, http.StatusConflict, "this document was already reviewed")
	case err != nil:
		httputil.WriteError(w, http.StatusBadRequest, "could not publish: "+err.Error())
	default:
		httputil.WriteJSON(w, http.StatusOK, e)
	}
}

// Reject (POST /admin/commitment-candidates/{id}/reject, admin): close without publishing.
func (h *CommitmentWatchHandler) Reject(w http.ResponseWriter, r *http.Request) {
	id, ok := candidateID(r)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var body struct {
		Note string `json:"note"`
	}
	_ = json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body)
	err := h.progress.RejectCandidate(r.Context(), id, body.Note, reviewer(r))
	switch {
	case errors.Is(err, store.ErrCandidateNotPending):
		httputil.WriteError(w, http.StatusConflict, "this document was already reviewed")
	case err != nil:
		httputil.WriteError(w, http.StatusInternalServerError, "could not reject")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// RunNow (POST /admin/commitment-watch/run, admin): read the listings now
// instead of waiting for the daily run. Runs in the background; one at a time.
func (h *CommitmentWatchHandler) RunNow(w http.ResponseWriter, r *http.Request) {
	if !h.running.CompareAndSwap(false, true) {
		httputil.WriteError(w, http.StatusConflict, "a check is already running")
		return
	}
	go func() {
		defer h.running.Store(false)
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
		defer cancel()
		commitwatch.Run(ctx, h.progress, time.Now())
	}()
	httputil.WriteJSON(w, http.StatusAccepted, map[string]string{"status": "started"})
}
