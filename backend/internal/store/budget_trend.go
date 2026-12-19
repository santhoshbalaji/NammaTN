package store

import (
	"context"
	"time"
)

// TrendPoint is one year's fiscal position in the multi-year trajectory table.
// All money values are in ₹ crore. FiscalDeficitPct and DebtPct are derived
// (value / gsdp * 100) and populated by Analyze — they are not stored.
type TrendPoint struct {
	FiscalYear      string  `json:"fiscalYear"`
	Stage           string  `json:"stage"` // "Actuals", "Revised", "Budget"
	GSDP            float64 `json:"gsdp"`
	OutstandingDebt float64 `json:"outstandingDebt"`
	FiscalDeficit   float64 `json:"fiscalDeficit"`
	// RevenueDeficit is stored as a POSITIVE magnitude (it is a deficit).
	RevenueDeficit    float64 `json:"revenueDeficit"`
	FiscalDeficitPct  float64 `json:"fiscalDeficitPct"`  // derived: FiscalDeficit/GSDP*100
	DebtPct           float64 `json:"debtPct"`           // derived: OutstandingDebt/GSDP*100
	RevenueDeficitPct float64 `json:"revenueDeficitPct"` // derived: RevenueDeficit/GSDP*100
	// Audit fields (populated from DB; absent on seed rows written before migration).
	UpdatedByName string     `json:"updatedByName,omitempty"`
	UpdatedAt     *time.Time `json:"updatedAt,omitempty"`
}

// EnsureTrendSchema creates the budget_trend table if it does not already exist,
// and backfills audit columns introduced after the initial schema. Safe to call
// on every boot (idempotent).
func (s *BudgetStore) EnsureTrendSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS budget_trend (
			fiscal_year      TEXT PRIMARY KEY,
			stage            TEXT NOT NULL DEFAULT '',
			gsdp             DOUBLE PRECISION NOT NULL DEFAULT 0,
			outstanding_debt DOUBLE PRECISION NOT NULL DEFAULT 0,
			fiscal_deficit   DOUBLE PRECISION NOT NULL DEFAULT 0,
			-- revenue_deficit is stored as a POSITIVE magnitude (it is a deficit).
			revenue_deficit  DOUBLE PRECISION NOT NULL DEFAULT 0,
			source_url       TEXT NOT NULL DEFAULT ''
		);
		-- Audit columns added for P5 Finance Portal. ALTER IF NOT EXISTS is
		-- idempotent so this is safe to run on every boot.
		ALTER TABLE budget_trend ADD COLUMN IF NOT EXISTS updated_by_name TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_trend ADD COLUMN IF NOT EXISTS updated_at TIMESTAMPTZ NOT NULL DEFAULT now();`)
	return err
}

// EnsureTrend upserts the authoritative 8-year fiscal trajectory rows from
// CAG State Finances Audit Reports (actuals) and TN Budget (RE, IBE & RBE).
// ON CONFLICT updates all fields so figures can be corrected by redeploying.
func (s *BudgetStore) EnsureTrend(ctx context.Context) error {
	type row struct {
		fy              string
		stage           string
		gsdp            float64
		outstandingDebt float64
		fiscalDeficit   float64
		// revenueDeficit is stored as a POSITIVE magnitude (it is a deficit).
		revenueDeficit float64
	}
	const src = "CAG State Finances Audit Reports / TN Revised Budget 2026-27"
	rows := []row{
		{"2019-20", "Actuals", 1854952, 452103, 60179, 35909},
		{"2020-21", "Actuals (COVID)", 1900829, 503680, 87742, 62326},
		{"2021-22", "Actuals", 2071286, 559247, 73740, 46538},
		{"2022-23", "Actuals", 2364514, 652606, 81886, 36215},
		{"2023-24", "Actuals", 2722502, 726029, 90430, 45121},
		{"2024-25", "Actuals", 3115998, 853766, 101344, 45840}, // liabilities: Budget Memorandum Part I (RBE 2026-27) p.66
		{"2025-26", "Revised", 3567818, 977805, 124007, 69219}, // liabilities: Budget Memorandum Part I (RBE 2026-27) p.66
		{"2026-27", "Revised Budget", 4067312, 1098768, 121819, 55775},
	}
	for _, r := range rows {
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO budget_trend
				(fiscal_year, stage, gsdp, outstanding_debt, fiscal_deficit, revenue_deficit, source_url)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (fiscal_year) DO UPDATE SET
				stage            = EXCLUDED.stage,
				gsdp             = EXCLUDED.gsdp,
				outstanding_debt = EXCLUDED.outstanding_debt,
				fiscal_deficit   = EXCLUDED.fiscal_deficit,
				revenue_deficit  = EXCLUDED.revenue_deficit,
				source_url       = EXCLUDED.source_url`,
			r.fy, r.stage, r.gsdp, r.outstandingDebt, r.fiscalDeficit, r.revenueDeficit, src,
		); err != nil {
			return err
		}
	}
	return nil
}

