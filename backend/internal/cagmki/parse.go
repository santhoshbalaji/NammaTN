// Package cagmki reads the Comptroller and Auditor General's (CAG) "Monthly Key
// Indicators" / Accounts at a Glance for Tamil Nadu: the state's un-audited
// provisional receipts and expenditure to the end of each month, against the
// Budget Estimates column CAG uses. It is the only official in-year spending
// series for the state (department-wise monthly actuals are not published).
package cagmki

import (
	"bytes"
	"errors"
	"fmt"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/ledongthuc/pdf"
)

// Indicator is one line of the Accounts at a Glance table (₹ crore).
type Indicator struct {
	Key            string   `json:"key"`
	Label          string   `json:"label"`
	BudgetEstimate float64  `json:"budgetEstimate"`
	Actual         *float64 `json:"actual"`      // nil while CAG marks it "compilation under progress"
	PctOfBudget    *float64 `json:"pctOfBudget"` // CAG's own percentage
	PrevYearPct    *float64 `json:"prevYearPct"` // same period of the previous year
	Order          int      `json:"order"`
}

// Report is one month's Accounts at a Glance.
type Report struct {
	FiscalYear string      `json:"fiscalYear"` // e.g. "2026-27"
	Month      string      `json:"month"`      // e.g. "2026-07" (end of month)
	SourceURL  string      `json:"sourceUrl"`
	Indicators []Indicator `json:"indicators"`
}

type rule struct {
	key string
	re  *regexp.Regexp
}

// rules map CAG's line labels to stable keys. Only the first match of each key
// is kept, so the sector-wise "(a) Revenue / (b) Capital" rows are ignored.
var rules = []rule{
	{"revenue_receipts", regexp.MustCompile(`(?i)^revenue receipts$`)},
	{"tax_revenue", regexp.MustCompile(`(?i)^tax revenue`)},
	{"sgst", regexp.MustCompile(`(?i)^goods and services? tax`)},
	{"stamps_registration", regexp.MustCompile(`(?i)^stamps and registration`)},
	{"land_revenue", regexp.MustCompile(`(?i)^land revenue$`)},
	{"sales_tax", regexp.MustCompile(`(?i)^taxes on sales`)},
	{"state_excise", regexp.MustCompile(`(?i)^state excise`)},
	{"union_tax_share", regexp.MustCompile("(?i)^state.?s share of union taxes")},
	{"other_taxes", regexp.MustCompile(`(?i)^other taxes and duties`)},
	{"non_tax_revenue", regexp.MustCompile(`(?i)^non-tax revenue`)},
	{"grants_in_aid", regexp.MustCompile(`(?i)^grants-in-aid and contributions`)},
	{"capital_receipts", regexp.MustCompile(`(?i)^capital receipts$`)},
	{"loan_recoveries", regexp.MustCompile(`(?i)^recovery of loans`)},
	{"borrowings", regexp.MustCompile(`(?i)^borrowings(,| and) other liabilities`)},
	{"total_receipts", regexp.MustCompile(`(?i)^total receipts`)},
	{"revenue_expenditure", regexp.MustCompile(`(?i)^revenue expenditure$`)},
	{"interest", regexp.MustCompile(`(?i)^expenditure on interest`)},
	{"salaries", regexp.MustCompile(`(?i)^expenditure on salaries`)},
	{"pension", regexp.MustCompile(`(?i)^expenditure on pension`)},
	{"subsidy", regexp.MustCompile(`(?i)^expenditure on subsidy`)},
	{"capital_expenditure", regexp.MustCompile(`(?i)^capital expenditure$`)},
	{"total_expenditure", regexp.MustCompile(`(?i)^total expenditure$`)},
	{"loans_disbursed", regexp.MustCompile(`(?i)^loans and advances disbursed`)},
	{"revenue_balance", regexp.MustCompile(`(?i)^revenue surplus`)},
	{"fiscal_balance", regexp.MustCompile(`(?i)^fiscal surplus`)},
	{"primary_balance", regexp.MustCompile(`(?i)^primary deficit`)},
}

var (
	lineRe        = regexp.MustCompile(`^\(\w+\)\s*(.+?)\s+\|\s+(-?[\d,]+\.\d+)\s+\|\s+(-?[\d,]+\.\d+|\$)(?:\s+\|\s+(-?[\d.]+))?(?:\s+\|\s+(-?[\d.]+))?\s*$`)
	labelOnlyRe   = regexp.MustCompile(`^\(\w+\)\s*[^|]*[A-Za-z][^|]*$`)
	numbersOnlyRe = regexp.MustCompile(`^(-?[\d,]+\.\d+|\$)(\s+\|\s+.+)?$`)
	monthRe       = regexp.MustCompile(`(?i)as at the end of\s+([a-z]+)\s*-\s*(\d{4})`)
	fyRe          = regexp.MustCompile(`^(20\d\d)\s*-\s*(20\d\d)$`)
	months        = map[string]int{"january": 1, "february": 2, "march": 3, "april": 4, "may": 5, "june": 6,
		"july": 7, "august": 8, "september": 9, "october": 10, "november": 11, "december": 12}
)

// ParsePDF extracts the report from a CAG Accounts at a Glance PDF.
func ParsePDF(data []byte) (*Report, error) {
	r, err := pdf.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return nil, fmt.Errorf("open pdf: %w", err)
	}
	var lines []string
	for i := 1; i <= r.NumPage() && i <= 3; i++ {
		lines = append(lines, pageLines(r.Page(i))...)
	}
	return ParseLines(lines)
}

