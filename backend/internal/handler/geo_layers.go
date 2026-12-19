package handler

import (
	"net/http"
	"strconv"
	"strings"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/tngis"
)

// GeoLayerHandler serves auxiliary display-only GIS layers (currently the TNGIS
// river/channel lines) plus their admin sync. Display layers carry no issue
// links — they exist to give the maps hydrological/terrain context.
type GeoLayerHandler struct {
	rivers *store.RiverSegmentStore
}

func NewGeoLayerHandler(rivers *store.RiverSegmentStore) *GeoLayerHandler {
	return &GeoLayerHandler{rivers: rivers}
}

// Rivers returns the river segments intersecting a district as a simplified
// GeoJSON FeatureCollection. ?districtId is required — the statewide layer is
// ~15.7k line features and never needed at once.
func (h *GeoLayerHandler) Rivers(w http.ResponseWriter, r *http.Request) {
	districtID, err := strconv.Atoi(strings.TrimSpace(r.URL.Query().Get("districtId")))
	if err != nil || districtID <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "districtId is required")
		return
	}
	fc, err := h.rivers.DistrictGeoJSON(r.Context(), districtID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load river layer")
		return
	}
	if fc == "" {
		fc = `{"type":"FeatureCollection","features":[]}`
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=86400") // static per sync
	_, _ = w.Write([]byte(fc))
}

// SyncRivers (admin) mirrors the TNGIS river layer into river_segments.
func (h *GeoLayerHandler) SyncRivers(w http.ResponseWriter, r *http.Request) {
	res, err := tngis.NewRiverSyncer(h.rivers).SyncRivers(r.Context(), nil)
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "TNGIS sync failed: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}
