package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

type JurisdictionHandler struct {
	jurisdiction *store.JurisdictionStore
	localBodies  *store.LocalBodyStore
}

func NewJurisdictionHandler(jurisdiction *store.JurisdictionStore) *JurisdictionHandler {
	return &JurisdictionHandler{jurisdiction: jurisdiction}
}

// AttachLocalBodies wires the local-body registry so /jurisdiction/local-bodies
// can search ULBs + wards (the store is constructed later in boot).
func (h *JurisdictionHandler) AttachLocalBodies(localBodies *store.LocalBodyStore) {
	h.localBodies = localBodies
}

func (h *JurisdictionHandler) Summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.jurisdiction.Summary(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load summary")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

func (h *JurisdictionHandler) ListDistricts(w http.ResponseWriter, r *http.Request) {
	items, err := h.jurisdiction.ListDistricts(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load districts")
		return
	}
	if items == nil {
		items = []store.District{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *JurisdictionHandler) ListRevenueDivisions(w http.ResponseWriter, r *http.Request) {
	districtID, err := strconv.Atoi(chi.URLParam(r, "districtID"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	items, err := h.jurisdiction.ListRevenueDivisions(r.Context(), districtID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load revenue divisions")
		return
	}
	if items == nil {
		items = []store.RevenueDivision{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *JurisdictionHandler) ListTaluks(w http.ResponseWriter, r *http.Request) {
	districtID, err := strconv.Atoi(chi.URLParam(r, "districtID"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	var divisionID *int
	if raw := r.URL.Query().Get("divisionId"); raw != "" {
		id, err := strconv.Atoi(raw)
		if err != nil {
			httputil.WriteError(w, http.StatusBadRequest, "invalid division id")
			return
		}
		divisionID = &id
	}
	items, err := h.jurisdiction.ListTaluks(r.Context(), districtID, divisionID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load taluks")
		return
	}
	if items == nil {
		items = []store.Taluk{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *JurisdictionHandler) ListVillages(w http.ResponseWriter, r *http.Request) {
	talukID, err := strconv.Atoi(chi.URLParam(r, "talukID"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid taluk id")
		return
	}
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))
	items, err := h.jurisdiction.ListVillages(r.Context(), talukID, limit, offset)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load villages")
		return
	}
	if items == nil {
		items = []store.Village{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *JurisdictionHandler) Search(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	result, err := h.jurisdiction.Search(r.Context(), q, limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "search failed")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, result)
}

// SearchLocalBodies finds urban local bodies and their wards by fuzzy name —
// the picker behind ward/ULB-scoped official assignments.
func (h *JurisdictionHandler) SearchLocalBodies(w http.ResponseWriter, r *http.Request) {
	if h.localBodies == nil {
		httputil.WriteError(w, http.StatusServiceUnavailable, "local bodies unavailable")
		return
	}
	q := r.URL.Query().Get("q")
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	items, err := h.localBodies.SearchLocalBodies(r.Context(), q, limit)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "search failed")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}
