package handler

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// MLA Command Centre — seat-scoped read endpoints for the representative
// workspace. Scope is always derived server-side from the caller's active MLA
// assignment (fail-closed 403 without one); the request host and query params
// are never trusted for scope.

// mlaSeat resolves the caller's active MLA seat, writing the error response
// itself when resolution fails. ok is false when a response was written.
func (h *RepresentativeHandler) mlaSeat(w http.ResponseWriter, r *http.Request) (*store.RepSeat, bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return nil, false
	}
	seat, err := h.reps.ActiveMLASeat(r.Context(), claims.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusForbidden, "an active MLA seat assignment is required")
			return nil, false
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve your seat")
		return nil, false
	}
	return seat, true
}

// repInsightsResponse is OfficialInsights plus the seat identity and the
// per-department snapshot. Embedding flattens the insights fields, so the
// payload is a strict superset of what <app-portal-insights> already renders.
type repInsightsResponse struct {
	*store.OfficialInsights
	Seat         store.RepSeat            `json:"seat"`
	ByDepartment []store.RepDepartmentRow `json:"byDepartment"`
}

// Insights serves GET /rep/insights — the OfficialInsights analytics payload
// scoped to the representative's seat, plus a routed-department snapshot.
func (h *RepresentativeHandler) Insights(w http.ResponseWriter, r *http.Request) {
	seat, ok := h.mlaSeat(w, r)
	if !ok {
		return
	}
	ins, err := h.issues.PortalInsights(r.Context(), "i.ac_id = $1", []any{seat.ACID}, "")
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load insights")
		return
	}
	// The shared insights view captions a non-statewide scope with its area
	// name; for a representative that area is the seat.
	ins.Scope = store.OfficialInsightsScope{Statewide: false, DistrictName: seat.Name}
	deps, err := h.issues.RepresentativeDepartments(r.Context(), seat.ACID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load departments")
		return
	}
	if deps == nil {
		deps = []store.RepDepartmentRow{}
	}
	httputil.WriteJSON(w, http.StatusOK, repInsightsResponse{OfficialInsights: ins, Seat: *seat, ByDepartment: deps})
}

// InsightsHotspots serves GET /rep/insights/hotspots?cellKm= — the grid
// density map over the seat's genuinely-geotagged issues.
func (h *RepresentativeHandler) InsightsHotspots(w http.ResponseWriter, r *http.Request) {
	seat, ok := h.mlaSeat(w, r)
	if !ok {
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
	cells, err := h.issues.PortalHotspots(r.Context(), "i.ac_id = $1", []any{seat.ACID}, cellKm/111.0)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load hotspots")
		return
	}
	if cells == nil {
		cells = []store.HotspotCell{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"cells": cells, "seat": seat})
}

// InsightsWards serves GET /rep/insights/wards — the seat's issues rolled up
// by locality (corporation ward → revenue village → Unattributed).
func (h *RepresentativeHandler) InsightsWards(w http.ResponseWriter, r *http.Request) {
	seat, ok := h.mlaSeat(w, r)
	if !ok {
		return
	}
	wards, err := h.issues.RepresentativeWards(r.Context(), seat.ACID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load ward rollup")
		return
	}
	if wards == nil {
		wards = []store.RepWardRow{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"wards": wards, "seat": seat})
}

// InsightsWardsGeo serves GET /rep/insights/wards/geo — the seat's ULB ward
// polygons (simplified) with per-ward issue counts, for the map's ward
// choropleth layer. Empty list for fully-rural seats.
func (h *RepresentativeHandler) InsightsWardsGeo(w http.ResponseWriter, r *http.Request) {
	seat, ok := h.mlaSeat(w, r)
	if !ok {
		return
	}
	wards, err := h.issues.RepresentativeWardGeo(r.Context(), seat.ACID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load ward boundaries")
		return
	}
	if wards == nil {
		wards = []store.RepWardGeo{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"wards": wards, "seat": seat})
}

// EngagementSummary serves GET /rep/engagement/summary — reply coverage over
// the seat's community-verified backlog.
func (h *RepresentativeHandler) EngagementSummary(w http.ResponseWriter, r *http.Request) {
	seat, ok := h.mlaSeat(w, r)
	if !ok {
		return
	}
	eng, err := h.issues.RepresentativeEngagement(r.Context(), seat.ACID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load engagement summary")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, eng)
}