// pageLines rebuilds visual rows from positioned text runs, joining the cells
// of one row with " | ".
func pageLines(p pdf.Page) []string {
	if p.V.IsNull() {
		return nil
	}
	type run struct {
		x, y, xe float64
		s        string
	}
	var runs []run
	for _, t := range p.Content().Text {
		n := len(runs)
		if n > 0 && math.Abs(runs[n-1].y-t.Y) < 0.5 && t.X >= runs[n-1].x && t.X-runs[n-1].xe < t.FontSize*0.3 {
			runs[n-1].s += t.S
			runs[n-1].xe = t.X + t.W
			continue
		}
		runs = append(runs, run{t.X, t.Y, t.X + t.W, t.S})
	}
	sort.SliceStable(runs, func(a, b int) bool {
		if math.Abs(runs[a].y-runs[b].y) > 2 {
			return runs[a].y > runs[b].y
		}
		return runs[a].x < runs[b].x
	})
	var out, cells []string
	cy := math.Inf(1)
	for _, ru := range runs {
		if !math.IsInf(cy, 1) && math.Abs(ru.y-cy) > 2 {
			out = append(out, strings.Join(cells, " | "))
			cells = nil
		}
		cy = ru.y
		if s := strings.TrimSpace(ru.s); s != "" {
			cells = append(cells, s)
		}
	}
	if len(cells) > 0 {
		out = append(out, strings.Join(cells, " | "))
	}
	return out
}

// ParseLines parses rows already rebuilt as "label | BE | actual | pct | prev".
func ParseLines(lines []string) (*Report, error) {
	rep := &Report{}
	seen := map[string]bool{}
	for _, l := range joinSplitRows(lines) {
		l = strings.TrimSpace(l)
		if rep.Month == "" {
			if m := monthRe.FindStringSubmatch(l); m != nil {
				if mo, ok := months[strings.ToLower(m[1])]; ok {
					rep.Month = fmt.Sprintf("%s-%02d", m[2], mo)
				}
			}
		}
		if rep.FiscalYear == "" {
			if m := fyRe.FindStringSubmatch(l); m != nil {
				rep.FiscalYear = m[1] + "-" + m[2][2:]
			}
		}
		m := lineRe.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		label := strings.TrimSpace(m[1])
		for _, ru := range rules {
			if seen[ru.key] || !ru.re.MatchString(label) {
				continue
			}
			be, err := num(m[2])
			if err != nil {
				return nil, err
			}
			ind := Indicator{Key: ru.key, Label: cleanLabel(label), BudgetEstimate: be, Order: len(rep.Indicators)}
			if m[3] != "$" {
				v, err := num(m[3])
				if err != nil {
					return nil, err
				}
				ind.Actual = &v
			}
			ind.PctOfBudget = optNum(m[4])
			ind.PrevYearPct = optNum(m[5])
			rep.Indicators = append(rep.Indicators, ind)
			seen[ru.key] = true
			break
		}
	}
	if err := rep.Validate(); err != nil {
		return nil, err
	}
	return rep, nil
}

// joinSplitRows re-attaches figures that the PDF set a little lower than their
// label (the September 2026 report prints "(11) Fiscal Surplus(+)/Deficit(-)"
// 2 pt above its numbers, so they come back as two rows).
func joinSplitRows(lines []string) []string {
	out := make([]string, 0, len(lines))
	for i := 0; i < len(lines); i++ {
		l := strings.TrimSpace(lines[i])
		if i+1 < len(lines) && labelOnlyRe.MatchString(l) {
			if next := strings.TrimSpace(lines[i+1]); numbersOnlyRe.MatchString(next) {
				out = append(out, l+" | "+next)
				i++
				continue
			}
		}
		out = append(out, l)
	}
	return out
}

// Validate fails closed on anything that does not look like a complete,
// internally consistent Accounts at a Glance.
func (r *Report) Validate() error {
	if r.Month == "" || r.FiscalYear == "" {
		return errors.New("cagmki: month or fiscal year not found")
	}
	get := func(k string) *Indicator {
		for i := range r.Indicators {
			if r.Indicators[i].Key == k {
				return &r.Indicators[i]
			}
		}
		return nil
	}
	for _, k := range []string{"revenue_receipts", "tax_revenue", "non_tax_revenue", "grants_in_aid", "revenue_expenditure", "capital_expenditure", "fiscal_balance"} {
		if ind := get(k); ind == nil || ind.Actual == nil {
			return fmt.Errorf("cagmki: required indicator %s missing", k)
		}
	}
	rr, tx, nt, gr := get("revenue_receipts"), get("tax_revenue"), get("non_tax_revenue"), get("grants_in_aid")
	if math.Abs(tx.BudgetEstimate+nt.BudgetEstimate+gr.BudgetEstimate-rr.BudgetEstimate) > 1 ||
		math.Abs(*tx.Actual+*nt.Actual+*gr.Actual-*rr.Actual) > 1 {
		return errors.New("cagmki: revenue receipts do not reconcile with their components")
	}
	if *rr.Actual < 0 || *rr.Actual > rr.BudgetEstimate*1.5 {
		return errors.New("cagmki: revenue receipts actual out of range")
	}
	return nil
}

func cleanLabel(s string) string {
	s = strings.ReplaceAll(s, "`", "'")
	if i := strings.Index(s, " ("); i > 0 && strings.Contains(s[i:], "+") {
		s = s[:i] // drop formula suffixes like "(i+ii+...)"
	}
	return strings.TrimSpace(strings.TrimSuffix(s, "{(excluding"))
}

func num(s string) (float64, error) {
	return strconv.ParseFloat(strings.ReplaceAll(s, ",", ""), 64)
}

func optNum(s string) *float64 {
	if s == "" {
		return nil
	}
	v, err := num(s)
	if err != nil {
		return nil
	}
	return &v
}
