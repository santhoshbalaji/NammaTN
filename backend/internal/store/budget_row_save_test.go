package store

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestDepartmentRowInputEmpty(t *testing.T) {
	if !(DepartmentRowInput{}).Empty() {
		t.Fatal("a save with no parts should be empty")
	}
	if (DepartmentRowInput{OpeningDebt: f64p(0)}).Empty() {
		t.Fatal("an opening debt of 0 is a change, not an empty save")
	}
}

// SaveDepartmentRow writes allocation, actuals and opening debt in one
// transaction: when a later part fails, the earlier parts are rolled back.
// Run with TEST_DATABASE_URL pointing at a disposable PostgreSQL database.
func TestSaveDepartmentRowIsAtomic(t *testing.T) {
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
	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS departments (slug TEXT PRIMARY KEY, name TEXT NOT NULL)`,
		// The booted schema makes departments.category and users.email NOT NULL; a bare test DB lacks both.
		`ALTER TABLE departments ADD COLUMN IF NOT EXISTS category TEXT`,
		`INSERT INTO departments (slug,name,category) VALUES ('test-row-save','Row Save Test','test') ON CONFLICT DO NOTHING`,
		`CREATE TABLE IF NOT EXISTS users (id UUID PRIMARY KEY, display_name TEXT NOT NULL DEFAULT '')`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS email TEXT`,
		`INSERT INTO users (id, display_name, email) VALUES ('00000000-0000-0000-0000-0000000000f2','Row Saver','00000000-0000-0000-0000-0000000000f2@test.invalid') ON CONFLICT DO NOTHING`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	s := NewBudgetStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	const fy, slug, editor = "2026-27", "test-row-save", "00000000-0000-0000-0000-0000000000f2"
	clean := func() {
		if _, err := pool.Exec(ctx, `DELETE FROM budget_departments WHERE department_slug = $1`, slug); err != nil {
			t.Fatal(err)
		}
	}
	clean()
	defer clean()

	// Starting row: allocation 100+20, spent 40 with a source, opening debt 7.
	src := "https://financedept.tn.gov.in/q2.pdf"
	demand := 19
	start, err := s.SaveDepartmentRow(ctx, fy, slug, DepartmentRowInput{
		Allocation:  &DepartmentAllocationInput{DemandNo: &demand, AllocatedRevenue: 100, AllocatedCapital: 20},
		Actuals:     &DepartmentActualsInput{SpentToDate: 40, AsOfDate: strp("2026-09"), SourceURL: &src},
		OpeningDebt: f64p(7),
	}, editor)
	if err != nil {
		t.Fatal(err)
	}
	if start.Allocated != 120 || start.SpentToDate != 40 || start.OpeningDebt != 7 ||
		start.ActualsSourceURL != src || start.AsOfDate == nil || *start.AsOfDate != "2026-09-01" ||
		start.ActualsUpdatedByName != "Row Saver" {
		t.Fatalf("full save = %+v", start)
	}

	unchanged := func(label string) {
		t.Helper()
		d, err := s.GetDepartment(ctx, fy, slug)
		if err != nil || d == nil {
			t.Fatalf("%s: reload = %v %v", label, d, err)
		}
		if d.Allocated != 120 || d.SpentToDate != 40 || d.OpeningDebt != 7 || d.ActualsSourceURL != src {
			t.Fatalf("%s: half-saved row %+v", label, d)
		}
	}

	// The actuals (2nd part) fail — 31 February passes the handler's
	// YYYY-MM-DD check but not Postgres — so the allocation (1st) rolls back.
	if _, err := s.SaveDepartmentRow(ctx, fy, slug, DepartmentRowInput{
		Allocation: &DepartmentAllocationInput{DemandNo: &demand, AllocatedRevenue: 500, AllocatedCapital: 20},
		Actuals:    &DepartmentActualsInput{SpentToDate: 90, AsOfDate: strp("2026-02-31"), SourceURL: &src},
	}, editor); err == nil {
		t.Fatal("an impossible as-of date should fail the save")
	}
	unchanged("actuals failed")

	// The opening debt (3rd part) fails — the editor id is not a UUID — so
	// the allocation and actuals written before it roll back too.
	if _, err := s.SaveDepartmentRow(ctx, fy, slug, DepartmentRowInput{
		Allocation:  &DepartmentAllocationInput{DemandNo: &demand, AllocatedRevenue: 500, AllocatedCapital: 20},
		Actuals:     &DepartmentActualsInput{SpentToDate: 90},
		OpeningDebt: f64p(9),
	}, "not-a-uuid"); err == nil {
		t.Fatal("a bad editor id should fail the save")
	}
	unchanged("opening debt failed")

	// A partial save touches only its part: the actuals' source survives an
	// allocation-only save, and the old single-part methods still work.
	d, err := s.SaveDepartmentRow(ctx, fy, slug, DepartmentRowInput{
		Allocation: &DepartmentAllocationInput{DemandNo: &demand, AllocatedRevenue: 110, AllocatedCapital: 20},
	}, editor)
	if err != nil {
		t.Fatal(err)
	}
	if d.Allocated != 130 || d.SpentToDate != 40 || d.ActualsSourceURL != src || d.OpeningDebt != 7 {
		t.Fatalf("allocation-only save = %+v", d)
	}
	if d, err = s.SetOpeningDebt(ctx, fy, slug, 8, editor); err != nil || d.OpeningDebt != 8 {
		t.Fatalf("SetOpeningDebt = %+v %v", d, err)
	}
	if d, err = s.UpsertAllocation(ctx, fy, slug, DepartmentAllocationInput{AllocatedRevenue: 1, AllocatedCapital: 2}); err != nil || d.Allocated != 3 || d.DemandNo != nil {
		t.Fatalf("UpsertAllocation = %+v %v", d, err)
	}
}
