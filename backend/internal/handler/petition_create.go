package handler

import (
	"encoding/json"
	"errors"
	"math"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/petitioncheck"
	"nammatn/backend/internal/store"
)

// petitionDraft is the body of the check and create requests.
type petitionDraft struct {
	Title          string `json:"title"`
	Body           string `json:"body"`
	Statewide      bool   `json:"statewide"`
	DistrictID     *int   `json:"districtId"`
	Area           string `json:"area"`
	DepartmentSlug string `json:"departmentSlug"` // create only

	district int // DistrictID, or 0
}

type petitionCheckResponse struct {
	Problems []petitioncheck.Problem `json:"problems"`
	Warnings []string                `json:"warnings"`
	Similar  []store.SimilarPetition `json:"similar"`
}

type petitionQualityError struct {
	httputil.ErrorResponse
	Problems []petitioncheck.Problem `json:"problems"`
}

func (d petitionDraft) checkInput() petitioncheck.Input {
	return petitioncheck.Input{
		Title: d.Title, Body: d.Body, Area: d.Area,
		Statewide: d.Statewide, DistrictID: d.district,
		HasContact: func(s string) bool { return store.MaskContactDetails(s) != s },
	}
}

// readPetitionDraft decodes, tidies and validates a draft. It writes the error
// itself.
func (h *ParticipationHandler) readPetitionDraft(w http.ResponseWriter, r *http.Request, withDepartment bool) (petitionDraft, bool) {
	var d petitionDraft
	if err := json.NewDecoder(r.Body).Decode(&d); err != nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return d, false
	}
	return d, h.tidyPetitionDraft(w, r, &d, withDepartment)
}

// tidyPetitionDraft cleans a decoded draft and checks that the district and the
// department it names exist. It writes the error itself.
func (h *ParticipationHandler) tidyPetitionDraft(w http.ResponseWriter, r *http.Request, d *petitionDraft, withDepartment bool) bool {
	// Postgres text cannot hold a NUL.
	clean := func(s string) string { return strings.TrimSpace(strings.ReplaceAll(s, "\x00", "")) }
	d.Title = strings.Join(strings.Fields(clean(d.Title)), " ")
	d.Body, d.Area = clean(d.Body), clean(d.Area)
	d.DepartmentSlug = clean(d.DepartmentSlug)
	if !withDepartment {
		d.DepartmentSlug = ""
	}
	if utf8.RuneCountInString(d.Area) > 80 {
		httputil.WriteError(w, http.StatusBadRequest, "area must be at most 80 characters")
		return false
	}
	if d.DistrictID != nil {
		if *d.DistrictID <= 0 || *d.DistrictID > math.MaxInt32 {
			httputil.WriteError(w, http.StatusBadRequest, "unknown district")
			return false
		}
		d.district = *d.DistrictID
	}
	departmentOK, districtOK, err := h.store.PetitionRefs(r.Context(), d.DepartmentSlug, d.district)
	switch {
	case err != nil:
		httputil.WriteError(w, http.StatusInternalServerError, "could not check the petition")
	case !departmentOK:
		httputil.WriteError(w, http.StatusBadRequest, "unknown department")
	case !districtOK:
		httputil.WriteError(w, http.StatusBadRequest, "unknown district")
	default:
		return true
	}
	return false
}

// petitionProblems is the rules plus the duplicate lookup, which needs a title
// of a sensible length and a single place.
func (h *ParticipationHandler) petitionProblems(r *http.Request, d petitionDraft) ([]petitioncheck.Problem, error) {
	problems := petitioncheck.Check(d.checkInput())
	if utf8.RuneCountInString(d.Title) > petitioncheck.MaxTitleRunes || d.Statewide == (d.district > 0) {
		return problems, nil
	}
	id, err := h.store.FindDuplicatePetition(r.Context(), d.Title, d.Statewide, d.district, d.Area)
	if err != nil {
		return nil, err
	}
	if id != 0 {
		problems = append(problems, duplicateProblem(id))
	}
	return problems, nil
}

// petitionQuotaError is the 429 body for an account over its quota.
type petitionQuotaError struct {
	httputil.ErrorResponse
	RetryAfterSeconds int `json:"retryAfterSeconds"`
}

// writePetitionQuota answers 429 petition_quota with Retry-After when err is a
// quota error, and reports whether it was one.
func writePetitionQuota(w http.ResponseWriter, err error) bool {
	var quota *store.PetitionQuotaError
	if !errors.As(err, &quota) {
		return false
	}
	secs := max(int(math.Ceil(quota.RetryAfter.Seconds())), 1)
	msg := "you have started as many petitions as you can for now, please try again later"
	if quota.Action == "sign" {
		msg = "you have signed as many petitions as you can for now, please try again later"
	}
	w.Header().Set("Retry-After", strconv.Itoa(secs))
	httputil.WriteJSON(w, http.StatusTooManyRequests, petitionQuotaError{
		ErrorResponse:     httputil.ErrorResponse{Error: msg, Code: httputil.CodePetitionQuota},
		RetryAfterSeconds: secs,
	})
	return true
}

