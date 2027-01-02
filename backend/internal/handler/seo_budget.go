package handler

// The server-written body of the /budget pages and of each demand for grants:
// the figures and tables the page opens with, in the order the app shows them
// (src/app/pages/budget). They were sent without a word of text, so a search
// engine saw the same empty page nine times over.

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"regexp"
	"strconv"
	"strings"
	"time"

	"nammatn/backend/internal/store"
)

// seoBudgetSource is the budget data behind these pages: the same store calls
// as the app's own requests.
type seoBudgetSource interface {
	LatestFiscalYear(ctx context.Context) (string, error)
	Overview(ctx context.Context, fy string) (*store.BudgetOverview, error)
	MonthlyActuals(ctx context.Context, fy string) (*store.MonthlyActualsResponse, error)
	ListDemands(ctx context.Context, fy, version, department string) ([]store.BudgetDemand, error)
	DemandDetail(ctx context.Context, fy string, demandNo int) (*store.BudgetDemandDetail, error)
	ListRevisions(ctx context.Context, fy string) ([]store.BudgetRevisionMetric, error)
	ListDistricts(ctx context.Context, fy string) ([]store.BudgetDistrictSummary, error)
}

type seoBudgetStores struct {
	*store.BudgetTransparencyStore
	budget *store.BudgetStore
}

func (s seoBudgetStores) LatestFiscalYear(ctx context.Context) (string, error) {
	return s.budget.LatestFiscalYear(ctx)
}

func (s seoBudgetStores) Overview(ctx context.Context, fy string) (*store.BudgetOverview, error) {
	return s.budget.Overview(ctx, fy)
}

// SetBudget gives the /budget pages their figures.
func (h *SEOHeadHandler) SetBudget(budget *store.BudgetStore, transparency *store.BudgetTransparencyStore) {
	h.budget = seoBudgetStores{transparency, budget}
}

const (
	seoBudgetPrefix       = "/budget/"
	seoBudgetDemandPrefix = "/budget/demands/"
	// seoDemandYear is the year of the demand books the demand pages show
	// (DEMAND_YEAR in budget-demand-names.ts).
	seoDemandYear = "2026-27"
)

// seoBudgetTabs are the section tabs, as in budget-hub.component.ts.
var seoBudgetTabs = []seoLink{
	{"/budget/overview", "Overview"}, {"/budget/spending", "Receipts & spending"}, {"/budget/fiscal-health", "Fiscal health"},
	{"/budget/departments", "Departments"}, {"/budget/revisions", "Revision comparison"}, {"/budget/works", "Works"},
	{"/budget/local", "My district"}, {"/budget/sources", "Sources & downloads"},
}

// seoBudgetUntil is what the app must have drawn before the server's text goes:
// the hub's heading is there well before the figures under it.
var seoBudgetUntil = map[string]string{
	"/budget/overview":      "app-budget-overview ui-stat-tile",
	"/budget/spending":      "app-budget-spending ui-panel",
	"/budget/fiscal-health": "app-budget-fiscal-health ui-panel",
	"/budget/departments":   "app-budget-demands-table ui-panel",
	"/budget/revisions":     "app-budget-revisions ui-stat-tile",
	"/budget/works":         "app-budget-works ui-stat-tile",
	"/budget/local":         "app-budget-local ui-data-table",
	"/budget/sources":       "app-budget-sources ui-panel",
}

// seoCr mirrors formatCr in budget-state.store.ts.
func seoCr(v float64) string {
	if math.Abs(v) >= 100000 {
		return fmt.Sprintf("₹%.2f L cr", v/100000)
	}
	return "₹" + seoThousands(int(math.Round(v))) + " cr"
}

func seoCrPtr(v *float64) string {
	if v == nil {
		return "—"
	}
	return seoCr(*v)
}

func seoPct(v float64) string { return fmt.Sprintf("%.1f%%", v) }

func seoPctPtr(v *float64) string {
	if v == nil {
		return "—"
	}
	return seoPct(*v)
}

