package benefitdata

import (
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

// Every scheme must be complete in both languages and only use answers the
// finder offers.
func TestSchemes(t *testing.T) {
	kindSeen, seen := map[string]int{}, map[string]bool{}
	for _, k := range kinds {
		kindSeen[k.Key] = 0
	}
	tamil := regexp.MustCompile(`\p{Tamil}`)
	check := func(slug string, xs ...Text) {
		for _, x := range xs {
			if x.En == "" || !tamil.MatchString(x.Ta) {
				t.Errorf("%s: %q / %q", slug, x.En, x.Ta)
			}
			if tamil.MatchString(x.En) || strings.Contains(x.En, "  ") || strings.Contains(x.Ta, "  ") {
				t.Errorf("%s: mixed or double space: %q / %q", slug, x.En, x.Ta)
			}
		}
	}
	for _, s := range schemes {
		if seen[s.Slug] || !regexp.MustCompile(`^[a-z0-9-]+$`).MatchString(s.Slug) {
			t.Errorf("slug %q", s.Slug)
		}
		seen[s.Slug] = true
		if _, ok := kindSeen[s.Kind]; !ok {
			t.Errorf("%s: kind %q", s.Slug, s.Kind)
		}
		kindSeen[s.Kind]++
		check(s.Slug, s.Name, s.Get, s.Office)
		check(s.Slug, s.More...)
		check(s.Slug, s.Also...)
		check(s.Slug, s.Docs...)
		check(s.Slug, s.Steps...)
		if len(s.Steps) == 0 || len(s.Sources) == 0 {
			t.Errorf("%s: no steps or source", s.Slug)
		}
		if s.Unclear != nil {
			check(s.Slug, *s.Unclear)
		}
		if s.Apply != nil {
			check(s.Slug, s.Apply.Label)
		}
		for _, l := range s.Sources {
			check(s.Slug, l.Label)
			if !strings.HasPrefix(l.URL, "https://") || !regexp.MustCompile(`\.(gov\.in|com)(/|$)`).MatchString(l.URL) {
				t.Errorf("%s: source %s", s.Slug, l.URL)
			}
		}
		for _, n := range s.Needs {
			check(s.Slug, n.Text)
			for _, v := range append(append([]string{}, n.Any...), n.Maybe...) {
				question(n.Q).option(v) // panics on an unknown answer
			}
			if len(n.Any) == 0 && n.Min == 0 && n.Max == 0 {
				t.Errorf("%s: empty need %s", s.Slug, n.Q)
			}
			// An income limit must be the top of a band, or the answer cannot decide it.
			if n.Q == "income" {
				question("income").option(strconv.Itoa(n.Max))
			}
		}
	}
	for k, n := range kindSeen {
		if n == 0 {
			t.Errorf("no scheme of kind %s", k)
		}
	}
	if len(schemes) < 40 {
		t.Errorf("%d schemes", len(schemes))
	}
	if _, err := time.Parse(time.DateOnly, Checked); err != nil {
		t.Error(err)
	}
}

func TestQuestions(t *testing.T) {
	for _, q := range questions {
		if (q.Type == "number") != (len(q.Options) == 0) {
			t.Errorf("%s: options", q.Key)
		}
		if q.When != nil {
			for _, v := range q.When.Any {
				question(q.When.Q).option(v)
			}
		}
	}
	if n := income(250000); n.Text.En != "Family income up to ₹2.5 lakh a year" {
		t.Error(n.Text.En)
	}
	if n := anyOf("community", "sc", "st"); n.Text.En != "Community: SC, ST" {
		t.Error(n.Text.En)
	}
}
