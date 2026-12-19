package handler

import (
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// OfficeHandler serves government office locations (Collectorate, department HQ,
// Tahsildar/taluk offices, and the VAO office count) for the revenue dashboard.
type OfficeHandler struct {
	offices *store.OfficeStore
}

func NewOfficeHandler(offices *store.OfficeStore) *OfficeHandler {
	return &OfficeHandler{offices: offices}
}

func (h *OfficeHandler) Summary(w http.ResponseWriter, r *http.Request) {
	summary, err := h.offices.Summary(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load office summary")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

// Points returns all offices that carry coordinates, for map markers.
func (h *OfficeHandler) Points(w http.ResponseWriter, r *http.Request) {
	items, err := h.offices.ListPoints(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load office points")
		return
	}
	if items == nil {
		items = []store.Office{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *OfficeHandler) ListByDistrict(w http.ResponseWriter, r *http.Request) {
	districtID, err := strconv.Atoi(chi.URLParam(r, "districtID"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district id")
		return
	}
	result, err := h.offices.ListByDistrict(r.Context(), districtID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load offices")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, result)
}
