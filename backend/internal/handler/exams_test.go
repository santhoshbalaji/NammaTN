package handler

import (
	"strings"
	"testing"

	"nammatn/backend/internal/examdata"
	"nammatn/backend/internal/jobdata"
	"nammatn/backend/internal/store"
)

// An exam whose board has put out a later notice than the one behind our rules
// says so, and is then among those to check.
func TestExamWithANewerNotice(t *testing.T) {
	e := examdata.BySlug("tnpsc-group-2")
	board := func(posted string, planned bool) *store.JobBoard {
		return &store.JobBoard{Notices: []store.JobRow{{Notice: jobdata.Notice{
			Title: "Combined Civil Services Examination - II (Group II and IIA Services)", Number: "99/2099", Posted: posted, Planned: planned}}}}
	}
	unclear := func(b *store.JobBoard) string {
		for _, r := range examRows(b, nil, nil) {
			if r.Slug == e.Slug && r.Unclear != nil {
				return r.Unclear.En
			}
		}
		return ""
	}
	if got := unclear(board("2099-01-01", false)); !strings.Contains(got, "No. 99/2099") {
		t.Errorf("a newer notice: %q", got)
	}
	for name, b := range map[string]*store.JobBoard{"the same notice": board(e.NoticeDay, false), "only planned": board("2099-01-01", true), "no board": nil} {
		if got := unclear(b); got != "" {
			t.Errorf("%s: %q", name, got)
		}
	}
	if examdata.BySlug("tnpsc-group-2").Unclear != nil {
		t.Error("the rules themselves were changed")
	}
}