// btf is bt with {placeholders}.
func (l seoI18n) btf(key string, params map[string]string) string {
	return seoFill(l.bt(key), params)
}

var seoMonthsTA = [...]string{"ஜனவரி", "பிப்ரவரி", "மார்ச்", "ஏப்ரல்", "மே", "ஜூன்", "ஜூலை", "ஆகஸ்ட்", "செப்டம்பர்", "அக்டோபர்", "நவம்பர்", "டிசம்பர்"}

// seoMonth writes "2026-11" as "November 2026".
func seoMonth(month string, l seoI18n) string {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}
	if l.ta {
		return seoMonthsTA[t.Month()-1] + " " + strconv.Itoa(t.Year())
	}
	return t.Format("January 2006")
}

var seoRevisedBudget = regexp.MustCompile(`(?i)revised|\brbe\b`)

// addBudgetPage writes the body of one /budget page. The hub's own heading and
// the links are worth showing even when the figures cannot be read.
func (h *SEOHeadHandler) addBudgetPage(ctx context.Context, p *seoPage, path string, l seoI18n) {
	if h.budget == nil {
		return
	}
	fy, err := h.budget.LatestFiscalYear(ctx)
	var ov *store.BudgetOverview
	if err == nil && fy != "" {
		ov, err = h.budget.Overview(ctx, fy)
	}
	if err != nil || ov == nil || ov.State == nil {
		if err != nil {
			slog.Error("seo budget", "error", err)
		}
		p.retry = true
		return
	}
	ov = store.PublicBudgetOverview(ov)
	st := ov.State
	short, stage := "BE", "Budget Estimate (BE)"
	if seoRevisedBudget.MatchString(st.Note + " " + st.SecondarySourceURL) {
		short, stage = "RBE", "Revised Budget Estimate (RBE)"
	}
	year := "?year=" + fy
	d := &seoRecordBodyData{
		Title: l.bt("Tamil Nadu budget — where the money goes"),
		Intro: l.btf("Published {stage} figures, mapped demand allocations and evidence-linked delivery updates. Unverified reports are excluded from public totals.", map[string]string{"stage": l.bt(stage)}),
		Until: seoBudgetUntil[path],
		Link:  seoLink{seoHref("/announcements", l), l.bt("Track budget announcements and delivery")},
		Data:  []string{"/api/v1/budget/years", "/api/v1/budget" + year},
	}
	if !l.ta {
		d.TitleLocal = "தமிழ்நாடு பட்ஜெட்"
	}
	d.Source = &seoSourceLine{Label: l.bt("As of"), Value: short + " " + fy}
	if st.SourceURL != "" {
		name := "Citizen Budget"
		if strings.Contains(st.SourceURL, "/budget-highlights/") {
			name = "Budget highlights"
		}
		d.Source.Links = append(d.Source.Links, seoLink{st.SourceURL, l.bt(name)})
	}
	if st.SecondarySourceURL != "" {
		d.Source.Links = append(d.Source.Links, seoLink{st.SecondarySourceURL, l.bt("Final RBE speech")})
	}
	d.Source.Links = append(d.Source.Links, seoLink{"", l.bt("Figure types:") + " " + strings.Join([]string{l.bt("Published estimate"), l.bt("Mapped allocation"), l.bt("Evidence-linked actual")}, ", ")})
	for _, t := range seoBudgetTabs {
		d.Tabs = append(d.Tabs, seoTab{seoLink{seoHref(t.URL, l), l.bt(t.Label)}, t.URL == path})
	}
	p.Body = d

	switch path {
	case "/budget/overview", "/budget/spending":
		d.Data = append(d.Data, "/api/v1/budget/monthly-actuals"+year)
		m, merr := h.budget.MonthlyActuals(ctx, fy)
		if err = merr; err != nil {
			m = nil
		}
		if path == "/budget/overview" {
			d.Sections = seoBudgetOverview(ov, m, short, l)
		} else {
			d.Sections = seoBudgetSpending(ov, m, l)
		}
	case "/budget/fiscal-health":
		d.Sections = seoBudgetFiscal(ov, short, l)
	case "/budget/departments":
		var list []store.BudgetDemand
		if list, err = h.budget.ListDemands(ctx, fy, "RBE", ""); err == nil {
			d.Data = append(d.Data, "/api/v1/budget/demands"+year+"&version=RBE")
			d.Sections = seoBudgetDemands(list, l)
		}
	case "/budget/revisions":
		var list []store.BudgetRevisionMetric
		if list, err = h.budget.ListRevisions(ctx, fy); err == nil {
			d.Data = append(d.Data, "/api/v1/budget/transparency"+year)
			d.LeadTitle = l.bt("What changed after the interim budget?")
			d.Lead = l.bt("This comparison view keeps unavailable demand-book amounts blank and marks combined parent allocations so citizens do not double-count them.")
			d.Sections = seoBudgetRevisions(list, l)
		}
	case "/budget/works":
		d.Data = append(d.Data, "/api/v1/budget/works-books?sort=rbe&offset=0&limit=25")
		var page *WorksBooksPage
		if page, err = worksBooksPage(seoDemandYear, worksQuery{sort: "rbe", limit: 25}); err == nil && page != nil {
			d.Sections = seoBudgetWorks(page, l)
		}
	case "/budget/local":
		var list []store.BudgetDistrictSummary
		if list, err = h.budget.ListDistricts(ctx, fy); err == nil {
			d.Data = append(d.Data, "/api/v1/budget/districts"+year)
			d.LeadTitle = l.bt("My district budget")
			d.Lead = l.bt("See the announcements whose speech wording names your district, including multi-district programmes, exact named-item amounts and verified works. A complete district budget is never inferred from a statewide total.")
			d.Sections = seoBudgetDistricts(list, l)
		}
	case "/budget/sources":
		d.Data = append(d.Data, "/api/v1/budget/source-index")
		d.LeadTitle = l.bt("Where every figure comes from")
		d.Lead = l.bt("Every figure on Budget & Spending is read from an official document. Download the data as CSV, or open the document it came from.")
	}
	if err != nil {
		slog.Error("seo budget page", "path", path, "error", err)
		p.retry = true
	}
}