func duplicateProblem(id int) petitioncheck.Problem {
	return petitioncheck.Problem{Code: petitioncheck.Duplicate, Field: "title", PetitionID: id}
}

func writePetitionProblems(w http.ResponseWriter, problems []petitioncheck.Problem) {
	httputil.WriteJSON(w, http.StatusUnprocessableEntity, petitionQualityError{
		ErrorResponse: httputil.ErrorResponse{Error: petitioncheck.Message(problems[0]), Code: httputil.CodePetitionQuality},
		Problems:      problems,
	})
}

// CheckPetition reports what is wrong with a draft and what it resembles. It
// saves nothing.
func (h *ParticipationHandler) CheckPetition(w http.ResponseWriter, r *http.Request) {
	d, ok := h.readPetitionDraft(w, r, false)
	if !ok {
		return
	}
	problems, err := h.petitionProblems(r, d)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not check the petition")
		return
	}
	out := petitionCheckResponse{Problems: problems, Warnings: petitioncheck.Warnings(d.checkInput()), Similar: []store.SimilarPetition{}}
	if d.Title != "" && utf8.RuneCountInString(d.Title) <= petitioncheck.MaxTitleRunes {
		out.Similar, err = h.store.SimilarPetitions(r.Context(), d.Title, d.Statewide, d.district)
		if err != nil {
			httputil.WriteError(w, http.StatusInternalServerError, "could not check the petition")
			return
		}
	}
	if len(out.Similar) > 0 {
		out.Warnings = append([]string{petitioncheck.Similar}, out.Warnings...)
	}
	httputil.WriteJSON(w, http.StatusOK, out)
}

// savePetition is the one way a petition is started, shared by POST /petitions
// and the older POST /proposals: a repeat of the author's own title within 10
// minutes, then the account's quota, then the hard checks, then the insert with
// the author's signature (which counts the quota again under a lock). status is
// 201, or 200 for a repeat. It writes the error, the 422 or the 429 itself and
// reports false.
func (h *ParticipationHandler) savePetition(w http.ResponseWriter, r *http.Request, authorID, categorySlug string, d petitionDraft) (id, status int, ok bool) {
	fail := func() { httputil.WriteError(w, http.StatusInternalServerError, "could not create the petition") }

	// A repeat comes first: its own first copy would otherwise be a duplicate.
	id, err := h.store.RecentOwnPetition(r.Context(), authorID, d.Title)
	if err != nil {
		fail()
		return 0, 0, false
	}
	if id != 0 {
		return id, http.StatusOK, true
	}
	// Told before the draft checks, so nobody fixes a draft they cannot post.
	if err := h.store.CheckCreateQuota(r.Context(), authorID); err != nil {
		if !writePetitionQuota(w, err) {
			fail()
		}
		return 0, 0, false
	}
	problems, err := h.petitionProblems(r, d)
	if err != nil {
		fail()
		return 0, 0, false
	}
	if len(problems) > 0 {
		writePetitionProblems(w, problems)
		return 0, 0, false
	}
	id, created, err := h.store.CreatePetition(r.Context(), store.CreatePetitionInput{
		Title: d.Title, Body: d.Body, Area: d.Area, CategorySlug: categorySlug, DepartmentSlug: d.DepartmentSlug,
		Statewide: d.Statewide, DistrictID: d.district, AuthorID: authorID,
	})
	var duplicate *store.DuplicatePetitionError
	switch {
	case errors.As(err, &duplicate):
		writePetitionProblems(w, []petitioncheck.Problem{duplicateProblem(duplicate.ID)})
	case writePetitionQuota(w, err):
	case err != nil:
		fail()
	case created:
		return id, http.StatusCreated, true
	default:
		return id, http.StatusOK, true
	}
	return 0, 0, false
}

// CreatePetition starts a petition and signs it for its author. Sending the
// same title again within 10 minutes returns the first one with 200.
func (h *ParticipationHandler) CreatePetition(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "sign in required")
		return
	}
	d, ok := h.readPetitionDraft(w, r, true)
	if !ok {
		return
	}
	id, status, ok := h.savePetition(w, r, claims.UserID, "", d)
	if !ok {
		return
	}
	p, err := h.store.GetPetition(r.Context(), id, claims.UserID, false)
	if err != nil {
		httputil.WriteError(w, http.StatusInternalServerError, "could not create the petition")
		return
	}
	httputil.WriteJSON(w, status, p)
}
