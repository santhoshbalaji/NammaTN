package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/tngis"
)

// RoadAssetHandler serves the Highways & Minor Ports asset registry — division
// jurisdictions and government minor ports.
type RoadAssetHandler struct {
	assets *store.RoadAssetStore
}

func NewRoadAssetHandler(assets *store.RoadAssetStore) *RoadAssetHandler {
	return &RoadAssetHandler{assets: assets}
}

// Points returns active geotagged road assets as lean map markers, optionally
// filtered by ?type=division|minor_port. The registry is small — no paging.
func (h *RoadAssetHandler) Points(w http.ResponseWriter, r *http.Request) {
	t := strings.TrimSpace(r.URL.Query().Get("type"))
	if t != "" && t != "division" && t != "minor_port" {
		httputil.WriteError(w, http.StatusBadRequest, "type must be 'division' or 'minor_port'")
		return
	}
	points, err := h.assets.ListPoints(r.Context(), t)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load road assets")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, points)
}

// Get returns one road asset with its issue track record.
func (h *RoadAssetHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid road asset id")
		return
	}
	detail, err := h.assets.AssetByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load road asset")
		return
	}
	if detail == nil {
		httputil.WriteError(w, http.StatusNotFound, "road asset not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// Sync (admin) pulls the TNGIS highways-division layer into the registry.
func (h *RoadAssetHandler) Sync(w http.ResponseWriter, r *http.Request) {
	res, err := tngis.NewRoadSyncer(h.assets).SyncRoadAssets(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "TNGIS sync failed: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}
