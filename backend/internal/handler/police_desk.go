package handler

import (
	"net/http"
	"strconv"
	"strings"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// PoliceDeskHandler serves the police officer work-desk: a scoped issue queue
// and summary derived from the officer's active police_assignments.
type PoliceDeskHandler struct {
	assignments *store.PoliceAssignmentStore
	issues      *store.IssueStore
}

// NewPoliceDeskHandler wires the handler with its store dependencies.
func NewPoliceDeskHandler(assignments *store.PoliceAssignmentStore, issues *store.IssueStore) *PoliceDeskHandler {
	return &PoliceDeskHandler{assignments: assignments, issues: issues}
}

// Queue returns the issues visible to the signed-in police officer based on
// their active assignments.  Supports the same query params as the official
// queue: status, category, severity, districtId, q, sort, limit, offset.
func (h *PoliceDeskHandler) Queue(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}

	assignments, err := h.assignments.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your assignments")
		return
	}

	q := r.URL.Query()
	f := store.IssueFilter{
		Status:       strings.TrimSpace(q.Get("status")),
		CategorySlug: strings.TrimSpace(q.Get("category")),
		Severity:     strings.TrimSpace(q.Get("severity")),
		Q:            strings.TrimSpace(q.Get("q")),
		Sort:         strings.TrimSpace(q.Get("sort")),
	}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		f.DistrictID = v
	}
	limit, offset := paginationParams(r)
	f.Limit, f.Offset = limit, offset

	items, err := h.issues.PoliceQueue(r.Context(), assignments, f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your queue")
		return
	}
	if items == nil {
		items = []store.Issue{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Summary returns status + category counts scoped to the signed-in officer's
// active assignments.
func (h *PoliceDeskHandler) Summary(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}

	assignments, err := h.assignments.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your assignments")
		return
	}

	summary, err := h.issues.PoliceSummary(r.Context(), assignments)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load summary")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

// Insights returns Phase 4 operational metrics (response/resolution times,
// status breakdown, category/severity/wing/district breakdowns) scoped to the
// signed-in officer's active assignments.
func (h *PoliceDeskHandler) Insights(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}

	assignments, err := h.assignments.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your assignments")
		return
	}

	data, err := h.issues.PoliceInsights(r.Context(), assignments)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load insights")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, data)
}
