package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// DeptHandler hosts department-scoped writes a department's own officials may make
// (today these were admin-only) — currently: publishing the department's
// announcements (commitments) and achievements. Authorization is the same
// CanManageDepartment scope used by the budget actuals path.
type DeptHandler struct {
	progress  *store.ProgressStore
	officials *store.OfficialStore
}

func NewDeptHandler(progress *store.ProgressStore, officials *store.OfficialStore) *DeptHandler {
	return &DeptHandler{progress: progress, officials: officials}
}

// canManage reports whether the caller is an admin or an official assigned to slug.
func (h *DeptHandler) canManage(r *http.Request, slug string) bool {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		return false
	}
	if hasRole(claims.Roles, "admin") {
		return true
	}
	can, _ := h.officials.CanManageDepartment(r.Context(), claims.UserID, slug)
	return can
}

type deptCommitmentRequest struct {
	Title       string `json:"title"`
	Description string `json:"description"`
	Kind        string `json:"kind"`
	Status      string `json:"status"`
	Target      string `json:"target"`
	SourceURL   string `json:"sourceUrl"`
}

// CreateCommitment publishes a new announcement/commitment for the department.
// (POST /dept/{slug}/commitments)
func (h *DeptHandler) CreateCommitment(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if !h.canManage(r, slug) {
		httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this department")
		return
	}
	var req deptCommitmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "a title is required")
		return
	}
	status := strings.TrimSpace(req.Status)
	if status == "" {
		status = "promised"
	}
	kind := strings.TrimSpace(req.Kind)
	if kind == "" {
		kind = "other"
	}
	c, err := h.progress.CreateCommitment(r.Context(), store.CommitmentInput{
		DepartmentSlug: slug,
		Title:          strings.TrimSpace(req.Title),
		Description:    strings.TrimSpace(req.Description),
		Kind:           kind,
		Status:         status,
		Target:         strings.TrimSpace(req.Target),
		SourceURL:      strings.TrimSpace(req.SourceURL),
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create announcement")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, c)
}

type deptAchievementRequest struct {
	Title        string `json:"title"`
	Description  string `json:"description"`
	AchievedOn   string `json:"achievedOn"`
	CommitmentID *int   `json:"commitmentId"`
	SourceURL    string `json:"sourceUrl"`
	AchievedDate string `json:"achievedDate"`
}

// CreateAchievement records a delivered achievement for the department.
// (POST /dept/{slug}/achievements)
func (h *DeptHandler) CreateAchievement(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if !h.canManage(r, slug) {
		httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this department")
		return
	}
	var req deptAchievementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "a title is required")
		return
	}
	a, err := h.progress.CreateAchievement(r.Context(), store.AchievementInput{
		DepartmentSlug: slug,
		Title:          strings.TrimSpace(req.Title),
		Description:    strings.TrimSpace(req.Description),
		AchievedOn:     strings.TrimSpace(req.AchievedOn),
		CommitmentID:   req.CommitmentID,
		SourceURL:      strings.TrimSpace(req.SourceURL),
		AchievedDate:   strings.TrimSpace(req.AchievedDate),
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not record achievement")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, a)
}

type setCommitmentBudgetRequest struct {
	Budgets []store.CommitmentBudget `json:"budgets"`
}

// SetCommitmentBudget sets an announcement item's per-financial-year budget,
// hard-capped to the department's allocation for each year.
// (PUT /dept/{slug}/commitments/{id}/budget)
func (h *DeptHandler) SetCommitmentBudget(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	if !h.canManage(r, slug) {
		httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this department")
		return
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid item id")
		return
	}
	cdept, err := h.progress.CommitmentDepartment(r.Context(), id)
	if err != nil {
		httputil.WriteError(w, http.StatusNotFound, "announcement item not found")
		return
	}
	if cdept != slug {
		httputil.WriteError(w, http.StatusForbidden, "this item is not in your department")
		return
	}
	var req setCommitmentBudgetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	out, err := h.progress.SetCommitmentBudgets(r.Context(), id, req.Budgets)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "announcement item not found")
			return
		}
		// Cap exceeded / validation -> 400 with the explanatory message.
		httputil.WriteError(w, http.StatusBadRequest, err.Error())
		return
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

// GetAccountability returns the department's allocated-vs-committed budget tally
// per financial year, with each item's multi-year breakdown. Public read.
// (GET /budget/departments/{slug}/accountability)
func (h *DeptHandler) GetAccountability(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	acc, err := h.progress.Accountability(r.Context(), slug)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load accountability")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, acc)
}
