package budgetdata

import (
	"strings"
	"testing"
	"testing/fstest"
)

func TestEmbeddedAnnouncementCandidates(t *testing.T) {
	cs, err := AnnouncementCandidates()
	if err != nil {
		t.Fatal(err)
	}
	reg, err := DepartmentDocuments()
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cs {
		if c.FiscalYear == SeededAnnouncementYear {
			t.Errorf("%s: the seeded year takes no candidates", c.RegistryID)
		}
		if _, ok := reg.Department(c.DepartmentSlug); !ok {
			t.Errorf("%s %s: unknown department %q", c.FiscalYear, c.RegistryID, c.DepartmentSlug)
		}
	}
}

func TestAnnouncementCandidateValidation(t *testing.T) {
	ok := AnnouncementCandidate{
		FiscalYear: "2027-28", RegistryID: "A-001", DepartmentSlug: "energy", Title: "Fixture",
		SourceURL: "https://financedept.tn.gov.in/speech.pdf", Page: 4,
		CurrentYearAmount: &AnnouncementAmount{Value: 250, Unit: UnitINRLakh},
	}
	if err := ok.Validate(); err != nil {
		t.Fatalf("well-formed candidate rejected: %v", err)
	}
	if got := *ok.CurrentYearAmount.Crore(); got != 2.5 {
		t.Errorf("250 lakh = %v crore", got)
	}
	for name, mutate := range map[string]func(c *AnnouncementCandidate){
		"seeded year":      func(c *AnnouncementCandidate) { c.FiscalYear = "2026-27" },
		"bad year":         func(c *AnnouncementCandidate) { c.FiscalYear = "2027-29" },
		"bad id":           func(c *AnnouncementCandidate) { c.RegistryID = "1" },
		"no title":         func(c *AnnouncementCandidate) { c.Title = " " },
		"no page":          func(c *AnnouncementCandidate) { c.Page = 0 },
		"press site":       func(c *AnnouncementCandidate) { c.SourceURL = "https://example.com/speech.pdf" },
		"plain http":       func(c *AnnouncementCandidate) { c.SourceURL = "http://tn.gov.in/speech.pdf" },
		"amount no unit":   func(c *AnnouncementCandidate) { c.CurrentYearAmount = &AnnouncementAmount{Value: 5} },
		"unknown unit":     func(c *AnnouncementCandidate) { c.TotalProjectCost = &AnnouncementAmount{Value: 5, Unit: "crore"} },
		"zero amount":      func(c *AnnouncementCandidate) { c.TotalProjectCost = &AnnouncementAmount{Unit: UnitINRCrore} },
		"unmapped distric": func(c *AnnouncementCandidate) { c.DistrictSlugs = []string{"madurai"} },
	} {
		c := ok
		mutate(&c)
		if c.Validate() == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestAnnouncementCandidateFileYearAndIDs(t *testing.T) {
	row := `{"fiscalYear":"2027-28","registryId":"A-001","departmentSlug":"energy","title":"Fixture","sourceUrl":"https://tn.gov.in/s.pdf","page":1}`
	read := func(name, body string) error {
		_, err := ReadAnnouncementCandidates(fstest.MapFS{name: {Data: []byte(body)}})
		return err
	}
	if err := read("budget_announcement_candidates_2027_28.json", "["+row+"]"); err != nil {
		t.Fatal(err)
	}
	for name, err := range map[string]error{
		"year differs from file name": read("budget_announcement_candidates_2028_29.json", "["+row+"]"),
		"duplicate id":                read("budget_announcement_candidates_2027_28.json", "["+row+","+row+"]"),
		"name without a year":         read("budget_announcement_candidates_next.json", "[]"),
	} {
		if err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	// A change to anything published changes the hash; the reviewer's copy of
	// the speech text does not.
	a := AnnouncementCandidate{Title: "x"}
	b := a
	b.SourceText = "text"
	if a.Hash() != b.Hash() {
		t.Error("source text changed the hash")
	}
	b.Title = strings.ToUpper(b.Title)
	if a.Hash() == b.Hash() {
		t.Error("title change kept the hash")
	}
}
