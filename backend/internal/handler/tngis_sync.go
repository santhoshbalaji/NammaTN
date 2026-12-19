package handler

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/tngis"
)

// TNGISHandler exposes the TNGIS GIS ingestion over HTTP. The orchestration lives
// in tngis.Syncer (shared with the cmd/synctngis CLI).
type TNGISHandler struct {
	syncer  *tngis.Syncer
	spatial *store.SpatialStore
}

func NewTNGISHandler(spatial *store.SpatialStore, offices *store.OfficeStore) *TNGISHandler {
	return &TNGISHandler{syncer: tngis.NewSyncer(spatial, offices), spatial: spatial}
}

// Sync ingests district + taluk boundaries and Tahsildar/RDO office coordinates.
func (h *TNGISHandler) Sync(w http.ResponseWriter, r *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, h.syncer.SyncCore(r.Context()))
}

// SyncDistrictVillages ingests revenue-village boundaries for one district.
func (h *TNGISHandler) SyncDistrictVillages(w http.ResponseWriter, r *http.Request) {
	districtID, err := strconv.Atoi(chi.URLParam(r, "districtID"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	res, err := h.syncer.SyncDistrictVillages(r.Context(), districtID)
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "tngis village sync failed: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"fetched": res.Fetched, "matched": res.Matched,
		"filledFromCadastral": res.Filled, "filledFromUrbanLocalBodies": res.UrbanFilled,
	})
}

// SyncAllVillages launches village-boundary ingestion for every district in the
// background and returns 202 immediately. The sync takes ~10 minutes and would
// exceed any reasonable reverse-proxy timeout if run synchronously.
func (h *TNGISHandler) SyncAllVillages(w http.ResponseWriter, r *http.Request) {
	go func() {
		_, _ = h.syncer.SyncAllVillages(context.Background(), nil)
	}()
	httputil.WriteJSON(w, http.StatusAccepted, map[string]any{
		"status": "started",
		"note":   "Village sync running in background (~10 min). Run TNGIS boundary sync afterwards to see updated geom counts.",
	})
}

// AssemblyConstituencyBoundaries serves a GeoJSON FeatureCollection of assembly
// constituency boundaries. With no query it returns every AC that has geometry
// (the primary boundary layer on the citizen issues map). With ?acNumber=N it
// returns just that one AC — used to frame a per-constituency portal map.
// Public, cacheable reference data.
func (h *TNGISHandler) AssemblyConstituencyBoundaries(w http.ResponseWriter, r *http.Request) {
	var (
		geojson string
		err     error
	)
	if raw := r.URL.Query().Get("acNumber"); raw != "" {
		acNumber, convErr := strconv.Atoi(raw)
		if convErr != nil || acNumber <= 0 {
			httputil.WriteError(w, http.StatusBadRequest, "invalid acNumber")
			return
		}
		geojson, err = h.spatial.AssemblyConstituencyBoundary(r.Context(), acNumber)
	} else {
		geojson, err = h.spatial.AssemblyConstituenciesGeoJSON(r.Context())
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load constituency boundaries")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write([]byte(geojson))
}

// VillageBoundaries serves a GeoJSON FeatureCollection of the villages in a taluk
// that have geometry (from the TNGIS village sync).
func (h *TNGISHandler) VillageBoundaries(w http.ResponseWriter, r *http.Request) {
	talukID, err := strconv.Atoi(chi.URLParam(r, "talukID"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid taluk id")
		return
	}
	geojson, err := h.spatial.TalukVillagesGeoJSON(r.Context(), talukID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load village boundaries")
		return
	}
	w.Header().Set("Content-Type", "application/json")
	_, _ = w.Write([]byte(geojson))
}
