package handler

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/petitioncheck"
	"nammatn/backend/internal/store"
)

func writePetitionError(w http.ResponseWriter, err error, fallback string) {
	var input store.PetitionInputError
	var duplicate *store.DuplicatePetitionError
	switch {
	case errors.As(err, &duplicate):
		// Publishing a held post that a published petition now repeats: merge
		// it into that one instead.
		problems := []petitioncheck.Problem{duplicateProblem(duplicate.ID)}
		httputil.WriteJSON(w, http.StatusConflict, petitionQualityError{
			ErrorResponse: httputil.ErrorResponse{Error: petitioncheck.Message(problems[0]), Code: httputil.CodePetitionQuality},
			Problems:      problems,
		})
	case errors.As(err, &input):
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, input.Error())
	case errors.Is(err, store.ErrNotFound):
		httputil.WriteError(w, http.StatusNotFound, "petition not found")
	case errors.Is(err, store.ErrPetitionMerged), errors.Is(err, store.ErrPetitionNotPublic),
		errors.Is(err, store.ErrPetitionTargetMerged), errors.Is(err, store.ErrPetitionChanged):
		httputil.WriteError(w, http.StatusConflict, err.Error())
	default:
		slog.Error("petitions: "+fallback, "err", err)
		httputil.WriteError(w, http.StatusInternalServerError, fallback)
	}
}

// petitionWrite reads the id, the signed-in actor and the JSON body of a
// moderation or reply request, answering the request itself when any is bad.
func petitionWrite(w http.ResponseWriter, r *http.Request, body any) (int, *auth.Claims, bool) {
	id, ok := positiveInt32(chi.URLParam(r, "id"))
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return 0, nil, false
	}
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return 0, nil, false
	}
	dec := json.NewDecoder(r.Body)
	// A field this route does not take (a title, say) is a mistake worth saying.
	dec.DisallowUnknownFields()
	if err := dec.Decode(body); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return 0, nil, false
	}
	return id, claims, true
}

// writePetition answers a successful write with the petition as it now stands.
func (h *ParticipationHandler) writePetition(w http.ResponseWriter, r *http.Request, id int, claims *auth.Claims) {
	p, err := h.store.GetPetition(r.Context(), id, claims.UserID, hasRole(claims.Roles, "admin"))
	if err != nil {
		writePetitionError(w, err, "could not load petition")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, p)
}

// AdminSetPetitionVisibility hides a petition or makes it public (again). A
// post held for review is published only if no published petition has its
// title in its place (409 otherwise); "review" is never a reason to choose.
func (h *ParticipationHandler) AdminSetPetitionVisibility(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Visibility string `json:"visibility"`
		Reason     string `json:"reason"`
	}
	id, claims, ok := petitionWrite(w, r, &body)
	if !ok {
		return
	}
	if err := h.store.SetPetitionVisibility(r.Context(), id, body.Visibility, body.Reason, claims.UserID); err != nil {
		writePetitionError(w, err, "could not change visibility")
		return
	}
	h.writePetition(w, r, id, claims)
}

// AdminMergePetition folds the petition into another and returns that one.
func (h *ParticipationHandler) AdminMergePetition(w http.ResponseWriter, r *http.Request) {
	var body struct {
		IntoID int `json:"intoId"`
	}
	id, claims, ok := petitionWrite(w, r, &body)
	if !ok {
		return
	}
	if body.IntoID <= 0 || int64(body.IntoID) > 1<<31-1 {
		httputil.WriteError(w, http.StatusBadRequest, "intoId is required")
		return
	}
	if err := h.store.MergePetitions(r.Context(), id, body.IntoID, claims.UserID); err != nil {
		writePetitionError(w, err, "could not merge")
		return
	}
	h.writePetition(w, r, body.IntoID, claims)
}

// PetitionTopics lists the fixed petition topics with their names in English
// and Tamil (public).
func (h *ParticipationHandler) PetitionTopics(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=3600")
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": store.PetitionTopics()})
}

// AdminUpdatePetition corrects a petition's department, place (one district,
// statewide, or several districts) and topic. A scope change that changes the
// milestone ladder recomputes the level reached.
func (h *ParticipationHandler) AdminUpdatePetition(w http.ResponseWriter, r *http.Request) {
	var body store.PetitionPlaceUpdate
	id, claims, ok := petitionWrite(w, r, &body)
	if !ok {
		return
	}
	if body.DistrictID != nil && int64(*body.DistrictID) > 1<<31-1 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid districtId")
		return
	}
	if err := h.store.UpdatePetitionPlace(r.Context(), id, body, claims.UserID); err != nil {
		writePetitionError(w, err, "could not update petition")
		return
	}
	h.writePetition(w, r, id, claims)
}

