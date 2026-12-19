package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// ConstituencyPortalHandler backs the per-constituency subdomain portals
// (e.g. perambur.nammatn.in). It resolves a URL slug to one assembly
// constituency's identity, MLA branding and public issue KPIs so the portal
// SPA can boot scoped to that AC. All reads are public — the portal is a
// citizen-facing front door.
type ConstituencyPortalHandler struct {
	constituencies *store.ConstituencyStore
}

func NewConstituencyPortalHandler(constituencies *store.ConstituencyStore) *ConstituencyPortalHandler {
	return &ConstituencyPortalHandler{constituencies: constituencies}
}

// Resolve maps a subdomain slug ("perambur") to its constituency portal payload.
// 404 when the slug is unknown so the SPA can show a "portal not available" page.
func (h *ConstituencyPortalHandler) Resolve(w http.ResponseWriter, r *http.Request) {
	slug := strings.ToLower(strings.TrimSpace(chi.URLParam(r, "slug")))
	if slug == "" {
		httputil.WriteError(w, http.StatusBadRequest, "missing constituency slug")
		return
	}
	portal, err := h.constituencies.PortalBySlug(r.Context(), slug)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not resolve constituency")
		return
	}
	if portal == nil {
		httputil.WriteError(w, http.StatusNotFound, "constituency not found")
		return
	}
	// Short cache — identity is stable, KPIs drift slowly and don't need to be live.
	w.Header().Set("Cache-Control", "public, max-age=300")
	httputil.WriteJSON(w, http.StatusOK, portal)
}

// ListEnabled returns every live (admin-enabled) constituency portal — the public
// list behind the scope switcher and the "go to my constituency" jump.
func (h *ConstituencyPortalHandler) ListEnabled(w http.ResponseWriter, r *http.Request) {
	items, err := h.constituencies.ListEnabledPortals(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not list constituency portals")
		return
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	httputil.WriteJSON(w, http.StatusOK, items)
}

// AdminList returns all 234 seats with their portal on/off state — for the admin
// enable/disable grid. Admin-gated at the route.
func (h *ConstituencyPortalHandler) AdminList(w http.ResponseWriter, r *http.Request) {
	items, err := h.constituencies.ListPortalsAdmin(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not list constituency portals")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// AdminSetEnabled turns one constituency's portal on/off (by ECI ac_number).
func (h *ConstituencyPortalHandler) AdminSetEnabled(w http.ResponseWriter, r *http.Request) {
	acNumber, err := strconv.Atoi(chi.URLParam(r, "acNumber"))
	if err != nil || acNumber <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid ac number")
		return
	}
	var body struct {
		Enabled bool `json:"enabled"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.constituencies.SetPortalEnabled(r.Context(), acNumber, body.Enabled); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "constituency not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not update portal")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"acNumber": acNumber, "enabled": body.Enabled})
}
