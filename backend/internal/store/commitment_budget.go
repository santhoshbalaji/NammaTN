package store

import (
	"context"
	"errors"
	"fmt"
)

// EnsureCommitmentBudgetSchema creates the per-financial-year budget table that
// ties each announcement item (commitment) to its department's allocated budget.
// A commitment can carry amounts across several years (multi-year projects).
func (s *ProgressStore) EnsureCommitmentBudgetSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS commitment_budgets (
			id            SERIAL PRIMARY KEY,
			commitment_id INTEGER NOT NULL REFERENCES commitments (id) ON DELETE CASCADE,
			fiscal_year   TEXT NOT NULL,
			amount        DOUBLE PRECISION NOT NULL DEFAULT 0,
			UNIQUE (commitment_id, fiscal_year)
		);
		CREATE INDEX IF NOT EXISTS idx_commitment_budgets_cid ON commitment_budgets (commitment_id);`)
	return err
}

// CommitmentBudget is one financial year's budget for an announcement item (₹ cr).
type CommitmentBudget struct {
	FiscalYear string  `json:"fiscalYear"`
	Amount     float64 `json:"amount"`
}

func (s *ProgressStore) GetCommitmentBudgets(ctx context.Context, commitmentID int) ([]CommitmentBudget, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT fiscal_year, amount FROM commitment_budgets WHERE commitment_id = $1 ORDER BY fiscal_year`, commitmentID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []CommitmentBudget{}
	for rows.Next() {
		var b CommitmentBudget
		if err := rows.Scan(&b.FiscalYear, &b.Amount); err != nil {
			return nil, err
		}
		out = append(out, b)
	}
	return out, rows.Err()
}

// CommitmentDepartment returns the department slug an announcement item belongs to.
func (s *ProgressStore) CommitmentDepartment(ctx context.Context, commitmentID int) (string, error) {
	var slug string
	err := s.pool.QueryRow(ctx, `SELECT department_slug FROM commitments WHERE id = $1`, commitmentID).Scan(&slug)
	if err != nil {
		return "", ErrNotFound
	}
	return slug, nil
}

