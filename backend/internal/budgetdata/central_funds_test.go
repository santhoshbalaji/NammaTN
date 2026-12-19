package budgetdata

import (
	"math"
	"strings"
	"testing"
)

func near(a, b float64) bool { return math.Abs(a-b) < 0.006 }

func TestCentralFundsReconcile(t *testing.T) {
	f, err := CentralFundsData()
	if err != nil {
		t.Fatal(err)
	}
	if len(f.Schemes) != 73 {
		t.Fatalf("schemes = %d, want 73", len(f.Schemes))
	}
	var rel, prev float64
	seen := map[string]bool{}
	for _, s := range f.Schemes {
		rel += s.ReleaseLakh
		prev += s.ReleasePrevLakh
		if s.Name == "" || s.ShortName == "" || len([]rune(s.ShortName)) > 34 || s.PDFPage < 512 || s.PDFPage > 539 {
			t.Errorf("%s %d: name %q short %q page %d", s.Section, s.Sl, s.Name, s.ShortName, s.PDFPage)
		}
		key := s.Section + "-" + s.Name
		if seen[key] {
			t.Errorf("duplicate %s", key)
		}
		seen[key] = true
	}
	// Appendix V(A) grand totals, ₹ lakh.
	if math.Abs(rel-1603174.24) > 0.05 || math.Abs(prev-1849822.13) > 0.05 {
		t.Fatalf("totals %.2f / %.2f", rel, prev)
	}
	r := f.Receipts
	for i := 0; i < 2; i++ {
		if !near(r["css"][i]+r["financeCommission"][i]+r["otherTransfers"][i], r["grants"][i]) {
			t.Errorf("grant groups do not add up for column %d", i)
		}
	}
}

func TestCentralFundsSlugsAreDepartments(t *testing.T) {
	f, _ := CentralFundsData()
	reg, err := DepartmentDocuments()
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, d := range reg.Departments {
		known[d.Slug] = true
	}
	for _, s := range f.Schemes {
		if s.DepartmentSlug != "" && !known[s.DepartmentSlug] {
			t.Errorf("%s: unknown department %q", s.Name, s.DepartmentSlug)
		}
	}
}

func TestCentralFundsState(t *testing.T) {
	cf, err := CentralFundsState()
	if err != nil {
		t.Fatal(err)
	}
	if !near(cf.ReleaseTotal, 16031.74) || !near(cf.Receipts.TaxShare.Year, 52491.88) || !near(cf.Receipts.Grants.Prev, 25342.16) {
		t.Fatalf("headline %+v %+v", cf.ReleaseTotal, cf.Receipts)
	}
	if cf.Schemes[0].Name != "Finance Commission grants for rural local bodies" || !near(cf.Schemes[0].Release, 1813.23) {
		t.Fatalf("largest = %+v", cf.Schemes[0])
	}
	if !strings.HasSuffix(cf.GrantsURL, "#page=34") {
		t.Fatalf("grants url %s", cf.GrantsURL)
	}
}

func TestCentralFundsFor(t *testing.T) {
	rd, err := CentralFundsFor("rural-development")
	if err != nil {
		t.Fatal(err)
	}
	// MGNREGS, PMGSY, PMAY-G, NRLM, SBM-G, RGSA + FC rural local bodies.
	if len(rd.Schemes) != 7 {
		t.Fatalf("rural-development schemes = %d", len(rd.Schemes))
	}
	var sum float64
	for _, s := range rd.Schemes {
		sum += s.Release
	}
	if !near(sum, rd.Release) || rd.Release <= 0 {
		t.Fatalf("release %.2f vs sum %.2f", rd.Release, sum)
	}
	if !strings.Contains(rd.Schemes[0].PageURL, "#page=") {
		t.Fatalf("page url %s", rd.Schemes[0].PageURL)
	}
	none, _ := CentralFundsFor("tamil-development")
	if len(none.Schemes) != 0 || none.Release != 0 {
		t.Fatalf("tamil-development = %+v", none)
	}
	ma, _ := CentralFundsFor("municipal-admin")
	for _, s := range ma.Schemes {
		if s.Name == "Deendayal Antyodaya Yojana – National Urban Livelihoods Mission" && !s.NotInPFMS {
			t.Fatal("DAY-NULM should carry the not-in-PFMS footnote")
		}
	}
}
