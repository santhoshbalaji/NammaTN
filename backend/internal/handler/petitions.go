package handler

import (
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// positiveInt32 parses an id that fits the database's integer columns.
func positiveInt32(s string) (int, bool) {
	n, err := strconv.Atoi(s)
	return n, err == nil && n > 0 && n <= math.MaxInt32
}

// searchQuery trims a search box value to at most 100 characters.
func searchQuery(s string) string {
	r := []rune(strings.TrimSpace(s))
	return string(r[:min(len(r), 100)])
}

// ListPetitions serves one filtered page of petitions.
func (h *ParticipationHandler) ListPetitions(w http.ResponseWriter, r *http.Request) {
	h.listPetitions(w, r, false)
}

// AdminListPetitions is the same list over every visibility, with the number of
// open reports on each (admin role only; gated by the route group).
func (h *ParticipationHandler) AdminListPetitions(w http.ResponseWriter, r *http.Request) {
	h.listPetitions(w, r, true)
}

func (h *ParticipationHandler) listPetitions(w http.ResponseWriter, r *http.Request, admin bool) {
	q := r.URL.Query()
	f := store.PetitionFilter{
		Query:      searchQuery(q.Get("q")),
		Status:     q.Get("status"),
		Department: q.Get("department"),
		Topic:      q.Get("topic"),
		Stage:      q.Get("stage"),
		Statewide:  q.Get("statewide") == "true",
		Mine:       q.Get("mine") == "true",
		ViewerID:   viewerID(r),
		Sort:       q.Get("sort"),
	}
	if admin {
		f.Admin = true
		f.Flagged = q.Get("flagged") == "true"
		f.Unplaced = q.Get("unplaced") == "true"
		f.Held = q.Get("held") == "true"
		f.Links = q.Get("links") == "true"
	}
	if raw := q.Get("districtId"); raw != "" {
		id, ok := positiveInt32(raw)
		if !ok {
			httputil.WriteError(w, http.StatusBadRequest, "invalid districtId")
			return
		}
		f.DistrictID = id
	}
	f.Page, _ = strconv.Atoi(q.Get("page"))
	f.PageSize, _ = strconv.Atoi(q.Get("pageSize"))
	if f.Mine && f.ViewerID == "" {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	page, err := h.store.ListPetitions(r.Context(), f)
	switch {
	case errors.Is(err, store.ErrInvalidPetitionStatus):
		httputil.WriteError(w, http.StatusBadRequest, "invalid status")
		return
	case errors.Is(err, store.ErrInvalidPetitionTopic):
		httputil.WriteError(w, http.StatusBadRequest, "invalid topic")
		return
	case errors.Is(err, store.ErrInvalidPetitionStage):
		httputil.WriteError(w, http.StatusBadRequest, "invalid stage")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load petitions")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, page)
}

// GetPetition serves one petition; see the store for who sees hidden ones.
func (h *ParticipationHandler) GetPetition(w http.ResponseWriter, r *http.Request) {
	id, ok := positiveInt32(chi.URLParam(r, "id"))
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	claims, signedIn := auth.ClaimsFromContext(r.Context())
	p, err := h.store.GetPetition(r.Context(), id, viewerID(r), signedIn && hasRole(claims.Roles, "admin"))
	if errors.Is(err, store.ErrNotFound) {
		httputil.WriteError(w, http.StatusNotFound, "petition not found")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load petition")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, p)
}

// SignPetition adds the viewer's signature (idempotent).
func (h *ParticipationHandler) SignPetition(w http.ResponseWriter, r *http.Request) {
	h.setSignature(w, r, true)
}

// WithdrawSignature removes the viewer's signature (idempotent).
func (h *ParticipationHandler) WithdrawSignature(w http.ResponseWriter, r *http.Request) {
	h.setSignature(w, r, false)
}

func (h *ParticipationHandler) setSignature(w http.ResponseWriter, r *http.Request, signed bool) {
	id, ok := positiveInt32(chi.URLParam(r, "id"))
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	res, err := h.store.SetSignature(r.Context(), id, claims.UserID, signed)
	switch {
	case errors.Is(err, store.ErrNotFound):
		httputil.WriteError(w, http.StatusNotFound, "petition not found")
	case errors.Is(err, store.ErrPetitionClosed):
		httputil.WriteErrorCode(w, http.StatusConflict, httputil.CodePetitionClosed, "this petition is closed for signatures")
	case writePetitionQuota(w, err):
	case err != nil:
		httputil.WriteError(w, http.StatusInternalServerError, "could not update your signature")
	default:
		httputil.WriteJSON(w, http.StatusOK, res)
	}
}

// PetitionContext serves the computed information page under a petition: who
// decides, official records about its topic in its place, related petitions
// and public reports. Visibility is GetPetition's (404 for a hidden petition
// except for its author or an admin; 404 for a merged one).
func (h *ParticipationHandler) PetitionContext(w http.ResponseWriter, r *http.Request) {
	id, ok := positiveInt32(chi.URLParam(r, "id"))
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	claims, signedIn := auth.ClaimsFromContext(r.Context())
	c, err := h.store.PetitionContext(r.Context(), id, viewerID(r), signedIn && hasRole(claims.Roles, "admin"))
	if errors.Is(err, store.ErrNotFound) {
		httputil.WriteError(w, http.StatusNotFound, "petition not found")
		return
	}
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the petition's information")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, c)
}
