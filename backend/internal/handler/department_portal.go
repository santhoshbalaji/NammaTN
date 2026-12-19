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

// DepartmentPortalHandler provides delegated provisioning for the generic
// departments (the ~40 that aren't Police/Health/Finance). A department
// STATE-LEAD — an official holding an active, state-scoped (districtId == 0),
// role_level='lead' assignment for a department — may create, list, and revoke
// DISTRICT-scoped staff for that same department WITHOUT the platform 'admin'
// role. This mirrors PolicePortalHandler's requireStateAdmin delegation model,
// generalised to the (department, district) scope grid that official_assignments
// already supports.
//
// A state-lead may not mint other state-level or 'lead' officials — only a
// platform admin can, via POST /admin/officials.
type DepartmentPortalHandler struct {
	officials *store.OfficialStore
	users     *store.UserStore
}

// NewDepartmentPortalHandler wires the handler with the official + user stores.
// The user store lets a state-lead target a user by email (they have no access
// to the platform user roster).
func NewDepartmentPortalHandler(officials *store.OfficialStore, users *store.UserStore) *DepartmentPortalHandler {
	return &DepartmentPortalHandler{officials: officials, users: users}
}

// stateLeadDepartments returns the set of department slugs for which the caller
// holds an active state-scope (district-less) lead assignment. ListForUser only
// returns active rows, so no separate active check is needed.
func (h *DepartmentPortalHandler) stateLeadDepartments(r *http.Request, userID string) (map[string]bool, error) {
	items, err := h.officials.ListForUser(r.Context(), userID)
	if err != nil {
		return nil, err
	}
	depts := map[string]bool{}
	for _, a := range items {
		// State-level = no district (0); lead = provisioning authority.
		if a.RoleLevel == "lead" && a.DistrictID == 0 && a.DepartmentSlug != "" {
			depts[a.DepartmentSlug] = true
		}
	}
	return depts, nil
}

// requireStateLead reads the caller and their led-department set, writing the
// appropriate error when the caller leads no department. Callers must return
// immediately when the final bool is false.
func (h *DepartmentPortalHandler) requireStateLead(w http.ResponseWriter, r *http.Request) (string, map[string]bool, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return "", nil, false
	}
	depts, err := h.stateLeadDepartments(r, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not verify your department assignment")
		return "", nil, false
	}
	if len(depts) == 0 {
		httputil.WriteError(w, http.StatusForbidden, "a state-level department lead assignment is required")
		return "", nil, false
	}
	return claims.UserID, depts, true
}

// provisionDistrictOfficerRequest identifies the target by userId or email (one
// required) and the district-scoped assignment to create.
type provisionDistrictOfficerRequest struct {
	UserID         string `json:"userId"`
	Email          string `json:"email"`
	DepartmentSlug string `json:"departmentSlug"`
	DistrictID     int    `json:"districtId"`
	DisplayLabel   string `json:"displayLabel"`
}

// ProvisionDistrictOfficer creates a district-scoped official assignment for a
// department the caller leads at state level. The new assignment is always
// role_level='staff' and district-scoped — a state-lead cannot create peers.
//
// POST /api/v1/department/officers
func (h *DepartmentPortalHandler) ProvisionDistrictOfficer(w http.ResponseWriter, r *http.Request) {
	callerID, ledDepts, ok := h.requireStateLead(w, r)
	if !ok {
		return
	}

	var req provisionDistrictOfficerRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	dept := strings.TrimSpace(req.DepartmentSlug)
	if dept == "" {
		httputil.WriteError(w, http.StatusBadRequest, "departmentSlug is required")
		return
	}
	if !ledDepts[dept] {
		httputil.WriteError(w, http.StatusForbidden, "you may only provision staff for a department you lead")
		return
	}
	if req.DistrictID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "districtId is required — state leads may only create district-scoped staff")
		return
	}

	// Resolve the target user: prefer an explicit userId; otherwise look up by
	// email (a state-lead has no access to the platform user roster).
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

	in := store.AssignOfficialInput{
		UserID:         targetUserID,
		DepartmentSlug: dept,
		DistrictID:     req.DistrictID,
		DisplayLabel:   strings.TrimSpace(req.DisplayLabel),
		RoleLevel:      "staff", // delegated provisioning creates staff, never leads
		CreatedBy:      callerID,
	}
	a, err := h.officials.Assign(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrAssignmentTarget):
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, store.ErrAssignmentExists):
			httputil.WriteError(w, http.StatusConflict, err.Error())
		case errors.Is(err, store.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "user or district not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not provision district officer")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, a)
}

// ListDepartmentOfficers returns active assignments across the departments the
// caller leads.
//
// GET /api/v1/department/officers
func (h *DepartmentPortalHandler) ListDepartmentOfficers(w http.ResponseWriter, r *http.Request) {
	_, ledDepts, ok := h.requireStateLead(w, r)
	if !ok {
		return
	}
	all, err := h.officials.ListAll(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load department officers")
		return
	}
	items := make([]store.OfficialAssignment, 0, len(all))
	for _, a := range all {
		if ledDepts[a.DepartmentSlug] {
			items = append(items, a)
		}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"assignments": items})
}

// RevokeDistrictOfficer deactivates an assignment, provided it belongs to a
// department the caller leads.
//
// DELETE /api/v1/department/officers/{id}
func (h *DepartmentPortalHandler) RevokeDistrictOfficer(w http.ResponseWriter, r *http.Request) {
	_, ledDepts, ok := h.requireStateLead(w, r)
	if !ok {
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid assignment id")
		return
	}
	// Verify the target belongs to a led department before revoking.
	all, err := h.officials.ListAll(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load assignments")
		return
	}
	var target *store.OfficialAssignment
	for i := range all {
		if all[i].ID == id {
			target = &all[i]
			break
		}
	}
	if target == nil {
		httputil.WriteError(w, http.StatusNotFound, "assignment not found or already revoked")
		return
	}
	if !ledDepts[target.DepartmentSlug] {
		httputil.WriteError(w, http.StatusForbidden, "you may only revoke staff in a department you lead")
		return
	}
	if err := h.officials.Revoke(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "assignment not found or already revoked")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not revoke assignment")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"revoked": true, "id": id})
}
