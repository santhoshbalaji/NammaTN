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

// ParticipationHandler serves Makkal Arangam: citizen ideas (proposals) and
// government consultations.
type ParticipationHandler struct {
	store     *store.ParticipationStore
	officials *store.OfficialStore
	// issues makes the report when an admin moves a petition to Report an
	// issue. Set with SetIssueStore; without it the move answers 503.
	issues *store.IssueStore
}

// SetIssueStore lets admins move a place-problem petition to a report.
func (h *ParticipationHandler) SetIssueStore(issues *store.IssueStore) { h.issues = issues }

func NewParticipationHandler(s *store.ParticipationStore, officials *store.OfficialStore) *ParticipationHandler {
	return &ParticipationHandler{store: s, officials: officials}
}

func viewerID(r *http.Request) string {
	if c, ok := auth.ClaimsFromContext(r.Context()); ok {
		return c.UserID
	}
	return ""
}

// ---- Proposals (ideas) ----

func (h *ParticipationHandler) ListProposals(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListProposals(r.Context(), r.URL.Query().Get("status"), r.URL.Query().Get("department"), r.URL.Query().Get("sort"), viewerID(r))
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load ideas")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

// createProposalRequest is the old body (title, body, categorySlug,
// departmentSlug) with the place fields a petition now needs.
type createProposalRequest struct {
	petitionDraft
	CategorySlug string `json:"categorySlug"`
}

// CreateProposal is the original create route, kept for cached web bundles. It
// starts a petition the same way CreatePetition does (the same checks and the
// author's signature) and answers in the old Proposal shape.
func (h *ParticipationHandler) CreateProposal(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	var req createProposalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if !h.tidyPetitionDraft(w, r, &req.petitionDraft, true) {
		return
	}
	category := strings.TrimSpace(strings.ReplaceAll(req.CategorySlug, "\x00", ""))
	id, status, ok := h.savePetition(w, r, claims.UserID, category, req.petitionDraft)
	if !ok {
		return
	}
	p, err := h.store.GetProposal(r.Context(), id, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create idea")
		return
	}
	httputil.WriteJSON(w, status, p)
}

func (h *ParticipationHandler) UpvoteProposal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	p, err := h.store.ToggleUpvote(r.Context(), id, claims.UserID)
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "idea not found")
			return
		}
		if errors.Is(err, store.ErrPetitionClosed) {
			httputil.WriteErrorCode(w, http.StatusConflict, httputil.CodePetitionClosed, "this petition is closed for signatures")
			return
		}
		if writePetitionQuota(w, err) {
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not upvote")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, p)
}

type respondProposalRequest struct {
	Status   string `json:"status"`
	Response string `json:"response"`
}

func (h *ParticipationHandler) RespondProposal(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	var req respondProposalRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	admin := hasRole(claims.Roles, "admin")
	// Scope: an official may only respond to ideas assigned to their department.
	if !admin {
		prop, perr := h.store.GetProposal(r.Context(), id, "")
		if perr != nil {
			if errors.Is(perr, store.ErrNotFound) {
				httputil.WriteError(w, http.StatusNotFound, "idea not found")
			} else {
				httputil.WriteError(w, http.StatusInternalServerError, "could not load idea")
			}
			return
		}
		can := false
		if prop.DepartmentSlug != "" {
			can, _ = h.officials.CanManageDepartment(r.Context(), claims.UserID, prop.DepartmentSlug)
		}
		if !can {
			httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this idea's department")
			return
		}
	}
	p, err := h.store.RespondProposal(r.Context(), id, strings.TrimSpace(req.Status), strings.TrimSpace(req.Response), claims.UserID, admin)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrInvalidProposalStatus):
			httputil.WriteError(w, http.StatusBadRequest, "invalid status")
		case errors.Is(err, store.ErrNotFound), errors.Is(err, store.ErrPetitionNotPublic):
			httputil.WriteError(w, http.StatusNotFound, "idea not found")
		default:
			httputil.WriteError(w, http.StatusInternalServerError, "could not respond")
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, p)
}

// ---- Consultations ----

func (h *ParticipationHandler) ListConsultations(w http.ResponseWriter, r *http.Request) {
	items, err := h.store.ListConsultations(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load consultations")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *ParticipationHandler) GetConsultation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	d, err := h.store.GetConsultation(r.Context(), id, viewerID(r))
	if err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "consultation not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not load consultation")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, d)
}

type createConsultationRequest struct {
	Title          string `json:"title"`
	Body           string `json:"body"`
	DepartmentSlug string `json:"departmentSlug"`
	ClosesAt       string `json:"closesAt"`
}

func (h *ParticipationHandler) CreateConsultation(w http.ResponseWriter, r *http.Request) {
	claims, _ := auth.ClaimsFromContext(r.Context())
	var req createConsultationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if strings.TrimSpace(req.Title) == "" {
		httputil.WriteError(w, http.StatusBadRequest, "a title is required")
		return
	}
	by := ""
	if claims != nil {
		by = claims.UserID
	}
	d, err := h.store.CreateConsultation(r.Context(), store.CreateConsultationInput{
		Title: strings.TrimSpace(req.Title), Body: strings.TrimSpace(req.Body),
		DepartmentSlug: strings.TrimSpace(req.DepartmentSlug), ClosesAt: strings.TrimSpace(req.ClosesAt), CreatedBy: by,
	})
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create consultation")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, d)
}

type respondConsultationRequest struct {
	Stance  string `json:"stance"`
	Comment string `json:"comment"`
}

func (h *ParticipationHandler) RespondConsultation(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	var req respondConsultationRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	d, err := h.store.RespondConsultation(r.Context(), id, claims.UserID, strings.TrimSpace(req.Stance), req.Comment)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrInvalidStance):
			httputil.WriteError(w, http.StatusBadRequest, "invalid stance")
		case errors.Is(err, store.ErrNotFound):
			httputil.WriteError(w, http.StatusNotFound, "consultation not found")
		default:
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	httputil.WriteJSON(w, http.StatusOK, d)
}
