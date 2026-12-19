package handler

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/cache"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/portalscope"
	"nammatn/backend/internal/store"
)

// portalCacheTTL is the fill TTL for the cached Portal* aggregate endpoints
// (insights, geo, hotspots). Cold-cache-after-deploy is acceptable — a single
// Go binary, in-process only, no Redis.
const portalCacheTTL = 90 * time.Second

// PortalHandler serves the generic, portalscope-gated /portal/* workspace: the
// same rich analytics (Insights/Points/Hotspots/Geo) /official/* has always
// served an official, now available to any of the four portal roles (official,
// police, health tiers) through one shared surface. Insights/Hotspots/Geo are
// cached in-process for portalCacheTTL; Points is never cached (it's the
// interactive map).
type PortalHandler struct {
	issues      *store.IssueStore
	officials   *store.OfficialStore
	police      *store.PoliceAssignmentStore
	hospitals   *store.HospitalStore
	departments *store.DepartmentStore
	cache       *cache.Cache
}

// NewPortalHandler constructs a PortalHandler and starts its in-process cache's
// sweep goroutine.
func NewPortalHandler(issues *store.IssueStore, officials *store.OfficialStore, police *store.PoliceAssignmentStore, hospitals *store.HospitalStore, departments *store.DepartmentStore) *PortalHandler {
	return &PortalHandler{
		issues:      issues,
		officials:   officials,
		police:      police,
		hospitals:   hospitals,
		departments: departments,
		cache:       cache.New(time.Minute),
	}
}

// deps bundles the store handles portalscope.Resolve needs.
func (h *PortalHandler) deps() portalscope.Deps {
	return portalscope.Deps{
		Officials:   h.officials,
		Police:      h.police,
		Hospitals:   h.hospitals,
		Issues:      h.issues,
		Departments: h.departments,
	}
}

// resolveScope resolves the signed-in caller's Scope from their JWT claims. The
// caller has already passed the route's RequireRoles gate; this additionally
// gives back an empty Scope for a role combination that gate lets through but
// has no active assignment underneath (e.g. an admin with no official/police/
// health provisioning) — the same "empty scope, not an error" convention as
// PoliceInsights. An admin caller may additionally pass ?department=<slug> to
// narrow their statewide view to one department (see portalscope.Resolve).
func (h *PortalHandler) resolveScope(r *http.Request) (portalscope.Scope, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		return portalscope.Scope{}, false
	}
	scope, err := portalscope.Resolve(r.Context(), claims, h.deps(), r.URL.Query().Get("department"))
	if err != nil {
		return portalscope.Scope{}, false
	}
	return scope, true
}

// scopeCacheKey builds a stable cache key from the resolved scope + any extra
// per-endpoint params (e.g. gridDeg, level), namespaced by endpoint so
// Insights/Hotspots/Geo never collide with each other.
func scopeCacheKey(endpoint string, scope portalscope.Scope, extra ...string) string {
	var b strings.Builder
	b.WriteString(endpoint)
	b.WriteByte('|')
	b.WriteString(string(scope.Kind))
	b.WriteByte('|')
	switch scope.Kind {
	case portalscope.KindOfficial:
		b.WriteString(scope.UserID)
	case portalscope.KindPolice:
		for _, pa := range scope.PoliceAssignments {
			fmt.Fprintf(&b, "%d,", pa.Assignment.ID)
		}
	case portalscope.KindHealth:
		fmt.Fprintf(&b, "d:%v h:%v", scope.HealthDistrictIDs, scope.HealthHospitalIDs)
	case portalscope.KindAdmin:
		b.WriteString(scope.AdminDepartmentSlug)
	}
	for _, e := range extra {
		b.WriteByte('|')
		b.WriteString(e)
	}
	return b.String()
}

