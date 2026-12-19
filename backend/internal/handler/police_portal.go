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
	"nammatn/backend/internal/policedata"
	"nammatn/backend/internal/store"
)

// PolicePortalHandler provides delegated provisioning endpoints accessible to
// state-scope police users ("state admins"). A state-scope officer can create,
// list, and revoke station/unit/wing assignments WITHOUT needing the platform
// 'admin' role. They cannot mint new state-scope assignments (only a platform
// admin can do that via the /admin/police-officers route).
type PolicePortalHandler struct {
	assignments *store.PoliceAssignmentStore
	users       *store.UserStore
}

// NewPolicePortalHandler wires the handler with the assignment + user stores.
// The user store lets a state admin target a user by email (they have no access
// to the platform user roster, so they cannot look up raw user ids).
func NewPolicePortalHandler(assignments *store.PoliceAssignmentStore, users *store.UserStore) *PolicePortalHandler {
	return &PolicePortalHandler{assignments: assignments, users: users}
}

// isStateAdmin returns true iff the given userID has at least one active
// police assignment with scope == "state". It is used to gate the delegated
// provisioning endpoints so that only state-scope officers can manage other
// officers, without requiring the platform 'admin' role.
func (h *PolicePortalHandler) isStateAdmin(r *http.Request, userID string) (bool, error) {
	items, err := h.assignments.ListForUser(r.Context(), userID)
	if err != nil {
		return false, err
	}
	for _, a := range items {
		if a.Scope == "state" && a.Active {
			return true, nil
		}
	}
	return false, nil
}

// requireStateAdmin is a shared guard: reads the authenticated caller's
// userID, calls isStateAdmin, and writes the appropriate error if the check
// fails. Returns (userID, ok); callers must return immediately when !ok.
func (h *PolicePortalHandler) requireStateAdmin(w http.ResponseWriter, r *http.Request) (string, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return "", false
	}
	stateAdmin, err := h.isStateAdmin(r, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not verify your police assignment")
		return "", false
	}
	if !stateAdmin {
		httputil.WriteError(w, http.StatusForbidden, "state-scope police assignment required")
		return "", false
	}
	return claims.UserID, true
}

// provisionPoliceOfficerRequest is the delegated-provisioning payload. The target
// user can be identified either by userId or by email (one is required) — a state
// admin has no user-roster access, so email is the usual path.
type provisionPoliceOfficerRequest struct {
	UserID       string `json:"userId"`
	Email        string `json:"email"`
	Scope        string `json:"scope"`
	StationID    *int   `json:"stationId"`
	UnitID       *int   `json:"unitId"`
	WingSlug     string `json:"wingSlug"`
	RankLabel    string `json:"rankLabel"`
	DisplayLabel string `json:"displayLabel"`
}

// ProvisionOfficer creates a station / unit / wing police assignment on behalf
// of the authenticated state-scope officer. Scope 'state' is rejected — only
// the platform admin (via /admin/police-officers) can mint state admins.
//
// POST /api/v1/police/officers
func (h *PolicePortalHandler) ProvisionOfficer(w http.ResponseWriter, r *http.Request) {
	callerID, ok := h.requireStateAdmin(w, r)
	if !ok {
		return
	}

	var req provisionPoliceOfficerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	// Resolve the target user: prefer an explicit userId; otherwise look the user
	// up by email (a state admin has no access to the platform user roster).
	targetUserID := strings.TrimSpace(req.UserID)
	if targetUserID == "" {
		email := strings.TrimSpace(req.Email)
		if email == "" {
			httputil.WriteError(w, http.StatusBadRequest, "userId or email is required")
			return
		}
		u, _, err := h.users.GetByEmail(r.Context(), email)
		if err != nil {
			if errors.Is(err, store.ErrNotFound) {
				httputil.WriteError(w, http.StatusNotFound, "no user with that email — they must sign in once first")
				return
			}
			httputil.WriteError(w, http.StatusInternalServerError, "could not look up user by email")
			return
		}
		targetUserID = u.ID
	}

	scope := strings.TrimSpace(req.Scope)
	if scope == "" {
		httputil.WriteError(w, http.StatusBadRequest, "scope is required (station|unit|wing)")
		return
	}

	// State admins cannot mint other state admins — that requires a platform admin.
	if scope == "state" {
		httputil.WriteError(w, http.StatusForbidden, "scope 'state' may only be granted by a platform admin via /admin/police-officers")
		return
	}

	switch scope {
	case "station", "unit", "wing":
	default:
		httputil.WriteError(w, http.StatusBadRequest, "scope must be one of: station, unit, wing")
		return
	}

	// For wing scope, validate the slug against the known wing/directorate catalog.
	if scope == "wing" {
		slug := strings.TrimSpace(req.WingSlug)
		if slug == "" {
			httputil.WriteError(w, http.StatusBadRequest, "wingSlug is required for scope 'wing'")
			return
		}
		if _, known := policedata.WingBySlug(slug); !known {
			httputil.WriteError(w, http.StatusBadRequest, "unknown wingSlug; see GET /api/v1/police/wings for valid slugs")
			return
		}
	}

	in := store.AssignPoliceInput{
		UserID:       targetUserID,
		Scope:        scope,
		StationID:    req.StationID,
		UnitID:       req.UnitID,
		WingSlug:     strings.TrimSpace(req.WingSlug),
		RankLabel:    strings.TrimSpace(req.RankLabel),
		DisplayLabel: strings.TrimSpace(req.DisplayLabel),
		CreatedBy:    callerID,
	}

	a, err := h.assignments.Assign(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrPoliceAssignmentExists):
			httputil.WriteError(w, http.StatusConflict, err.Error())
		case errors.Is(err, store.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "user, station, or unit not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not provision police officer")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, a)
}

// ListPortalOfficers returns all active police assignments so the state admin
// can review the full roster from within the police portal.
//
// GET /api/v1/police/officers
func (h *PolicePortalHandler) ListPortalOfficers(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireStateAdmin(w, r); !ok {
		return
	}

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

// RevokePortalOfficer deactivates a police assignment by id. The state admin
// can revoke any active assignment (including state-scope ones) to support
// off-boarding workflows.
//
// DELETE /api/v1/police/officers/{id}
func (h *PolicePortalHandler) RevokePortalOfficer(w http.ResponseWriter, r *http.Request) {
	if _, ok := h.requireStateAdmin(w, r); !ok {
		return
	}

	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid assignment id")
		return
	}

	if err := h.assignments.Revoke(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "assignment not found or already revoked")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not revoke assignment")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"revoked": true, "id": id})
}
