package store

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Run with TEST_DATABASE_URL pointing at a disposable PostgreSQL database.
// The test proves that evidence-missing quarter rows remain auditable without
// leaking into the public totals.
func TestBudgetPublicTotalsRequireQuarterEvidence(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS departments (slug TEXT PRIMARY KEY, name TEXT NOT NULL)`); err != nil {
		t.Fatal(err)
	}
	// The booted schema makes category NOT NULL; a bare test DB has no such column.
	if _, err := pool.Exec(ctx, `ALTER TABLE departments ADD COLUMN IF NOT EXISTS category TEXT`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `INSERT INTO departments (slug,name,category) VALUES ('finance','Finance Department','test') ON CONFLICT DO NOTHING`); err != nil {
		t.Fatal(err)
	}

	s := NewBudgetStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureWhitePaperBaseline(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.EnsureBudgetAllocations(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO budget_quarters (fiscal_year,department_slug,quarter,income,expenditure,debt_repaid)
		VALUES ('2026-27','finance',1,200,300,10)
		ON CONFLICT (fiscal_year,department_slug,quarter) DO UPDATE SET
			income=200,expenditure=300,debt_repaid=10,source_url=''`); err != nil {
		t.Fatal(err)
	}

	ov, err := s.Overview(ctx, "2026-27")
	if err != nil {
		t.Fatal(err)
	}
	if ov.RevenueReceipts != 350027 || ov.State.GrossBorrowings != 173445 || ov.FiscalDeficit != 121819 {
		t.Fatalf("unexpected official overview: receipts %.0f, gross borrowing %.0f, fiscal deficit %.0f", ov.RevenueReceipts, ov.State.GrossBorrowings, ov.FiscalDeficit)
	}
	if ov.ConsolidatedSpent != 0 {
		t.Fatalf("unsourced expenditure leaked into public total: %.0f", ov.ConsolidatedSpent)
	}
	finance, err := s.GetDepartment(ctx, "2026-27", "finance")
	if err != nil {
		t.Fatal(err)
	}
	if finance.ActualsEvidenceStatus != "evidence_missing" || finance.SpentToDate != 300 || finance.SourceLinkedSpentToDate != 0 {
		t.Fatalf("unexpected unsourced row classification: %+v", finance)
	}

	if _, err := pool.Exec(ctx, `UPDATE budget_quarters SET source_url='https://example.gov.in/q1.pdf' WHERE fiscal_year='2026-27' AND department_slug='finance' AND quarter=1`); err != nil {
		t.Fatal(err)
	}
	ov, err = s.Overview(ctx, "2026-27")
	if err != nil {
		t.Fatal(err)
	}
	if ov.ConsolidatedSpent != 300 {
		t.Fatalf("source-linked expenditure was not published: %.0f", ov.ConsolidatedSpent)
	}
}
