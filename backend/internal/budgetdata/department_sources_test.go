package budgetdata

import (
	"net/url"
	"strings"
	"testing"

	"nammatn/backend/internal/deptdata"
)

// officialHost reports whether a document URL is on a government host the
// registry may cite: the Tamil Nadu government (*.tn.gov.in) or the
// Comptroller and Auditor General (cag.gov.in and its subdomains, e.g. the
// CAG digital-reports site; saiindia.gov.in).
func officialHost(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.Host == "" {
		return false
	}
	h := strings.ToLower(u.Hostname())
	for _, root := range []string{"tn.gov.in", "cag.gov.in", "saiindia.gov.in"} {
		if h == root || strings.HasSuffix(h, "."+root) {
			return true
		}
	}
	return false
}

func TestDepartmentSourcesRegistry(t *testing.T) {
	s, err := DepartmentDocuments()
	if err != nil {
		t.Fatal(err)
	}
	if s.AsOf != "2026-11-29" {
		t.Errorf("asOf = %q", s.AsOf)
	}
	seed := map[string]bool{}
	for _, d := range deptdata.All() {
		seed[d.Slug] = true
	}
	book, err := DemandBooks()
	if err != nil {
		t.Fatal(err)
	}
	bookURL := map[int]string{}
	for _, d := range book.Demands {
		bookURL[d.DemandNo] = d.SourceURL
	}

	checkURL := func(where, raw string) {
		t.Helper()
		if !officialHost(raw) {
			t.Errorf("%s: %q is not an https URL on an official host", where, raw)
		}
	}

	seen := map[string]bool{}
	for _, d := range s.Departments {
		if !seed[d.Slug] {
			t.Errorf("registry department %q is not in the departments seed", d.Slug)
		}
		if seen[d.Slug] {
			t.Errorf("department %q listed twice", d.Slug)
		}
		seen[d.Slug] = true
		if len(d.DemandNumbers) == 0 && d.DemandMappingNote == "" && d.Slug != "adi-dravidar" {
			t.Errorf("%s: no demand and no mapping note", d.Slug)
		}
		books := map[int]bool{}
		for _, b := range d.DemandBooks {
			books[b.Number] = true
			checkURL(d.Slug+" demand book", b.URL)
			if bookURL[b.Number] != b.URL {
				t.Errorf("%s: demand book %d URL %q differs from the demand-book dataset %q", d.Slug, b.Number, b.URL, bookURL[b.Number])
			}
		}
		for _, n := range d.DemandNumbers {
			if !books[n] {
				t.Errorf("%s: demand %d has no demand book link", d.Slug, n)
			}
		}
		for _, p := range d.PolicyNotes {
			checkURL(d.Slug+" policy note", p.URL)
			if p.Year == "" || p.PageCount <= 0 {
				t.Errorf("%s: policy note %s missing year/page count", d.Slug, p.URL)
			}
		}
	}
	for slug := range seed {
		if !seen[slug] {
			t.Errorf("seed department %q has no registry entry", slug)
		}
	}

	a := s.AppropriationAccounts
	checkURL("appropriation index", a.IndexURL)
	checkURL("appropriation archive", a.ArchiveURL)
	if len(a.Editions) == 0 {
		t.Error("no appropriation accounts editions")
	}
	for _, e := range a.Editions {
		checkURL("appropriation "+e.Year, e.URL)
	}

	ids := map[string]bool{}
	for _, r := range s.AuditReports {
		if ids[r.ID] {
			t.Errorf("audit report %s listed twice", r.ID)
		}
		ids[r.ID] = true
		if r.ReportNumber == "" || r.Title == "" || len(r.TabledDate) != len("2006-01-02") {
			t.Errorf("audit report %s: missing number/title/tabled date", r.ID)
		}
		if r.URL != "" {
			checkURL("audit "+r.ID, r.URL)
		}
		if r.PDFURL != "" {
			checkURL("audit "+r.ID+" pdf", r.PDFURL)
		}
		if len(r.DepartmentSlugs) > 0 && r.URL == "" && r.PDFURL == "" {
			t.Errorf("audit report %s is shown on a department page but has no link", r.ID)
		}
		for _, slug := range r.DepartmentSlugs {
			if !seed[slug] {
				t.Errorf("audit report %s: unknown department %q", r.ID, slug)
			}
		}
	}
}

func TestAuditReportsForSortsNewestFirst(t *testing.T) {
	s, err := DepartmentDocuments()
	if err != nil {
		t.Fatal(err)
	}
	got := s.AuditReportsFor("finance")
	if len(got) == 0 {
		t.Fatal("finance should have audit reports")
	}
	for i := 1; i < len(got); i++ {
		if got[i-1].TabledDate < got[i].TabledDate {
			t.Fatalf("not newest first: %s before %s", got[i-1].TabledDate, got[i].TabledDate)
		}
	}
	if len(s.AuditReportsFor("no-such-department")) != 0 {
		t.Fatal("unknown department should have no reports")
	}
	if _, ok := s.Department("health"); !ok {
		t.Fatal("health missing")
	}
}
