package handler

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// CadrePostHandler serves the X3 eligibility/service-rules registry
// (docs/nrd-hrm-departmental-portals.md §3.2) — read-only and public: what it
// takes to hold a post carries no PII (unlike the org tree, which names the
// current incumbent). Writes are curated only (SeedCuratedCadrePosts in
// main.go) for this phase; a portal authoring editor is future work (§5, HRM
// Portal "Eligibility" tab).
type CadrePostHandler struct {
	posts *store.CadrePostStore
}

func NewCadrePostHandler(posts *store.CadrePostStore) *CadrePostHandler {
	return &CadrePostHandler{posts: posts}
}

// List returns cadre posts, optionally filtered by ?department= and/or
// ?cadreType=.
func (h *CadrePostHandler) List(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	f := store.CadrePostFilter{
		DepartmentSlug: strings.TrimSpace(q.Get("department")),
		CadreType:      strings.TrimSpace(q.Get("cadreType")),
	}
	items, err := h.posts.List(r.Context(), f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load cadre posts")
		return
	}
	if items == nil {
		items = []store.CadrePost{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// Get returns one cadre post's eligibility card by id.
func (h *CadrePostHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid cadre post id")
		return
	}
	item, err := h.posts.Get(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load cadre post")
		return
	}
	if item == nil {
		httputil.WriteError(w, http.StatusNotFound, "cadre post not found")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, item)
}
