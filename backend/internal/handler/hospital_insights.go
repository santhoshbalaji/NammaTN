package handler

import (
	"net/http"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// PortalInsights handles GET /api/v1/health-portal/insights.
//
// It resolves the caller's scope (tier) using the same logic as PortalContextHandler,
// then delegates to HospitalStore.Insights.
func (h *HospitalHandler) PortalInsights(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}

	var tier string
	switch {
	case hasRole(claims.Roles, "admin") || hasRole(claims.Roles, "health_dept"):
		tier = "ministry"
	case hasRole(claims.Roles, "health_district"):
		tier = "district"
	case hasRole(claims.Roles, "hospital_manager"):
		tier = "hospital"
	default:
		httputil.WriteError(w, http.StatusForbidden, "not a health portal user")
		return
	}

	ctx := r.Context()
	var scope store.HealthInsightsScope
	var scopeLabel string

	switch tier {
	case "ministry":
		// No filter — statewide. Ministry must be set explicitly so the store
		// filters never confuse it with an empty district/hospital scope.
		scope.Ministry = true
		scopeLabel = "Tamil Nadu — all districts"

	case "district":
		districts, err := h.hospitals.DistrictsForOfficer(ctx, claims.UserID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not resolve your districts")
			return
		}
		ids := make([]int, len(districts))
		for i, d := range districts {
			ids[i] = d.ID
		}
		scope.DistrictIDs = ids
		switch len(districts) {
		case 0:
			scopeLabel = "no districts assigned"
		case 1:
			scopeLabel = districts[0].Name + " district"
		default:
			scopeLabel = districts[0].Name + " and " + itoa(len(districts)-1) + " more"
		}

	case "hospital":
		hospList, err := h.hospitals.ListManagedByUser(ctx, claims.UserID)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not resolve your hospitals")
			return
		}
		ids := make([]int, len(hospList))
		for i, h := range hospList {
			ids[i] = h.ID
		}
		scope.HospitalIDs = ids
		switch len(hospList) {
		case 0:
			scopeLabel = "no hospitals assigned"
		case 1:
			scopeLabel = hospList[0].Name
		default:
			scopeLabel = hospList[0].Name + " + " + itoa(len(hospList)-1) + " more"
		}
	}

	result, err := h.hospitals.Insights(ctx, scope)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load insights")
		return
	}

	result.Tier = tier
	result.ScopeLabel = scopeLabel

	httputil.WriteJSON(w, http.StatusOK, result)
}

// itoa is a tiny helper to avoid importing strconv just for Itoa.
func itoa(n int) string {
	if n < 0 {
		return "-" + itoa(-n)
	}
	if n < 10 {
		return string(rune('0' + n))
	}
	return itoa(n/10) + string(rune('0'+n%10))
}
