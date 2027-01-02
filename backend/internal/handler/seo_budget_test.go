package handler

import (
	"context"
	"errors"
	"net/http"
	"os"
	"regexp"
	"strings"
	"testing"

	"nammatn/backend/internal/store"
)

type fakeSEOBudget struct{ monthlyErr error }

func f64(v float64) *float64 { return &v }

func (fakeSEOBudget) LatestFiscalYear(context.Context) (string, error) { return "2026-27", nil }

func (fakeSEOBudget) Overview(context.Context, string) (*store.BudgetOverview, error) {
	return &store.BudgetOverview{FiscalYear: "2026-27", TotalOutlay: 471862, RevenueReceipts: 350027, RevenueDeficit: 55775, FiscalDeficit: 121819,
		State: &store.StateBudget{OutstandingDebt: 1098768, GSDP: 4067312, Salaries: 91032, TaxCommercial: 156224, RevenueExpenditure: 405802,
			Note: "Final RBE speech", SourceURL: "https://example.test/citizen.pdf"},
		SectorAllocations: []store.SectorAllocation{{Sector: "Education", Allocation: 52920}}}, nil
}

func (f fakeSEOBudget) MonthlyActuals(context.Context, string) (*store.MonthlyActualsResponse, error) {
	if f.monthlyErr != nil {
		return nil, f.monthlyErr
	}
	return &store.MonthlyActualsResponse{Months: []store.MonthlyActuals{{Month: "2026-11", Indicators: []store.MonthlyIndicator{
		{Key: "revenue_receipts", BudgetEstimate: 350027, Actual: f64(196000), PctOfBudget: f64(56.1)},
		{Key: "total_expenditure", BudgetEstimate: 471862, Actual: f64(246000), PctOfBudget: f64(52.1)},
	}}}}, nil
}

func (fakeSEOBudget) ListDemands(context.Context, string, string, string) ([]store.BudgetDemand, error) {
	return []store.BudgetDemand{
		{DemandNo: 43, DemandTitle: "SCHOOL EDUCATION DEPARTMENT", DepartmentName: "School Education Department", BookTotal: f64(44527.37), NetRE2025_26: f64(43114), NetRBE2026_27: f64(44527)},
		{DemandNo: 56, DemandTitle: "Debt Charges", StatewideCharge: true, BookTotal: f64(76782), NetRBE2026_27: f64(76782)},
	}, nil
}

func (f fakeSEOBudget) DemandDetail(ctx context.Context, fy string, no int) (*store.BudgetDemandDetail, error) {
	list, _ := f.ListDemands(ctx, fy, "", "")
	for _, d := range list {
		if d.DemandNo == no {
			d.DepartmentSlug = "school-education"
			return &store.BudgetDemandDetail{BudgetDemand: d, Units: []store.BudgetDemandUnit{{Name: "Directorate of <School> Education", Total: 16828}}}, nil
		}
	}
	return nil, store.ErrNotFound
}

func (fakeSEOBudget) ListRevisions(context.Context, string) ([]store.BudgetRevisionMetric, error) {
	return []store.BudgetRevisionMetric{{Label: "Revenue deficit", IBEValue: 48696, RBEValue: 55775, Change: 7079, PercentChange: 14.5}}, nil
}

func (fakeSEOBudget) ListDistricts(context.Context, string) ([]store.BudgetDistrictSummary, error) {
	return []store.BudgetDistrictSummary{{DistrictSlug: "ariyalur", DistrictName: "Ariyalur", DistrictAnnouncementCount: 2, SharedAnnouncementCount: 110}}, nil
}

