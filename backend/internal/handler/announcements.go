package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// AnnouncementsHandler serves the commitment status-summary endpoints.
// All routes are public — no authentication required.
type AnnouncementsHandler struct {
	progress *store.ProgressStore
}

// NewAnnouncementsHandler constructs an AnnouncementsHandler backed by the
// shared ProgressStore (which owns both the commitments and achievements tables).
func NewAnnouncementsHandler(progress *store.ProgressStore) *AnnouncementsHandler {
	return &AnnouncementsHandler{progress: progress}
}

// Scorecard (GET /announcements/scorecard) returns the commitment summary:
// counts by delivery stage overall and per department, and achievements by year.
func (h *AnnouncementsHandler) Scorecard(w http.ResponseWriter, r *http.Request) {
	sc, err := h.progress.GovernmentScorecard(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load scorecard")
		return
	}
	if sc.Departments == nil {
		sc.Departments = []store.DepartmentGrade{}
	}
	httputil.WriteJSON(w, http.StatusOK, sc)
}

// Department (GET /announcements/departments/{slug}) returns commitments,
// achievements and a stage summary for the named department.
func (h *AnnouncementsHandler) Department(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	da, err := h.progress.DepartmentAnnouncements(r.Context(), slug)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load department announcements")
		return
	}
	if da == nil {
		httputil.WriteError(w, http.StatusNotFound, "department not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, da)
}

// Commitments (GET /announcements/commitments) returns every commitment with
// its delivery stage, dated official evidence and the government's version.
func (h *AnnouncementsHandler) Commitments(w http.ResponseWriter, r *http.Request) {
	cs, err := h.progress.AllCommitments(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load commitments")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, cs)
}
