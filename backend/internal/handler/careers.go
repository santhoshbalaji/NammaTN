package handler

import (
	"log"
	"net/http"
	"path"
	"strings"

	"nammatn/backend/internal/benefitdata"
	"nammatn/backend/internal/careerdata"
	"nammatn/backend/internal/examdata"
	"nammatn/backend/internal/httputil"
	"nammatn/backend/internal/jobdata"
)

// careerRow is a post that government bodies recruit, open now or not.
type careerRow struct {
	careerdata.Career
	Age    *examdata.Age `json:"age,omitempty"` // with its words
	Source careerSource  `json:"source"`
	// Until is the last day to apply when a notice for the post is open now.
	Until string `json:"until,omitempty"`
}

type careerSource struct {
	Title string `json:"title"`
	URL   string `json:"url"`
	Day   string `json:"day"`
}

// fileOf is the part of a notice's address that stays when a site is reached
// under another name: the file, in small letters.
func fileOf(url string) string {
	url, _, _ = strings.Cut(url, "?")
	name := strings.ToLower(path.Base(url))
	if !strings.HasSuffix(name, ".pdf") {
		return ""
	}
	return name
}

func careerRows(open []jobRow, lang string) []careerRow {
	until := map[string]string{}
	for _, j := range open {
		if s := jobdata.SourceByKey(j.Source); s != nil && s.District == "" && j.LastDate != "" {
			if f := fileOf(j.URL); f != "" {
				until[f] = j.LastDate
			}
		}
	}
	careers := careerdata.In(lang)
	out := make([]careerRow, 0, len(careers))
	for _, c := range careers {
		age := c.Age.Rule()
		if age != nil && lang == "en" {
			age.Text.Ta = ""
		} else if age != nil && lang == "ta" {
			age.Text.En = ""
		}
		out = append(out, careerRow{Career: c, Age: age, Source: careerSource{c.Source.Title, c.Source.URL, c.Source.Day}, Until: until[fileOf(c.Source.URL)]})
	}
	return out
}

// Careers serves the posts that government bodies recruit, with who may apply.
// The browser does the matching: a person's answers are never sent here. With
// ?lang=en or ?lang=ta the words of the posts come in that language only.
func (h *JobHandler) Careers(w http.ResponseWriter, r *http.Request) {
	b, err := h.jobs.Board(r.Context())
	if err != nil {
		log.Printf("careers: %v", err) // the rules are still worth showing
	}
	var open []jobRow
	if b != nil {
		open = jobsOpen(b, istNow())
	}
	w.Header().Set("Cache-Control", "public, max-age=600")
	httputil.WriteJSON(w, http.StatusOK, struct {
		Checked   string                 `json:"checked"`
		Questions []benefitdata.Question `json:"questions"`
		Groups    []careerdata.Group     `json:"groups"`
		Boards    []careerdata.Board     `json:"boards"`
		Careers   []careerRow            `json:"careers"`
	}{careerdata.Checked, jobQuestions(), careerdata.Groups, careerdata.Boards(), careerRows(open, r.URL.Query().Get("lang"))})
}
