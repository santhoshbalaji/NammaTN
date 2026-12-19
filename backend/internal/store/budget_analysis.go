package store

import (
	"context"
	"fmt"
	"sort"
)

// ---- Budget analysis & insights -------------------------------------------
// A consolidated analytics layer over the department budget + quarterly ledger:
// state-wide totals, the debt trajectory, department rankings, and a set of
// auto-generated plain-language insights. All money is in ₹ crore.

// QuarterTrend is one quarter's consolidated movement across every department.
type QuarterTrend struct {
	Quarter         int     `json:"quarter"`
	Income          float64 `json:"income"`
	Expenditure     float64 `json:"expenditure"`
	DebtRaised      float64 `json:"debtRaised"`
	DebtRepaid      float64 `json:"debtRepaid"`
	OutstandingDebt float64 `json:"outstandingDebt"` // consolidated running balance
}

// DeptStat is a department ranked by one analysis metric.
type DeptStat struct {
	Slug  string  `json:"slug"`
	Name  string  `json:"name"`
	Value float64 `json:"value"`
	Note  string  `json:"note,omitempty"`
}

// Insight is one auto-generated finding. Kind drives the UI accent.
type Insight struct {
	Kind string `json:"kind"` // good | watch | alert | info
	Text string `json:"text"`
}

// BudgetAnalysis is the consolidated analytics + insights payload for a year.
type BudgetAnalysis struct {
	FiscalYear                    string `json:"fiscalYear"`
	DepartmentCount               int    `json:"departmentCount"`
	EvidenceLinkedDepartmentCount int    `json:"evidenceLinkedDepartmentCount"`

	TotalAllocated   float64 `json:"totalAllocated"`
	TotalIncome      float64 `json:"totalIncome"`
	TotalExpenditure float64 `json:"totalExpenditure"`
	Utilisation      float64 `json:"utilisation"`
	RevenueBalance   float64 `json:"revenueBalance"` // income − expenditure

	OpeningDebt   float64 `json:"openingDebt"` // consolidated
	TotalBorrowed float64 `json:"totalBorrowed"`
	TotalRepaid   float64 `json:"totalRepaid"`
	NetBorrowing  float64 `json:"netBorrowing"`
	ClosingDebt   float64 `json:"closingDebt"`
	DebtChangePct float64 `json:"debtChangePct"`

	Quarterly []QuarterTrend `json:"quarterly"`

	TopSpenders          []DeptStat `json:"topSpenders"`
	HighestUtilisation   []DeptStat `json:"highestUtilisation"`
	BiggestDebtIncrease  []DeptStat `json:"biggestDebtIncrease"`
	BiggestDebtReduction []DeptStat `json:"biggestDebtReduction"`

	Insights []Insight `json:"insights"`

	// FiscalTrend is the 8-year trajectory (2019-20 → 2026-27) of TN's key fiscal
	// indicators sourced from CAG Audit Reports (actuals) and the TN Budget (RE/BE).
	// The same trend is returned for every fiscal year — it is state-wide context,
	// not specific to the queried year.
	FiscalTrend []TrendPoint `json:"fiscalTrend"`
}