func TestSEOBudgetPages(t *testing.T) {
	h, _ := newTestSEO()
	h.budget = fakeSEOBudget{}
	for _, c := range []struct {
		uri  string
		want []string
	}{
		{"/budget/overview", []string{`data-until="app-budget-overview ui-stat-tile"`, "<h1>Tamil Nadu budget — where the money goes</h1>", "₹4.72 L cr", "to the end of November 2026", "27.0% of GSDP",
			`<a href="/budget/overview" aria-current="page">Overview</a>`, `<a href="/budget/spending">`, "RBE 2026-27", "Citizen Budget"}},
		{"/budget/overview?lang=ta", []string{"நவம்பர் 2026", `href="/budget/spending?lang=ta"`}},
		{"/budget/spending", []string{"<h2>Spending so far this year</h2>", "₹1.96 L cr", "56.1%", "Commercial taxes (GST/VAT)", "Education"}},
		{"/budget/fiscal-health", []string{"<h3>Fiscal deficit</h3>", "3.0% of GSDP"}},
		{"/budget/departments", []string{`<a href="/budget/demands/43">School Education</a>`, "₹44,527 cr", "&#43;3.3%", "Statewide charge"}},
		{"/budget/departments?lang=ta", []string{`<a href="/budget/demands/43?lang=ta">பள்ளிக் கல்வி</a>`}},
		{"/budget/revisions", []string{"<td>₹48,696 cr</td><td>₹55,775 cr</td><td>&#43;₹7,079 cr (14.5%)</td>"}},
		{"/budget/works", []string{"<h2>Works in the budget</h2>", "<td>₹"}},
		{"/budget/local", []string{`<a href="/districts/ariyalur">Ariyalur</a>`}},
		{"/budget/sources", []string{"Where every figure comes from"}},
		{"/budget/demands/43", []string{"<h1>School Education budget 2026-27</h1>", "பள்ளிக் கல்வி", "₹44,527 cr", "Directorate of &lt;School&gt; Education",
			`<a href="/departments/school-education/budget">School Education Department</a>`}},
		{"/budget/demands/43?lang=ta", []string{"<h1>பள்ளிக் கல்வி — பட்ஜெட் 2026-27</h1>"}},
	} {
		code, body := seoBodyGet(t, h, c.uri)
		if code != http.StatusOK {
			t.Errorf("%s: status %d", c.uri, code)
			continue
		}
		if strings.Count(body, "<h1>") != 1 {
			t.Errorf("%s: want one h1", c.uri)
		}
		for _, w := range c.want {
			if !strings.Contains(body, w) {
				t.Errorf("%s: missing %q in\n%s", c.uri, w, body)
			}
		}
	}
	for _, uri := range []string{"/budget/demands/99", "/budget/spending?district=madurai", "/budget/nope"} {
		if code, body := seoBodyGet(t, h, uri); code != http.StatusNoContent || body != "" {
			t.Errorf("%s: want no body, got %d %q", uri, code, body)
		}
	}
}

func TestSEOBudgetDemandHead(t *testing.T) {
	h, _ := newTestSEO()
	h.budget = fakeSEOBudget{}
	_, head := seoGet(t, h, "/budget/demands/43")
	for _, w := range []string{"<title>School Education budget 2026-27, Tamil Nadu · NammaTN</title>", "₹44,527 cr in the revised budget",
		`<link rel="canonical" href="https://nammatn.in/budget/demands/43">`} {
		if !strings.Contains(head, w) {
			t.Errorf("missing %q in %s", w, head)
		}
	}
	if _, head = seoGet(t, h, "/budget/demands/99"); !strings.Contains(head, "noindex") {
		t.Errorf("a demand that is not in the books is noindex: %s", head)
	}
	if _, head = seoGet(t, h, "/budget/demands/56?lang=ta"); !strings.Contains(head, "கடன் மீதான வட்டிச் செலவுகள் — தமிழ்நாடு பட்ஜெட் 2026-27") {
		t.Errorf("tamil title: %s", head)
	}
}

// Without the monthly accounts the rest of the page is still written, and the
// short version is not kept for long.
func TestSEOBudgetWithoutMonthlyAccounts(t *testing.T) {
	h, _ := newTestSEO()
	h.budget = fakeSEOBudget{monthlyErr: errors.New("db down")}
	if _, body := seoBodyGet(t, h, "/budget/overview"); !strings.Contains(body, "₹4.72 L cr") || strings.Contains(body, "Spent so far") {
		t.Errorf("want the budget without the accounts: %s", body)
	}
}

func TestSEODemandNamesMatchClient(t *testing.T) {
	b, err := os.ReadFile("../../../src/app/pages/budget/budget-demand-names.ts")
	if err != nil {
		t.Skipf("app source not found: %v", err)
	}
	got := map[string]string{}
	for _, m := range regexp.MustCompile(`(?m)^  '([^']+)': '([^']+)',$`).FindAllStringSubmatch(string(b), -1) {
		got[m[1]] = m[2]
	}
	if len(got) != len(seoDemandTA) || len(got) != 57 {
		t.Errorf("client has %d names, server %d", len(got), len(seoDemandTA))
	}
	for k, v := range seoDemandTA {
		if got[k] != v {
			t.Errorf("%q: server %q, client %q", k, v, got[k])
		}
	}
	for in, want := range map[string]string{
		"POLICE (Home, Prohibition and Excise Department)":        "Police",
		"DEPARTMENT FOR THE WELFARE OF DIFFERENTLY ABLED PERSONS": "Welfare of Differently Abled Persons",
		"PUBLIC DEPARTMENT":                           "Public Department",
		"AGRICULTURE AND FARMER’S WELFARE DEPARTMENT": "Agriculture and Farmer’s Welfare",
	} {
		if name := seoDemandName(in, seoI18n{}); name != want {
			t.Errorf("%q = %q, want %q", in, name, want)
		}
	}
}