func seoIndicator(m *store.MonthlyActualsResponse, key string) (*store.MonthlyIndicator, string) {
	if m == nil || len(m.Months) == 0 {
		return nil, ""
	}
	last := m.Months[len(m.Months)-1]
	for i := range last.Indicators {
		if last.Indicators[i].Key == key {
			return &last.Indicators[i], last.Month
		}
	}
	return nil, last.Month
}

func seoOfGSDP(v float64, st *store.StateBudget, l seoI18n) string {
	if v == 0 || st.GSDP <= 0 {
		return ""
	}
	return seoPct(math.Abs(v)*100/st.GSDP) + " " + l.bt("of GSDP")
}

func seoBudgetOverview(ov *store.BudgetOverview, m *store.MonthlyActualsResponse, short string, l seoI18n) []seoRecordSection {
	st := ov.State
	top := seoRecordSection{Bare: true, Tiles: []seoTile{{l.bt("Budget for the year"), seoCr(ov.TotalOutlay),
		l.btf("{stage} total outlay, {year}", map[string]string{"stage": short, "year": ov.FiscalYear})}}}
	for _, k := range []struct{ key, label string }{
		{"total_expenditure", "Spent so far"}, {"revenue_receipts", "Revenue received so far"}, {"fiscal_balance", "Borrowed so far"},
	} {
		i, month := seoIndicator(m, k.key)
		if i == nil || i.Actual == nil {
			continue
		}
		hint := ""
		switch {
		case k.key == "fiscal_balance":
			hint = l.btf("Fiscal deficit to {month}; {planned} planned for the year", map[string]string{"month": seoMonth(month, l), "planned": seoCr(math.Abs(i.BudgetEstimate))})
		case i.PctOfBudget == nil:
			hint = l.btf("to the end of {month}", map[string]string{"month": seoMonth(month, l)})
		default:
			hint = l.btf("{pct}% of the year’s budget, to the end of {month}", map[string]string{"pct": fmt.Sprintf("%.1f", *i.PctOfBudget), "month": seoMonth(month, l)})
		}
		top.Tiles = append(top.Tiles, seoTile{l.bt(k.label), seoCr(math.Abs(*i.Actual)), hint})
	}
	out := []seoRecordSection{top}
	if st.OutstandingDebt > 0 {
		s := seoRecordSection{Heading: l.bt("Official state fiscal position"), Tiles: []seoTile{
			{l.bt("Outstanding debt"), seoCr(st.OutstandingDebt), seoOfGSDP(st.OutstandingDebt, st, l)},
			{l.bt("Revenue deficit"), seoCr(ov.RevenueDeficit), seoOfGSDP(ov.RevenueDeficit, st, l)},
			{l.bt("Fiscal deficit"), seoCr(ov.FiscalDeficit), seoOfGSDP(ov.FiscalDeficit, st, l)},
			{l.bt("Revenue receipts"), seoCr(ov.RevenueReceipts), ""},
			{l.bt("GSDP"), seoCr(st.GSDP), ""},
		}}
		if st.GrossBorrowingsAvailable {
			s.Tiles = append(s.Tiles, seoTile{l.bt("Gross borrowings planned"), seoCr(st.GrossBorrowings), ""})
		}
		if st.NetPublicDebtIncreaseAvailable {
			s.Tiles = append(s.Tiles, seoTile{l.bt("Net public-debt increase"), seoCr(st.NetPublicDebtIncrease), ""})
		}
		out = append(out, s)
	}
	if st.Salaries > 0 {
		from := [][2]any{{"Own tax", st.OwnTaxRevenue}, {"Central devolution", st.CentralTaxShare}, {"Own non-tax", st.OwnNonTaxRevenue}, {"Grants", st.GrantsInAid}}
		title := "Published revenue sources"
		if st.GrossBorrowingsAvailable {
			from, title = append(from, [2]any{"Public debt", st.GrossBorrowings}), "How ₹1 is mobilised"
		}
		out = append(out,
			seoRecordSection{Heading: l.bt("Where the money comes from & goes"), Note: l.bt(title), Table: seoAmounts(from, l)},
			seoRecordSection{Heading: l.bt("How planned outlay is used"), Table: seoAmounts([][2]any{
				{"Subsidies", st.Subsidies}, {"Salaries", st.Salaries}, {"Interest payments", st.InterestPayments}, {"Capital expenditure", st.CapitalExpenditure},
				{"Debt repayment", st.DebtRepayment}, {"Pensions", st.Pensions}, {"Operations & maintenance", st.OperationsMaintenance}, {"Loan disbursals", st.LoansDisbursed},
			}, l)})
	}
	return out
}

