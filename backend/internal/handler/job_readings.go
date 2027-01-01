package handler

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/jobdata"
	"nammatn/backend/internal/qualdata"
	"nammatn/backend/internal/store"
)

// jobCode is a qualification a reading may name.
type jobCode struct {
	Code string           `json:"code"`
	Name benefitdata.Text `json:"name"`
	UG   bool             `json:"ug,omitempty"`
	PG   bool             `json:"pg,omitempty"`
}

// AdminToRead lists the open notices nobody has read yet, or since they
// changed, and the codes a reading may use. ?all=1 adds those already read.
func (h *JobHandler) AdminToRead(w http.ResponseWriter, r *http.Request) {
	rows, err := h.jobs.ToRead(r.Context(), istNow(), r.URL.Query().Get("all") == "1")
	if err != nil {
		log.Printf("jobs to read: %v", err)
		httputil.WriteError(w, http.StatusInternalServerError, "could not load the notices")
		return
	}
	var subjects, courses []jobCode
	for _, s := range qualdata.Subjects() {
		subjects = append(subjects, jobCode{Code: s.Code, Name: s.Name, UG: s.UG, PG: s.PG})
	}
	for _, c := range qualdata.Courses() {
		courses = append(courses, jobCode{Code: c.Code, Name: c.Name})
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"notices": rows, "levels": qualdata.Levels[1:], "subjects": subjects, "courses": courses, "applyWays": jobdata.ApplyWays,
	})
}

// AdminSaveReading keeps what a notice says about its posts.
func (h *JobHandler) AdminSaveReading(w http.ResponseWriter, r *http.Request) {
	claims, ok := auth.ClaimsFromContext(r.Context())
	if !ok {
		httputil.WriteError(w, http.StatusUnauthorized, "authentication required")
		return
	}
	var body struct {
		Key     string           `json:"key"`
		Reading *jobdata.Reading `json:"reading"`
	}
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20))
	dec.DisallowUnknownFields() // a misspelt rule must not be lost silently
	if err := dec.Decode(&body); err != nil || body.Reading == nil {
		httputil.WriteError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	err := h.jobs.SaveReading(r.Context(), chi.URLParam(r, "id"), body.Key, body.Reading, claims.UserID)
	var wrong *store.JobReadingError
	switch {
	case errors.As(err, &wrong):
		httputil.WriteErrorCode(w, http.StatusBadRequest, httputil.CodeValidation, wrong.Error())
	case errors.Is(err, store.ErrJobNotFound):
		httputil.WriteError(w, http.StatusNotFound, err.Error())
	case errors.Is(err, store.ErrJobChanged):
		httputil.WriteError(w, http.StatusConflict, err.Error())
	case err != nil:
		log.Printf("save job reading: %v", err)
		httputil.WriteError(w, http.StatusInternalServerError, "could not save the reading")
	default:
		w.WriteHeader(http.StatusNoContent)
	}
}
