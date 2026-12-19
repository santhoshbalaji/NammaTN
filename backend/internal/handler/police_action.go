package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// PoliceActionHandler handles the police officer action track on issues.
// POST /api/v1/issues/{id}/police-action — gated RequireRoles("police") +
// CanActOnIssue scope check.
type PoliceActionHandler struct {
	assignments *store.PoliceAssignmentStore
	issues      *store.IssueStore
}

func NewPoliceActionHandler(assignments *store.PoliceAssignmentStore, issues *store.IssueStore) *PoliceActionHandler {
	return &PoliceActionHandler{assignments: assignments, issues: issues}
}

type policeActionRequest struct {
	Status string `json:"status"` // acknowledged | in_progress | action_taken | resolved
	Note   string `json:"note"`   // optional citizen-visible note
	FirRef string `json:"firRef"` // optional FIR / CSR reference
}

// Act records a police status change on an issue. The officer must have an
// active assignment that covers the issue (scope check via CanActOnIssue);
// returns 403 when out of scope.
func (h *PoliceActionHandler) Act(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}

	issueID, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}

	var req policeActionRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	status := strings.TrimSpace(req.Status)
	if !store.ValidPoliceStatus(status) {
		httputil.WriteError(w, http.StatusBadRequest,
			"status must be one of: acknowledged, in_progress, action_taken, resolved")
		return
	}

	// Load the officer's active assignments.
	assignments, err := h.assignments.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your assignments")
		return
	}

	// Scope check: the officer must have at least one assignment covering this issue.
	ok, err = h.issues.CanActOnIssue(r.Context(), claims.UserID, issueID, assignments)
	if err != nil {
		if errors.Is(err, store.ErrIssueNotFound) {
			httputil.WriteErrorCode(w, http.StatusNotFound, httputil.CodeNotFound, "issue not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not check scope")
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusForbidden,
			"this issue is not within your assignment scope")
		return
	}

	// Pick the first matching assignment's display label and id for the audit row.
	scopeLabel := ""
	assignmentID := 0
	for _, a := range assignments {
		if !a.Active {
			continue
		}
		// Re-check scope per assignment to find the matching one for the label.
		covered, _ := h.issues.CanActOnIssue(r.Context(), claims.UserID, issueID, []store.PoliceAssignment{a})
		if covered {
			scopeLabel = a.DisplayLabel
			assignmentID = a.ID
			break
		}
	}
	if scopeLabel == "" {
		scopeLabel = "TN Police"
	}

	detail, err := h.issues.PoliceAction(r.Context(), store.PoliceActionInput{
		IssueID:      issueID,
		UserID:       claims.UserID,
		AssignmentID: assignmentID,
		Status:       status,
		Note:         strings.TrimSpace(req.Note),
		FirRef:       strings.TrimSpace(req.FirRef),
		ScopeLabel:   scopeLabel,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not record police action")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}
