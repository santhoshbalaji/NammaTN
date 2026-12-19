package handler

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/cea"
	"nammatn/backend/internal/energysync"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
	"nammatn/backend/internal/tngis"
)

// energyDeptSlug is the department every energy official is scoped to.
const energyDeptSlug = "energy"

// EnergyHandler serves the Energy Department surfaces: the public transparency
// reads (grid KPIs, generation mix, substation map), the admin-triggered TNGIS
// substation resync, and the departmental-portal writes (KPI snapshots, manual
// substation entry). Portal issue/insight/map feeds reuse the generic
// /portal/* endpoints (energy officials hold the 'official' role scoped to the
// 'energy' department), so this handler only adds what is energy-specific.
type EnergyHandler struct {
	energy    *store.EnergyStore
	officials *store.OfficialStore // tier + write-guard assignment lookup
}

func NewEnergyHandler(energy *store.EnergyStore) *EnergyHandler {
	return &EnergyHandler{energy: energy}
}

// AttachOfficials gives the handler the assignment lookup used for the portal
// tier resolution and the write guards.
func (h *EnergyHandler) AttachOfficials(officials *store.OfficialStore) {
	h.officials = officials
}

// ── Public reads ─────────────────────────────────────────────────────────────

// Overview returns the public headline aggregate: latest grid KPIs, generation
// mix, and asset/complaint counts.
func (h *EnergyHandler) Overview(w http.ResponseWriter, r *http.Request) {
	o, err := h.energy.Overview(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load energy overview")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, o)
}

// Stats returns the official power statistics: CEA installed capacity for
// Tamil Nadu and the comparison states, MNRE renewables by source, the recent
// Grid-India daily supply series, TNPDCL's annual performance, and each
// source's freshness.
func (h *EnergyHandler) Stats(w http.ResponseWriter, r *http.Request) {
	st, err := h.energy.Stats(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load energy statistics")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, st)
}

// Generation returns the full list of active generation stations (map + list).
func (h *EnergyHandler) Generation(w http.ResponseWriter, r *http.Request) {
	stations, err := h.energy.ListGeneration(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load generation stations")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, stations)
}

// MostLoadedSubstations returns the substations running closest to their rated
// capacity (public headroom-risk board). Optional ?limit (default 10).
func (h *EnergyHandler) MostLoadedSubstations(w http.ResponseWriter, r *http.Request) {
	limit := 10
	if v, err := strconv.Atoi(r.URL.Query().Get("limit")); err == nil && v > 0 {
		limit = v
	}
	rows, err := h.energy.MostLoadedSubstations(r.Context(), limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load substation load ranking")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, rows)
}

// SubstationPoints returns active geotagged substations as lean map markers.
// Substations statewide number in the thousands once synced, so a large map may
// pass ?districtId or ?minVoltage to narrow the set (the store caps the count).
func (h *EnergyHandler) SubstationPoints(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.SubstationFilter{}
	if v, err := strconv.Atoi(q.Get("districtId")); err == nil {
		f.DistrictID = v
	}
	if v, err := strconv.Atoi(q.Get("minVoltage")); err == nil {
		f.MinVoltage = v
	}
	points, err := h.energy.ListSubstationPoints(r.Context(), f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load substations")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, points)
}

// Substation returns one substation with its issue track record.
func (h *EnergyHandler) Substation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid substation id")
		return
	}
	detail, err := h.energy.SubstationByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load substation")
		return
	}
	if detail == nil {
		httputil.WriteError(w, http.StatusNotFound, "substation not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// KPIHistory returns recent grid KPI snapshots (public — the trend chart reads this).
func (h *EnergyHandler) KPIHistory(w http.ResponseWriter, r *http.Request) {
	history, err := h.energy.KPIHistory(r.Context(), 24)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load KPI history")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, history)
}

// ── Admin: TNGIS substation resync ───────────────────────────────────────────

// Sync (admin) probes the TNGIS substation layer and upserts the registry.
func (h *EnergyHandler) Sync(w http.ResponseWriter, r *http.Request) {
	res, err := tngis.NewEnergySyncer(h.energy).SyncSubstations(r.Context(), nil)
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "TNGIS sync failed: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

// ImportSubstations (admin) ingests the bundled TNGIS substation snapshot —
// the offline path for deployments that cannot reach the TNGIS GeoServer (e.g.
// a firewalled VPS). Same registry keys as the live sync, so it is idempotent
// and a later live sync updates the same rows.
func (h *EnergyHandler) ImportSubstations(w http.ResponseWriter, r *http.Request) {
	res, err := tngis.NewEnergySyncer(h.energy).ImportSubstationSnapshot(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "substation snapshot import failed: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

// ImportCEA (admin) ingests the CEA station list into the generation register
// and makes it authoritative: it upserts every CEA row (source 'cea') then
// retires the curated seed so there are no duplicates. Reads the embedded
// dataset by default, or a live CSV export when CEA_STATIONS_URL is set.
// Officials' manual stations are left untouched.
func (h *EnergyHandler) ImportCEA(w http.ResponseWriter, r *http.Request) {
	inputs, err := cea.LoadStations(r.Context(), os.Getenv(cea.EnvURL))
	if err != nil {
		httputil.WriteError(w, http.StatusBadGateway, "CEA load failed: "+err.Error())
		return
	}
	imported, retired, err := h.energy.ImportCEAGeneration(r.Context(), inputs)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "CEA import failed")
		return
	}
	// Only counts — no `note`, which the admin console renders as a warning.
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"ceaStations":    imported,
		"retiredCurated": retired,
	})
}

// ── Portal context (tier) ────────────────────────────────────────────────────

// EnergyPortalContext is the signed-in user's Energy-portal tier and scope
// summary, used by the standalone portal shell to render the scope chip and gate
// tier-specific nav. Tiers, derived from the caller's active 'energy'
// official_assignments:
//   - ministry:   admin, or an energy assignment with no district (statewide)
//   - circle:     a district-scoped energy LEAD (circle superintendent)
//   - substation: a district-scoped energy STAFF member (field/substation crew)
type EnergyPortalContext struct {
	Tier        string `json:"tier"` // 'ministry' | 'circle' | 'substation'
	ScopeLabel  string `json:"scopeLabel"`
	DistrictIDs []int  `json:"districtIds"`
	CanManage   bool   `json:"canManage"`   // may add/correct substations
	CanEditKPIs bool   `json:"canEditKpis"` // ministry-only: maintain grid KPIs
}

// energyAssignments returns the caller's active 'energy' assignments plus their
// platform-admin flag.
func (h *EnergyHandler) energyAssignments(r *http.Request) (assignments []store.OfficialAssignment, isAdmin bool) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		return nil, false
	}
	for _, role := range claims.Roles {
		if role == "admin" {
			isAdmin = true
		}
	}
	if h.officials == nil {
		return nil, isAdmin
	}
	all, err := h.officials.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		return nil, isAdmin
	}
	for _, a := range all {
		if a.DepartmentSlug == energyDeptSlug {
			assignments = append(assignments, a)
		}
	}
	return assignments, isAdmin
}

// PortalContext resolves and returns the caller's Energy-portal tier.
func (h *EnergyHandler) PortalContext(w http.ResponseWriter, r *http.Request) {
	assignments, isAdmin := h.energyAssignments(r)
	ctx := EnergyPortalContext{DistrictIDs: []int{}}

	// Ministry: admin, or a statewide (district-less) energy assignment.
	// Among district-scoped assignments a LEAD runs the circle, a STAFF member is
	// field/substation crew; a user holding both resolves to the higher (circle).
	ministry := isAdmin
	hasLead, hasStaff := false, false
	var labels []string
	seen := map[int]bool{}
	for _, a := range assignments {
		if a.DistrictID <= 0 {
			ministry = true
			continue
		}
		if !seen[a.DistrictID] {
			seen[a.DistrictID] = true
			ctx.DistrictIDs = append(ctx.DistrictIDs, a.DistrictID)
			if a.DistrictName != "" {
				labels = append(labels, a.DistrictName)
			}
		}
		if strings.EqualFold(a.RoleLevel, "lead") {
			hasLead = true
		} else {
			hasStaff = true
		}
	}

	switch {
	case ministry:
		ctx.Tier = "ministry"
		ctx.ScopeLabel = "Tamil Nadu — statewide grid"
		ctx.CanManage = true
		ctx.CanEditKPIs = true
	case hasLead:
		ctx.Tier = "circle"
		ctx.ScopeLabel = joinScope(labels, "Circle")
		ctx.CanManage = true
	case hasStaff:
		ctx.Tier = "substation"
		ctx.ScopeLabel = joinScope(labels, "field")
		ctx.CanManage = true
	default:
		// An energy role with no resolvable assignment — no scope.
		ctx.Tier = "substation"
		ctx.ScopeLabel = "no circle assigned"
	}
	httputil.WriteJSON(w, http.StatusOK, ctx)
}

// joinScope renders the district-scope label, e.g. "Coimbatore Circle" or
// "Coimbatore, Salem field".
func joinScope(labels []string, suffix string) string {
	if len(labels) == 0 {
		return "no district assigned"
	}
	return strings.Join(labels, ", ") + " " + suffix
}

// ── Portal writes ────────────────────────────────────────────────────────────

func (h *EnergyHandler) canManage(r *http.Request) bool {
	assignments, isAdmin := h.energyAssignments(r)
	return isAdmin || len(assignments) > 0
}

// canEditKPIs restricts grid-KPI maintenance to the ministry tier (admins or a
// statewide, district-less energy assignment).
func (h *EnergyHandler) canEditKPIs(r *http.Request) bool {
	assignments, isAdmin := h.energyAssignments(r)
	if isAdmin {
		return true
	}
	for _, a := range assignments {
		if a.DistrictID <= 0 {
			return true
		}
	}
	return false
}

type manageSubstationRequest struct {
	Name        *string  `json:"name"`
	NameLocal   *string  `json:"nameLocal"`
	VoltageKV   *int     `json:"voltageKv"`
	Utility     *string  `json:"utility"`
	CircleName  *string  `json:"circleName"`
	CapacityMVA *float64 `json:"capacityMva"`
	Latitude    float64  `json:"latitude"`
	Longitude   float64  `json:"longitude"`
}

// CreateSubstation adds an officially-entered substation (energy officials + admins).
func (h *EnergyHandler) CreateSubstation(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires an Energy Department assignment or admin role")
		return
	}
	var req manageSubstationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in := store.ManualSubstationInput{
		Latitude: req.Latitude, Longitude: req.Longitude,
		VoltageKV: req.VoltageKV, CapacityMVA: req.CapacityMVA,
	}
	if req.Name != nil {
		in.Name = *req.Name
	}
	if req.NameLocal != nil {
		in.NameLocal = *req.NameLocal
	}
	if req.Utility != nil {
		in.Utility = *req.Utility
	}
	if req.CircleName != nil {
		in.CircleName = *req.CircleName
	}
	id, msg, err := h.energy.CreateManualSubstation(r.Context(), in)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create substation")
		return
	}
	if msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	detail, err := h.energy.SubstationByID(r.Context(), id)
	if err != nil || detail == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "created but could not load substation")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, detail)
}

