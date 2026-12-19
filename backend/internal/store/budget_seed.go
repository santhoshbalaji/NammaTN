package store

import "context"

// budgetFiscalYear is the year the seed figures describe.
const budgetFiscalYear = "2025-26"

// IsSeeded reports whether a state budget row exists for the seed year.
func (s *BudgetStore) IsSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM budget_state WHERE fiscal_year = $1`, budgetFiscalYear).Scan(&n)
	return n > 0, err
}

// Seed loads the Tamil Nadu 2025-26 consolidated budget (published Budget
// Estimate, ₹ crore). Department allocations come from the official demand
// books (see applyDemandBookAllocations); no department actuals are seeded —
// only source-linked figures reported by a department are ever shown.
//
// Sources: Tamil Nadu Budget 2025-26 (financedept.tn.gov.in) and PRS Legislative
// Research analysis. State own revenues are 75.3% of revenue receipts; revenue
// deficit derives to ₹41,635 cr and fiscal deficit to ~3% of GSDP.
func (s *BudgetStore) Seed(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO budget_state (fiscal_year, own_tax_revenue, own_non_tax_revenue, central_tax_share,
			grants_in_aid, revenue_expenditure, capital_expenditure, loans_disbursed, net_borrowings,
			outstanding_debt, gsdp, note, source_url, updated_by_name)
		VALUES ($1, 220895, 28818, 58022, 23834, 373204, 57231, 8097, 106968, 929959, 3565600,
			'Budget Estimate 2025-26. Revenue deficit ₹41,635 cr; fiscal deficit ~3% of GSDP.',
			'https://financedept.tn.gov.in/budget/', 'Finance Department (seed)')
		ON CONFLICT (fiscal_year) DO NOTHING`, budgetFiscalYear); err != nil {
		return err
	}

	return nil
}
