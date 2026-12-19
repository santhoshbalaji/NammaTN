package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// HRMHandler serves the H1 HR Management cross-department consolidation
// surface (docs/nrd-hrm-departmental-portals.md §3.2 item 3, §6.2): HRM's
// actual mandate is uniform service rules and workforce oversight ACROSS
// every department, not just its own, so — unlike every other departmental
// portal extension tab — this read reaches into every department's staff
// strength. Per §6.2/§9 there is deliberately NO new JWT role for this: the
// gate is a handler-level check for an active hr-management assignment (or
// admin), the exact pattern MineralAssetHandler.canManage uses for its own
// natural-resources write guard.
type HRMHandler struct {
	cadre     *store.DepartmentCadreStrengthStore
	officials *store.OfficialStore
}

func NewHRMHandler(cadre *store.DepartmentCadreStrengthStore, officials *store.OfficialStore) *HRMHandler {
	return &HRMHandler{cadre: cadre, officials: officials}
}

// canManage mirrors MineralAssetHandler.canManage exactly, scoped to
// hr-management: admins always pass; everyone else needs a live
// hr-management row in official_assignments, read fresh from the officials
// store (never trusted off the JWT, which carries only the coarse 'official'
// role).
func (h *HRMHandler) canManage(r *http.Request) bool {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		return false
	}
	for _, role := range claims.Roles {
		if role == "admin" {
			return true
		}
	}
	if h.officials == nil {
		return false
	}
	assignments, err := h.officials.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		return false
	}
	for _, a := range assignments {
		if a.DepartmentSlug == "hr-management" {
			return true
		}
	}
	return false
}

// CadreStrength returns the consolidated cross-department cadre matrix —
// docs/nrd-hrm-departmental-portals.md §3.2 item 3: one row per department
// (all ~43, not only those with a mapped posting), AIS counts derived live,
// state/subordinate cadre aggregated from whatever has been curated so far
// (§7: honestly empty rather than fabricated where nothing is curated yet).
func (h *HRMHandler) CadreStrength(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires an HR Management assignment or admin role")
		return
	}
	rows, err := h.cadre.ConsolidatedWorkforce(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load consolidated workforce")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}

// validCadreTypes is the closed set a cadre-strength row may declare. 'ais'
// here is a curated sanctioned/in-position STRENGTH figure (e.g. from a staff-
// strength statement), distinct from the derived AIS head-count on Workforce.
var validCadreTypes = map[string]bool{"ais": true, "state": true, "subordinate": true}

const forbiddenWorkforceMsg = "requires a department-lead assignment for this department, an HR Management assignment, or admin role"

// authorizeDept reports whether the caller may edit deptSlug's cadre strength —
// admin, an active hr-management assignment (HRM's mandate spans every
// department), or an active 'lead'-level assignment to THIS department. Mirrors
// DepartmentOrgHandler.authorizeStructure so org-structure and workforce edits
// share one authorization model.
func (h *HRMHandler) authorizeDept(r *http.Request, deptSlug string) bool {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		return false
	}
	for _, role := range claims.Roles {
		if role == "admin" {
			return true
		}
	}
	if h.officials == nil {
		return false
	}
	assignments, err := h.officials.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		return false
	}
	for _, a := range assignments {
		if a.DepartmentSlug == "hr-management" {
			return true
		}
		if a.DepartmentSlug == deptSlug && strings.EqualFold(a.RoleLevel, "lead") {
			return true
		}
	}
	return false
}

// cadreStrengthInput is the body of a per-department cadre-strength upsert.
type cadreStrengthInput struct {
	CadreType   string `json:"cadreType"`
	Service     string `json:"service"`
	Designation string `json:"designation"` // '' = a whole-service line; else a posting
	Sanctioned  int    `json:"sanctioned"`
	Filled      int    `json:"filled"`
	AsOf        string `json:"asOf"`
	Source      string `json:"source"`
}

// UpsertCadreStrength writes one cadre-strength row for a department — a whole-
// service line (blank designation) or a posting within a service — and returns
// the department's refreshed workforce. PUT /departments/{slug}/cadre-strength.
func (h *HRMHandler) UpsertCadreStrength(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if !h.authorizeDept(r, slug) {
		httputil.WriteError(w, http.StatusForbidden, forbiddenWorkforceMsg)
		return
	}
	var in cadreStrengthInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in.CadreType = strings.TrimSpace(strings.ToLower(in.CadreType))
	in.Service = strings.TrimSpace(in.Service)
	in.Designation = strings.TrimSpace(in.Designation)
	in.Source = strings.TrimSpace(in.Source)
	in.AsOf = strings.TrimSpace(in.AsOf)
	if !validCadreTypes[in.CadreType] {
		httputil.WriteError(w, http.StatusBadRequest, "cadreType must be one of ais, state, subordinate")
		return
	}
	if in.Service == "" {
		httputil.WriteError(w, http.StatusBadRequest, "service is required")
		return
	}
	if in.Sanctioned < 0 || in.Filled < 0 {
		httputil.WriteError(w, http.StatusBadRequest, "sanctioned and filled must be non-negative")
		return
	}
	if err := h.cadre.Upsert(r.Context(), store.CadreStrengthRow{
		DepartmentSlug: slug,
		CadreType:      in.CadreType,
		Service:        in.Service,
		Designation:    in.Designation,
		Sanctioned:     in.Sanctioned,
		Filled:         in.Filled,
		AsOf:           in.AsOf,
		Source:         in.Source,
	}); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not save cadre strength")
		return
	}
	wf, err := h.cadre.Workforce(r.Context(), slug, nil)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not reload workforce")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, wf)
}

// DeleteCadreStrength removes one cadre-strength row keyed by cadreType /
// service / designation (query params) and returns the refreshed workforce.
// DELETE /departments/{slug}/cadre-strength.
func (h *HRMHandler) DeleteCadreStrength(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if !h.authorizeDept(r, slug) {
		httputil.WriteError(w, http.StatusForbidden, forbiddenWorkforceMsg)
		return
	}
	cadreType := strings.TrimSpace(strings.ToLower(r.URL.Query().Get("cadreType")))
	service := strings.TrimSpace(r.URL.Query().Get("service"))
	designation := strings.TrimSpace(r.URL.Query().Get("designation"))
	if cadreType == "" || service == "" {
		httputil.WriteError(w, http.StatusBadRequest, "cadreType and service are required")
		return
	}
	removed, err := h.cadre.Delete(r.Context(), slug, cadreType, service, designation)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete cadre strength")
		return
	}
	if removed == 0 {
		httputil.WriteError(w, http.StatusNotFound, "cadre-strength row not found")
		return
	}
	wf, err := h.cadre.Workforce(r.Context(), slug, nil)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not reload workforce")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, wf)
}
