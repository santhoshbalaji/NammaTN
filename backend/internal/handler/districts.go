package handler

import (
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

type DistrictProfileHandler struct {
	districts *store.DistrictProfileStore
}

func NewDistrictProfileHandler(districts *store.DistrictProfileStore) *DistrictProfileHandler {
	return &DistrictProfileHandler{districts: districts}
}

// List returns every district as a dashboard card (public).
func (h *DistrictProfileHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.districts.ListAll(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load districts")
		return
	}
	if items == nil {
		items = []store.DistrictCard{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Get returns the full profile + famous places for one district by slug (public).
func (h *DistrictProfileHandler) Get(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "slug")))
	if slug == "" {
		httputil.WriteError(w, http.StatusBadRequest, "invalid district")
		return
	}
	item, err := h.districts.GetBySlug(r.Context(), slug)
	if err != nil {
		if store.IsNotFound(err) {
			httputil.WriteError(w, http.StatusNotFound, "district not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load district")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}
