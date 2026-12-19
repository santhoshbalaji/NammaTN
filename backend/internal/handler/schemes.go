package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// SchemeHandler serves the public government schemes directory and the
// finance-authorized write paths (create / update / delete).
type SchemeHandler struct {
	schemes *store.SchemeStore
}

func NewSchemeHandler(schemes *store.SchemeStore) *SchemeHandler {
	return &SchemeHandler{schemes: schemes}
}

// ---- Finance-authorized write endpoints -------------------------------------

type schemeWriteRequest struct {
	Name           string   `json:"name"`
	DepartmentSlug string   `json:"departmentSlug"`
	Sector         string   `json:"sector"`
	Allocation     float64  `json:"allocation"`
	Status         string   `json:"status"`
	Category       string   `json:"category"`
	Description    string   `json:"description"`
	GeographyScope string   `json:"geographyScope"`
	DistrictSlugs  []string `json:"districtSlugs"`
	AmountType     string   `json:"amountType"`
	AmountNote     string   `json:"amountNote"`
	SourceURL      string   `json:"sourceUrl"`
}

func (req schemeWriteRequest) validate() string {
	if strings.TrimSpace(req.Name) == "" {
		return "name is required"
	}
	if req.Allocation < 0 {
		return "allocation must be ≥ 0"
	}
	if req.Status != "" && req.Status != "on-going" && req.Status != "new" {
		return "status must be 'on-going' or 'new'"
	}
	if strings.TrimSpace(req.DepartmentSlug) == "" {
		return "departmentSlug is required"
	}
	if req.AmountType != "" && req.AmountType != "annual_allocation" && req.AmountType != "estimated_cost" && req.AmountType != "total_cost" {
		return "amountType must be 'annual_allocation', 'estimated_cost' or 'total_cost'"
	}
	return ""
}

// Create inserts a new scheme for the fiscal year supplied via ?year=.
// POST /admin/schemes
func (h *SchemeHandler) Create(w http.ResponseWriter, r *http.Request) {
	year := strings.TrimSpace(r.URL.Query().Get("year"))

	var req schemeWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if msg := req.validate(); msg != "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, msg)
		return
	}
	if req.Status == "" {
		req.Status = "on-going"
	}
	if req.SourceURL == "" {
		req.SourceURL = "Finance Portal"
	}

	sc := store.Scheme{
		FiscalYear:     year,
		Name:           strings.TrimSpace(req.Name),
		DepartmentSlug: strings.TrimSpace(req.DepartmentSlug),
		Sector:         strings.TrimSpace(req.Sector),
		Allocation:     req.Allocation,
		Status:         req.Status,
		Category:       strings.TrimSpace(req.Category),
		Description:    strings.TrimSpace(req.Description),
		GeographyScope: strings.TrimSpace(req.GeographyScope),
		DistrictSlugs:  req.DistrictSlugs,
		AmountType:     strings.TrimSpace(req.AmountType),
		AmountNote:     strings.TrimSpace(req.AmountNote),
		SourceURL:      req.SourceURL,
	}

	created, err := h.schemes.CreateScheme(r.Context(), sc)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create scheme: "+err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, created)
}

// Update replaces the mutable fields of a scheme identified by slug + ?year=.
// PUT /admin/schemes/{slug}
func (h *SchemeHandler) Update(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	year := strings.TrimSpace(r.URL.Query().Get("year"))

	var req schemeWriteRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid JSON")
		return
	}
	if msg := req.validate(); msg != "" {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, msg)
		return
	}
	if req.Status == "" {
		req.Status = "on-going"
	}

	fields := store.Scheme{
		Name:           strings.TrimSpace(req.Name),
		DepartmentSlug: strings.TrimSpace(req.DepartmentSlug),
		Sector:         strings.TrimSpace(req.Sector),
		Allocation:     req.Allocation,
		Status:         req.Status,
		Category:       strings.TrimSpace(req.Category),
		Description:    strings.TrimSpace(req.Description),
		GeographyScope: strings.TrimSpace(req.GeographyScope),
		DistrictSlugs:  req.DistrictSlugs,
		AmountType:     strings.TrimSpace(req.AmountType),
		AmountNote:     strings.TrimSpace(req.AmountNote),
		SourceURL:      req.SourceURL,
	}

	updated, err := h.schemes.UpdateScheme(r.Context(), year, slug, fields)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "scheme not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not update scheme")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, updated)
}

// Delete removes a scheme by slug + ?year=.
// DELETE /admin/schemes/{slug}
func (h *SchemeHandler) Delete(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	year := strings.TrimSpace(r.URL.Query().Get("year"))

	if err := h.schemes.DeleteScheme(r.Context(), year, slug); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "scheme not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete scheme")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"deleted": true})
}

// List returns all schemes for a fiscal year.
// GET /schemes?year=2026-27&department=health
func (h *SchemeHandler) List(w http.ResponseWriter, r *http.Request) {
	year := strings.TrimSpace(r.URL.Query().Get("year"))
	dept := strings.TrimSpace(r.URL.Query().Get("department"))

	schemes, err := h.schemes.List(r.Context(), year, dept)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load schemes")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, schemes)
}

// Get returns one scheme by slug.
// GET /schemes/{slug}?year=2026-27
func (h *SchemeHandler) Get(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	year := strings.TrimSpace(r.URL.Query().Get("year"))

	sc, err := h.schemes.Get(r.Context(), year, slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "scheme not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not load scheme")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, sc)
}
