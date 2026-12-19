package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// AnnouncementCandidateHandler serves the staff review queue for announcements
// drafted from a budget speech. A candidate becomes a public budget
// announcement only after an admin checks it against the speech page.
type AnnouncementCandidateHandler struct {
	queue *store.AnnouncementCandidateStore
}

func NewAnnouncementCandidateHandler(queue *store.AnnouncementCandidateStore) *AnnouncementCandidateHandler {
	return &AnnouncementCandidateHandler{queue: queue}
}

// Candidates (GET /admin/budget-announcement-candidates?status=pending|approved|rejected&year=, admin).
func (h *AnnouncementCandidateHandler) Candidates(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "pending"
	}
	if status != "pending" && status != "approved" && status != "rejected" {
		httputil.WriteError(w, http.StatusBadRequest, "status must be pending, approved or rejected")
		return
	}
	items, err := h.queue.List(r.Context(), status, r.URL.Query().Get("year"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the review queue")
		return
	}
	counts, err := h.queue.Counts(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the review queue")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "counts": counts})
}

// AnnouncementCandidateReview is the approve/reject body. Approving requires
// Checked: the reviewer compared the announcement with the speech page.
type AnnouncementCandidateReview struct {
	Note    string `json:"note"`
	Checked bool   `json:"checked"`
}

func (h *AnnouncementCandidateHandler) review(w http.ResponseWriter, r *http.Request, approve bool) {
	id, ok := candidateID(r)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in AnnouncementCandidateReview
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if approve && !in.Checked {
		httputil.WriteError(w, http.StatusBadRequest, "confirm that the announcement was checked against the speech page")
		return
	}
	err := h.queue.Review(r.Context(), id, approve, in.Note, reviewer(r))
	switch {
	case errors.Is(err, store.ErrAnnouncementCandidateNotPending):
		httputil.WriteError(w, http.StatusConflict, "this announcement was already reviewed")
	case errors.Is(err, store.ErrAnnouncementCandidateUnpublishable):
		httputil.WriteError(w, http.StatusUnprocessableEntity, err.Error())
	case err != nil:
		httputil.WriteError(w, http.StatusInternalServerError, "could not save the review")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// Approve (POST /admin/budget-announcement-candidates/{id}/approve, admin): publish.
func (h *AnnouncementCandidateHandler) Approve(w http.ResponseWriter, r *http.Request) {
	h.review(w, r, true)
}

// Reject (POST /admin/budget-announcement-candidates/{id}/reject, admin): close without publishing.
func (h *AnnouncementCandidateHandler) Reject(w http.ResponseWriter, r *http.Request) {
	h.review(w, r, false)
}
