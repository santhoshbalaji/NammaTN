package store

import (
	"context"
	"math"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/budgetdata"
)

func TestDemandBookRollupExcludesStatewideCharges(t *testing.T) {
	book, err := budgetdata.DemandBooks()
	if err != nil {
		t.Fatal(err)
	}
	r := demandBookRollup(book, "2026-27")
	var capital float64
	for slug, d := range r {
		capital += d.capital
		if slug == "finance" && len(d.demands) != 1 {
			t.Fatalf("finance should carry only its own demand 16, got %v", d.demands)
		}
	}
	// Speech: capital expenditure 56,985.11 (all of it sits in department demands).
	if math.Abs(capital-56985.11) > 0.5 {
		t.Fatalf("department capital %.2f != 56,985.11", capital)
	}
	if got := r["home"].demands; len(got) != 5 {
		t.Fatalf("home should roll up demands 22-25 and 37, got %v", got)
	}
}

// Run with TEST_DATABASE_URL pointing at a disposable PostgreSQL database.
func TestDemandBookAllocationsReplacePlaceholders(t *testing.T) {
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
	s := NewBudgetStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO budget_departments (fiscal_year, department_slug, allocated_revenue, spent_to_date, note, source_url)
		VALUES ('2025-26', 'school-education', 46767, 20800, 'Provisional — awaiting department confirmation', $1)
		ON CONFLICT (fiscal_year, department_slug) DO UPDATE SET spent_to_date = 20800, note = EXCLUDED.note, source_url = EXCLUDED.source_url`,
		budgetAllocationSource); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO budget_quarters (fiscal_year, department_slug, quarter, income, expenditure, debt_repaid)
		VALUES ('2026-27', 'finance', 1, 200, 300, 10)
		ON CONFLICT (fiscal_year, department_slug, quarter) DO UPDATE SET income = 200, expenditure = 300, debt_repaid = 10, source_url = '', note = ''`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `
		INSERT INTO budget_departments (fiscal_year, department_slug, spent_to_date) VALUES ('2026-27', 'finance', 300)
		ON CONFLICT (fiscal_year, department_slug) DO UPDATE SET spent_to_date = 300, actuals_source_url = '', revised_estimate = NULL, as_of_date = NULL`); err != nil {
		t.Fatal(err)
	}
	if _, err := s.EnsureBudgetAllocations(ctx); err != nil {
		t.Fatal(err)
	}
	var financeSpent float64
	if err := pool.QueryRow(ctx, `SELECT spent_to_date FROM budget_departments WHERE fiscal_year = '2026-27' AND department_slug = 'finance'`).Scan(&financeSpent); err != nil {
		t.Fatal(err)
	}
	if financeSpent != 0 {
		t.Fatalf("fixture spend left on the finance row: %.0f", financeSpent)
	}
	var spent, rev, capital float64
	if err := pool.QueryRow(ctx, `SELECT spent_to_date, allocated_revenue, allocated_capital FROM budget_departments
		WHERE fiscal_year = '2025-26' AND department_slug = 'school-education'`).Scan(&spent, &rev, &capital); err != nil {
		t.Fatal(err)
	}
	if spent != 0 || rev < 40000 || capital <= 0 {
		t.Fatalf("2025-26 school education not rebuilt from the demand book: spent %.0f rev %.0f cap %.0f", spent, rev, capital)
	}
	var n int
	if err := pool.QueryRow(ctx, `SELECT COUNT(*) FROM budget_quarters WHERE fiscal_year = '2026-27' AND department_slug = 'finance' AND quarter = 1`).Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != 0 {
		t.Fatal("test fixture quarter row was not removed")
	}
}