// Analyze computes the consolidated analytics + insights for a financial year.
func (s *BudgetStore) Analyze(ctx context.Context, fy string) (*BudgetAnalysis, error) {
	depts, err := s.ListDepartments(ctx, fy)
	if err != nil {
		return nil, err
	}
	a := &BudgetAnalysis{FiscalYear: fy, DepartmentCount: len(depts)}
	for _, d := range depts {
		a.TotalAllocated += d.Allocated
		a.TotalIncome += d.SourceLinkedIncome
		a.TotalExpenditure += d.SourceLinkedSpentToDate
		a.TotalBorrowed += d.SourceLinkedBorrowed
		a.TotalRepaid += d.SourceLinkedRepaid
		if d.ActualsEvidenceStatus == "source_linked" || d.ActualsEvidenceStatus == "mixed" {
			a.EvidenceLinkedDepartmentCount++
		}
	}
	a.NetBorrowing = a.TotalBorrowed - a.TotalRepaid
	a.ClosingDebt = a.OpeningDebt + a.NetBorrowing
	a.RevenueBalance = a.TotalIncome - a.TotalExpenditure
	if a.TotalAllocated > 0 {
		a.Utilisation = a.TotalExpenditure * 100 / a.TotalAllocated
	}
	if a.OpeningDebt > 0 {
		a.DebtChangePct = (a.ClosingDebt - a.OpeningDebt) * 100 / a.OpeningDebt
	}

	if a.Quarterly, err = s.quarterlyTrend(ctx, fy, a.OpeningDebt); err != nil {
		return nil, err
	}

	a.TopSpenders = topBy(depts, 5,
		func(d DepartmentBudget) float64 { return d.SourceLinkedSpentToDate },
		func(d DepartmentBudget) string {
			return fmt.Sprintf("%.0f%% of mapped allocation", sourceLinkedUtilisation(d))
		})
	a.HighestUtilisation = topBy(depts, 5,
		func(d DepartmentBudget) float64 { return sourceLinkedUtilisation(d) },
		func(d DepartmentBudget) string {
			return crNote(d.SourceLinkedSpentToDate) + " source-linked expenditure"
		})
	a.BiggestDebtIncrease = topBy(depts, 5,
		func(d DepartmentBudget) float64 { return d.SourceLinkedBorrowed - d.SourceLinkedRepaid },
		func(d DepartmentBudget) string { return crNote(d.SourceLinkedBorrowed) + " source-linked borrowing" })
	a.BiggestDebtReduction = topBy(depts, 5,
		func(d DepartmentBudget) float64 { return d.SourceLinkedRepaid - d.SourceLinkedBorrowed },
		func(d DepartmentBudget) string { return crNote(d.SourceLinkedRepaid) + " source-linked repayment" })

	a.Insights = buildInsights(a, depts)

	// Populate the multi-year fiscal trajectory (same for every year — state context).
	if trend, terr := s.listTrend(ctx); terr == nil {
		a.FiscalTrend = trend
	}
	// If the trend table is empty (fresh DB before EnsureTrend runs) leave the
	// field as nil rather than returning an error — the dashboard degrades gracefully.

	return a, nil
}

