package store

import (
	"context"
	"errors"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func strp(s string) *string   { return &s }
func f64p(v float64) *float64 { return &v }

func TestResolveActuals(t *testing.T) {
	old := actualsProvenance{revised: f64p(120), spent: 40, asOf: "2026-09-01", note: "Q2 MIS", sourceURL: "https://finance.tn.gov.in/q2.pdf"}

	// Another column was edited: same amounts, no provenance sent → nothing to write.
	if _, _, _, write := resolveActuals(old, DepartmentActualsInput{RevisedEstimate: f64p(120), SpentToDate: 40}); write {
		t.Fatal("an unchanged save must not touch the actuals")
	}
	// Same amounts, new source sent → the source changes, the rest is kept.
	asOf, note, src, write := resolveActuals(old, DepartmentActualsInput{RevisedEstimate: f64p(120), SpentToDate: 40, SourceURL: strp("https://finance.tn.gov.in/q2-final.pdf")})
	if !write || asOf != "2026-09-01" || note != "Q2 MIS" || src != "https://finance.tn.gov.in/q2-final.pdf" {
		t.Fatalf("source-only update = %q %q %q %v", asOf, note, src, write)
	}
	// New amount without provenance → the old citation does not stay on it.
	asOf, note, src, write = resolveActuals(old, DepartmentActualsInput{RevisedEstimate: f64p(120), SpentToDate: 55})
	if !write || asOf != "" || note != "" || src != "" {
		t.Fatalf("changed amount kept stale provenance: %q %q %q", asOf, note, src)
	}
	// New amount with its own source and month.
	asOf, _, src, _ = resolveActuals(old, DepartmentActualsInput{RevisedEstimate: nil, SpentToDate: 55, AsOfDate: strp("2026-12"), SourceURL: strp("https://x.tn.gov.in/q3.pdf")})
	if asOf != "2026-12-01" || src != "https://x.tn.gov.in/q3.pdf" {
		t.Fatalf("new provenance = %q %q", asOf, src)
	}
	// Clearing the revised estimate is a change.
	if _, _, src, _ = resolveActuals(old, DepartmentActualsInput{SpentToDate: 40}); src != "" {
		t.Fatal("dropping the revised estimate should clear unsent provenance")
	}
	// A brand-new row with nothing sent and zero amounts writes nothing.
	if _, _, _, write = resolveActuals(actualsProvenance{}, DepartmentActualsInput{}); write {
		t.Fatal("empty save on a missing row should not create one")
	}
}

// Run with TEST_DATABASE_URL pointing at a disposable PostgreSQL database.
func TestBudgetProvenanceAndDraftYears(t *testing.T) {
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
		`INSERT INTO departments (slug,name,category) VALUES ('finance','Finance Department','test'), ('test-provenance','Provenance Test','test') ON CONFLICT DO NOTHING`,
		`CREATE TABLE IF NOT EXISTS users (id UUID PRIMARY KEY, display_name TEXT NOT NULL DEFAULT '')`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS email TEXT`,
		`INSERT INTO users (id, display_name, email) VALUES ('00000000-0000-0000-0000-0000000000f1','Finance Officer','00000000-0000-0000-0000-0000000000f1@test.invalid') ON CONFLICT DO NOTHING`,
		`CREATE TABLE IF NOT EXISTS schemes (slug TEXT, fiscal_year TEXT, name TEXT, department_slug TEXT, sector TEXT, allocation DOUBLE PRECISION,
			status TEXT, category TEXT, description TEXT, geography_scope TEXT, district_slugs TEXT[], amount_type TEXT, amount_note TEXT, source_url TEXT,
			UNIQUE (fiscal_year, slug))`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	const editor = "00000000-0000-0000-0000-0000000000f1"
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
	if _, err := pool.Exec(ctx, `DELETE FROM budget_state WHERE fiscal_year = '2027-28'; DELETE FROM budget_departments WHERE fiscal_year = '2027-28'`); err != nil {
		t.Fatal(err)
	}

	// Provenance survives a save of another column, and is cleared by a new
	// amount (a department with no quarterly ledger, so direct actuals count).
	if _, err := pool.Exec(ctx, `DELETE FROM budget_departments WHERE department_slug = 'test-provenance'`); err != nil {
		t.Fatal(err)
	}
	src := "https://financedept.tn.gov.in/q2.pdf"
	if _, err := s.UpdateActuals(ctx, "2026-27", "test-provenance", DepartmentActualsInput{
		SpentToDate: 40, AsOfDate: strp("2026-09"), Note: strp("Q2"), SourceURL: &src,
	}, editor); err != nil {
		t.Fatal(err)
	}
	d, err := s.UpdateActuals(ctx, "2026-27", "test-provenance", DepartmentActualsInput{SpentToDate: 40}, editor)
	if err != nil {
		t.Fatal(err)
	}
	if d.ActualsSourceURL != src || d.AsOfDate == nil || *d.AsOfDate != "2026-09-01" || d.ActualsNote != "Q2" || d.ActualsEvidenceStatus != "source_linked" {
		t.Fatalf("unchanged save lost provenance: %+v", d)
	}
	d, err = s.UpdateActuals(ctx, "2026-27", "test-provenance", DepartmentActualsInput{SpentToDate: 41}, editor)
	if err != nil {
		t.Fatal(err)
	}
	if d.ActualsSourceURL != "" || d.AsOfDate != nil || d.ActualsEvidenceStatus != "evidence_missing" {
		t.Fatalf("new amount kept the old citation: %+v", d)
	}
	if _, err := pool.Exec(ctx, `DELETE FROM budget_departments WHERE department_slug = 'test-provenance'`); err != nil {
		t.Fatal(err)
	}

	// A cloned year is a draft: hidden from public years, shown to staff, publishable once.
	before, err := s.LatestFiscalYear(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.CloneFiscalYear(ctx, "2026-27", "2027-28", editor); err != nil {
		t.Fatal(err)
	}
	defer pool.Exec(ctx, `DELETE FROM budget_state WHERE fiscal_year = '2027-28'; DELETE FROM budget_departments WHERE fiscal_year = '2027-28'; DELETE FROM schemes WHERE fiscal_year = '2027-28'`)
	if latest, _ := s.LatestFiscalYear(ctx); latest != before {
		t.Fatalf("latest public year = %s, want %s", latest, before)
	}
	public, _ := s.ListYears(ctx, false)
	staff, _ := s.ListYears(ctx, true)
	if contains(public, "2027-28") || !contains(staff, "2027-28") {
		t.Fatalf("years public %v staff %v", public, staff)
	}
	if draft, _ := s.IsDraftYear(ctx, "2027-28"); !draft {
		t.Fatal("clone should be a draft")
	}
	st, err := s.GetState(ctx, "2027-28")
	if err != nil || st == nil || st.SourceURL != "" {
		t.Fatalf("clone kept last year's source: %+v %v", st, err)
	}
	y, err := s.PublishFiscalYear(ctx, "2027-28", "https://financedept.tn.gov.in/budget-2027-28.pdf", editor)
	if err != nil || y.Status != "published" || y.PublishedByName != "Finance Officer" || y.SourceURL == "" {
		t.Fatalf("publish = %+v %v", y, err)
	}
	if _, err := s.PublishFiscalYear(ctx, "2027-28", "https://x.in/a.pdf", editor); !errors.Is(err, ErrNotDraft) {
		t.Fatalf("second publish err = %v", err)
	}
	if public, _ = s.ListYears(ctx, false); !contains(public, "2027-28") {
		t.Fatalf("published year missing: %v", public)
	}
}

func contains(xs []string, x string) bool {
	for _, v := range xs {
		if v == x {
			return true
		}
	}
	return false
}
