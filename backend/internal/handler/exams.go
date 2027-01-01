package handler

import (
	"log"
	"net/http"

	"nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/examdata"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/store"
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
	}{now[:10], examdata.Checked, examdata.Kinds(), examdata.Questions(), examRows(b, open, ahead)})
}

// newerNotice is the last notice of an exam that came out after the one its
// rules were read from; nil when the rules are the latest.
func newerNotice(b *store.JobBoard, e *examdata.Exam) *store.JobRow {
	if b == nil || e.NoticeDay == "" {
		return nil
	}
	var last *store.JobRow
	for i := range b.Notices {
		n := &b.Notices[i]
		if !n.Planned && n.Posted > e.NoticeDay && e.Matches(n.Title) && (last == nil || n.Posted > last.Posted) {
			last = n
		}
	}
	return last
}

func examRows(b *store.JobBoard, open, ahead []jobRow) []examRow {
	out := make([]examRow, 0, len(examdata.Exams()))
	for _, e := range examdata.Exams() {
		if n := newerNotice(b, &e); n != nil {
			e.Unclear = &benefitdata.Text{
				En: "A newer notice, No. " + n.Number + ", is out. We have not read its rules yet, so check it before you apply.",
				Ta: "புதிய அறிவிப்பு எண் " + n.Number + " வெளியாகியுள்ளது. அதன் விதிகளை நாங்கள் இன்னும் படிக்கவில்லை; விண்ணப்பிக்கும் முன் சரிபாருங்கள்.",
			}
		}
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
