package store

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"math"
	"strconv"
	"strings"
	"time"

	"nammatn/backend/internal/budgetdata"
	"nammatn/backend/internal/cagmki"
)

// Monthly actuals: CAG's Monthly Key Indicators (Accounts at a Glance) are the
// only official in-year receipts and spending series for Tamil Nadu. They are
// state-level only — department-wise monthly actuals are not published.

// MonthlyIndicator is one CAG line for one month (₹ crore).
type MonthlyIndicator struct {
	Key            string   `json:"key"`
	Label          string   `json:"label"`
	BudgetEstimate float64  `json:"budgetEstimate"`
	Actual         *float64 `json:"actual"`
	PctOfBudget    *float64 `json:"pctOfBudget"`
	PrevYearPct    *float64 `json:"prevYearPct"`
}

// MonthlyActuals is one month's report.
type MonthlyActuals struct {
	Month      string             `json:"month"` // YYYY-MM (end of month)
	SourceURL  string             `json:"sourceUrl"`
	Indicators []MonthlyIndicator `json:"indicators"`
}

// MonthlyActualsResponse is the public payload for one fiscal year.
type MonthlyActualsResponse struct {
	FiscalYear  string           `json:"fiscalYear"`
	LatestMonth string           `json:"latestMonth"`
	BudgetBasis string           `json:"budgetBasis"`
	Publisher   string           `json:"publisher"`
	ListingURL  string           `json:"listingUrl"`
	CheckedAt   *time.Time       `json:"checkedAt"`
	Months      []MonthlyActuals `json:"months"`
}

func (s *BudgetTransparencyStore) ensureMonthlyActualsSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS budget_monthly_actuals (
			fiscal_year TEXT NOT NULL,
			month TEXT NOT NULL,
			indicator_key TEXT NOT NULL,
			label TEXT NOT NULL,
			budget_estimate NUMERIC NOT NULL,
			actual NUMERIC,
			pct_of_budget NUMERIC,
			prev_year_pct NUMERIC,
			sort_order INTEGER NOT NULL DEFAULT 0,
			source_url TEXT NOT NULL,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (fiscal_year, month, indicator_key)
		);
		CREATE TABLE IF NOT EXISTS budget_monthly_sources (
			url TEXT PRIMARY KEY,
			status TEXT NOT NULL,
			month TEXT NOT NULL DEFAULT '',
			error TEXT NOT NULL DEFAULT '',
			checked_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`)
	return err
}

// seedMonthlyActuals loads the embedded snapshot. A month already loaded (from
// an earlier boot or the live refresher) is replaced only by the same or a
// newer source, so the snapshot never rolls back a fresher CAG reissue.
func (s *BudgetTransparencyStore) seedMonthlyActuals(ctx context.Context) error {
	var reps []cagmki.Report
	if err := json.Unmarshal(budgetdata.CAGMonthlySnapshot(), &reps); err != nil {
		return err
	}
	for i := range reps {
		var exists bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM budget_monthly_actuals WHERE fiscal_year = $1 AND month = $2)`,
			reps[i].FiscalYear, reps[i].Month).Scan(&exists); err != nil {
			return err
		}
		if exists {
			continue
		}
		if err := s.saveMonthlyReport(ctx, &reps[i]); err != nil {
			return err
		}
	}
	return nil
}

func (s *BudgetTransparencyStore) saveMonthlyReport(ctx context.Context, r *cagmki.Report) error {
	if err := r.Validate(); err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM budget_monthly_actuals WHERE fiscal_year = $1 AND month = $2`, r.FiscalYear, r.Month); err != nil {
		return err
	}
	for _, ind := range r.Indicators {
		if _, err := tx.Exec(ctx, `
			INSERT INTO budget_monthly_actuals (fiscal_year, month, indicator_key, label, budget_estimate, actual, pct_of_budget,
				prev_year_pct, sort_order, source_url)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)`,
			r.FiscalYear, r.Month, ind.Key, ind.Label, ind.BudgetEstimate, ind.Actual, ind.PctOfBudget, ind.PrevYearPct, ind.Order, r.SourceURL); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO budget_monthly_sources (url, status, month, error, checked_at) VALUES ($1, 'ok', $2, '', now())
		ON CONFLICT (url) DO UPDATE SET status = 'ok', month = EXCLUDED.month, error = '', checked_at = now()`, r.SourceURL, r.Month); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// RefreshMonthlyActuals checks CAG's listing for reports not yet loaded and
