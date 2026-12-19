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

// ProgressHandler serves government progress (promises vs achievements). Reads are
// public; create/update/delete require an admin.
type ProgressHandler struct {
	progress *store.ProgressStore
}

func NewProgressHandler(progress *store.ProgressStore) *ProgressHandler {
	return &ProgressHandler{progress: progress}
}

var validCommitmentStatus = map[string]bool{
	"promised": true, "in_progress": true, "achieved": true, "stalled": true, "dropped": true,
}

func validDeliveryEvidenceURL(value string) bool {
	value = strings.TrimSpace(value)
	return (strings.HasPrefix(value, "https://") || strings.HasPrefix(value, "http://")) &&
		value != "https://tvkvijay.com/en/manifesto"
}

// DepartmentProgress (public) returns commitments + achievements + summary for one department.
func (h *ProgressHandler) DepartmentProgress(w http.ResponseWriter, r *http.Request) {
	slug := chi.URLParam(r, "slug")
	p, err := h.progress.GetDepartmentProgress(r.Context(), slug)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load progress")
		return
	}
	if p.Commitments == nil {
		p.Commitments = []store.Commitment{}
	}
	if p.Achievements == nil {
		p.Achievements = []store.Achievement{}
	}
	httputil.WriteJSON(w, http.StatusOK, p)
}

// Scorecards (public) returns sector-level rollups of commitment progress.
func (h *ProgressHandler) Scorecards(w http.ResponseWriter, r *http.Request) {
	cards, err := h.progress.SectorScorecards(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load scorecards")
		return
	}
	if cards == nil {
		cards = []store.SectorScorecard{}
	}
	httputil.WriteJSON(w, http.StatusOK, cards)
}

type commitmentRequest struct {
	DepartmentSlug       string   `json:"departmentSlug"`
	Title                string   `json:"title"`
	Description          string   `json:"description"`
	Kind                 string   `json:"kind"`
	Status               string   `json:"status"`
	Target               string   `json:"target"`
	SourceURL            string   `json:"sourceUrl"`
	RelatedCategorySlugs []string `json:"relatedCategorySlugs"`
	DistrictID           *int     `json:"districtId"`
}

type achievementRequest struct {
	DepartmentSlug string `json:"departmentSlug"`
	Title          string `json:"title"`
	Description    string `json:"description"`
	AchievedOn     string `json:"achievedOn"`
	CommitmentID   *int   `json:"commitmentId"`
	SourceURL      string `json:"sourceUrl"`
	AchievedDate   string `json:"achievedDate"` // ISO date "YYYY-MM-DD", optional
}

func (h *ProgressHandler) CreateCommitment(w http.ResponseWriter, r *http.Request) {
	var req commitmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.DepartmentSlug = strings.TrimSpace(req.DepartmentSlug)
	if req.DepartmentSlug == "" {
		httputil.WriteError(w, http.StatusBadRequest, "departmentSlug is required")
		return
	}
	if req.Title == "" {
		httputil.WriteError(w, http.StatusBadRequest, "title is required")
		return
	}
	if req.Status != "" && !validCommitmentStatus[req.Status] {
		httputil.WriteError(w, http.StatusBadRequest, "invalid status")
		return
	}
	c, err := h.progress.CreateCommitment(r.Context(), store.CommitmentInput{
		DepartmentSlug: req.DepartmentSlug, Title: req.Title, Description: strings.TrimSpace(req.Description),
		Kind: req.Kind, Status: req.Status, Target: strings.TrimSpace(req.Target), SourceURL: strings.TrimSpace(req.SourceURL),
		RelatedCategorySlugs: req.RelatedCategorySlugs,
		DistrictID:           req.DistrictID,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create commitment")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, c)
}

func (h *ProgressHandler) UpdateCommitment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req commitmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		httputil.WriteError(w, http.StatusBadRequest, "title is required")
		return
	}
	if req.Status != "" && !validCommitmentStatus[req.Status] {
		httputil.WriteError(w, http.StatusBadRequest, "invalid status")
		return
	}
	c, err := h.progress.UpdateCommitment(r.Context(), id, store.CommitmentInput{
		Title: req.Title, Description: strings.TrimSpace(req.Description), Kind: req.Kind,
		Status: req.Status, Target: strings.TrimSpace(req.Target), SourceURL: strings.TrimSpace(req.SourceURL),
		RelatedCategorySlugs: req.RelatedCategorySlugs,
		DistrictID:           req.DistrictID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "commitment not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not update commitment")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, c)
}

func (h *ProgressHandler) DeleteCommitment(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.progress.DeleteCommitment(r.Context(), id); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete commitment")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (h *ProgressHandler) CreateAchievement(w http.ResponseWriter, r *http.Request) {
	var req achievementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	req.DepartmentSlug = strings.TrimSpace(req.DepartmentSlug)
	if req.DepartmentSlug == "" {
		httputil.WriteError(w, http.StatusBadRequest, "departmentSlug is required")
		return
	}
	if req.Title == "" {
		httputil.WriteError(w, http.StatusBadRequest, "title is required")
		return
	}
	if !validDeliveryEvidenceURL(req.SourceURL) {
		httputil.WriteError(w, http.StatusBadRequest, "a distinct http(s) delivery evidence URL is required")
		return
	}
	a, err := h.progress.CreateAchievement(r.Context(), store.AchievementInput{
		DepartmentSlug: req.DepartmentSlug, Title: req.Title, Description: strings.TrimSpace(req.Description),
		AchievedOn: strings.TrimSpace(req.AchievedOn), CommitmentID: req.CommitmentID, SourceURL: strings.TrimSpace(req.SourceURL),
		AchievedDate: strings.TrimSpace(req.AchievedDate),
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create achievement")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, a)
}

func (h *ProgressHandler) UpdateAchievement(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	var req achievementRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Title = strings.TrimSpace(req.Title)
	if req.Title == "" {
		httputil.WriteError(w, http.StatusBadRequest, "title is required")
		return
	}
	if !validDeliveryEvidenceURL(req.SourceURL) {
		httputil.WriteError(w, http.StatusBadRequest, "a distinct http(s) delivery evidence URL is required")
		return
	}
	a, err := h.progress.UpdateAchievement(r.Context(), id, store.AchievementInput{
		Title: req.Title, Description: strings.TrimSpace(req.Description), AchievedOn: strings.TrimSpace(req.AchievedOn),
		CommitmentID: req.CommitmentID, SourceURL: strings.TrimSpace(req.SourceURL),
		AchievedDate: strings.TrimSpace(req.AchievedDate),
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			httputil.WriteError(w, http.StatusNotFound, "achievement not found")
		} else {
			httputil.WriteError(w, http.StatusInternalServerError, "could not update achievement")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, a)
}

func (h *ProgressHandler) DeleteAchievement(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	if err := h.progress.DeleteAchievement(r.Context(), id); err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not delete achievement")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]bool{"ok": true})
}