// seoAmounts is a two-column table: what, and how much.
func seoAmounts(rows [][2]any, l seoI18n) *seoTable {
	t := &seoTable{}
	for _, r := range rows {
		t.Rows = append(t.Rows, seoRow{Label: l.bt(r[0].(string)), Cells: []string{seoCr(r[1].(float64))}})
	}
	return t
}

// seoMonthlyRows are the rows of the CAG table (TABLE_KEYS + LABELS in
// budget-monthly-actuals.component.ts).
var seoMonthlyRows = [][2]string{
	{"revenue_receipts", "Revenue receipts"}, {"tax_revenue", "Tax revenue (incl. share of Union taxes)"}, {"non_tax_revenue", "Non-tax revenue"},
	{"grants_in_aid", "Grants from the Union"}, {"borrowings", "Borrowings and other liabilities"}, {"revenue_expenditure", "Revenue expenditure"},
	{"interest", "Interest payments"}, {"salaries", "Salaries and wages"}, {"pension", "Pensions"}, {"subsidy", "Subsidies"},
	{"capital_expenditure", "Capital expenditure"}, {"loans_disbursed", "Loans and advances given"},
	{"revenue_balance", "Revenue deficit (−)"}, {"fiscal_balance", "Fiscal deficit (−)"},
}

