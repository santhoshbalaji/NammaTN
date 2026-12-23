package examdata

import (
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	bd "nammatn/backend/internal/benefitdata"
)

// Every exam must be complete in both languages, ask only for answers the
// questions offer, and name its official notice.
func TestExams(t *testing.T) {
	tamil := regexp.MustCompile(`\p{Tamil}`)
	check := func(slug string, xs ...bd.Text) {
		for _, x := range xs {
			if x.En == "" || tamil.MatchString(x.En) || !tamil.MatchString(x.Ta) && x.Ta != x.En {
				t.Errorf("%s: %q / %q", slug, x.En, x.Ta)
			}
		}
	}
	offered := map[string][]string{}
	for _, q := range Questions() {
		check(q.Key, q.Label)
		for _, o := range q.Options {
			check(q.Key, o.Label)
			offered[q.Key] = append(offered[q.Key], o.Value)
		}
	}
	if len(offered["community"]) != 6 || len(offered["gender"]) != 3 {
		t.Fatalf("the shared questions are gone: %v", offered)
	}
	seen := map[string]bool{}
	for _, e := range Exams() {
		if seen[e.Slug] || !slices.ContainsFunc(Kinds(), func(k bd.Kind) bool { return k.Key == e.Kind }) {
			t.Errorf("%s: twice, or kind %s", e.Slug, e.Kind)
		}
		seen[e.Slug] = true
		check(e.Slug, e.Name, e.Posts, e.Age.Text, e.Apply.Label, e.Notice.Label)
		check(e.Slug, e.Also...)
		check(e.Slug, e.Stages...)
		if len(e.Stages) == 0 || len(e.Needs) == 0 || e.Age.Others == 0 {
			t.Errorf("%s: incomplete", e.Slug)
		}
		for _, n := range e.Needs {
			check(e.Slug, n.Text)
			for _, v := range slices.Concat(n.Any, n.Maybe) {
				if !slices.Contains(offered[n.Q], v) {
					t.Errorf("%s: answer %s=%s is not offered", e.Slug, n.Q, v)
				}
			}
		}
		for _, l := range []bd.Link{e.Apply, e.Notice} {
			if !regexp.MustCompile(`^https://([a-z]+\.)*(tn\.gov\.in|tnpsc\.gov\.in|tnpscexams\.in)/`).MatchString(l.URL) || strings.Contains(l.URL, " ") {
				t.Errorf("%s: %s is not an official page", e.Slug, l.URL)
			}
		}
		if _, err := time.Parse(time.DateOnly, e.NoticeDay); e.NoticeDay != "" && err != nil {
			t.Error(err)
		}
	}
}

func TestMatches(t *testing.T) {
	for title, want := range map[string]string{
		"Combined Civil Services Examination - IV (Group IV Services)":                                    "tnpsc-group-4",
		"Combined Civil Services Examination - II (Group II and IIA Services) (Preliminary)":              "tnpsc-group-2",
		"Combined Civil Services Examination - I (Group I Services) (Preliminary)":                        "tnpsc-group-1",
		"Combined Technical Services Examination (Interview Posts)":                                       "",
		"Direct Recruitment for the Post of Secondary Grade Teachers  2024":                               "secondary-grade-teacher",
		"DIRECT RECRUITMENT OF GRADUATETEACHERS  BLOCK RESOURCE TEACHER EDUCATORS BRTE  2023":             "graduate-teacher",
		"Direct Recruitment for Post Graduate Assistant  Physical Director Grade  I  Computer Instructor": "postgraduate-teacher",
		"TAMIL NADU TEACHER ELIGIBILITY TEST FOR WORKING TEACHERS  2026":                                  "",
	} {
		var got []string
		for _, e := range Exams() {
			if e.Matches(title) {
				got = append(got, e.Slug)
			}
		}
		if strings.Join(got, " ") != want {
			t.Errorf("%q: %v, want %q", title, got, want)
		}
	}
}
