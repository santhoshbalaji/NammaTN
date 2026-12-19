package store

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// ---- Fiscal-year clone-forward -------------------------------------------

// CloneFiscalYear copies budget data from sourceYear into newYear.
// What is copied:
//   - budget_state row (all figures; updated_by set to the caller), as a
//     DRAFT with no source: the public does not see the year until Finance
//     publishes it with the new year's document (PublishFiscalYear)
//   - budget_departments rows (allocation columns only; spent_to_date and
//     revised_estimate are reset to 0/NULL since they are actuals for a new year)
//   - schemes rows (same allocation/status; new FY slug suffix to ensure uniqueness)
//
// budget_quarters are NOT copied — a new year starts with an empty ledger.
// Returns an error that wraps ErrFYExists when newYear already has a
// budget_state row.
var ErrFYExists = errors.New("fiscal year already exists")

// CloneFiscalYearResult summarises what was created.
type CloneFiscalYearResult struct {
	NewYear           string `json:"newYear"`
	StateCreated      bool   `json:"stateCreated"`
	DepartmentsCopied int    `json:"departmentsCopied"`
	SchemesCopied     int    `json:"schemesCopied"`
}

// CloneFiscalYear copies sourceYear data into newYear (explicit admin action,
// not a boot seed). Guard: returns ErrFYExists when newYear already has a
// budget_state row.
func (s *BudgetStore) CloneFiscalYear(ctx context.Context, sourceYear, newYear, editorUserID string) (CloneFiscalYearResult, error) {
	var res CloneFiscalYearResult
	res.NewYear = newYear

	// Guard: reject if newYear already exists.
	var existCount int
	if err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM budget_state WHERE fiscal_year = $1`, newYear,
	).Scan(&existCount); err != nil {
		return res, fmt.Errorf("check existing year: %w", err)
	}
	if existCount > 0 {
		return res, fmt.Errorf("%w: %s", ErrFYExists, newYear)
	}

	// 1. Clone budget_state (if sourceYear has one).
	tag, err := s.pool.Exec(ctx, `
		INSERT INTO budget_state (
			fiscal_year, own_tax_revenue, own_non_tax_revenue, central_tax_share,
			grants_in_aid, revenue_expenditure, capital_expenditure, loans_disbursed,
			net_borrowings, outstanding_debt, gsdp, note, source_url, publication_status,
			salaries, pensions, interest_payments, subsidies, operations_maintenance, debt_repayment,
			tax_commercial, tax_excise, tax_stamps, tax_vehicles, tax_other, broader_debt_exposure,
			updated_by_name, updated_at
		)
		SELECT $2, own_tax_revenue, own_non_tax_revenue, central_tax_share,
			grants_in_aid, revenue_expenditure, capital_expenditure, loans_disbursed,
			net_borrowings, outstanding_debt, gsdp,
			'Draft cloned from ' || fiscal_year || ': these are that year''s figures until Finance updates and publishes this year.', '', 'draft',
			salaries, pensions, interest_payments, subsidies, operations_maintenance, debt_repayment,
			tax_commercial, tax_excise, tax_stamps, tax_vehicles, tax_other, broader_debt_exposure,
			COALESCE((SELECT display_name FROM users WHERE id = $3::uuid), 'Finance Portal'), now()
		FROM budget_state WHERE fiscal_year = $1`,
		sourceYear, newYear, editorUserID)
	if err != nil {
		return res, fmt.Errorf("clone budget_state: %w", err)
	}
	res.StateCreated = tag.RowsAffected() > 0

	// 2. Clone budget_departments allocation rows.
	// Reset spent_to_date to 0 and revised_estimate to NULL (those are actuals).
	tagDept, err := s.pool.Exec(ctx, `
		INSERT INTO budget_departments (
			fiscal_year, department_slug, demand_no,
			allocated_revenue, allocated_capital, allocated_loans,
			revised_estimate, spent_to_date, opening_debt,
			note, source_url, updated_by_name, updated_at
		)
		SELECT $2, department_slug, demand_no,
			allocated_revenue, allocated_capital, allocated_loans,
			NULL, 0, opening_debt,
			note, source_url,
			COALESCE((SELECT display_name FROM users WHERE id = $3::uuid), 'Finance Portal'), now()
		FROM budget_departments
		WHERE fiscal_year = $1
		ON CONFLICT (fiscal_year, department_slug) DO NOTHING`,
		sourceYear, newYear, editorUserID)
	if err != nil {
		return res, fmt.Errorf("clone budget_departments: %w", err)
	}
	res.DepartmentsCopied = int(tagDept.RowsAffected())

	// 3. Clone schemes — same allocation/status, new FY. Slug uniqueness is
	// guaranteed by the (fiscal_year, slug) unique index so we can reuse slugs
	// across fiscal years.
	tagScheme, err := s.pool.Exec(ctx, `
		INSERT INTO schemes (
			slug, fiscal_year, name, department_slug, sector,
			allocation, status, category, description, geography_scope,
			district_slugs, amount_type, amount_note, source_url
		)
		SELECT slug, $2, name, department_slug, sector,
			allocation, status, category, description, geography_scope,
			district_slugs, amount_type, amount_note, source_url
		FROM schemes
		WHERE fiscal_year = $1
		ON CONFLICT (fiscal_year, slug) DO NOTHING`,
		sourceYear, newYear)
	if err != nil {
		return res, fmt.Errorf("clone schemes: %w", err)
	}
	res.SchemesCopied = int(tagScheme.RowsAffected())

	return res, nil
}

// ---- Recent-changes activity feed ----------------------------------------

// ActivityEntry represents one recently-edited budget row across all tables.
type ActivityEntry struct {
	Entity        string    `json:"entity"`
	Label         string    `json:"label"`
	FiscalYear    string    `json:"fiscalYear"`
	UpdatedByName string    `json:"updatedByName"`
	UpdatedAt     time.Time `json:"updatedAt"`
}

// ListActivity returns the most-recently-updated rows across budget_state,
// budget_departments, budget_quarters, schemes and budget_trend, ordered by
// updated_at desc and capped at limit rows.
func (s *BudgetStore) ListActivity(ctx context.Context, limit int) ([]ActivityEntry, error) {
	if limit <= 0 {
		limit = 20
	}
	// UNION of all tables. budget_trend and schemes may lack updated_by_name
	// before the audit-column migration — COALESCE guards the empty case.
	rows, err := s.pool.Query(ctx, `
		SELECT entity, label, fiscal_year, updated_by_name, updated_at
		FROM (
			SELECT 'State position'   AS entity,
			       fiscal_year        AS label,
			       fiscal_year,
			       COALESCE(updated_by_name, '') AS updated_by_name,
			       updated_at
			FROM budget_state

			UNION ALL

			SELECT 'Department allocation' AS entity,
			       COALESCE(d.name, bd.department_slug) AS label,
			       bd.fiscal_year,
			       COALESCE(bd.updated_by_name, '') AS updated_by_name,
			       bd.updated_at
			FROM budget_departments bd
			LEFT JOIN departments d ON d.slug = bd.department_slug

			UNION ALL

			SELECT 'Quarterly ledger' AS entity,
			       COALESCE(d.name, bq.department_slug) || ' Q' || bq.quarter AS label,
			       bq.fiscal_year,
			       COALESCE(bq.updated_by_name, '') AS updated_by_name,
			       bq.updated_at
			FROM budget_quarters bq
			LEFT JOIN departments d ON d.slug = bq.department_slug

			UNION ALL

			SELECT 'Scheme' AS entity,
			       s.name   AS label,
			       s.fiscal_year,
			       '' AS updated_by_name,
			       s.created_at AS updated_at
			FROM schemes s

			UNION ALL

			SELECT 'Fiscal trend' AS entity,
			       fiscal_year    AS label,
			       fiscal_year,
			       COALESCE(updated_by_name, '') AS updated_by_name,
			       updated_at
			FROM budget_trend
		) combined
		ORDER BY updated_at DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []ActivityEntry{}
	for rows.Next() {
		var e ActivityEntry
		if err := rows.Scan(&e.Entity, &e.Label, &e.FiscalYear, &e.UpdatedByName, &e.UpdatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
