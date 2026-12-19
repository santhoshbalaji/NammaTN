package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// AISOfficerHandler serves the public AIS roster + officer↔post mapping
// reads, and (docs/nrd-hrm-departmental-portals.md §6.2, G10) the writes HR
// Management officials use to maintain the cadre. Per §6.2 there is
// deliberately NO new JWT role for this: writes sit behind the coarse
// 'official' (+admin etc.) role gate in main.go, and this handler adds the
// fine-grained check — admin, or a live hr-management assignment — exactly
// like MineralAssetHandler.canManage / HRMHandler.canManage.
type AISOfficerHandler struct {
	officers    *store.AISOfficerStore
	officials   *store.OfficialStore   // write-guard assignment lookup (AttachOfficials)
	departments *store.DepartmentStore // org_member target → department resolve (AttachDepartments)
}

func NewAISOfficerHandler(officers *store.AISOfficerStore) *AISOfficerHandler {
	return &AISOfficerHandler{officers: officers}
}

// AttachOfficials gives the handler the assignment lookup for the write guard.
func (h *AISOfficerHandler) AttachOfficials(officials *store.OfficialStore) {
	h.officials = officials
}

// AttachDepartments gives the handler the org_member→department lookup used
// by canManageAssignment to authorize a department-lead's officer mapping on
// their own department's posts.
func (h *AISOfficerHandler) AttachDepartments(departments *store.DepartmentStore) {
	h.departments = departments
}

