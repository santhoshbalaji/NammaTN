package handler

import (
	"net/http"

	"nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/httputil"
)

// Benefits serves the questions and the schemes of the benefits finder. The
// browser does the matching: a person's answers are never sent here.
func Benefits(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Cache-Control", "public, max-age=600")
	httputil.WriteJSON(w, http.StatusOK, struct {
		Checked   string                 `json:"checked"`
		Kinds     []benefitdata.Kind     `json:"kinds"`
		Questions []benefitdata.Question `json:"questions"`
		Schemes   []benefitdata.Scheme   `json:"schemes"`
	}{benefitdata.Checked, benefitdata.Kinds(), benefitdata.Questions(), benefitdata.Schemes()})
}