func seoBudgetSpending(ov *store.BudgetOverview, m *store.MonthlyActualsResponse, l seoI18n) []seoRecordSection {
	var out []seoRecordSection
	if m != nil && len(m.Months) > 0 {
		last := m.Months[len(m.Months)-1]
		s := seoRecordSection{Heading: l.bt("Spending so far this year"), Note: l.bt("Actuals to the end of") + " " + seoMonth(last.Month, l), Notice: l.bt(m.BudgetBasis),
			Table: &seoTable{Head: []string{l.bt("Item"), l.bt("Budget estimate"), l.bt("Actual to date"), l.bt("% of budget"), l.bt("Same period last year")}}}
		for _, k := range []string{"revenue_receipts", "revenue_expenditure", "capital_expenditure"} {
			i, _ := seoIndicator(m, k)
			if i == nil || i.Actual == nil {
				continue
			}
			hint := ""
			if i.PctOfBudget != nil {
				hint = seoPct(*i.PctOfBudget) + " " + l.bt("of budget")
			}
			for _, r := range seoMonthlyRows {
				if r[0] == k {
					s.Tiles = append(s.Tiles, seoTile{l.bt(r[1]), seoCr(*i.Actual), hint})
				}
			}
		}
		if i, _ := seoIndicator(m, "fiscal_balance"); i != nil && i.Actual != nil {
			s.Tiles = append(s.Tiles, seoTile{l.bt("Fiscal deficit so far"), seoCr(math.Abs(*i.Actual)), l.bt("Budgeted for the year") + ": " + seoCr(math.Abs(i.BudgetEstimate))})
		}
		for _, r := range seoMonthlyRows {
			i, _ := seoIndicator(m, r[0])
			if i == nil {
				continue
			}
			actual := l.bt("Being compiled")
			if i.Actual != nil {
				actual = seoCr(math.Abs(*i.Actual))
			}
			s.Table.Rows = append(s.Table.Rows, seoRow{Label: l.bt(r[1]), Cells: []string{seoCr(math.Abs(i.BudgetEstimate)), actual, seoPctPtr(i.PctOfBudget), seoPctPtr(i.PrevYearPct)}})
		}
		out = append(out, s)
	}
	st := ov.State
	if st.Salaries <= 0 {
		return out
	}
	out = append(out, seoRecordSection{Heading: l.bt("State's own-tax revenue breakdown"), Table: seoAmounts([][2]any{
		{"Commercial taxes (GST/VAT)", st.TaxCommercial}, {"State excise", st.TaxExcise}, {"Stamps & registration", st.TaxStamps},
		{"Motor vehicles", st.TaxVehicles}, {"Others", st.TaxOther},
	}, l)})
	if ov.TotalOutlay > 0 {
		out = append(out, seoRecordSection{Heading: l.bt("Capital vs revenue budget"), Table: seoAmounts([][2]any{
			{"Revenue expenditure", st.RevenueExpenditure}, {"Capital expenditure", st.CapitalExpenditure}, {"Net loans disbursed", st.LoansDisbursed},
		}, l)})
	}
	if len(ov.SectorAllocations) > 0 {
		t := &seoTable{}
		for _, a := range ov.SectorAllocations {
			t.Rows = append(t.Rows, seoRow{Label: a.Sector, Cells: []string{seoCr(a.Allocation)}})
		}
		out = append(out, seoRecordSection{Heading: l.bt("Budget allocations by major sector"), Table: t})
	}
	return out
}

