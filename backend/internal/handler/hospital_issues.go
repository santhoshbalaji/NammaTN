package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// PortalIssues handles GET /api/v1/health-portal/issues.
// Returns health issues scoped to the caller's portal tier.
// Query param ?status=open (default) | all.
func (h *HospitalHandler) PortalIssues(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}

	scope, allowed, serr := h.resolveHealthScope(r, claims)
	if !allowed {
		httputil.WriteError(w, http.StatusForbidden, "not a health portal user")
		return
	}
	if serr != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve your scope")
		return
	}

	status := r.URL.Query().Get("status")
	if status == "" {
		status = "open"
	}
	if status != "open" && status != "all" {
		status = "open"
	}

	issues, err := h.issues.ListHealthIssues(r.Context(), scope, status)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load issues")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, issues)
}

// resolveHealthActionScope is the single health-tier scope check, shared by
// PortalIssueReply, the reassign checker built in IssueHandler.Reassign, and
// ServiceHandler.SetStatus's health-tier fallback.
// deptHealth reports whether the issue is a health-department issue at all;
// allowed additionally reports whether claims' tier covers it (ministry-wide for
// admin/health_dept, the officer's own district for health_district, the
// manager's own hospital for hospital_manager). err is non-nil only for a
// genuine lookup failure (issue not found / DB error).
func (h *HospitalHandler) resolveHealthActionScope(ctx context.Context, claims *auth.Claims, issueID int) (deptHealth bool, allowed bool, label string, err error) {
	deptHealth, districtID, hospitalID, err := h.issues.HealthIssueScopeCheck(ctx, issueID)
	if err != nil || !deptHealth {
		return deptHealth, false, "", err
	}

	switch {
	case hasRole(claims.Roles, "admin") || hasRole(claims.Roles, "health_dept"):
		// Ministry tier: statewide access.
		return true, true, "Health Dept", nil

	case hasRole(claims.Roles, "health_district"):
		// District tier: covers the issue only if it's in their district.
		if districtID == 0 {
			return true, false, "", nil
		}
		can, cerr := h.hospitals.CanManageDistrict(ctx, claims.UserID, districtID)
		if cerr != nil || !can {
			return true, false, "", cerr
		}
		districtName := ""
		districts, _ := h.hospitals.DistrictsForOfficer(ctx, claims.UserID)
		for _, d := range districts {
			if d.ID == districtID {
				districtName = d.Name
				break
			}
		}
		if districtName != "" {
			return true, true, districtName + " Health Dept", nil
		}
		return true, true, "District Health Dept", nil

	case hasRole(claims.Roles, "hospital_manager"):
		// Hospital tier: covers the issue only if it references one of their hospitals.
		if hospitalID == 0 {
			return true, false, "", nil
		}
		managedHospitals, merr := h.hospitals.ListManagedByUser(ctx, claims.UserID)
		if merr != nil {
			return true, false, "", merr
		}
		for _, hosp := range managedHospitals {
			if hosp.ID == hospitalID {
				return true, true, hosp.Name, nil
			}
		}
		return true, false, "", nil
	}

	return true, false, "", nil
}

// PortalIssueReply handles POST /api/v1/health-portal/issues/{id}/reply.
// Posts a badged official response on behalf of the caller. Reply-only — does NOT
// change issue status. Body: {"body": "...", "photoUrl": "..." (optional)}.
func (h *HospitalHandler) PortalIssueReply(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}

	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}

	var req struct {
		Body     string `json:"body"`
		PhotoURL string `json:"photoUrl"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if len([]rune(req.Body)) == 0 {
		httputil.WriteError(w, http.StatusBadRequest, "body is required")
		return
	}

	ctx := r.Context()
	deptHealth, authorized, label, aerr := h.resolveHealthActionScope(ctx, claims, id)
	if aerr != nil {
		httputil.WriteError(w, http.StatusNotFound, "issue not found")
		return
	}
	if !deptHealth {
		httputil.WriteError(w, http.StatusForbidden, "this issue is not a health department issue")
		return
	}
	if !authorized {
		httputil.WriteError(w, http.StatusForbidden, "you do not have permission to reply to this issue")
		return
	}

	update, err := h.issues.AddOfficialReply(ctx, id, claims.UserID, req.Body, req.PhotoURL, label, "health", 0)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not post reply")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, update)
}

// resolveHealthScope converts the caller's roles into a HealthIssueScope.
// allowed is false when the caller has no health portal role (→ 403). err is
// non-nil for a genuine assignment-lookup failure (→ 500); it is NEVER swallowed
// into an empty scope, because an empty district/hospital scope now fails closed
// and returning it silently would hide the failure as "no issues".
func (h *HospitalHandler) resolveHealthScope(r *http.Request, claims *auth.Claims) (scope store.HealthIssueScope, allowed bool, err error) {
	ctx := r.Context()
	switch {
	case hasRole(claims.Roles, "admin") || hasRole(claims.Roles, "health_dept"):
		return store.HealthIssueScope{Ministry: true}, true, nil

	case hasRole(claims.Roles, "health_district"):
		districts, derr := h.hospitals.DistrictsForOfficer(ctx, claims.UserID)
		if derr != nil {
			return store.HealthIssueScope{}, true, derr
		}
		ids := make([]int, 0, len(districts))
		for _, d := range districts {
			ids = append(ids, d.ID)
		}
		return store.HealthIssueScope{DistrictIDs: ids}, true, nil

	case hasRole(claims.Roles, "hospital_manager"):
		managed, merr := h.hospitals.ListManagedByUser(ctx, claims.UserID)
		if merr != nil {
			return store.HealthIssueScope{}, true, merr
		}
		ids := make([]int, 0, len(managed))
		for _, hosp := range managed {
			ids = append(ids, hosp.ID)
		}
		return store.HealthIssueScope{HospitalIDs: ids}, true, nil

	default:
		return store.HealthIssueScope{}, false, nil
	}
}