// UpdateSubstation corrects a substation's fields (row becomes curated).
func (h *EnergyHandler) UpdateSubstation(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "requires an Energy Department assignment or admin role")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid substation id")
		return
	}
	var req manageSubstationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ok, err := h.energy.UpdateSubstation(r.Context(), id, req.Name, req.NameLocal, req.Utility, req.CircleName, req.VoltageKV, req.CapacityMVA)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "substation not found")
		return
	}
	detail, err := h.energy.SubstationByID(r.Context(), id)
	if err != nil || detail == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "updated but could not load substation")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

type manageGenerationRequest struct {
	Name             *string  `json:"name"`
	NameLocal        *string  `json:"nameLocal"`
	FuelType         *string  `json:"fuelType"`
	Utility          *string  `json:"utility"`
	InstalledMW      *float64 `json:"installedMw"`
	CommissionedYear *int     `json:"commissionedYear"`
	Latitude         float64  `json:"latitude"`
	Longitude        float64  `json:"longitude"`
}

// CreateGeneration adds an officially-entered generation station. Ministry tier
// only — generation stations are statewide power infrastructure, not a
// per-circle asset (mirrors the grid-KPI gate).
func (h *EnergyHandler) CreateGeneration(w http.ResponseWriter, r *http.Request) {
	if !h.canEditKPIs(r) {
		httputil.WriteError(w, http.StatusForbidden, "generation stations are maintained at the ministry tier")
		return
	}
	var req manageGenerationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	in := store.ManualGenerationInput{
		Latitude: req.Latitude, Longitude: req.Longitude,
		InstalledMW: req.InstalledMW, CommissionedYear: req.CommissionedYear,
	}
	if req.Name != nil {
		in.Name = *req.Name
	}
	if req.NameLocal != nil {
		in.NameLocal = *req.NameLocal
	}
	if req.FuelType != nil {
		in.FuelType = *req.FuelType
	}
	if req.Utility != nil {
		in.Utility = *req.Utility
	}
	id, msg, err := h.energy.CreateManualGeneration(r.Context(), in)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create generation station")
		return
	}
	if msg != "" {
		httputil.WriteError(w, http.StatusBadRequest, msg)
		return
	}
	station, err := h.energy.GenerationByID(r.Context(), id)
	if err != nil || station == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "created but could not load generation station")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, station)
}

