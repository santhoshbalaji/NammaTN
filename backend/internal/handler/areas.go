package handler

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/damdata"
	"nammatn/backend/internal/holidays"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/webpush"
)

// AreaHandler serves "My Area": what is new in a district, and following one.
type AreaHandler struct {
	areas *store.AreaStore
	dams  *DamHandler
	push  *webpush.Client
	jobs  *store.JobStore
}

func NewAreaHandler(areas *store.AreaStore, dams *DamHandler, push *webpush.Client) *AreaHandler {
	return &AreaHandler{areas: areas, dams: dams, push: push}
}

// SetJobs adds the district's government jobs to the news and the alerts.
func (h *AreaHandler) SetJobs(jobs *store.JobStore) { h.jobs = jobs }

// openJobs are the jobs of one district's offices one can apply for now.
func (h *AreaHandler) openJobs(ctx context.Context, slug string) []jobRow {
	out := []jobRow{}
	if h.jobs == nil {
		return out
	}
	b, err := h.jobs.Board(ctx)
	if err != nil {
		log.Printf("area jobs: %v", err)
	}
	if b == nil {
		return out
	}
	for _, j := range jobsOpen(b, istNow()) {
		if j.DistrictSlug == slug {
			out = append(out, j)
		}
	}
	return out
}

func damSourceURL(day string) string {
	t, err := time.Parse(time.DateOnly, day)
	if err != nil {
		return ""
	}
	return damdata.URL(t)
}

const officerDays = 30

// Area returns what is new in one district.
func (h *AreaHandler) Area(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	fail := func() { httputil.WriteError(w, http.StatusInternalServerError, "could not load the district") }
	a, err := h.areas.District(ctx, chi.URLParam(r, "district"))
	if err != nil {
		fail()
		return
	}
	if a == nil {
		httputil.WriteError(w, http.StatusNotFound, "district not found")
		return
	}
	day := h.dams.latest(r)
	dams := []damRow{}
	for _, e := range damdata.OfDistrict(a.Slug) {
		dams = append(dams, damRowOf(e, day))
	}
	petitions, petitionTotal, err := h.areas.Petitions(ctx, a.ID, time.Time{}, time.Time{}, 3)
	if err != nil {
		fail()
		return
	}
	officers, officerTotal, err := h.areas.NewOfficers(ctx, a.ID, time.Now().AddDate(0, 0, -officerDays), time.Time{}, 6)
	if err != nil {
		fail()
		return
	}
	reports, err := h.areas.Reports(ctx, a.ID)
	if err != nil {
		fail()
		return
	}
	today := istNow()[:10]
	jobs := h.openJobs(ctx, a.Slug)
	out := map[string]any{
		"jobs": jobs[:min(3, len(jobs))], "jobTotal": len(jobs),
		"district": a, "today": today,
		"dams": dams, "holidays": holidays.Coming(today, 3), "holidayOrder": map[string]string{"name": holidays.Order, "url": holidays.OrderURL},
		"petitions": petitions, "petitionTotal": petitionTotal,
		"officers": officers, "officerTotal": officerTotal, "officerDays": officerDays, "reports": reports,
	}
	if day != nil {
		out["damDay"], out["damSourceUrl"] = day.Day, damSourceURL(day.Day)
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

type followReq struct {
	Follower     string               `json:"follower"`
	District     string               `json:"district"`
	Lang         string               `json:"lang"`
	Subscription webpush.Subscription `json:"subscription"`
}

// A key is the 36 characters of a random UUID.
var followerRe = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func readFollow(w http.ResponseWriter, r *http.Request) (*followReq, bool) {
	var in followReq
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil || !followerRe.MatchString(in.Follower) || len(in.District) > 60 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return nil, false
	}
	if in.Lang != "ta" {
		in.Lang = "en"
	}
	return &in, true
}

// Follow adds a district to a browser's list. No account is needed.
func (h *AreaHandler) Follow(w http.ResponseWriter, r *http.Request) {
	in, ok := readFollow(w, r)
	if !ok {
		return
	}
	switch err := h.areas.Follow(r.Context(), in.Follower, in.Lang, in.District); {
	case errors.Is(err, store.ErrUnknownDistrict):
		httputil.WriteError(w, http.StatusBadRequest, "unknown district")
	case errors.Is(err, store.ErrTooManyFollows):
		httputil.WriteError(w, http.StatusConflict, "you can follow up to five districts")
	case err != nil:
		httputil.WriteError(w, http.StatusInternalServerError, "could not follow the district")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// Unfollow takes a district off a browser's list.
func (h *AreaHandler) Unfollow(w http.ResponseWriter, r *http.Request) {
	in, ok := readFollow(w, r)
	if !ok {
		return
	}
	if err := h.areas.Unfollow(r.Context(), in.Follower, in.District); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not unfollow the district")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// AlertsKey is what a browser needs before it can ask for alerts.
func (h *AreaHandler) AlertsKey(w http.ResponseWriter, _ *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, map[string]string{"publicKey": h.push.PublicKey()})
}

// SetAlerts turns alerts on, or off when no subscription is sent.
func (h *AreaHandler) SetAlerts(w http.ResponseWriter, r *http.Request) {
	in, ok := readFollow(w, r)
	if !ok {
		return
	}
	if in.Subscription.Endpoint == "" {
		in.Subscription = webpush.Subscription{}
	} else if !in.Subscription.Valid() {
		httputil.WriteError(w, http.StatusBadRequest, "this browser's alerts are not supported")
		return
	}
	switch err := h.areas.SetAlerts(r.Context(), in.Follower, in.Lang, in.Subscription); {
	case errors.Is(err, store.ErrNotFollowing):
		httputil.WriteError(w, http.StatusConflict, "follow a district first")
	case err != nil:
		httputil.WriteError(w, http.StatusInternalServerError, "could not save the alerts")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// Counts returns how many people follow each district. Admin only.
func (h *AreaHandler) Counts(w http.ResponseWriter, r *http.Request) {
	c, err := h.areas.Counts(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not count the followers")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, c)
}
