package store

import "context"

// budgetAllocationSource cites the Tamil Nadu 2025-26 Budget (Demands for Grants),
// as analysed by PRS Legislative Research. It is the idempotency marker for the
// budget-seeded department allocations: a row carrying this source may be refreshed,
// while a row edited to a different source (an admin override) is left untouched.
const budgetAllocationSource = "TN Budget 2025-26 (Demands for Grants)"

// EnsureBudgetAllocations rebuilds the managed 2025-26 and 2026-27 department
// allocations from the official RBE 2026-27 demand books (net expenditure,
// split into revenue / capital / loans by major head). Earlier speech-stated and
// estimated baselines are replaced; admin overrides with another source stay.
func (s *BudgetStore) EnsureBudgetAllocations(ctx context.Context) (int, error) {
	return s.applyDemandBookAllocations(ctx)
}