// quarterlyTrend rolls every department's quarter into a state-wide series and
// threads the consolidated outstanding-debt balance through it.
func (s *BudgetStore) quarterlyTrend(ctx context.Context, fy string, openingDebt float64) ([]QuarterTrend, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT quarter, COALESCE(SUM(income),0), COALESCE(SUM(expenditure),0),
		       COALESCE(SUM(debt_raised),0), COALESCE(SUM(debt_repaid),0)
		FROM budget_quarters
		WHERE fiscal_year=$1 AND NULLIF(BTRIM(source_url),'') IS NOT NULL
		GROUP BY quarter`, fy)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byQ := map[int]QuarterTrend{}
	for rows.Next() {
		var t QuarterTrend
		if err := rows.Scan(&t.Quarter, &t.Income, &t.Expenditure, &t.DebtRaised, &t.DebtRepaid); err != nil {
			return nil, err
		}
		byQ[t.Quarter] = t
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]QuarterTrend, 0, 4)
	running := openingDebt
	for q := 1; q <= 4; q++ {
		t, ok := byQ[q]
		if !ok {
			t = QuarterTrend{Quarter: q}
		}
		running += t.DebtRaised - t.DebtRepaid
		t.OutstandingDebt = running
		out = append(out, t)
	}
	return out, nil
}

// topBy ranks departments by a metric (descending), dropping non-positive values,
// and returns the top n with a human note.
func topBy(depts []DepartmentBudget, n int, value func(DepartmentBudget) float64, note func(DepartmentBudget) string) []DeptStat {
	stats := make([]DeptStat, 0, len(depts))
	for _, d := range depts {
		v := value(d)
		if v <= 0 {
			continue
		}
		stats = append(stats, DeptStat{Slug: d.DepartmentSlug, Name: d.DepartmentName, Value: v, Note: note(d)})
	}
	sort.Slice(stats, func(i, j int) bool { return stats[i].Value > stats[j].Value })
	if len(stats) > n {
		stats = stats[:n]
	}
	return stats
}

func buildInsights(a *BudgetAnalysis, depts []DepartmentBudget) []Insight {
	ins := []Insight{}

	// Debt trajectory — the headline of the ledger model.
	if a.OpeningDebt > 0 || a.ClosingDebt > 0 || a.TotalBorrowed > 0 {
		switch {
		case a.NetBorrowing > 0:
			ins = append(ins, Insight{"watch", fmt.Sprintf(
				"Outstanding debt rose %s (%.1f%%) to %s — %s borrowed against %s repaid.",
				crNote(a.NetBorrowing), a.DebtChangePct, crNote(a.ClosingDebt), crNote(a.TotalBorrowed), crNote(a.TotalRepaid))})
		case a.NetBorrowing < 0:
			ins = append(ins, Insight{"good", fmt.Sprintf(
				"Outstanding debt fell %s to %s — %s repaid against %s borrowed.",
				crNote(-a.NetBorrowing), crNote(a.ClosingDebt), crNote(a.TotalRepaid), crNote(a.TotalBorrowed))})
		default:
			ins = append(ins, Insight{"info", fmt.Sprintf("Outstanding debt held flat at %s.", crNote(a.ClosingDebt))})
		}
	}

	if len(a.BiggestDebtReduction) > 0 {
		r := a.BiggestDebtReduction[0]
		ins = append(ins, Insight{"good", fmt.Sprintf("%s reduced its debt the most — a net %s repaid.", r.Name, crNote(r.Value))})
	}

	if a.TotalIncome > 0 || a.TotalExpenditure > 0 {
		if a.RevenueBalance >= 0 {
			ins = append(ins, Insight{"good", fmt.Sprintf("Departments reported %s more income than expenditure.", crNote(a.RevenueBalance))})
		} else {
			ins = append(ins, Insight{"watch", fmt.Sprintf("Expenditure exceeded income by %s.", crNote(-a.RevenueBalance))})
		}
	}

	over := 0
	for _, d := range depts {
		if d.Allocated > 0 && sourceLinkedUtilisation(d) >= 90 {
			over++
		}
	}
	if over > 0 {
		ins = append(ins, Insight{"watch", fmt.Sprintf("%d department(s) have spent 90%% or more of their allocation.", over)})
	}

	if len(a.TopSpenders) > 0 {
		t := a.TopSpenders[0]
		ins = append(ins, Insight{"info", fmt.Sprintf("%s is the biggest spender at %s (%s).", t.Name, crNote(t.Value), t.Note)})
	}

	if a.TotalAllocated > 0 {
		if a.EvidenceLinkedDepartmentCount == 0 {
			ins = append(ins, Insight{"info", "No department has published source-linked quarterly actuals for this year. Evidence-missing entries are excluded from public totals."})
		} else {
			ins = append(ins, Insight{"info", fmt.Sprintf("Source-linked expenditure equals %.0f%% of the %s mapped demand allocations.", a.Utilisation, crNote(a.TotalAllocated))})
		}
	}
	return ins
}

func sourceLinkedUtilisation(d DepartmentBudget) float64 {
	if d.Allocated <= 0 {
		return 0
	}
	return d.SourceLinkedSpentToDate * 100 / d.Allocated
}

// crNote formats a ₹-crore figure compactly (lakh-crore for large totals).
func crNote(v float64) string {
	if v >= 100000 {
		return fmt.Sprintf("₹%.2f L cr", v/100000)
	}
	return fmt.Sprintf("₹%.0f cr", v)
}
