package budgetdata

import (
	"encoding/json"
	"testing"
)

func TestOfficialTNURL(t *testing.T) {
	for raw, want := range map[string]bool{
		"https://cms.tn.gov.in/cms_migrated/document/docfiles/agri_e_pn_2026_27.pdf": true,
		"https://tn.gov.in/x.pdf":              true,
		"http://cms.tn.gov.in/x.pdf":           false,
		"https://evil.com/x.tn.gov.in/x.pdf":   false,
		"https://cms.tn.gov.in.evil.com/x.pdf": false,
		"https://user@cms.tn.gov.in/x.pdf":     false,
		"https://nottn.gov.in/x.pdf":           false,
	} {
		if got := officialTNURL(raw); got != want {
			t.Errorf("officialTNURL(%q) = %v, want %v", raw, got, want)
		}
	}
}

func TestEmbeddedPolicyNoteCandidatesAreValid(t *testing.T) {
	cs, err := PolicyNoteCandidates()
	if err != nil {
		t.Fatal(err)
	}
	seen := map[string]bool{}
	for _, c := range cs {
		if seen[c.Key()] {
			t.Errorf("duplicate candidate %s", c.Key())
		}
		seen[c.Key()] = true
	}
}

func TestValidateRejectsRaggedRows(t *testing.T) {
	c := PolicyNoteCandidate{
		DepartmentSlug: "agriculture",
		NoteURL:        "https://cms.tn.gov.in/x.pdf",
		NoteYear:       "2026-27",
		PDFPage:        1,
		Title:          "District table",
		Columns:        []string{"District", "Nos"},
		Rows:           [][]string{{"Ariyalur", "1"}},
	}
	if err := c.Validate(); err != nil {
		t.Fatalf("well-formed table rejected: %v", err)
	}
	for _, row := range [][]string{{"Chennai"}, {"Chennai", "1", "2"}} {
		c.Rows = [][]string{{"Ariyalur", "1"}, row}
		if c.Validate() == nil {
			t.Errorf("row %q accepted for %d columns", row, len(c.Columns))
		}
	}
}

// Each file holds one note year: the year in its name.
func TestPolicyNoteFileYearMatchesEveryRow(t *testing.T) {
	files := 0
	err := readYearFiles(policyNoteFS, "policy_note_candidates_", func(name, year string, raw []byte) error {
		files++
		var cs []PolicyNoteCandidate
		if err := json.Unmarshal(raw, &cs); err != nil {
			return err
		}
		if len(cs) == 0 {
			t.Errorf("%s is empty", name)
		}
		for _, c := range cs {
			if c.NoteYear != year {
				t.Errorf("%s: %q has noteYear %q", name, c.Title, c.NoteYear)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	all, err := PolicyNoteCandidates()
	if err != nil {
		t.Fatal(err)
	}
	if files < 2 || len(all) < 262 {
		t.Fatalf("loader returned %d tables from %d files", len(all), files)
	}
}
