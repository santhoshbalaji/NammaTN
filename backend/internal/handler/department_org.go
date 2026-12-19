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

// DepartmentOrgHandler serves the org-structure editing writes on a
// department's org tree — add / edit / delete / reparent a post
// (docs/nrd-hrm-departmental-portals.md §6.2). Per §6.2 there is
// deliberately NO new JWT role for this: writes sit behind the coarse
// 'official' (+ police/health/admin etc.) role gate in main.go, and this
// handler adds the fine-grained check — admin, OR an active LEAD assignment
// to the post's own department, OR an active hr-management assignment
// (HRM's mandate spans every department's org structure) — exactly like
// AISOfficerHandler.canManage / MineralAssetHandler.canManage, but resolved
// per-post rather than against one fixed department.
type DepartmentOrgHandler struct {
	departments *store.DepartmentStore
	officials   *store.OfficialStore
}

func NewDepartmentOrgHandler(departments *store.DepartmentStore, officials *store.OfficialStore) *DepartmentOrgHandler {
	return &DepartmentOrgHandler{departments: departments, officials: officials}
}

// validOrgLevels mirrors the level strings deptdata's seed actually uses
// (backend/internal/deptdata/data.go) — 'Minister' is the department's
// political head (normally a single seeded root) and the rest are the
// civil-service ranks used down the tree. Kept as a closed set (rather than
// free text) so the level badge the org tree renders stays meaningful.
var validOrgLevels = map[string]bool{
	"Minister":  true,
	"Secretary": true,
	"HOD":       true,
	"Field":     true,
	"Officer":   true,
	"Senior":    true,
}

// authorizeStructure reports whether the caller may edit deptSlug's org
// structure: admin, an active hr-management assignment (any level — HRM's
// mandate spans every department, mirroring AISOfficerHandler.canManage), or
// an active 'lead'-level assignment to THIS department specifically.
func (h *DepartmentOrgHandler) authorizeStructure(r *http.Request, deptSlug string) bool {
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

// resolveDeptSlug looks up the department a post belongs to (for per-post
// authorization) and writes a 404/500 response itself on failure. Returns
// ok=false when a response has already been written.
func (h *DepartmentOrgHandler) resolveDeptSlug(w http.ResponseWriter, r *http.Request, id int) (string, bool) {
	slug, err := h.departments.OrgMemberDepartmentSlug(r.Context(), id)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "post not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load post")
		}
		return "", false
	}
	return slug, true
}

const forbiddenStructureMsg = "requires a department-lead assignment for this department, an HR Management assignment, or admin role"

type orgMemberInput struct {
	Designation string `json:"designation"`
	Level       string `json:"level"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Office      string `json:"office"`
	Position    int    `json:"position"`
	ParentID    *int   `json:"parentId"`
}

func (in *orgMemberInput) normalize() {
	in.Designation = strings.TrimSpace(in.Designation)
	in.Level = strings.TrimSpace(in.Level)
	in.Name = strings.TrimSpace(in.Name)
	in.Email = strings.TrimSpace(in.Email)
	in.Phone = strings.TrimSpace(in.Phone)
	in.Office = strings.TrimSpace(in.Office)
}

func validateOrgMemberInput(designation, level string) string {
	if designation == "" {
		return "designation is required"
	}
	if !validOrgLevels[level] {
		return "level must be one of Minister, Secretary, HOD, Field, Officer, Senior"
	}
	return ""
}

// Add creates a new post under a department's org tree (POST
// /departments/{slug}/org-members). An optional parentId nests it under an
// existing post in the same department; omitted, it becomes an additional
// top-level root.
func (h *DepartmentOrgHandler) Add(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if !h.authorizeStructure(r, slug) {
		httputil.WriteError(w, http.StatusForbidden, forbiddenStructureMsg)
		return
	}
	var in orgMemberInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in.normalize()
	if msg := validateOrgMemberInput(in.Designation, in.Level); msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	member, err := h.departments.AddOrgMember(r.Context(), slug, in.ParentID, in.Designation, in.Level, in.Name, in.Email, in.Phone, in.Office, in.Position)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "department or parent post not found")
		case errors.Is(err, store.ErrOrgMemberCrossDepartment):
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not create post")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, member)
}

// Update edits a post's fields in place (PUT /org-members/{id}). Its parent
// is untouched here — see Reparent to move it.
func (h *DepartmentOrgHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	slug, ok := h.resolveDeptSlug(w, r, id)
	if !ok {
		return
	}
	if !h.authorizeStructure(r, slug) {
		httputil.WriteError(w, http.StatusForbidden, forbiddenStructureMsg)
		return
	}
	var in orgMemberInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in.normalize()
	if msg := validateOrgMemberInput(in.Designation, in.Level); msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	member, found, err := h.departments.UpdateOrgMember(r.Context(), id, in.Designation, in.Level, in.Name, in.Email, in.Phone, in.Office, in.Position)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not update post")
		return
	}
	if !found {
		httputil.WriteError(w, http.StatusNotFound, "post not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, member)
}

// Delete removes a post and its whole subtree (DELETE /org-members/{id}).
// The frontend must warn about the subtree removal before calling this.
func (h *DepartmentOrgHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	slug, ok := h.resolveDeptSlug(w, r, id)
	if !ok {
		return
	}
	if !h.authorizeStructure(r, slug) {
		httputil.WriteError(w, http.StatusForbidden, forbiddenStructureMsg)
		return
	}
	removed, err := h.departments.DeleteOrgMember(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete post")
		return
	}
	if removed == 0 {
		httputil.WriteError(w, http.StatusNotFound, "post not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true, "id": id, "removedCount": removed})
}

type reparentInput struct {
	ParentID *int `json:"parentId"`
}

// Reparent moves a post (and its subtree) under a new parent, or to the top
// level of its own department when parentId is omitted/null (PUT
// /org-members/{id}/parent).
func (h *DepartmentOrgHandler) Reparent(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid post id")
		return
	}
	slug, ok := h.resolveDeptSlug(w, r, id)
	if !ok {
		return
	}
	if !h.authorizeStructure(r, slug) {
		httputil.WriteError(w, http.StatusForbidden, forbiddenStructureMsg)
		return
	}
	var in reparentInput
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	moved, err := h.departments.ReparentOrgMember(r.Context(), id, in.ParentID)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrOrgMemberCycle):
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, store.ErrOrgMemberCrossDepartment):
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		case errors.Is(err, store.ErrNotFound):
			httputil.WriteError(w, http.StatusBadRequest, "new parent post not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not move post")
		}
		return
	}
	if !moved {
		httputil.WriteError(w, http.StatusNotFound, "post not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"moved": true, "id": id})
}
