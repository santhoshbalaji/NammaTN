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

// PoliceAssignmentHandler manages admin-provisioned police officer enrolment and
// the police officer's own scoped assignments view.
type PoliceAssignmentHandler struct {
	assignments *store.PoliceAssignmentStore
}

func NewPoliceAssignmentHandler(assignments *store.PoliceAssignmentStore) *PoliceAssignmentHandler {
	return &PoliceAssignmentHandler{assignments: assignments}
}

type assignPoliceOfficerRequest struct {
	UserID       string `json:"userId"`
	Scope        string `json:"scope"`
	StationID    *int   `json:"stationId"`
	UnitID       *int   `json:"unitId"`
	WingSlug     string `json:"wingSlug"`
	RankLabel    string `json:"rankLabel"`
	DisplayLabel string `json:"displayLabel"`
}

// AssignOfficer grants a user the police role scoped to a station / unit / wing / state.
func (h *PoliceAssignmentHandler) AssignOfficer(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.ClaimsFromContext(r.Context())
	var req assignPoliceOfficerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.UserID = strings.TrimSpace(req.UserID)
	if req.UserID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "userId is required")
		return
	}
	scope := strings.TrimSpace(req.Scope)
	if scope == "" {
		httputil.WriteError(w, http.StatusBadRequest, "scope is required (station|unit|wing|state)")
		return
	}
	switch scope {
	case "station", "unit", "wing", "state":
	default:
		httputil.WriteError(w, http.StatusBadRequest, "scope must be one of: station, unit, wing, state")
		return
	}

	in := store.AssignPoliceInput{
		UserID:       req.UserID,
		Scope:        scope,
		StationID:    req.StationID,
		UnitID:       req.UnitID,
		WingSlug:     strings.TrimSpace(req.WingSlug),
		RankLabel:    strings.TrimSpace(req.RankLabel),
		DisplayLabel: strings.TrimSpace(req.DisplayLabel),
	}
	if actor != nil {
		in.CreatedBy = actor.UserID
	}

	a, err := h.assignments.Assign(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrPoliceAssignmentExists):
			httputil.WriteError(w, http.StatusConflict, err.Error())
		case errors.Is(err, store.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "user, station, or unit not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not assign police officer")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, a)
}

// RevokeOfficer deactivates a police assignment by id.
func (h *PoliceAssignmentHandler) RevokeOfficer(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid assignment id")
		return
	}
	if err := h.assignments.Revoke(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "assignment not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not revoke assignment")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"revoked": true, "id": id})
}

// MyAssignments returns the signed-in police officer's own active assignments.
func (h *PoliceAssignmentHandler) MyAssignments(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	items, err := h.assignments.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your assignments")
		return
	}
	if items == nil {
		items = []store.PoliceAssignment{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"assignments": items})
}

// ListOfficers returns all active police assignments for the admin roster view.
// GET /api/v1/admin/police-officers
func (h *PoliceAssignmentHandler) ListOfficers(w http.ResponseWriter, r *http.Request) {
	items, err := h.assignments.ListAll(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police officers")
		return
	}
	if items == nil {
		items = []store.PoliceAssignment{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"assignments": items})
}