func seoBudgetFiscal(ov *store.BudgetOverview, short string, l seoI18n) []seoRecordSection {
	st := ov.State
	if st.GSDP <= 0 {
		return nil
	}
	at := map[string]string{"stage": short}
	out := []seoRecordSection{{
		Heading: l.bt("Published fiscal indicators"), Note: short + " " + l.bt("ratios with source-stage labels") + " · " + ov.FiscalYear,
		Facts: []seoTile{
			{l.bt("Fiscal deficit"), seoOfGSDP(ov.FiscalDeficit, st, l), l.btf("The selected {stage} reports this fiscal-deficit ratio. This dashboard does not independently determine statutory compliance.", at)},
			{l.bt("Revenue deficit"), seoOfGSDP(ov.RevenueDeficit, st, l), l.bt("Revenue expenditure exceeds revenue receipts by the published amount; this is a fiscal pressure indicator, not an audit finding.")},
			{l.bt("Outstanding debt"), seoOfGSDP(st.OutstandingDebt, st, l), l.btf("This is the selected year-end liability estimate stated in the {stage}, shown without an unsupported pass/fail threshold.", at)},
		},
	}}
	if st.OutstandingDebt > 0 && st.WhitePaperDirectLiability > 0 && st.MajorPSUDebt > 0 {
		out = append(out, seoRecordSection{Heading: l.bt("Liability measures from different source periods"), Table: seoAmounts([][2]any{
			{"2026-27 RBE closing liability", st.OutstandingDebt}, {"Direct state liability at 31 March 2026", st.WhitePaperDirectLiability},
			{"Major PSU debt at 31 March 2026", st.MajorPSUDebt},
		}, l)})
	}
	return out
}

func seoBudgetDemands(list []store.BudgetDemand, l seoI18n) []seoRecordSection {
	t := &seoTable{Head: []string{l.bt("Demand"), l.bt("Revenue"), l.bt("Capital"), l.bt("Total"), l.bt("vs RE 2025-26")}}
	var all, charges float64
	for _, d := range list {
		if d.BookTotal == nil {
			continue
		}
		who, change := d.DepartmentName, "—"
		if d.StatewideCharge {
			who = l.bt("Statewide charge")
		}
		if d.NetRBE2026_27 != nil {
			all += *d.NetRBE2026_27
			if d.StatewideCharge {
				charges += *d.NetRBE2026_27
			}
			if d.NetRE2025_26 != nil && *d.NetRE2025_26 > 0 {
				change = fmt.Sprintf("%+.1f%%", (*d.NetRBE2026_27-*d.NetRE2025_26)*100 / *d.NetRE2025_26)
			}
		}
		t.Rows = append(t.Rows, seoRow{
			Label: seoDemandName(d.DemandTitle, l), URL: seoHref(seoBudgetDemandPrefix+strconv.Itoa(d.DemandNo), l), Sub: who,
			Cells: []string{seoCrPtr(d.BookRevenue), seoCrPtr(d.BookCapital), seoCrPtr(d.BookTotal), change},
		})
	}
	if len(t.Rows) == 0 {
		return nil
	}
	return []seoRecordSection{{Heading: l.bt("Demands for grants 2026-27"), Count: len(t.Rows), Table: t, Tiles: []seoTile{
		{l.bt("All demands (net)"), seoCr(all), ""}, {l.bt("Department programmes"), seoCr(all - charges), ""},
		{l.bt("Pension, interest and debt repayment"), seoCr(charges), l.bt("Statewide charges administered by the Finance Department")},
	}}}
}

func seoBudgetRevisions(list []store.BudgetRevisionMetric, l seoI18n) []seoRecordSection {
	if len(list) == 0 {
		return nil
	}
	t := &seoTable{Head: []string{l.bt("Metric"), "IBE", "RBE", l.bt("Change")}}
	for _, m := range list {
		sign := ""
		if m.Change >= 0 {
			sign = "+"
		}
		t.Rows = append(t.Rows, seoRow{Label: m.Label, Cells: []string{seoCr(m.IBEValue), seoCr(m.RBEValue), sign + seoCr(m.Change) + " (" + seoPct(m.PercentChange) + ")"}})
	}
	return []seoRecordSection{{Heading: l.bt("RBE versus IBE fiscal position"), Note: l.bt("Every headline delta is traceable to the reviewed source figures."), Table: t}}
}