// UpdateGeneration edits a generation station (row becomes curated).
func (h *EnergyHandler) UpdateGeneration(w http.ResponseWriter, r *http.Request) {
	if !h.canEditKPIs(r) {
		httputil.WriteError(w, http.StatusForbidden, "generation stations are maintained at the ministry tier")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid generation station id")
		return
	}
	var req manageGenerationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	ok, err := h.energy.UpdateGeneration(r.Context(), id, req.Name, req.NameLocal, req.FuelType, req.Utility, req.InstalledMW, req.CommissionedYear)
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "generation station not found")
		return
	}
	station, err := h.energy.GenerationByID(r.Context(), id)
	if err != nil || station == nil {
		httputil.WriteError(w, http.StatusInternalServerError, "updated but could not load generation station")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, station)
}

// DeleteGeneration soft-removes a generation station (decommissioned / entered
// in error). Ministry tier only.
func (h *EnergyHandler) DeleteGeneration(w http.ResponseWriter, r *http.Request) {
	if !h.canEditKPIs(r) {
		httputil.WriteError(w, http.StatusForbidden, "generation stations are maintained at the ministry tier")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid generation station id")
		return
	}
	ok, err := h.energy.DeactivateGeneration(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not remove generation station")
		return
	}
	if !ok {
		httputil.WriteError(w, http.StatusNotFound, "generation station not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

type kpiRequest struct {
	AsOf                    string   `json:"asOf"` // 'YYYY-MM-DD'
	PeakDemandMetMW         *float64 `json:"peakDemandMetMw"`
	PeakDemandMW            *float64 `json:"peakDemandMw"`
	EnergyShortfallPct      *float64 `json:"energyShortfallPct"`
	ATCLossesPct            *float64 `json:"atcLossesPct"`
	RenewableSharePct       *float64 `json:"renewableSharePct"`
	CollectionEfficiencyPct *float64 `json:"collectionEfficiencyPct"`
	Source                  string   `json:"source"`
	Note                    string   `json:"note"`
}

// UpsertKPIs records (or updates in place, keyed by date) a grid KPI snapshot.
// Ministry tier only — the statewide grid is not a per-circle figure.
func (h *EnergyHandler) UpsertKPIs(w http.ResponseWriter, r *http.Request) {
	if !h.canEditKPIs(r) {
		httputil.WriteError(w, http.StatusForbidden, "grid KPIs are maintained at the ministry tier")
		return
	}
	var req kpiRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	asOf, err := time.Parse("2006-01-02", strings.TrimSpace(req.AsOf))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "asOf must be a YYYY-MM-DD date")
		return
	}
	claims, _ := auth.ClaimsFromContext(r.Context())
	updatedBy := ""
	if claims != nil {
		updatedBy = claims.UserID
	}
	k := store.EnergyKPIs{
		AsOf:                    asOf,
		PeakDemandMetMW:         req.PeakDemandMetMW,
		PeakDemandMW:            req.PeakDemandMW,
		EnergyShortfallPct:      req.EnergyShortfallPct,
		ATCLossesPct:            req.ATCLossesPct,
		RenewableSharePct:       req.RenewableSharePct,
		CollectionEfficiencyPct: req.CollectionEfficiencyPct,
		Source:                  strings.TrimSpace(req.Source),
		Note:                    strings.TrimSpace(req.Note),
	}
	if err := h.energy.UpsertKPIs(r.Context(), k, updatedBy); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not save KPI snapshot")
		return
	}
	latest, err := h.energy.LatestKPIs(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "saved but could not reload KPIs")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, latest)
}