// Insights returns the rich, portalscope-gated analytics payload — the generic
// equivalent of OfficialHandler.Insights. Cached in-process for portalCacheTTL.
func (h *PortalHandler) Insights(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.resolveScope(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	if scope.IsEmpty() {
		httputil.WriteJSON(w, http.StatusOK, zeroOfficialInsights())
		return
	}
	key := scopeCacheKey("insights", scope)
	data, err := cache.Get(h.cache, key, portalCacheTTL, func() (*store.OfficialInsights, error) {
		scopeSQL, scopeArgs := scope.IssueWhere("i", 1)
		userID := ""
		if scope.Kind == portalscope.KindOfficial {
			userID = scope.UserID
		}
		return h.issues.PortalInsights(r.Context(), scopeSQL, scopeArgs, userID)
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load insights")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, data)
}

// zeroOfficialInsights mirrors the zero-value shape OfficialInsights /
// PortalInsights initialize their slices to, for an empty scope.
func zeroOfficialInsights() *store.OfficialInsights {
	return &store.OfficialInsights{
		Trend:            []store.OfficialTrendPoint{},
		CategorySeverity: []store.CategorySeverityRow{},
		Aging:            []store.LabelCount{},
		Pipeline:         []store.LabelCount{},
		ByDistrict:       []store.DistrictBenchmarkRow{},
		Satisfaction:     store.OfficialSatisfaction{RatingHistogram: []store.LabelCount{}},
	}
}

// Points returns map markers for the caller's portalscope-gated issues — the
// generic equivalent of OfficialHandler.Points. Never cached: this is the
// interactive map, which callers expect to reflect live state.
func (h *PortalHandler) Points(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.resolveScope(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	if scope.IsEmpty() {
		httputil.WriteJSON(w, http.StatusOK, []store.IssuePoint{})
		return
	}
	q := r.URL.Query()
	f := store.IssueFilter{
		Status:       strings.TrimSpace(q.Get("status")),
		CategorySlug: strings.TrimSpace(q.Get("category")),
	}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		f.DistrictID = v
	}
	scopeSQL, scopeArgs := scope.IssueWhere("i", 1)
	items, err := h.issues.PortalPoints(r.Context(), scopeSQL, scopeArgs, f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load issue points")
		return
	}
	if items == nil {
		items = []store.IssuePoint{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Hotspots returns a grid density map over the caller's portalscope-gated,
// genuinely-geotagged issues — the generic equivalent of OfficialHandler.Hotspots.
// Cached in-process for portalCacheTTL, keyed by scope + cellKm.
func (h *PortalHandler) Hotspots(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.resolveScope(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	if scope.IsEmpty() {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"cells": []store.HotspotCell{}})
		return
	}
	cellKm := hotspotCellKmDefault
	if v, err := strconv.ParseFloat(strings.TrimSpace(r.URL.Query().Get("cellKm")), 64); err == nil {
		cellKm = v
	}
	if cellKm < hotspotCellKmMin {
		cellKm = hotspotCellKmMin
	} else if cellKm > hotspotCellKmMax {
		cellKm = hotspotCellKmMax
	}
	gridDeg := cellKm / 111.0

	key := scopeCacheKey("hotspots", scope, strconv.FormatFloat(gridDeg, 'g', -1, 64))
	cells, err := cache.Get(h.cache, key, portalCacheTTL, func() ([]store.HotspotCell, error) {
		scopeSQL, scopeArgs := scope.IssueWhere("i", 1)
		return h.issues.PortalHotspots(r.Context(), scopeSQL, scopeArgs, gridDeg)
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load hotspots")
		return
	}
	if cells == nil {
		cells = []store.HotspotCell{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"cells": cells})
}

// portalGeoResult bundles PortalGeoStats' (level, units) return so it can be
// cached as a single value.
type portalGeoResult struct {
	Level string          `json:"level"`
	Units []store.GeoUnit `json:"units"`
}

// Geo returns the caller's portalscope-gated issues aggregated by administrative
// unit — the generic equivalent of OfficialHandler.Geo. Cached in-process for
// portalCacheTTL, keyed by scope + level.
func (h *PortalHandler) Geo(w http.ResponseWriter, r *http.Request) {
	scope, ok := h.resolveScope(r)
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	level := strings.TrimSpace(r.URL.Query().Get("level"))
	if scope.IsEmpty() {
		httputil.WriteJSON(w, http.StatusOK, map[string]any{"level": level, "units": []store.GeoUnit{}})
		return
	}
	key := scopeCacheKey("geo", scope, level)
	result, err := cache.Get(h.cache, key, portalCacheTTL, func() (portalGeoResult, error) {
		scopeSQL, scopeArgs := scope.IssueWhere("i", 1)
		lvl, units, err := h.issues.PortalGeoStats(r.Context(), scopeSQL, scopeArgs, level)
		return portalGeoResult{Level: lvl, Units: units}, err
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load geo stats")
		return
	}
	if result.Units == nil {
		result.Units = []store.GeoUnit{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"level": result.Level, "units": result.Units})
}
