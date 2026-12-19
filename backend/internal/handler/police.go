package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/policedata"
	"nammatn/backend/internal/store"
)

// PoliceHandler serves the Tamil Nadu Police units & officers directory,
// mirroring police.tn.gov.in (synced from the admin console).
type PoliceHandler struct {
	police         *store.PoliceStore
	ais            *store.AISOfficerStore
	structureCache structureCache
	// public reads the portal's public Contact Us pages: the only source of a
	// unit's officers (police_sync.go). Required for the sync.
	public *livecontacts.Service
}

func NewPoliceHandler(police *store.PoliceStore, ais *store.AISOfficerStore) *PoliceHandler {
	return &PoliceHandler{police: police, ais: ais}
}

// WithPublicRoster makes the sync take each unit's officers from its public
// Contact Us block when it has one.
func (h *PoliceHandler) WithPublicRoster(svc *livecontacts.Service) *PoliceHandler {
	h.public = svc
	return h
}

// List returns every police unit (district / city / special unit) with its
// officers nested, command-first.
func (h *PoliceHandler) List(w http.ResponseWriter, r *http.Request) {
	units, err := h.police.ListUnits(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police directory")
		return
	}
	if units == nil {
		units = []store.PoliceUnit{}
	}
	httputil.WriteJSON(w, http.StatusOK, units)
}

// ByDistrict returns the police units (district + city) mapped to a revenue
// district, with their command officers — used by the district detail page.
func (h *PoliceHandler) ByDistrict(w http.ResponseWriter, r *http.Request) {
	districtID, err := strconv.Atoi(chi.URLParam(r, "districtID"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	units, err := h.police.ListUnitsByDistrict(r.Context(), districtID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police units")
		return
	}
	if units == nil {
		units = []store.PoliceUnit{}
	}
	httputil.WriteJSON(w, http.StatusOK, units)
}

// StationsByDistrict returns the police stations in a revenue district, each
// with its taluk and in-charge officer — used by the district detail page.
func (h *PoliceHandler) StationsByDistrict(w http.ResponseWriter, r *http.Request) {
	districtID, err := strconv.Atoi(chi.URLParam(r, "districtID"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	stations, err := h.police.ListStationsByDistrict(r.Context(), districtID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police stations")
		return
	}
	if stations == nil {
		stations = []store.PoliceStation{}
	}
	httputil.WriteJSON(w, http.StatusOK, stations)
}

// Stations returns the first-class police-station directory. Filter by ?districtId,
// ?orgUnit (structure node slug), ?type and ?q, or find the nearest stations to a point via ?lat & ?lng (each result
// then carries a distanceKm). Powers the station browse page and station pickers.
func (h *PoliceHandler) Stations(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	limit, _ := strconv.Atoi(q.Get("limit"))
	lat, latErr := strconv.ParseFloat(q.Get("lat"), 64)
	lng, lngErr := strconv.ParseFloat(q.Get("lng"), 64)
	if latErr == nil && lngErr == nil && (lat != 0 || lng != 0) {
		stations, err := h.police.NearestStations(r.Context(), lat, lng, strings.TrimSpace(q.Get("type")), limit)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load police stations")
			return
		}
		httputil.WriteJSON(w, http.StatusOK, stations)
		return
	}
	districtID, _ := strconv.Atoi(q.Get("districtId"))
	stations, err := h.police.ListStations(r.Context(), store.StationFilter{
		DistrictID: districtID,
		OrgUnit:    strings.TrimSpace(q.Get("orgUnit")),
		Type:       strings.TrimSpace(q.Get("type")),
		Query:      strings.TrimSpace(q.Get("q")),
		Limit:      limit,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police stations")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, stations)
}

// StationPoints returns every geotagged police station as a lean map marker
// (id/name/type/coordinates), for the public facilities layer on the citizen map.
func (h *PoliceHandler) StationPoints(w http.ResponseWriter, r *http.Request) {
	items, err := h.police.ListStationPoints(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police station points")
		return
	}
	if items == nil {
		items = []store.PoliceStationPoint{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Station returns one police station with its parent unit's command officers as
// escalation contacts.
func (h *PoliceHandler) Station(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid station id")
		return
	}
	st, err := h.police.StationByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load station")
		return
	}
	if st == nil {
		httputil.WriteError(w, http.StatusNotFound, "station not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, st)
}

// Wings returns the curated specialised police wings + separate directorates (DVAC,
// Singappenn Padai, Cyber Crime Wing …) — for browsing and to show issue routing.
func (h *PoliceHandler) Wings(w http.ResponseWriter, r *http.Request) {
	httputil.WriteJSON(w, http.StatusOK, policedata.Wings())
}

// Unit returns one police office (unit) with its officers nested, the district it
// covers, and the count of mappable stations under it.
func (h *PoliceHandler) Unit(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid office id")
		return
	}
	unit, err := h.police.UnitByID(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load police office")
		return
	}
	if unit == nil {
		httputil.WriteError(w, http.StatusNotFound, "police office not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, unit)
}

// SyncStations refreshes the station directory from OpenStreetMap (with a bundled
// fallback) and re-resolves jurisdiction. Admin-only.
func (h *PoliceHandler) SyncStations(w http.ResponseWriter, r *http.Request) {
	res, err := h.police.SyncStations(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "station sync failed")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}

// Reconcile folds IPS police officers into the shared AIS roster. Admin-only.
func (h *PoliceHandler) Reconcile(w http.ResponseWriter, r *http.Request) {
	res, err := h.police.ReconcilePoliceOfficers(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "reconcile failed")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, res)
}