// SetCommitmentBudgets replaces a commitment's per-financial-year budgets, HARD-
// CAPPING each year so the department's committed total stays within its allocated
// budget for that year. Returns an error naming the year if a cap would be breached.
func (s *ProgressStore) SetCommitmentBudgets(ctx context.Context, commitmentID int, budgets []CommitmentBudget) ([]CommitmentBudget, error) {
	deptSlug, err := s.CommitmentDepartment(ctx, commitmentID)
	if err != nil {
		return nil, err
	}
	for _, b := range budgets {
		if b.Amount < 0 {
			return nil, errors.New("amount must be non-negative")
		}
		if b.Amount == 0 {
			continue
		}
		var allocated, committedOthers float64
		if err := s.pool.QueryRow(ctx,
			`SELECT COALESCE(allocated_revenue + allocated_capital + allocated_loans, 0) FROM budget_departments WHERE fiscal_year = $1 AND department_slug = $2`,
			b.FiscalYear, deptSlug).Scan(&allocated); err != nil {
			// no allocation row -> allocated stays 0
			allocated = 0
		}
		if err := s.pool.QueryRow(ctx, `
			SELECT COALESCE(SUM(cb.amount), 0)
			FROM commitment_budgets cb JOIN commitments c ON c.id = cb.commitment_id
			WHERE c.department_slug = $1 AND cb.fiscal_year = $2 AND cb.commitment_id <> $3`,
			deptSlug, b.FiscalYear, commitmentID).Scan(&committedOthers); err != nil {
			return nil, err
		}
		if committedOthers+b.Amount > allocated+0.001 {
			return nil, fmt.Errorf("%s: ₹%.0f cr would exceed the department's allocated ₹%.0f cr (₹%.0f cr already committed to other items)",
				b.FiscalYear, b.Amount, allocated, committedOthers)
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM commitment_budgets WHERE commitment_id = $1`, commitmentID); err != nil {
		return nil, err
	}
	for _, b := range budgets {
		if b.Amount <= 0 {
			continue
		}
		if _, err := tx.Exec(ctx,
			`INSERT INTO commitment_budgets (commitment_id, fiscal_year, amount) VALUES ($1, $2, $3)`,
			commitmentID, b.FiscalYear, b.Amount); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.GetCommitmentBudgets(ctx, commitmentID)
}

// ---- Department accountability (allocated vs committed-to-items, per year) ----

type DeptYearBudget struct {
	FiscalYear string  `json:"fiscalYear"`
	Allocated  float64 `json:"allocated"`
	Committed  float64 `json:"committed"`
	Remaining  float64 `json:"remaining"`
}

type AccountabilityItem struct {
	CommitmentID int                `json:"commitmentId"`
	Title        string             `json:"title"`
	Kind         string             `json:"kind"`
	Status       string             `json:"status"`
	Budgets      []CommitmentBudget `json:"budgets"`
	Total        float64            `json:"total"`
}

type DepartmentAccountability struct {
	DepartmentSlug string               `json:"departmentSlug"`
	Years          []DeptYearBudget     `json:"years"`
	Items          []AccountabilityItem `json:"items"`
}

// Accountability reports, per financial year, the department's allocated budget,
// how much is committed to announcement items, and what remains — plus each item's
// multi-year budget breakdown.
func (s *ProgressStore) Accountability(ctx context.Context, deptSlug string) (*DepartmentAccountability, error) {
	out := &DepartmentAccountability{DepartmentSlug: deptSlug, Years: []DeptYearBudget{}, Items: []AccountabilityItem{}}

	yrows, err := s.pool.Query(ctx, `
		SELECT fy, COALESCE(SUM(alloc), 0), COALESCE(SUM(comm), 0) FROM (
			SELECT fiscal_year fy, allocated_revenue + allocated_capital + allocated_loans alloc, 0 comm
			FROM budget_departments WHERE department_slug = $1
			UNION ALL
			SELECT cb.fiscal_year fy, 0, cb.amount
			FROM commitment_budgets cb JOIN commitments c ON c.id = cb.commitment_id
			WHERE c.department_slug = $1
		) t GROUP BY fy ORDER BY fy`, deptSlug)
	if err != nil {
		return nil, err
	}
	defer yrows.Close()
	for yrows.Next() {
		var y DeptYearBudget
		if err := yrows.Scan(&y.FiscalYear, &y.Allocated, &y.Committed); err != nil {
			return nil, err
		}
		y.Remaining = y.Allocated - y.Committed
		out.Years = append(out.Years, y)
	}
	if err := yrows.Err(); err != nil {
		return nil, err
	}

	irows, err := s.pool.Query(ctx, `
		SELECT c.id, c.title, COALESCE(c.kind, 'other'), c.status
		FROM commitments c
		WHERE c.department_slug = $1
		  AND EXISTS (SELECT 1 FROM commitment_budgets cb WHERE cb.commitment_id = c.id)
		ORDER BY c.id`, deptSlug)
	if err != nil {
		return nil, err
	}
	defer irows.Close()
	var ids []int
	for irows.Next() {
		var it AccountabilityItem
		if err := irows.Scan(&it.CommitmentID, &it.Title, &it.Kind, &it.Status); err != nil {
			return nil, err
		}
		out.Items = append(out.Items, it)
		ids = append(ids, it.CommitmentID)
	}
	if err := irows.Err(); err != nil {
		return nil, err
	}
	for i := range out.Items {
		bs, _ := s.GetCommitmentBudgets(ctx, out.Items[i].CommitmentID)
		out.Items[i].Budgets = bs
		for _, b := range bs {
			out.Items[i].Total += b.Amount
		}
	}
	return out, nil
}
