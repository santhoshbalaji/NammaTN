package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/tngis"
)

// WaterAssetHandler serves the PWD / WRD water-asset registry (dams, reservoirs,
// tanks) — map points, asset detail, and the admin-triggered TNGIS resync.
type WaterAssetHandler struct {
	assets    *store.WaterAssetStore
	officials *store.OfficialStore // write-guard assignment lookup (AttachOfficials)
}

func NewWaterAssetHandler(assets *store.WaterAssetStore) *WaterAssetHandler {
	return &WaterAssetHandler{assets: assets}
}

// Points returns active geotagged water assets as lean map markers. Reservoirs
// (~90) may be requested statewide; tanks (~20k) require ?districtId so a single
// request never dumps the whole state onto a map.
func (h *WaterAssetHandler) Points(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.WaterAssetPointFilter{Type: strings.TrimSpace(q.Get("type"))}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		f.DistrictID = v
	}
	if f.Type != "" && f.Type != "reservoir" && f.Type != "tank" {
		httputil.WriteError(w, http.StatusBadRequest, "type must be 'reservoir' or 'tank'")
		return
	}
	if f.DistrictID <= 0 && f.Type != "reservoir" {
		httputil.WriteError(w, http.StatusBadRequest, "districtId is required unless type=reservoir")
		return
	}
	points, err := h.assets.ListPoints(r.Context(), f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load water assets")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, points)
}

// Get returns one water asset with its issue track record.
func (h *WaterAssetHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid water asset id")
		return
	}
	detail, err := h.assets.AssetByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load water asset")
		return
	}
	if detail == nil {
		httputil.WriteError(w, http.StatusNotFound, "water asset not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// Sync (admin) pulls the TNGIS reservoir + tank layers into the registry. The
// fetch takes tens of seconds — it runs inline and reports the counts, matching
// how other admin syncs behave.
func (h *WaterAssetHandler) Sync(w http.ResponseWriter, r *http.Request) {
	res, err := tngis.NewWaterSyncer(h.assets).SyncWaterAssets(r.Context(), nil)
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "TNGIS sync failed: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

// ── Official management: add/correct assets, log storage levels ──────────────
//
// Write access: admins, or officials holding a public-works assignment (the
// PWD/WRD staff the registry belongs to). Wired with the officials store so the
// guard reads live assignments, not token claims.

// AttachOfficials gives the handler the assignment lookup for the write guard.
func (h *WaterAssetHandler) AttachOfficials(officials *store.OfficialStore) {
	h.officials = officials
}

func (h *WaterAssetHandler) canManage(r *http.Request) bool {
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
		if a.DepartmentSlug == "public-works" {
			return true
		}
	}
	return false
}

type manageWaterAssetRequest struct {
	Name         *string  `json:"name"`
	NameLocal    *string  `json:"nameLocal"`
	AssetType    *string  `json:"assetType"`
	BasinName    *string  `json:"basinName"`
	Custodian    *string  `json:"custodian"`
	CapacityMcft *float64 `json:"capacityMcft"`
	Latitude     float64  `json:"latitude"`
	Longitude    float64  `json:"longitude"`
}

// Create adds an officially-entered water asset (PWD officials + admins).
func (h *WaterAssetHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires a Public Works assignment or admin role")
		return
	}
	var req manageWaterAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in := store.ManualWaterAssetInput{
		Latitude: req.Latitude, Longitude: req.Longitude,
		CapacityMcft: req.CapacityMcft,
	}
	if req.Name != nil {
		in.Name = *req.Name
	}
	if req.NameLocal != nil {
		in.NameLocal = *req.NameLocal
	}
	if req.AssetType != nil {
		in.AssetType = *req.AssetType
	}
	if req.BasinName != nil {
		in.BasinName = *req.BasinName
	}
	if req.Custodian != nil {
		in.Custodian = *req.Custodian
	}
	id, msg, err := h.assets.CreateManualAsset(r.Context(), in)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create water asset")
		return
	}
	if msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	detail, err := h.assets.AssetByID(r.Context(), id)
	if err != nil || detail == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "created but could not load water asset")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, detail)
}

// Update corrects an asset's identity fields; the row becomes curated so TNGIS
// resyncs never rewrite the official's edits.
func (h *WaterAssetHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires a Public Works assignment or admin role")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid water asset id")
		return
	}
	var req manageWaterAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ok, err := h.assets.UpdateAsset(r.Context(), id, req.Name, req.NameLocal, req.AssetType, req.BasinName, req.Custodian, req.CapacityMcft)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "water asset not found")
		return
	}
	detail, err := h.assets.AssetByID(r.Context(), id)
	if err != nil || detail == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "updated but could not load water asset")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

type storageUpdateRequest struct {
	CurrentStorageMcft float64  `json:"currentStorageMcft"`
	TotalStorageMcft   *float64 `json:"totalStorageMcft"`
}

// UpdateStorage logs a storage-level reading (current level; optionally
// corrects total capacity) and appends to the readings history.
func (h *WaterAssetHandler) UpdateStorage(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires a Public Works assignment or admin role")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid water asset id")
		return
	}
	var req storageUpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	updatedBy := ""
	if claims != nil {
		updatedBy = claims.UserID
	}
	ok, err := h.assets.UpdateStorage(r.Context(), id, req.CurrentStorageMcft, req.TotalStorageMcft, updatedBy)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "water asset not found")
		return
	}
	detail, err := h.assets.AssetByID(r.Context(), id)
	if err != nil || detail == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "updated but could not load water asset")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// StorageHistory returns the recent official storage readings for an asset
// (public — the citizen gauge and its trend read this).
func (h *WaterAssetHandler) StorageHistory(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid water asset id")
		return
	}
	readings, err := h.assets.StorageHistory(r.Context(), id, 60)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load storage history")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, readings)
}