func seoBudgetWorks(page *WorksBooksPage, l seoI18n) []seoRecordSection {
	works, heads, ok, rbe := 0, 0, 0, 0.0
	for _, b := range page.Books {
		works, heads, ok, rbe = works+b.Works, heads+b.Heads, ok+b.HeadsReconciled, rbe+b.RBE2026
	}
	t := &seoTable{Head: []string{l.bt("Works"), l.bt("Estimate"), l.bt("Revised budget 2026-27")}}
	for _, w := range page.Items {
		t.Rows = append(t.Rows, seoRow{Label: w.Title, Sub: w.Division, Cells: []string{seoCrPtr(w.Estimate), seoCrPtr(w.RBE2026)}})
	}
	return []seoRecordSection{{
		Heading: l.bt("Works in the budget"),
		Note:    l.bt("Every work listed in the 2026-27 works books of Public Works (buildings), Highways and Water Resources: its estimate, what was spent to 31 March 2025, and what this year’s budget gives it."),
		Tiles: []seoTile{
			{l.bt("Works listed"), seoThousands(works), l.bt("Across the three works books")},
			{l.bt("Revised budget 2026-27"), seoCr(rbe), l.bt("For these works, in the revised budget")},
			{l.bt("Account heads that add up"), strconv.Itoa(ok) + " / " + strconv.Itoa(heads), l.bt("Works under a head match its printed total")},
		},
		Table: t,
	}}
}

func seoBudgetDistricts(list []store.BudgetDistrictSummary, l seoI18n) []seoRecordSection {
	t := &seoTable{Head: []string{l.bt("District"), l.bt("Mapped announcements"), l.bt("Shared announcements")}}
	for _, d := range list {
		t.Rows = append(t.Rows, seoRow{Label: d.DistrictName, URL: seoHref("/districts/"+d.DistrictSlug, l),
			Cells: []string{strconv.Itoa(d.DistrictAnnouncementCount), strconv.Itoa(d.SharedAnnouncementCount)}})
	}
	return []seoRecordSection{{Heading: l.btf("{n}-district announcement and allocation coverage", map[string]string{"n": strconv.Itoa(len(list))}), Table: t}}
}

// ---- One demand for grants ------------------------------------------------

