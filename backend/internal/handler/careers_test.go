package handler

import (
	"encoding/json"
	"strings"
	"testing"

	"nammatn/backend/internal/careerdata"
)

func TestCareerRows(t *testing.T) {
	c := careerdata.Careers()[0]
	open := jobRow{Source: "tnpsc", URL: strings.Replace(c.Source.URL, "https://", "https://www2.", 1) + "?v=2", LastDate: "2099-01-31"}
	rows := careerRows([]jobRow{open}, "")
	if len(rows) != len(careerdata.Careers()) {
		t.Fatalf("%d rows", len(rows))
	}
	if strings.HasSuffix(strings.ToLower(c.Source.URL), ".pdf") && rows[0].Until != open.LastDate {
		t.Errorf("until %q: the same notice under another address is open", rows[0].Until)
	}
	raw, err := json.Marshal(rows[0])
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"quote"`) {
		t.Error("the quote is for whoever checks a rule, not for the page")
	}
	for _, r := range rows {
		if r.Age != nil && (r.Age.Text.En == "" || r.Age.Text.Ta == "") {
			t.Errorf("%s: an age without words", r.ID)
		}
	}

	for lang, other := range map[string]func(careerdata.Text) string{
		"en": func(t careerdata.Text) string { return t.Ta },
		"ta": func(t careerdata.Text) string { return t.En },
	} {
		for i, r := range careerRows(nil, lang) {
			words := []careerdata.Text{r.Department}
			for _, x := range r.Routes {
				words = append(words, x.Text)
			}
			words = append(words, r.Also...)
			if r.Age != nil {
				words = append(words, careerdata.Text(r.Age.Text))
			}
			for _, w := range words {
				if other(w) != "" || w.En+w.Ta == "" {
					t.Fatalf("%s, %s: %+v", r.ID, lang, w)
				}
			}
			if r.Name.En == "" && lang == "en" || r.Name.Ta == "" && lang == "ta" {
				t.Errorf("%s, %s: no name", r.ID, lang)
			}
			if both := rows[i]; both.Department.En == "" || both.Routes[0].Text.Ta == "" {
				t.Fatalf("%s: the full list lost a language", r.ID)
			}
		}
	}
}
