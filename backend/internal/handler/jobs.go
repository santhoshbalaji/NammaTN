package handler

import (
	"cmp"
	"log"
	"net/http"
	"slices"
	"time"

	"nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/examdata"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/jobdata"
	"nammatn/backend/internal/qualdata"
	"nammatn/backend/internal/store"
)

// JobHandler serves the government jobs open now and the exams ahead.
type JobHandler struct{ jobs *store.JobStore }

func NewJobHandler(jobs *store.JobStore) *JobHandler { return &JobHandler{jobs: jobs} }

type jobRow struct {
	ID           string         `json:"id"`
	Source       string         `json:"source"`
	Office       jobdata.Text   `json:"office"`
	Group        string         `json:"group"`
	Title        string         `json:"title"` // the office's own words
	TitleTa      string         `json:"titleLocal,omitempty"`
	Posts        []jobdata.Text `json:"posts"`
	Number       string         `json:"number,omitempty"`
	District     *jobdata.Text  `json:"district,omitempty"`
	DistrictSlug string         `json:"districtSlug,omitempty"`
	Posted       string         `json:"posted,omitempty"`
	LastDate     string         `json:"lastDate,omitempty"`
	LastTime     string         `json:"lastTime,omitempty"`
	Exam         string         `json:"exam,omitempty"`
	Contract     bool           `json:"contract,omitempty"`
	URL          string         `json:"url"`
	URLTa        string         `json:"urlLocal,omitempty"`
	FormURL      string         `json:"formUrl,omitempty"`
	New          bool           `json:"new,omitempty"`
	Planned      bool           `json:"planned,omitempty"`
	Read         *jobRead       `json:"read,omitempty"` // missing: nobody has read the notice yet
}

// jobRead is what the notice says about who can apply.
type jobRead struct {
	Posts []jobPost     `json:"posts"` // none: the notice could not be read
	Apply []string      `json:"apply,omitempty"`
	Note  *jobdata.Text `json:"note,omitempty"`
}

type jobPost struct {
	jobdata.Post
	Age *examdata.Age `json:"age,omitempty"` // with its words
}

func jobReadOf(r *jobdata.Reading) *jobRead {
	if r == nil {
		return nil
	}
	out := &jobRead{Apply: r.Apply, Note: r.Note, Posts: make([]jobPost, len(r.Posts))}
	for i, p := range r.Posts {
		out.Posts[i] = jobPost{Post: p, Age: p.Age.Rule()}
	}
	return out
}

// jobQuestions are what the jobs page asks. Age, studies, gender and community
// are those of the exams, so an answer given there counts here.
func jobQuestions() []benefitdata.Question {
	qs := examdata.Questions()
	i := slices.IndexFunc(qs, func(q benefitdata.Question) bool { return q.Key == "gender" })
	return slices.Insert(qs, i, qualdata.Years())
}

func jobRowOf(n *store.JobRow, today string) jobRow {
	r := jobRow{
		ID: n.ID, Source: n.Source, Group: n.Group, Title: n.Title, TitleTa: n.TitleTa, Posts: n.Posts, Number: n.Number,
		Posted: n.Posted, LastDate: n.LastDate, LastTime: n.LastTime, Exam: n.Exam, Contract: n.Contract,
		URL: n.URL, URLTa: n.URLTa, FormURL: n.FormURL, Planned: n.Planned, Read: jobReadOf(n.Reading),
	}
	if r.Posts == nil {
		r.Posts = []jobdata.Text{}
	}
	if s := jobdata.SourceByKey(n.Source); s != nil {
		r.Office = s.Name
		if s.District != "" {
			d := jobdata.Text(damDistrict[s.District])
			r.District, r.DistrictSlug = &d, s.District
		}
	}
	if t, err := time.Parse(time.DateOnly, today); err == nil && n.Posted != "" && !n.Planned {
		r.New = n.Posted >= t.AddDate(0, 0, -3).Format(time.DateOnly)
	}
	return r
}

// jobsOpen lists the jobs one can apply for at now, the soonest last day first.
func jobsOpen(b *store.JobBoard, now string) []jobRow {
	out := []jobRow{}
	for i := range b.Notices {
		if n := &b.Notices[i]; n.Open(now) {
			out = append(out, jobRowOf(n, now[:10]))
		}
	}
	const never = "9999"
	slices.SortStableFunc(out, func(a, b jobRow) int {
		return cmp.Or(cmp.Compare(cmp.Or(a.LastDate, never), cmp.Or(b.LastDate, never)), cmp.Compare(b.Posted, a.Posted), cmp.Compare(a.Title, b.Title))
	})
	return out
}

// jobsAhead lists the exams to come: planned ones by the day of the notice,
// the others by the day of the exam.
func jobsAhead(b *store.JobBoard, now string) []jobRow {
	out := []jobRow{}
	for i := range b.Notices {
		if n := &b.Notices[i]; n.Ahead(now) {
			out = append(out, jobRowOf(n, now[:10]))
		}
	}
	at := func(r jobRow) string {
		if r.Planned {
			return r.Posted
		}
		return r.Exam
	}
	slices.SortStableFunc(out, func(a, b jobRow) int { return cmp.Or(cmp.Compare(at(a), at(b)), cmp.Compare(a.Title, b.Title)) })
	return out
}

type jobSourceRow struct {
	Key          string       `json:"key"`
	Name         jobdata.Text `json:"name"`
	DistrictSlug string       `json:"districtSlug,omitempty"`
	URL          string       `json:"url"`
	ReadAt       *time.Time   `json:"readAt,omitempty"` // last time the page could be read
}

// List returns the jobs open now, the exams ahead and when each office's page
// was last read.
func (h *JobHandler) List(w http.ResponseWriter, r *http.Request) {
	b, err := h.jobs.Board(r.Context())
	if err != nil {
		log.Printf("jobs: %v", err)
	}
	if b == nil {
		httputil.WriteError(w, http.StatusServiceUnavailable, "the job notices are not available now")
		return
	}
	now := istNow()
	sources := make([]jobSourceRow, len(jobdata.Sources))
	for i, s := range jobdata.Sources {
		sources[i] = jobSourceRow{Key: s.Key, Name: s.Name, DistrictSlug: s.District, URL: s.URL}
		if t, ok := b.ReadAt[s.Key]; ok {
			sources[i].ReadAt = &t
		}
	}
	httputil.WriteJSON(w, http.StatusOK, map[string]any{
		"now": now, "questions": jobQuestions(), "open": jobsOpen(b, now), "ahead": jobsAhead(b, now),
		"groups": jobdata.Groups, "sources": sources, "sites": jobdata.Sites,
	})
}
