package qualdata

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	bd "nammatn/backend/internal/benefitdata"
)

func TestLists(t *testing.T) {
	code, tamil := regexp.MustCompile(`^[a-z0-9-]+$`), regexp.MustCompile(`\p{Tamil}`)
	field := map[string]int{}
	for _, f := range fields {
		field[f.Key] = 0
	}
	seen := map[string]bool{}
	check := func(c, f string, name bd.Text) {
		t.Helper()
		if _, ok := field[f]; !ok || !code.MatchString(c) || seen[c] || name.En == "" || name.Ta == "" || tamil.MatchString(name.En) {
			t.Errorf("%s: field %s, %+v", c, f, name)
		}
		field[f]++
		seen[c] = true
	}
	for _, s := range subjects {
		check(s.Code, s.Field, s.Name)
		if !s.UG && !s.PG {
			t.Errorf("%s: offered nowhere", s.Code)
		}
		for _, g := range s.Gives {
			if CourseByCode(g) == nil {
				t.Errorf("%s gives %s", s.Code, g)
			}
		}
	}
	clear(seen) // a course may have the code of a subject
	for _, c := range courses {
		check(c.Code, c.Field, c.Name)
	}
	clear(seen)
	for _, c := range specialities {
		check(c.Code, c.Field, c.Name)
	}
	for f, n := range field {
		if n == 0 {
			t.Errorf("field %s is empty", f)
		}
	}
}

func TestQuestionsUseTheLists(t *testing.T) {
	var levels []string
	for _, o := range bd.Passed().Options {
		levels = append(levels, o.Value)
	}
	if !slices.Equal(levels, Levels) {
		t.Errorf("levels %v, question %v", Levels, levels)
	}
	for _, q := range append(Studies(), Years()) {
		if !strings.Contains("one many", q.Type) || len(q.Options) < 5 {
			t.Errorf("%s: %s, %d options", q.Key, q.Type, len(q.Options))
		}
		group := ""
		done := map[string]bool{}
		for _, o := range q.Options {
			if o.Group == nil {
				continue
			}
			if o.Group.En != group {
				if group = o.Group.En; done[group] {
					t.Errorf("%s: %s is in two places", q.Key, group)
				}
				done[group] = true
			}
		}
	}
}