// ── Data sources (staff source health) ───────────────────────────────────────

// refreshCooldown stops repeated "Refresh now" presses from hammering a
// publisher's site.
const refreshCooldown = 2 * time.Minute

// Sources returns every official source behind /energy with its freshness,
// the last refresh error in plain-words form, and when to look for the next
// edition. Any energy official (or admin) may read it.
func (h *EnergyHandler) Sources(w http.ResponseWriter, r *http.Request) {
	if !h.canManage(r) {
		httputil.WriteError(w, http.StatusForbidden, "energy department access required")
		return
	}
	now := time.Now()
	rows, err := h.energy.SourceHealth(r.Context(), now)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the data sources")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, store.EnergySourceHealthReport{CheckedAt: now.UTC(), CanRefresh: h.canEditKPIs(r), Sources: rows})
}

type energyRefreshResponse struct {
	Message string                   `json:"message"`
	OK      bool                     `json:"ok"`
	Source  store.EnergySourceHealth `json:"source"`
}

// RefreshSource runs one automatic feed now (ministry tier) and returns the
// source's updated health. A failed fetch is a normal answer (ok=false) — the
// last good figures stay in place and the error is shown in plain words.
func (h *EnergyHandler) RefreshSource(w http.ResponseWriter, r *http.Request) {
	if !h.canEditKPIs(r) {
		httputil.WriteError(w, http.StatusForbidden, "data sources are refreshed at the ministry tier")
		return
	}
	key := chi.URLParam(r, "key")
	if !store.IsAutomaticEnergySource(key) {
		httputil.WriteError(w, http.StatusBadRequest, "this source is reviewed by hand and cannot be refreshed automatically")
		return
	}
	current, err := h.sourceHealth(r, key)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "unknown data source")
		return
	}
	if current.LastAttemptAt != nil && time.Since(*current.LastAttemptAt) < refreshCooldown {
		httputil.WriteError(w, http.StatusTooManyRequests, "this source was checked less than two minutes ago")
		return
	}
	// Finish the refresh even if the browser gives up waiting.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), 85*time.Second)
	defer cancel()
	msg, syncErr := energysync.RefreshSource(ctx, h.energy, key)
	if errors.Is(syncErr, energysync.ErrBusy) {
		httputil.WriteError(w, http.StatusConflict, "a refresh is already running — try again in a minute")
		return
	}
	updated, err := h.sourceHealth(r, key)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the data source")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, energyRefreshResponse{Message: msg, OK: syncErr == nil, Source: updated})
}

func (h *EnergyHandler) sourceHealth(r *http.Request, key string) (store.EnergySourceHealth, error) {
	rows, err := h.energy.SourceHealth(r.Context(), time.Now())
	if err != nil {
		return store.EnergySourceHealth{}, err
	}
	for _, s := range rows {
		if s.Key == key {
			return s, nil
		}
	}
	return store.EnergySourceHealth{}, errors.New("not found")
}
