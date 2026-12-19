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

// RepresentativeHandler serves the elected-representative (MLA/MP) workspace and
// the admin assignment management. Representatives comment only — they never
// change issue status.
type RepresentativeHandler struct {
	reps   *store.RepresentativeStore
	issues *store.IssueStore
}

func NewRepresentativeHandler(reps *store.RepresentativeStore, issues *store.IssueStore) *RepresentativeHandler {
	return &RepresentativeHandler{reps: reps, issues: issues}
}

type assignRepRequest struct {
	UserID       string `json:"userId"`
	Kind         string `json:"kind"` // mla | mp
	ACID         int    `json:"acId"`
	PCID         int    `json:"pcId"`
	DisplayLabel string `json:"displayLabel"`
}

// Assign makes a user an MLA (of an AC) or MP (of a PC).
func (h *RepresentativeHandler) Assign(w http.ResponseWriter, r *http.Request) {
	actor, _ := auth.ClaimsFromContext(r.Context())
	var req assignRepRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.UserID = strings.TrimSpace(req.UserID)
	req.Kind = strings.TrimSpace(req.Kind)
	if req.UserID == "" {
		httputil.WriteError(w, http.StatusBadRequest, "userId is required")
		return
	}
	in := store.AssignRepInput{
		UserID: req.UserID, Kind: req.Kind, ACID: req.ACID, PCID: req.PCID,
		DisplayLabel: strings.TrimSpace(req.DisplayLabel),
	}
	if actor != nil {
		in.CreatedBy = actor.UserID
	}
	a, err := h.reps.Assign(r.Context(), in)
	if err != nil {
		switch {
		case errors.Is(err, store.ErrAssignmentExists):
			httputil.WriteError(w, http.StatusConflict, "this user already represents that constituency")
		default:
			httputil.WriteError(w, http.StatusBadRequest, err.Error())
		}
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, a)
}

func (h *RepresentativeHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	items, err := h.reps.ListAll(r.Context())
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load representatives")
		return
	}
	if items == nil {
		items = []store.RepAssignment{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *RepresentativeHandler) Revoke(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(chi.URLParam(r, "assignmentId"))
	if err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid assignment id")
		return
	}
	if err := h.reps.Revoke(r.Context(), id); err != nil {
		if errors.Is(err, store.ErrNotFound) {
			httputil.WriteError(w, http.StatusNotFound, "assignment not found")
			return
		}
		httputil.WriteError(w, http.StatusInternalServerError, "could not revoke assignment")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"revoked": true, "id": id})
}

// Me returns the signed-in representative's own assignment(s).
func (h *RepresentativeHandler) Me(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	items, err := h.reps.ListForUser(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your assignments")
		return
	}
	if items == nil {
		items = []store.RepAssignment{}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"assignments": items})
}

// Queue returns the issues in the representative's constituency.
func (h *RepresentativeHandler) Queue(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	q := r.URL.Query()
	f := store.IssueFilter{
		Status:       strings.TrimSpace(q.Get("status")),
		CategorySlug: strings.TrimSpace(q.Get("category")),
		Sort:         strings.TrimSpace(q.Get("sort")),
		VerifiedOnly: boolQueryParam(q.Get("verified")),
		Unanswered:   boolQueryParam(q.Get("unanswered")),
	}
	if id, err := strconv.Atoi(strings.TrimSpace(q.Get("wardId"))); err == nil && id > 0 {
		f.WardID = id
	}
	f.Limit, f.Offset = paginationParams(r)
	items, err := h.issues.RepresentativeQueue(r.Context(), claims.UserID, f)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load your queue")
		return
	}
	if items == nil {
		items = []store.Issue{}
	}
	httputil.WriteJSON(w, http.StatusOK, items)
}

func (h *RepresentativeHandler) Summary(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	summary, err := h.issues.RepresentativeSummary(r.Context(), claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load summary")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, summary)
}

// boolQueryParam interprets the usual truthy query spellings ("1", "true").
func boolQueryParam(v string) bool {
	v = strings.TrimSpace(strings.ToLower(v))
	return v == "1" || v == "true"
}

type repReplyRequest struct {
	Body     string `json:"body"`
	PhotoURL string `json:"photoUrl"`
}

// Reply posts an MLA/MP badged reply to an issue in the representative's scope.
func (h *RepresentativeHandler) Reply(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	id, ok := issueIDParam(r)
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return
	}
	assignment, allowed, err := h.reps.CanActOnIssue(r.Context(), claims.UserID, id)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not verify your scope")
		return
	}
	if !allowed {
		httputil.WriteError(w, http.StatusForbidden, "this issue is not in your constituency")
		return
	}
	var req repReplyRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	req.Body = strings.TrimSpace(req.Body)
	if req.Body == "" {
		httputil.WriteError(w, http.StatusBadRequest, "reply body is required")
		return
	}
	if len(req.Body) > 5000 {
		httputil.WriteError(w, http.StatusBadRequest, "reply must be 5000 characters or fewer")
		return
	}
	req.PhotoURL = strings.TrimSpace(req.PhotoURL)
	if req.PhotoURL != "" && !strings.HasPrefix(req.PhotoURL, "http://") && !strings.HasPrefix(req.PhotoURL, "https://") {
		httputil.WriteError(w, http.StatusBadRequest, "photo URL must be an http(s) link")
		return
	}
	update, err := h.issues.AddRepresentativeReply(r.Context(), id, claims.UserID, req.Body, req.PhotoURL,
		assignment.Kind, assignment.DisplayLabel)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not post reply")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, update)
}
