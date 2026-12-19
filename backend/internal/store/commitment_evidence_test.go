package store

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestFurthestStage(t *testing.T) {
	cases := []struct {
		ev      []CommitmentEvidence
		stage   string
		partial bool
	}{
		{nil, StagePledged, false},
		{[]CommitmentEvidence{{Stage: StageAnnounced, Coverage: "full"}}, StageAnnounced, false},
		{[]CommitmentEvidence{{Stage: StageOrdered, Coverage: "full"}, {Stage: StageFunded, Coverage: "full"}}, StageOrdered, false},
		{[]CommitmentEvidence{{Stage: StageLaunched, Coverage: "partial"}, {Stage: StageAnnounced, Coverage: "full"}}, StageLaunched, true},
		// One full document at the furthest stage clears "partial".
		{[]CommitmentEvidence{{Stage: StageOrdered, Coverage: "partial"}, {Stage: StageOrdered, Coverage: "full"}}, StageOrdered, false},
	}
	for i, c := range cases {
		st, p := furthestStage(c.ev)
		if st != c.stage || p != c.partial {
			t.Errorf("case %d: got %s/%v, want %s/%v", i, st, p, c.stage, c.partial)
		}
	}
}

// The reviewed seed must only use official https sources, known stages, real
// dates and titles that exist in the manifesto register, and never cite the
// manifesto (or news) as delivery evidence.
func TestReviewedPledgeEvidence(t *testing.T) {
	raw, err := os.ReadFile("progress.go")
	if err != nil {
		t.Fatal(err)
	}
	src := string(raw)
	official := regexp.MustCompile(`^https://([a-z0-9-]+\.)*(tn\.gov\.in|nic\.in|gov\.in|s3waas\.gov\.in)/`)
	seen := 0
	for _, p := range reviewedPledgeEvidence {
		if !strings.Contains(src, `"`+p.title+`"`) {
			t.Errorf("pledge %q is not in the manifesto seed", p.title)
		}
		if p.govVersionURL != "" && !official.MatchString(p.govVersionURL) {
			t.Errorf("%q: government's version source is not official: %s", p.title, p.govVersionURL)
		}
		for _, e := range p.evidence {
			seen++
			if stageIndex(e.stage) == 0 {
				t.Errorf("%q: stage %q is not a delivery stage", p.title, e.stage)
			}
			if _, err := time.Parse("2006-01-02", e.date); err != nil {
				t.Errorf("%q: bad date %q", p.title, e.date)
			}
			if !official.MatchString(e.url) || strings.Contains(e.url, manifestoSourceURL) {
				t.Errorf("%q: evidence is not an official source: %s", p.title, e.url)
			}
			if e.coverage != "full" && e.coverage != "partial" {
				t.Errorf("%q: coverage %q", p.title, e.coverage)
			}
			if strings.TrimSpace(e.summary) == "" || e.publisher == "" {
				t.Errorf("%q: evidence on %s needs a summary and publisher", p.title, e.date)
			}
		}
	}
	if seen != 41 {
		t.Errorf("reviewed evidence items = %d, want 41", seen)
	}
}

// The reviewed budget-announcement evidence must cite official sources only,
// use real stages and dates, and name announcements that exist in the register.
func TestReviewedAnnouncementEvidence(t *testing.T) {
	// Announcements are seeded across the budget seed files.
	files, err := filepath.Glob("budget_transparency*.go")
	if err != nil || len(files) == 0 {
		t.Fatal("no budget seed files", err)
	}
	var src strings.Builder
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		src.Write(b)
	}
	official := regexp.MustCompile(`^https://([a-z0-9-]+\.)*(tn\.gov\.in|nic\.in|gov\.in)/`)
	seen := 0
	for _, a := range reviewedAnnouncementEvidence {
		if a.fiscalYear != "2026-27" || !strings.Contains(src.String(), `"`+a.registryID+`"`) {
			t.Errorf("unknown announcement %s %s", a.fiscalYear, a.registryID)
		}
		for _, e := range a.evidence {
			seen++
			if stageIndex(e.stage) == 0 || !official.MatchString(e.url) || (e.coverage != "full" && e.coverage != "partial") || len(e.summary) < 20 || e.publisher == "" {
				t.Errorf("%s %s: bad evidence %+v", a.registryID, e.date, e)
			}
			if _, err := time.Parse("2006-01-02", e.date); err != nil {
				t.Errorf("%s: bad date %q", a.registryID, e.date)
			}
		}
	}
	if seen != 40 {
		t.Errorf("reviewed announcement evidence items = %d, want 40", seen)
	}
}