// seoDemandPage is nil when the year's books have no such demand.
func (h *SEOHeadHandler) seoDemandPage(ctx context.Context, no int, l seoI18n) (*seoPage, error) {
	if h.budget == nil {
		return &seoPage{Title: l.t("Demand for grants"), Path: seoBudgetDemandPrefix + strconv.Itoa(no), Type: "article"}, nil
	}
	d, err := h.budget.DemandDetail(ctx, seoDemandYear, no)
	if errors.Is(err, store.ErrNotFound) || err == nil && d == nil {
		return seoNotFound(), nil
	}
	if err != nil {
		return nil, err
	}
	name := seoDemandName(d.DemandTitle, l)
	at := map[string]string{"name": name, "year": seoDemandYear, "amount": seoCrPtr(d.BookTotal)}
	p := &seoPage{
		Title:       l.btf("{name} budget {year}, Tamil Nadu", at),
		Description: seoClip(l.btf("{name} in the Tamil Nadu budget {year}: {amount} in the revised budget. Revenue, capital, who spends it and the change since 2024-25.", at), 158),
		Path:        seoBudgetDemandPrefix + strconv.Itoa(no), Type: "article",
	}
	b := &seoRecordBodyData{
		Crumbs: []seoLink{{seoHref("/budget/overview", l), l.bt("Budget & spending")}, {seoHref("/budget/departments", l), l.bt("Departments")}, {"", name}},
		Title:  l.btf("{name} budget {year}", at),
		Place:  l.bt("Demand") + " " + strconv.Itoa(no),
		Data:   []string{seoDemandAPI(no)},
		Sections: []seoRecordSection{
			{Bare: true, Tiles: []seoTile{
				{l.bt("Total (RBE 2026-27)"), seoCrPtr(d.BookTotal), ""}, {l.bt("Revenue"), seoCrPtr(d.BookRevenue), ""},
				{l.bt("Capital"), seoCrPtr(d.BookCapital), ""}, {l.bt("Loans"), seoCrPtr(d.BookLoan), ""},
				{l.bt("Charged (not voted)"), seoCrPtr(d.BookCharged), l.bt("Spent without an Assembly vote, e.g. debt and constitutional posts")},
			}},
			{Heading: l.bt("Four-year trend (net expenditure)"), Tiles: []seoTile{
				{l.bt("Accounts 2024-25"), seoCrPtr(d.NetAccounts2024_25), ""}, {l.bt("Revised Estimate 2025-26"), seoCrPtr(d.NetRE2025_26), ""},
				{l.bt("Interim Budget 2026-27"), seoCrPtr(d.NetIBE2026_27), ""}, {l.bt("Revised Budget 2026-27"), seoCrPtr(d.NetRBE2026_27), ""},
			}},
		},
	}
	if !l.ta {
		b.TitleLocal = seoDemandName(d.DemandTitle, seoI18n{ta: true})
	}
	if d.StatewideCharge {
		b.Place += " · " + l.bt("Statewide charge administered by the Finance Department")
	} else {
		b.Place += " · " + l.bt("Administered by")
		b.Office = seoLink{seoHref("/departments/"+d.DepartmentSlug+"/budget", l), d.DepartmentName}
	}
	if len(d.Units) > 0 {
		t := &seoTable{Head: []string{l.bt("Head of department"), l.bt("Revenue"), l.bt("Capital"), l.bt("Total (incl. loans and charged)")}}
		for _, u := range d.Units {
			t.Rows = append(t.Rows, seoRow{Label: u.Name, Cells: []string{seoCr(u.VotedRevenue), seoCr(u.VotedCapital), seoCr(u.Total)}})
		}
		b.Sections = append(b.Sections, seoRecordSection{Heading: l.bt("Heads of department"), Count: len(d.Units), Table: t})
	}
	if len(d.Heads) > 0 {
		t := &seoTable{Head: []string{l.bt("Major head"), l.bt("Accounts 2024-25"), l.bt("RE 2025-26"), l.bt("IBE 2026-27"), l.bt("RBE 2026-27")}}
		for _, m := range d.Heads {
			t.Rows = append(t.Rows, seoRow{Label: m.MajorHead + " · " + m.Name, Cells: []string{seoCr(m.Accounts), seoCr(m.Revised), seoCr(m.Interim), seoCr(m.RevisedBud)}})
		}
		b.Sections = append(b.Sections, seoRecordSection{Heading: l.bt("By major head (net)"), Count: len(d.Heads), Table: t})
	}
	if d.SourceURL != "" {
		b.Foot = &seoSourceLine{Label: l.bt("As of"), Value: "RBE 2026-27", Links: []seoLink{{d.SourceURL, l.bt("Demand book") + " " + strconv.Itoa(no)}}}
	}
	p.Body = b
	return p, nil
}

func seoDemandAPI(no int) string {
	return "/api/v1/budget/demands/" + strconv.Itoa(no) + "?year=" + seoDemandYear
}

// seoDemandName mirrors demandName in budget-demand-names.ts: the books print
// "SCHOOL EDUCATION DEPARTMENT" and "POLICE (Home, … Department)".
func seoDemandName(title string, l seoI18n) string {
	if i := strings.Index(title, " ("); i > 0 {
		title = title[:i]
	}
	small := map[string]bool{"and": true, "of": true, "on": true, "for": true, "the": true, "to": true, "in": true, "or": true, "by": true}
	words := strings.Fields(strings.ToLower(title))
	for i, w := range words {
		if i == 0 || !small[w] {
			words[i] = seoCapitalize(w)
		}
	}
	name := strings.Join(words, " ")
	name = strings.TrimPrefix(strings.TrimPrefix(name, "Department for the "), "Department of ")
	if name != "Public Department" {
		name = strings.TrimSuffix(name, " Department")
	}
	if ta, ok := seoDemandTA[name]; ok && l.ta {
		return ta
	}
	return name
}

// seoCapitalize raises the first a–z letter.
func seoCapitalize(w string) string {
	for i := 0; i < len(w); i++ {
		if w[i] >= 'a' && w[i] <= 'z' {
			return w[:i] + strings.ToUpper(w[i:i+1]) + w[i+1:]
		}
	}
	return w
}
