package handler

import (
	"net/http"
	"strconv"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// InsightsHandler serves admin-only analytics over the confidential issue
// categories (corruption-bribery, crime-reporting, women-safety,
// public-safety-hazards). Every endpoint returns only aggregate counts —
// no individual report is ever exposed.
type InsightsHandler struct {
	issues *store.IssueStore
}

// NewInsightsHandler constructs an InsightsHandler backed by the given IssueStore.
func NewInsightsHandler(issues *store.IssueStore) *InsightsHandler {
	return &InsightsHandler{issues: issues}
}

// Crime handles GET /admin/insights/crime
//
// Optional query parameter:
//
//	?district=<id>  — scope results to one revenue district (0 or absent = state-wide)
//
// The response is a CrimeInsights JSON object containing only aggregate
// counts/sums. Admin role is enforced by the router middleware, not here.
func (h *InsightsHandler) Crime(w http.ResponseWriter, r *http.Request) {
	districtID := 0
	if raw := r.URL.Query().Get("district"); raw != "" {
		if id, err := strconv.Atoi(raw); err == nil && id > 0 {
			districtID = id
		}
	}

	data, err := h.issues.CrimeInsights(r.Context(), districtID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load crime insights")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, data)
}

// ConfidentialSummary handles GET /admin/insights/confidential-summary — a compact
// total-issues / confidential-count / by-category summary for the home dashboard.
// Aggregate counts only. Admin role is enforced by the router middleware.
func (h *InsightsHandler) ConfidentialSummary(w http.ResponseWriter, r *http.Request) {
	data, err := h.issues.ConfidentialStats(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load confidential summary")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, data)
}

// PoliceResponsiveness handles GET /insights/police-responsiveness — the public
// "are the police responsive?" scorecard. Aggregate counts only: total/resolved/
// rates + per-district breakdown. Gated by the crime_insights or admin role
// (same gate as the crime insights endpoint) so it is not exposed to the open
// internet but is accessible to analysts, journalists, and civil-society groups
// that have been granted the role.
func (h *InsightsHandler) PoliceResponsiveness(w http.ResponseWriter, r *http.Request) {
	data, err := h.issues.PoliceResponsivenessStats(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police responsiveness")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, data)
}
