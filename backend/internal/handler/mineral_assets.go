package handler

import (
	"encoding/json"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// MineralAssetHandler serves the Natural Resources mineral-asset registry
// (quarries, leases, DMF works) — map points, asset detail, and the
// official-entered create/update/status-transition writes. Mirrors
// WaterAssetHandler; there is no sync action here (curated-only store).
type MineralAssetHandler struct {
	assets    *store.MineralAssetStore
	officials *store.OfficialStore // write-guard assignment lookup (AttachOfficials)
}

func NewMineralAssetHandler(assets *store.MineralAssetStore) *MineralAssetHandler {
	return &MineralAssetHandler{assets: assets}
}

// AttachOfficials gives the handler the assignment lookup for the write guard.
func (h *MineralAssetHandler) AttachOfficials(officials *store.OfficialStore) {
	h.officials = officials
}

// Points returns active geotagged mineral assets as lean map markers. The
// registry is small (curated), so it may be requested statewide.
func (h *MineralAssetHandler) Points(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.MineralAssetPointFilter{
		Kind:   strings.TrimSpace(q.Get("kind")),
		Status: strings.TrimSpace(q.Get("status")),
	}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		f.DistrictID = v
	}
	if f.Kind != "" && !validMineralKindQuery[f.Kind] {
		httputil.WriteError(w, http.StatusBadRequest, "kind must be 'quarry', 'lease' or 'dmf_work'")
		return
	}
	if f.Status != "" && !validMineralStatusQuery[f.Status] {
		httputil.WriteError(w, http.StatusBadRequest, "status must be 'active', 'expired' or 'suspended'")
		return
	}
	points, err := h.assets.ListPoints(r.Context(), f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load mineral assets")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, points)
}

// validMineralKindQuery / validMineralStatusQuery mirror the store's closed
// enums for the handler's own query-param validation (kept local so the
// handler package does not need the store's unexported maps).
var validMineralKindQuery = map[string]bool{"quarry": true, "lease": true, "dmf_work": true}
var validMineralStatusQuery = map[string]bool{"active": true, "expired": true, "suspended": true}

// Get returns one mineral asset with its issue track record.
func (h *MineralAssetHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid mineral asset id")
		return
	}
	detail, err := h.assets.AssetByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load mineral asset")
		return
	}
	if detail == nil {
		httputil.WriteError(w, http.StatusNotFound, "mineral asset not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// ── Official management: add/correct assets, transition status ──────────────
//
// Write access: admins, or officials holding a natural-resources assignment
// (the DGM staff the registry belongs to). Wired with the officials store so
// the guard reads live assignments, not token claims — mirrors
// WaterAssetHandler.canManage exactly, scoped to natural-resources.

func (h *MineralAssetHandler) canManage(r *http.Request) bool {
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
		if a.DepartmentSlug == "natural-resources" {
			return true
		}
	}
	return false
}

type manageMineralAssetRequest struct {
	Name         *string    `json:"name"`
	NameLocal    *string    `json:"nameLocal"`
	Kind         *string    `json:"kind"`
	Mineral      *string    `json:"mineral"`
	Status       *string    `json:"status"`
	LesseeMasked *string    `json:"lesseeMasked"`
	ValidFrom    *time.Time `json:"validFrom"`
	ValidTo      *time.Time `json:"validTo"`
	Latitude     float64    `json:"latitude"`
	Longitude    float64    `json:"longitude"`
}

// Create adds an officially-entered mineral asset (Natural Resources
// officials + admins).
func (h *MineralAssetHandler) Create(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires a Natural Resources assignment or admin role")
		return
	}
	var req manageMineralAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in := store.ManualMineralAssetInput{
		Latitude: req.Latitude, Longitude: req.Longitude,
		ValidFrom: req.ValidFrom, ValidTo: req.ValidTo,
	}
	if req.Name != nil {
		in.Name = *req.Name
	}
	if req.NameLocal != nil {
		in.NameLocal = *req.NameLocal
	}
	if req.Kind != nil {
		in.Kind = *req.Kind
	}
	if req.Mineral != nil {
		in.Mineral = *req.Mineral
	}
	if req.Status != nil {
		in.Status = *req.Status
	}
	if req.LesseeMasked != nil {
		in.LesseeMasked = *req.LesseeMasked
	}
	id, msg, err := h.assets.CreateManualAsset(r.Context(), in)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create mineral asset")
		return
	}
	if msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	detail, err := h.assets.AssetByID(r.Context(), id)
	if err != nil || detail == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "created but could not load mineral asset")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, detail)
}

// Update corrects an asset's identity fields; the row becomes curated.
func (h *MineralAssetHandler) Update(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires a Natural Resources assignment or admin role")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid mineral asset id")
		return
	}
	body, err := io.ReadAll(r.Body)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	var req manageMineralAssetRequest
	if err := json.Unmarshal(body, &req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	// Detect which validity keys were actually present so an official can clear a
	// date (key present, value null) as distinct from leaving it untouched (key
	// absent) — a plain *time.Time can't tell those apart.
	var present map[string]json.RawMessage
	_ = json.Unmarshal(body, &present)
	_, validFromSet := present["validFrom"]
	_, validToSet := present["validTo"]
	ok, err := h.assets.UpdateAsset(r.Context(), id, req.Name, req.NameLocal, req.Kind, req.Mineral, req.LesseeMasked, req.ValidFrom, req.ValidTo, validFromSet, validToSet)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "mineral asset not found")
		return
	}
	detail, err := h.assets.AssetByID(r.Context(), id)
	if err != nil || detail == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "updated but could not load mineral asset")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

type mineralAssetStatusRequest struct {
	Status string `json:"status"`
	// Reason is a short, public-facing justification for the transition (e.g.
	// "lease expired", "suspended pending inspection"). Logged to the asset's
	// status history (G6).
	Reason string `json:"reason"`
}

// SetStatus transitions an asset's lifecycle status (active/expired/suspended)
// — e.g. enforcement suspending a quarry, or a lease expiring.
func (h *MineralAssetHandler) SetStatus(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires a Natural Resources assignment or admin role")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid mineral asset id")
		return
	}
	var req mineralAssetStatusRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	// canManage guaranteed a claims presence; record the acting user as the change
	// author for the internal audit trail (never served publicly).
	changedBy := ""
	if claims, ok := auth.ClaimsFromContext(r.Context()); ok {
		changedBy = claims.UserID
	}
	ok, err := h.assets.SetStatus(r.Context(), id, strings.TrimSpace(req.Status), strings.TrimSpace(req.Reason), changedBy)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "mineral asset not found")
		return
	}
	detail, err := h.assets.AssetByID(r.Context(), id)
	if err != nil || detail == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "updated but could not load mineral asset")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}