// listTrend reads all budget_trend rows ordered by fiscal_year and computes
// the derived percentage fields.
func (s *BudgetStore) listTrend(ctx context.Context) ([]TrendPoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT fiscal_year, stage, gsdp, outstanding_debt, fiscal_deficit, revenue_deficit,
		       updated_by_name, updated_at
		FROM budget_trend
		ORDER BY fiscal_year`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []TrendPoint{}
	for rows.Next() {
		var t TrendPoint
		if err := rows.Scan(&t.FiscalYear, &t.Stage, &t.GSDP, &t.OutstandingDebt,
			&t.FiscalDeficit, &t.RevenueDeficit, &t.UpdatedByName, &t.UpdatedAt); err != nil {
			return nil, err
		}
		if t.GSDP > 0 {
			t.FiscalDeficitPct = t.FiscalDeficit / t.GSDP * 100
			t.DebtPct = t.OutstandingDebt / t.GSDP * 100
			t.RevenueDeficitPct = t.RevenueDeficit / t.GSDP * 100
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

// UpsertTrend inserts or updates a single trend-year row (Finance/Admin write).
// On conflict (fiscal_year) it updates all stored fields. The audit columns are
// written using the editor's display_name resolved from the users table.
func (s *BudgetStore) UpsertTrend(ctx context.Context, t TrendPoint, editorUserID string) (TrendPoint, error) {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO budget_trend
			(fiscal_year, stage, gsdp, outstanding_debt, fiscal_deficit, revenue_deficit,
			 source_url, updated_by_name, updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,'Finance Portal',
			COALESCE((SELECT display_name FROM users WHERE id = $7::uuid), ''), now())
		ON CONFLICT (fiscal_year) DO UPDATE SET
			stage            = EXCLUDED.stage,
			gsdp             = EXCLUDED.gsdp,
			outstanding_debt = EXCLUDED.outstanding_debt,
			fiscal_deficit   = EXCLUDED.fiscal_deficit,
			revenue_deficit  = EXCLUDED.revenue_deficit,
			updated_by_name  = COALESCE((SELECT display_name FROM users WHERE id = $7::uuid), budget_trend.updated_by_name),
			updated_at       = now()`,
		t.FiscalYear, t.Stage, t.GSDP, t.OutstandingDebt, t.FiscalDeficit, t.RevenueDeficit, editorUserID)
	if err != nil {
		return TrendPoint{}, err
	}
	// Return the saved row.
	var saved TrendPoint
	err = s.pool.QueryRow(ctx, `
		SELECT fiscal_year, stage, gsdp, outstanding_debt, fiscal_deficit, revenue_deficit,
		       updated_by_name, updated_at
		FROM budget_trend WHERE fiscal_year = $1`, t.FiscalYear).Scan(
		&saved.FiscalYear, &saved.Stage, &saved.GSDP, &saved.OutstandingDebt,
		&saved.FiscalDeficit, &saved.RevenueDeficit, &saved.UpdatedByName, &saved.UpdatedAt)
	if err != nil {
		return TrendPoint{}, err
	}
	if saved.GSDP > 0 {
		saved.FiscalDeficitPct = saved.FiscalDeficit / saved.GSDP * 100
		saved.DebtPct = saved.OutstandingDebt / saved.GSDP * 100
		saved.RevenueDeficitPct = saved.RevenueDeficit / saved.GSDP * 100
	}
	return saved, nil
}

// DeleteTrend removes one budget_trend row by fiscal year. Returns false (not an
// error) when the row does not exist.
func (s *BudgetStore) DeleteTrend(ctx context.Context, fiscalYear string) (bool, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM budget_trend WHERE fiscal_year = $1`, fiscalYear)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
