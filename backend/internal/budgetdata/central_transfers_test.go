package budgetdata

import (
	"math"
	"strings"
	"testing"
)

func ptr(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

// The budget book's 2024-25 accounts column is the same money CAG audited:
// tax share and grants must match the Finance Accounts figures (₹ crore).
func TestEstimatesAccountsMatchCAG(t *testing.T) {
	est, err := CentralEstimatesState()
	if err != nil {
		t.Fatal(err)
	}
	cf, err := CentralFundsData()
	if err != nil {
		t.Fatal(err)
	}
	if est.AccountsYear != cf.Year {
		t.Fatalf("accounts year %s, CAG year %s", est.AccountsYear, cf.Year)
	}
	for name, pair := range map[string][2]float64{
		"taxShare": {ptr(est.TaxShare.Accounts), cf.Receipts["taxShare"][0]},
		"grants":   {ptr(est.Grants.Accounts), cf.Receipts["grants"][0]},
		"css":      {ptr(est.CSS.Accounts), cf.Receipts["css"][0]},
		"fc":       {ptr(est.FinanceCommission.Accounts), cf.Receipts["financeCommission"][0]},
		"other":    {ptr(est.OtherTransfers.Accounts), cf.Receipts["otherTransfers"][0]},
	} {
		if math.Abs(pair[0]-pair[1]) > 0.011 {
			t.Errorf("%s: budget book %.2f, CAG %.2f", name, pair[0], pair[1])
		}
	}
}

// Every rupee of 1601 is in a sub-head: the sub-heads add up to the detailed
// total in all four columns (₹ thousand, as printed), and the printed totals
// are the ones the build script checked.
func TestEstimateSubHeadsAddUp(t *testing.T) {
	f, _, err := TransfersData()
	if err != nil {
		t.Fatal(err)
	}
	var sum [4]float64
	subs := 0
	for _, g := range f.Grants {
		if g.Level != "sub_head" {
			continue
		}
		subs++
		for i, v := range g.Values {
			sum[i] += ptr(v)
		}
	}
	if subs != 124 {
		t.Errorf("sub-heads = %d, want 124", subs)
	}
	if sum != f.GrantsDetailedTotal {
		t.Errorf("sub-heads %v, detailed total %v", sum, f.GrantsDetailedTotal)
	}
	var tax [4]float64
	for _, r := range f.TaxShare {
		for i, v := range r.Values {
			tax[i] += ptr(v)
		}
	}
	if tax != f.TaxShareTotal {
		t.Errorf("tax lines %v, printed %v", tax, f.TaxShareTotal)
	}
	// RBE 2026-27: ₹62,530.65 cr tax share, ₹32,921.57 cr grants.
	est, _ := CentralEstimatesState()
	if ptr(est.TaxShare.Budget) != 62530.65 || ptr(est.Grants.Budget) != 32921.57 {
		t.Errorf("RBE 2026-27 tax %v grants %v", ptr(est.TaxShare.Budget), ptr(est.Grants.Budget))
	}
	if len(est.Schemes) != 124 || est.Schemes[0].Values.Budget == nil {
		t.Fatalf("schemes = %d", len(est.Schemes))
	}
	for i := 1; i < len(est.Schemes); i++ {
		if ptr(est.Schemes[i].Values.Budget) > ptr(est.Schemes[i-1].Values.Budget) {
			t.Fatalf("schemes not sorted by budget at %d", i)
		}
	}
	for _, s := range est.Schemes {
		if strings.Contains(s.Name, "[") || !strings.HasPrefix(s.PageURL, "https://financedept.tn.gov.in/") {
			t.Fatalf("scheme %+v", s)
		}
	}
}

func TestSplitSchemeCode(t *testing.T) {
	for in, want := range map[string][2]string{
		"National Programme for Mid Day meals in Schools [04503]": {"National Programme for Mid Day meals in Schools", "04503"},
		"Grants from Central Road Fund":                           {"Grants from Central Road Fund", ""},
	} {
		n, c := splitSchemeCode(in)
		if n != want[0] || c != want[1] {
			t.Errorf("%q → %q %q", in, n, c)
		}
	}
}

// Appendix VI: the rows add up to CAG's printed totals; the heading that says
// the money is outside the State budget and unaudited is kept verbatim.
func TestDirectTransfers(t *testing.T) {
	d, err := DirectTransfersState()
	if err != nil {
		t.Fatal(err)
	}
	if len(d.Schemes) != 127 {
		t.Fatalf("schemes = %d", len(d.Schemes))
	}
	var cs, css, csPrev, cssPrev float64
	for _, s := range d.Schemes {
		switch s.Section {
		case "centralSector":
			cs += ptr(s.Amount)
			csPrev += ptr(s.AmountPrev)
		case "css":
			css += ptr(s.Amount)
			cssPrev += ptr(s.AmountPrev)
		default:
			t.Fatalf("section %q", s.Section)
		}
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 0.6 } // per-row rounding to ₹0.01 cr
	if !near(cs, d.CentralSector.Year) || !near(css, d.CentrallySponsored.Year) ||
		!near(csPrev, d.CentralSector.Prev) || !near(cssPrev, d.CentrallySponsored.Prev) {
		t.Errorf("rows %.2f/%.2f %.2f/%.2f vs printed %+v %+v", cs, css, csPrev, cssPrev, d.CentralSector, d.CentrallySponsored)
	}
	if d.Total.Year != 28074.57 || d.Total.Prev != 30085.53 {
		t.Errorf("total %+v", d.Total)
	}
	if d.Heading != "(funds routed outside State Budget) (Unaudited Figures)" {
		t.Errorf("heading %q", d.Heading)
	}
	cf, _ := CentralFundsData()
	if !strings.HasPrefix(d.URL, cf.ReleasesURL+"#page=") {
		t.Errorf("Appendix VI should cite the same Vol II as Appendix V(A): %s", d.URL)
	}
}