// canManage mirrors MineralAssetHandler.canManage / HRMHandler.canManage
// exactly, scoped to hr-management: admins always pass; everyone else needs a
// live hr-management row in official_assignments, read fresh from the
// officials store (never trusted off the JWT, which carries only the coarse
// 'official' role). The AIS roster + officer↔post mappings are HR
// Management's actual mandate (uniform service rules across departments), so
// unlike a department-scoped registry, ANY hr-management assignment (not
// tied to a specific department) is sufficient.
func (h *AISOfficerHandler) canManage(r *http.Request) bool {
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

var validServices = map[string]bool{"IAS": true, "IPS": true, "IFS": true}

func (h *AISOfficerHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.officers.ListAll(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load officers")
		return
	}
	if items == nil {
		items = []store.AISOfficer{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *AISOfficerHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	item, err := h.officers.GetByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "officer not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load officer")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// validate normalises and checks a create/update payload.
func validate(in *store.AISOfficerInput) string {
	in.Name = strings.TrimSpace(in.Name)
	in.Service = strings.ToUpper(strings.TrimSpace(in.Service))
	in.Designation = strings.TrimSpace(in.Designation)
	if in.Name == "" {
		return "name is required"
	}
	if !validServices[in.Service] {
		return "service must be one of IAS, IPS, IFS"
	}
	if in.BatchYear != 0 && (in.BatchYear < 1900 || in.BatchYear > 2100) {
		return "batchYear is out of range"
	}
	return ""
}

func (h *AISOfficerHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires an HR Management assignment or admin role")
		return
	}
	var in store.AISOfficerInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if msg := validate(&in); msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	officer, err := h.officers.Create(r.Context(), in)
	if err != nil {
		if isUniqueViolation(err) {
			httputil.WriteError(w, http.StatusConflict, "an officer with this name and service already exists")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not create officer")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, officer)
}

func (h *AISOfficerHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires an HR Management assignment or admin role")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var in store.AISOfficerInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if msg := validate(&in); msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	officer, err := h.officers.Update(r.Context(), id, in)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "officer not found")
			return
		}
		if isUniqueViolation(err) {
			httputil.WriteError(w, http.StatusConflict, "an officer with this name and service already exists")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not update officer")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, officer)
}

func (h *AISOfficerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires an HR Management assignment or admin role")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.officers.Delete(r.Context(), id); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete officer")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// isUniqueViolation reports whether err is a Postgres unique-constraint error (SQLSTATE 23505).
func isUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

// isForeignKeyViolation reports whether err is a Postgres FK violation (SQLSTATE 23503).
func isForeignKeyViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23503"
}

// ---- Officer ↔ post assignments ----

// canManageAssignment authorizes a specific officer↔post mapping write.
// canManage() (admin or hr-management — HRM's mandate spans every officer
// mapping) always passes. For an org_member target specifically, a
// department LEAD may also map/clear the AIS officer on a post IN THEIR OWN
// department — the org-structure editing feature extends officer↔post
// mapping to department leads, not just admin/hr-management (docs/nrd-hrm-
// departmental-portals.md §6.2). Other target types (district_collector,
// division_officer) keep the canManage-only gate; a department has no
// notion of "leading" a district or revenue division.
func (h *AISOfficerHandler) canManageAssignment(r *http.Request, targetType string, targetID int) bool {
	if h.canManage(r) {
		return true
	}
	if targetType != "org_member" || targetID <= 0 || h.departments == nil || h.officials == nil {
		return false
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		return false
	}
	slug, err := h.departments.OrgMemberDepartmentSlug(r.Context(), targetID)
	if err != nil {
		return false
	}
	assignments, err := h.officials.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		return false
	}
	for _, a := range assignments {
		if a.DepartmentSlug == slug && strings.EqualFold(a.RoleLevel, "lead") {
			return true
		}
	}
	return false
}

var validTargetTypes = map[string]bool{
	"org_member":         true, // departments org-tree post (org_members.id)
	"district_collector": true, // revenue District Collector (districts.id)
	"division_officer":   true, // revenue Sub-Collector / RDO (revenue_divisions.id)
}

type assignmentInput struct {
	TargetType string `json:"targetType"`
	TargetID   int    `json:"targetId"`
	OfficerID  int    `json:"officerId"`
}

func (h *AISOfficerHandler) ListAssignments(w http.ResponseWriter, r *http.Request) {
	items, err := h.officers.ListAssignments(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load assignments")
		return
	}
	if items == nil {
		items = []store.Assignment{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *AISOfficerHandler) SetAssignment(w http.ResponseWriter, r *http.Request) {
	var in assignmentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in.TargetType = strings.TrimSpace(in.TargetType)
	if !h.canManageAssignment(r, in.TargetType, in.TargetID) {
		httputil.WriteError(w, http.StatusForbidden, "requires an HR Management assignment, a department-lead assignment for this post, or admin role")
		return
	}
	if !validTargetTypes[in.TargetType] {
		httputil.WriteError(w, http.StatusBadRequest, "invalid targetType")
		return
	}
	if in.TargetID <= 0 || in.OfficerID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "targetId and officerId are required")
		return
	}
	assignment, err := h.officers.SetAssignment(r.Context(), in.TargetType, in.TargetID, in.OfficerID)
	if err != nil {
		if isForeignKeyViolation(err) {
			httputil.WriteError(w, http.StatusBadRequest, "officer not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not save assignment")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, assignment)
}

// Reconcile pulls every IAS/IPS/IFS officer currently shown on the Departments
// and Revenue Jurisdiction pages into the AIS roster and links them to their posts.
func (h *AISOfficerHandler) Reconcile(w http.ResponseWriter, r *http.Request) {
	result, err := h.officers.ReconcileFromPosts(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "reconcile failed")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, result)
}

func (h *AISOfficerHandler) ClearAssignment(w http.ResponseWriter, r *http.Request) {
	targetType := strings.TrimSpace(r.URL.Query().Get("targetType"))
	targetID, err := strconv.Atoi(r.URL.Query().Get("targetId"))
	if !h.canManageAssignment(r, targetType, targetID) {
		httputil.WriteError(w, http.StatusForbidden, "requires an HR Management assignment, a department-lead assignment for this post, or admin role")
		return
	}
	if err != nil || !validTargetTypes[targetType] || targetID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "valid targetType and targetId are required")
		return
	}
	if err := h.officers.ClearAssignment(r.Context(), targetType, targetID); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not clear assignment")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}
