package store

import (
	"context"
	"errors"
	"time"
)

// ListQuarters returns the four quarters (Q1–Q4) for a department's financial year,
// filling absent quarters with zeros, and computes the running outstanding debt
// balance after each quarter (opening + Σ(raised − repaid) up to that quarter).
func (s *BudgetStore) ListQuarters(ctx context.Context, fy, slug string) ([]QuarterEntry, error) {
	var opening float64
	_ = s.pool.QueryRow(ctx,
		`SELECT COALESCE(opening_debt,0) FROM budget_departments WHERE fiscal_year=$1 AND department_slug=$2`,
		fy, slug).Scan(&opening)

	rows, err := s.pool.Query(ctx, `
		SELECT quarter, income, expenditure, debt_raised, debt_repaid, note, source_url, updated_by_name, updated_at
		FROM budget_quarters WHERE fiscal_year = $1 AND department_slug = $2`, fy, slug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	byQ := map[int]QuarterEntry{}
	for rows.Next() {
		var q QuarterEntry
		var t time.Time
		if err := rows.Scan(&q.Quarter, &q.Income, &q.Expenditure, &q.DebtRaised, &q.DebtRepaid,
			&q.Note, &q.SourceURL, &q.UpdatedByName, &t); err != nil {
			return nil, err
		}
		q.UpdatedAt = &t
		if q.SourceURL != "" {
			q.EvidenceStatus = "source_linked"
		} else if q.Income != 0 || q.Expenditure != 0 || q.DebtRaised != 0 || q.DebtRepaid != 0 {
			q.EvidenceStatus = "evidence_missing"
		} else {
			q.EvidenceStatus = "not_reported"
		}
		byQ[q.Quarter] = q
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := make([]QuarterEntry, 0, 4)
	running := opening
	for q := 1; q <= 4; q++ {
		e, ok := byQ[q]
		if !ok {
			e = QuarterEntry{Quarter: q, EvidenceStatus: "not_reported"}
		}
		running += e.DebtRaised - e.DebtRepaid
		e.OutstandingDebt = running
		out = append(out, e)
	}
	return out, nil
}

// QuarterInput is the editable payload for one quarter.
type QuarterInput struct {
	Income      float64
	Expenditure float64
	DebtRaised  float64
	DebtRepaid  float64
	Note        string
	SourceURL   string
}

// UpsertQuarter records one quarter's figures and recomputes the department's
// spent_to_date as the sum of quarterly expenditure (so the public dashboard stays
// consistent). It creates the department demand row if absent. Authorization
// (department scope) is enforced by the caller.
func (s *BudgetStore) UpsertQuarter(ctx context.Context, fy, slug string, quarter int, in QuarterInput, editorUserID string) (*DepartmentBudget, error) {
	if quarter < 1 || quarter > 4 {
		return nil, errors.New("quarter must be between 1 and 4")
	}
	var editorArg any
	if editorUserID != "" {
		editorArg = editorUserID
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO budget_quarters (fiscal_year, department_slug, quarter, income, expenditure, debt_raised, debt_repaid, note, source_url, updated_by_name, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9, COALESCE((SELECT display_name FROM users WHERE id = $10::uuid), ''), now())
		ON CONFLICT (fiscal_year, department_slug, quarter) DO UPDATE SET
			income = EXCLUDED.income, expenditure = EXCLUDED.expenditure,
			debt_raised = EXCLUDED.debt_raised, debt_repaid = EXCLUDED.debt_repaid,
			note = EXCLUDED.note, source_url = EXCLUDED.source_url,
			updated_by_name = COALESCE((SELECT display_name FROM users WHERE id = $10::uuid), budget_quarters.updated_by_name),
			updated_at = now()`,
		fy, slug, quarter, in.Income, in.Expenditure, in.DebtRaised, in.DebtRepaid, in.Note, in.SourceURL, editorArg); err != nil {
		return nil, err
	}
	// Roll quarterly expenditure up into the department's cumulative spent, creating
	// the demand row if Finance has not set an allocation yet.
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO budget_departments (fiscal_year, department_slug, spent_to_date, updated_by_name, updated_at)
		VALUES ($1, $2,
			(SELECT COALESCE(SUM(expenditure),0) FROM budget_quarters WHERE fiscal_year=$1 AND department_slug=$2),
			COALESCE((SELECT display_name FROM users WHERE id = $3::uuid), ''), now())
		ON CONFLICT (fiscal_year, department_slug) DO UPDATE SET
			spent_to_date = (SELECT COALESCE(SUM(expenditure),0) FROM budget_quarters WHERE fiscal_year=$1 AND department_slug=$2),
			updated_by_name = COALESCE((SELECT display_name FROM users WHERE id = $3::uuid), budget_departments.updated_by_name),
			updated_at = now()`,
		fy, slug, editorArg); err != nil {
		return nil, err
	}
	return s.GetDepartment(ctx, fy, slug)
}

// SetOpeningDebt sets a department's outstanding debt carried into the financial
// year — the pre-existing balance the quarterly ledger builds on. Creates the
// demand row if absent. Authorization (department scope) is enforced by the caller.
func (s *BudgetStore) SetOpeningDebt(ctx context.Context, fy, slug string, openingDebt float64, editorUserID string) (*DepartmentBudget, error) {
	if err := setOpeningDebt(ctx, s.pool, fy, slug, openingDebt, editorUserID); err != nil {
		return nil, err
	}
	return s.GetDepartment(ctx, fy, slug)
}

func setOpeningDebt(ctx context.Context, db pgExec, fy, slug string, openingDebt float64, editorUserID string) error {
	var editorArg any
	if editorUserID != "" {
		editorArg = editorUserID
	}
	_, err := db.Exec(ctx, `
		INSERT INTO budget_departments (fiscal_year, department_slug, opening_debt, updated_by_name, updated_at)
		VALUES ($1, $2, $3, COALESCE((SELECT display_name FROM users WHERE id = $4::uuid), ''), now())
		ON CONFLICT (fiscal_year, department_slug) DO UPDATE SET
			opening_debt = EXCLUDED.opening_debt,
			updated_by_name = COALESCE((SELECT display_name FROM users WHERE id = $4::uuid), budget_departments.updated_by_name),
			updated_at = now()`,
		fy, slug, openingDebt, editorArg)
	return err
}