// ReplyPetition records a reply from the petition's department, or an admin's
// record of one given elsewhere.
func (h *ParticipationHandler) ReplyPetition(w http.ResponseWriter, r *http.Request) {
	var body store.PetitionReply
	id, claims, ok := petitionWrite(w, r, &body)
	if !ok {
		return
	}
	admin := hasRole(claims.Roles, "admin")
	if !admin {
		p, err := h.store.GetPetition(r.Context(), id, claims.UserID, false)
		if err != nil {
			writePetitionError(w, err, "could not load petition")
			return
		}
		can, err := h.officials.CanManageDepartment(r.Context(), claims.UserID, p.DepartmentSlug)
		if err != nil {
			writePetitionError(w, err, "could not check your department")
			return
		}
		if !can {
			httputil.WriteError(w, http.StatusForbidden, "you are not assigned to this petition's department")
			return
		}
	}
	if err := h.store.ReplyPetition(r.Context(), id, claims.UserID, admin, body); err != nil {
		writePetitionError(w, err, "could not record the reply")
		return
	}
	h.writePetition(w, r, id, claims)
}

// AdminMovePetitionToReport turns a petition about a problem at one place into
// a report under its author's account, hides the petition with a link to it and
// tells the author. A retry returns the same report.
func (h *ParticipationHandler) AdminMovePetitionToReport(w http.ResponseWriter, r *http.Request) {
	if h.issues == nil {
		httputil.WriteError(w, http.StatusServiceUnavailable, "moving to a report is not available")
		return
	}
	var body store.PetitionMoveInput
	id, claims, ok := petitionWrite(w, r, &body)
	if !ok {
		return
	}
	if body.DistrictID != nil && int64(*body.DistrictID) > 1<<31-1 {
		httputil.WriteError(w, http.StatusBadRequest, "invalid districtId")
		return
	}
	src, err := h.store.PetitionMoveSource(r.Context(), id)
	if err != nil {
		writePetitionError(w, err, "could not load petition")
		return
	}
	in, err := store.PetitionMoveIssue(src, body)
	if err != nil {
		writePetitionError(w, err, "could not move petition")
		return
	}
	issueID, err := h.issues.Create(r.Context(), in)
	if err != nil {
		if msg, bad := createErrorMessage(err); bad {
			httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, msg)
			return
		}
		writePetitionError(w, err, "could not create the report")
		return
	}
	if err := h.store.FinishPetitionMove(r.Context(), id, issueID, claims.UserID); err != nil {
		writePetitionError(w, err, "could not move petition")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]int{"petitionId": id, "issueId": issueID})
}

// AdminPetitionLinks lists a petition's official links in every status, each
// with the record it points to (or why it cannot be shown).
func (h *ParticipationHandler) AdminPetitionLinks(w http.ResponseWriter, r *http.Request) {
	id, ok := positiveInt32(chi.URLParam(r, "id"))
	if !ok {
		httputil.WriteError(w, http.StatusBadRequest, "invalid id")
		return
	}
	links, err := h.store.PetitionLinks(r.Context(), id)
	if err != nil {
		writePetitionError(w, err, "could not load links")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{"items": links})
}

// AdminAddPetitionLink adds an official link: approved at once when an admin
// adds it (origin admin), proposed when the daily review does (origin review).
func (h *ParticipationHandler) AdminAddPetitionLink(w http.ResponseWriter, r *http.Request) {
	var body store.PetitionLinkInput
	id, claims, ok := petitionWrite(w, r, &body)
	if !ok {
		return
	}
	link, err := h.store.AddPetitionLink(r.Context(), id, body, claims.UserID)
	if errors.Is(err, store.ErrPetitionLinkExists) {
		httputil.WriteError(w, http.StatusConflict, err.Error())
		return
	}
	if err != nil {
		writePetitionError(w, err, "could not add the link")
		return
	}
	httputil.WriteJSON(w, http.StatusCreated, link)
}

// AdminReviewPetitionLink approves or rejects an official link.
func (h *ParticipationHandler) AdminReviewPetitionLink(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Status string `json:"status"`
	}
	id, claims, ok := petitionWrite(w, r, &body)
	if !ok {
		return
	}
	link, err := h.store.ReviewPetitionLink(r.Context(), int64(id), body.Status, claims.UserID)
	if errors.Is(err, store.ErrNotFound) {
		httputil.WriteError(w, http.StatusNotFound, "link not found")
		return
	}
	if err != nil {
		writePetitionError(w, err, "could not review the link")
		return
	}
	httputil.WriteJSON(w, http.StatusOK, link)
}
