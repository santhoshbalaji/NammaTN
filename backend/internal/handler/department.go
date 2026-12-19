package handler

import (
	"errors"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

type DepartmentHandler struct {
	departments *store.DepartmentStore
	links       *store.EntityDepartmentLinkStore
	cadre       *store.DepartmentCadreStrengthStore
	cadrePosts  *store.CadrePostStore
}

func NewDepartmentHandler(departments *store.DepartmentStore, links *store.EntityDepartmentLinkStore, cadre *store.DepartmentCadreStrengthStore, cadrePosts *store.CadrePostStore) *DepartmentHandler {
	return &DepartmentHandler{departments: departments, links: links, cadre: cadre, cadrePosts: cadrePosts}
}

// List returns every department with its full org tree. Auth-gated — the tree
// includes incumbent names and contacts (PII).
func (h *DepartmentHandler) List(w http.ResponseWriter, r *http.Request) {
	items, err := h.departments.ListDepartments(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load departments")
		return
	}
	if items == nil {
		items = []*store.Department{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Catalog returns department metadata only (no org tree / personnel) — PII-safe and
// public, powering the citizen home hub grid.
func (h *DepartmentHandler) Catalog(w http.ResponseWriter, r *http.Request) {
	items, err := h.departments.ListCatalog(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load departments")
		return
	}
	if items == nil {
		items = []*store.Department{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// CatalogItem returns one department's public metadata by slug.
func (h *DepartmentHandler) CatalogItem(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	item, err := h.departments.GetCatalog(r.Context(), slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "department not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not load department")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}

// Assets returns every natural-asset a department either OWNS or is typed-
// linked to (entity_department_links) — the cross-department interlink
// surface (docs/nrd-hrm-departmental-portals.md §3.1). Public and read-only:
// ownership/linkage of a public asset registry carries no PII.
func (h *DepartmentHandler) Assets(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	items, err := h.links.DepartmentAssets(r.Context(), slug)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load department assets")
		return
	}
	if items == nil {
		items = []store.DepartmentAsset{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Workforce returns one department's owned staff strength — AIS (IAS/IPS/IFS)
// counts derived from postings, plus any curated state/subordinate cadre
// figures (docs/nrd-hrm-departmental-portals.md §3.2), plus (X3) the
// eligibility/service-rules registry entries that apply to this department
// (§3.2 item 2). Public and read-only: aggregate staff-strength counts and
// post-eligibility rules carry no PII (unlike the org tree, which names
// incumbents and is auth-gated via List).
func (h *DepartmentHandler) Workforce(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	wf, err := h.cadre.Workforce(r.Context(), slug, h.cadrePosts)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load department workforce")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, wf)
}
