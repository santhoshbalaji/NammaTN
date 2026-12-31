package handler

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
)

// duplicateIssueResponse is the 404 for a report that repeats another one: it
// names the original, so an old link can lead there.
type duplicateIssueResponse struct {
	Error         string `json:"error"`
	Code          string `json:"code"`
	DuplicateOfID int    `json:"duplicateOfId"`
}

func issueReviewWrite(w http.ResponseWriter, r *http.Request, body any) (id int, claims *auth.Claims, ok bool) {
	claims, ok = auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required")
		return 0, nil, false
	}
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id <= 0 || int64(id) > 1<<31-1 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid issue id")
		return 0, nil, false
	}
	dec := json.NewDecoder(r.Body)
	// A misspelt field must not look like a correction that worked.
	dec.DisallowUnknownFields()
	if err := dec.Decode(body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return 0, nil, false
	}
	return id, claims, true
}

func (h *IssueHandler) finishIssueReview(w http.ResponseWriter, r *http.Request, id int, claims *auth.Claims, err error) {
	var review store.IssueReviewError
	switch {
	case errors.As(err, &review):
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, review.Error())
		return
	case err != nil:
		h.writeVoteError(w, err)
		return
	}
	detail, err := h.issues.Get(r.Context(), id, claims.UserID)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not load issue")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, detail)
}

// AdminCorrect corrects a report's category, place or department, and rebuilds a
// title the app made up. The reporter's own words are never changed.
func (h *IssueHandler) AdminCorrect(w http.ResponseWriter, r *http.Request) {
	var body store.IssueCorrection
	id, claims, ok := issueReviewWrite(w, r, &body)
	if !ok {
		return
	}
	if body.AcID != nil && (*body.AcID <= 0 || int64(*body.AcID) > 1<<31-1) {
		httputil.WriteError(w, http.StatusBadRequest, "invalid acId")
		return
	}
	_, err := h.issues.CorrectIssue(r.Context(), id, body, claims.UserID)
	h.finishIssueReview(w, r, id, claims, err)
}

// AdminSetDuplicate links a report to the one it repeats; duplicateOfId 0 undoes it.
func (h *IssueHandler) AdminSetDuplicate(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DuplicateOfID *int `json:"duplicateOfId"`
	}
	id, claims, ok := issueReviewWrite(w, r, &body)
	if !ok {
		return
	}
	if body.DuplicateOfID == nil || *body.DuplicateOfID < 0 || int64(*body.DuplicateOfID) > 1<<31-1 {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "duplicateOfId is required (0 undoes the link)")
		return
	}
	var err error
	if *body.DuplicateOfID == 0 {
		_, err = h.issues.UndoIssueDuplicate(r.Context(), id, claims.UserID)
	} else {
		err = h.issues.MarkIssueDuplicate(r.Context(), id, *body.DuplicateOfID, claims.UserID)
	}
	h.finishIssueReview(w, r, id, claims, err)
}

// AdminSetNeedsDetails marks a report that does not say enough, or clears the mark.
func (h *IssueHandler) AdminSetNeedsDetails(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Needed *bool `json:"needed"`
		Hide   bool  `json:"hide"`
	}
	id, claims, ok := issueReviewWrite(w, r, &body)
	if !ok {
		return
	}
	if body.Needed == nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "needed is required")
		return
	}
	err := h.issues.SetNeedsDetails(r.Context(), id, *body.Needed, body.Hide, claims.UserID)
	h.finishIssueReview(w, r, id, claims, err)
}

// AdminSetPhotoHidden takes a report's photo out of public view, or puts it back.
func (h *IssueHandler) AdminSetPhotoHidden(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Hidden *bool `json:"hidden"`
	}
	id, claims, ok := issueReviewWrite(w, r, &body)
	if !ok {
		return
	}
	if body.Hidden == nil {
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, "hidden is required")
		return
	}
	err := h.issues.SetIssuePhotoHidden(r.Context(), id, *body.Hidden, claims.UserID)
	h.finishIssueReview(w, r, id, claims, err)
}