// ingests them. Reports that fail to download or validate are recorded and
// retried on the next run; existing data is never overwritten by a bad parse.
func (s *BudgetTransparencyStore) RefreshMonthlyActuals(ctx context.Context, f *cagmki.Fetcher) (int, error) {
	now := time.Now()
	years := []string{strconv.Itoa(now.Year() - 1), strconv.Itoa(now.Year())}
	links, err := f.ListLinks(ctx, years)
	if err != nil {
		return 0, err
	}
	done := map[string]bool{}
	rows, err := s.pool.Query(ctx, `SELECT url FROM budget_monthly_sources WHERE status = 'ok'
		UNION SELECT DISTINCT source_url FROM budget_monthly_actuals`)
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var u string
		if err := rows.Scan(&u); err != nil {
			rows.Close()
			return 0, err
		}
		done[u] = true
	}
	rows.Close()
	n := 0
	for _, l := range links {
		if done[l] || done[strings.Replace(l, "account-report-account-report-", "account-report-", 1)] {
			continue
		}
		rep, err := f.Fetch(ctx, l)
		if err == nil && done[rep.SourceURL] {
			continue
		}
		if err != nil {
			log.Printf("cag monthly actuals: %s: %v", l, err)
			if _, e := s.pool.Exec(ctx, `
				INSERT INTO budget_monthly_sources (url, status, error, checked_at) VALUES ($1, 'failed', $2, now())
				ON CONFLICT (url) DO UPDATE SET status = 'failed', error = EXCLUDED.error, checked_at = now()`, l, err.Error()); e != nil {
				return n, e
			}
			continue
		}
		var existing string
		_ = s.pool.QueryRow(ctx, `SELECT source_url FROM budget_monthly_actuals WHERE fiscal_year = $1 AND month = $2 LIMIT 1`,
			rep.FiscalYear, rep.Month).Scan(&existing)
		if existing != "" && cagmki.Edition(rep.SourceURL) < cagmki.Edition(existing) {
			// An earlier edition (March preliminary) never replaces a later one.
			_, _ = s.pool.Exec(ctx, `INSERT INTO budget_monthly_sources (url, status, month, error, checked_at) VALUES ($1, 'ok', $2, $3, now())
				ON CONFLICT (url) DO UPDATE SET status = 'ok', month = EXCLUDED.month, error = EXCLUDED.error, checked_at = now()`,
				l, rep.Month, "superseded by "+existing)
			continue
		}
		if err := s.saveMonthlyReport(ctx, rep); err != nil {
			log.Printf("cag monthly actuals: save %s: %v", rep.Month, err)
			continue
		}
		if rep.SourceURL != l {
			_, _ = s.pool.Exec(ctx, `INSERT INTO budget_monthly_sources (url, status, month) VALUES ($1, 'ok', $2)
				ON CONFLICT (url) DO UPDATE SET status = 'ok', month = EXCLUDED.month, error = '', checked_at = now()`, l, rep.Month)
		}
		n++
	}
	_, _ = s.pool.Exec(ctx, `INSERT INTO budget_monthly_sources (url, status, checked_at) VALUES ($1, 'listing', now())
		ON CONFLICT (url) DO UPDATE SET checked_at = now()`, cagmki.ListingURL)
	return n, nil
}

const (
	monthlyBasisInterim2026 = "CAG compares actuals with the Interim Budget Estimates 2026-27 (February 2026), not the Revised Budget Estimates presented in August 2026."
	monthlyBasisRevised2026 = "CAG now compares actuals with the Revised Budget Estimates 2026-27 (August 2026). Its earlier monthly reports used the Interim Budget Estimates (February 2026), so the month-by-month percentages change basis part-way through the year."
)

// budgetBasisChanged reports whether CAG's printed budget for revenue receipts
// moved between the first and the latest month, i.e. CAG switched from the
// interim to the revised budget (it did from the September 2026 report).
func budgetBasisChanged(months []MonthlyActuals) bool {
	be := func(m MonthlyActuals) (float64, bool) {
		for _, ind := range m.Indicators {
			if ind.Key == "revenue_receipts" {
				return ind.BudgetEstimate, true
			}
		}
		return 0, false
	}
	first, ok1 := be(months[0])
	last, ok2 := be(months[len(months)-1])
	return ok1 && ok2 && math.Abs(first-last) > 1
}

// MonthlyActuals returns every loaded month of one fiscal year, oldest first.
func (s *BudgetTransparencyStore) MonthlyActuals(ctx context.Context, fy string) (*MonthlyActualsResponse, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	out := &MonthlyActualsResponse{
		FiscalYear: fy, Publisher: "Office of the Principal Accountant General (A&E), Tamil Nadu — CAG of India",
		ListingURL: cagmki.ListingURL, Months: []MonthlyActuals{},
		BudgetBasis: fmt.Sprintf("Budget Estimates %s as printed by CAG.", fy),
	}
	if fy == "2026-27" {
		out.BudgetBasis = monthlyBasisInterim2026
	}
	var checked time.Time
	if err := s.pool.QueryRow(ctx, `SELECT checked_at FROM budget_monthly_sources WHERE url = $1`, cagmki.ListingURL).Scan(&checked); err == nil {
		out.CheckedAt = &checked
	}
	rows, err := s.pool.Query(ctx, `
		SELECT month, source_url, indicator_key, label, budget_estimate::float8, actual::float8, pct_of_budget::float8, prev_year_pct::float8
		FROM budget_monthly_actuals WHERE fiscal_year = $1 ORDER BY month, sort_order`, fy)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var month, src string
		var ind MonthlyIndicator
		if err := rows.Scan(&month, &src, &ind.Key, &ind.Label, &ind.BudgetEstimate, &ind.Actual, &ind.PctOfBudget, &ind.PrevYearPct); err != nil {
			return nil, err
		}
		if n := len(out.Months); n == 0 || out.Months[n-1].Month != month {
			out.Months = append(out.Months, MonthlyActuals{Month: month, SourceURL: src})
		}
		m := &out.Months[len(out.Months)-1]
		m.Indicators = append(m.Indicators, ind)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if n := len(out.Months); n > 0 {
		out.LatestMonth = out.Months[n-1].Month
		if fy == "2026-27" && budgetBasisChanged(out.Months) {
			out.BudgetBasis = monthlyBasisRevised2026
		}
	}
	return out, nil
}
