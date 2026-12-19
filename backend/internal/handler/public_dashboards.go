package handler

import (
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// PublicDashboardHandler serves aggregate-only civic transparency views. It has
// no mutation methods and no dependency on representative/official identity.
type PublicDashboardHandler struct {
	dashboards *store.PublicDashboardStore
}

const publicDashboardCacheControl = "public, max-age=60, stale-while-revalidate=300"

func writePublicDashboardJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Cache-Control", publicDashboardCacheControl)
	httputil.WriteJSON(w, status, value)
}

func NewPublicDashboardHandler(dashboards *store.PublicDashboardStore) *PublicDashboardHandler {
	return &PublicDashboardHandler{dashboards: dashboards}
}

func (h *PublicDashboardHandler) ListAssemblies(w http.ResponseWriter, r *http.Request) {
	items, err := h.dashboards.ListAssemblies(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load assembly dashboards")
		return
	}
	writePublicDashboardJSON(w, http.StatusOK, items)
}

func (h *PublicDashboardHandler) Assembly(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "slug")))
	item, err := h.dashboards.Assembly(r.Context(), slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "assembly constituency not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load assembly dashboard")
		}
		return
	}
	writePublicDashboardJSON(w, http.StatusOK, item)
}

func (h *PublicDashboardHandler) ListDepartments(w http.ResponseWriter, r *http.Request) {
	items, err := h.dashboards.ListDepartments(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load department dashboards")
		return
	}
	writePublicDashboardJSON(w, http.StatusOK, items)
}

func (h *PublicDashboardHandler) Department(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "slug")))
	item, err := h.dashboards.Department(r.Context(), slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "department not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load department dashboard")
		}
		return
	}
	writePublicDashboardJSON(w, http.StatusOK, item)
}

func (h *PublicDashboardHandler) ListMinisters(w http.ResponseWriter, r *http.Request) {
	items, err := h.dashboards.ListMinisters(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load minister dashboards")
		return
	}
	writePublicDashboardJSON(w, http.StatusOK, items)
}

func (h *PublicDashboardHandler) Minister(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "slug")))
	item, err := h.dashboards.Minister(r.Context(), slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "minister not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load minister dashboard")
		}
		return
	}
	writePublicDashboardJSON(w, http.StatusOK, item)
}
