package handler

import (
	"log"
	"net/http"

	"nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/examdata"
	"nammatn/backend/internal/httputil"
)

// examRow is an exam with its notices on the jobs page: those one can apply
// for now, and the coming ones.
type examRow struct {
	examdata.Exam
	Open  []jobRow `json:"open"`
	Ahead []jobRow `json:"ahead"`
}

// Exams serves the questions and the recruitment exams of /exams. The browser
// does the matching: a person's answers are never sent here.
func (h *JobHandler) Exams(w http.ResponseWriter, r *http.Request) {
	b, err := h.jobs.Board(r.Context())
	if err != nil {
		log.Printf("exams: %v", err) // the rules are still worth showing
	}
	now := istNow()
	var open, ahead []jobRow
	if b != nil {
		open, ahead = jobsOpen(b, now), jobsAhead(b, now)
	}
	httputil.WriteJSON(w, http.StatusOK, struct {
		Today     string                 `json:"today"`
		Checked   string                 `json:"checked"`
		Kinds     []benefitdata.Kind     `json:"kinds"`
		Questions []benefitdata.Question `json:"questions"`
		Exams     []examRow              `json:"exams"`
	}{now[:10], examdata.Checked, examdata.Kinds(), examdata.Questions(), examRows(open, ahead)})
}

func examRows(open, ahead []jobRow) []examRow {
	out := make([]examRow, 0, len(examdata.Exams()))
	for _, e := range examdata.Exams() {
		of := func(rows []jobRow) []jobRow {
			own := []jobRow{}
			for _, j := range rows {
				if e.Matches(j.Title) {
					own = append(own, j)
				}
			}
			return own
		}
		out = append(out, examRow{Exam: e, Open: of(open), Ahead: of(ahead)})
	}
	return out
}
