package handler

import (
	"encoding/json"
	"errors"
	"net/http"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// PolicyNoteHandler serves the staff review queue for tables read from
// departments' Policy Notes. A table reaches the public department Budget tab
// only after an admin compares it with the PDF page and approves it.
type PolicyNoteHandler struct {
	notes *store.PolicyNoteStore
}

func NewPolicyNoteHandler(notes *store.PolicyNoteStore) *PolicyNoteHandler {
	return &PolicyNoteHandler{notes: notes}
}

// Tables (GET /admin/policy-note-tables?status=pending|approved|rejected&department=, admin).
func (h *PolicyNoteHandler) Tables(w http.ResponseWriter, r *http.Request) {
	status := r.URL.Query().Get("status")
	if status == "" {
		status = "pending"
	}
	if status != "pending" && status != "approved" && status != "rejected" {
		httputil.WriteError(w, http.StatusBadRequest, "status must be pending, approved or rejected")
		return
	}
	items, err := h.notes.List(r.Context(), status, r.URL.Query().Get("department"))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the review queue")
		return
	}
	counts, err := h.notes.Counts(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the review queue")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": items, "counts": counts})
}

// PolicyNoteReview is the approve/reject body. Approving requires Checked:
// the reviewer confirms every value was compared with the PDF page.
type PolicyNoteReview struct {
	Note    string `json:"note"`
	Checked bool   `json:"checked"`
}

func (h *PolicyNoteHandler) review(w http.ResponseWriter, r *http.Request, approve bool) {
	id, ok := candidateID(r)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in PolicyNoteReview
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid body")
		return
	}
	if approve && !in.Checked {
		httputil.WriteError(w, http.StatusBadRequest, "confirm that every value was checked against the PDF page")
		return
	}
	err := h.notes.Review(r.Context(), id, approve, in.Note, reviewer(r))
	switch {
	case errors.Is(err, store.ErrPolicyNoteNotPending):
		httputil.WriteError(w, http.StatusConflict, "this table was already reviewed")
	case err != nil:
		httputil.WriteError(w, http.StatusInternalServerError, "could not save the review")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}

// Approve (POST /admin/policy-note-tables/{id}/approve, admin): publish on the department Budget tab.
func (h *PolicyNoteHandler) Approve(w http.ResponseWriter, r *http.Request) { h.review(w, r, true) }

// Reject (POST /admin/policy-note-tables/{id}/reject, admin): close without publishing.
func (h *PolicyNoteHandler) Reject(w http.ResponseWriter, r *http.Request) { h.review(w, r, false) }
