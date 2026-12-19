package handler

import (
	"net/http"
	"strings"

	"nammatn/backend/internal/httputil"
)

// Scorecard returns the public per-district accountability view for one
// department's issues (open/resolved/median days + road-class breakdown) — the
// data behind the citizen /roads district scorecard.
func (h *IssueHandler) Scorecard(w http.ResponseWriter, r *http.Request) {
	dept := strings.TrimSpace(r.URL.Query().Get("department"))
	if dept == "" {
		httputil.WriteError(w, http.StatusBadRequest, "department is required")
		return
	}
	sc, err := h.issues.Scorecard(r.Context(), dept)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load scorecard")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, sc)
}
