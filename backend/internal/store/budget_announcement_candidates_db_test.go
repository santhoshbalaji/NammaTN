package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/budgetdata"
)

// announcementQueueFixture runs the real budget transparency and queue schemas
// in a throwaway Postgres schema. Needs TEST_DATABASE_URL (CI has none).
func announcementQueueFixture(t *testing.T) (*AnnouncementCandidateStore, *BudgetTransparencyStore, *pgxpool.Pool) {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is required for announcement queue integration tests")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("ac_test_%d", time.Now().UnixNano())
	if _, err = root.Exec(ctx, "CREATE SCHEMA "+schema); err != nil {
		root.Close()
		t.Fatal(err)
	}
	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		t.Fatal(err)
	}
	cfg.ConnConfig.RuntimeParams["search_path"] = schema
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		pool.Close()
		_, _ = root.Exec(context.Background(), "DROP SCHEMA "+schema+" CASCADE")
		root.Close()
	})
	if _, err := pool.Exec(ctx, `CREATE TABLE departments (slug TEXT PRIMARY KEY, name TEXT NOT NULL);
		INSERT INTO departments VALUES ('energy','Energy')`); err != nil {
		t.Fatal(err)
	}
	register := NewBudgetTransparencyStore(pool)
	if err := register.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	queue := NewAnnouncementCandidateStore(pool)
	for range 2 { // idempotent
		if err := queue.EnsureSchema(ctx); err != nil {
			t.Fatal(err)
		}
	}
	return queue, register, pool
}

func TestAnnouncementQueueAgainstPostgres(t *testing.T) {
	queue, register, pool := announcementQueueFixture(t)
	ctx := context.Background()
	cs, err := budgetdata.ReadAnnouncementCandidates(os.DirFS("testdata"))
	if err != nil || len(cs) != 2 {
		t.Fatalf("fixture: %d candidates, %v", len(cs), err)
	}
	// A seeded 2026-27 row that the queue must never touch.
	if _, err := pool.Exec(ctx, `INSERT INTO budget_announcements_registry (registry_id, fiscal_year, department_slug, title)
		VALUES ('A-001','2026-27','energy','Seeded row')`); err != nil {
		t.Fatal(err)
	}
	listed := func(fy string) []BudgetAnnouncement {
		t.Helper()
		out, err := register.ListAnnouncements(ctx, fy, "", "")
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	deliveries := func(fy string) int {
		t.Helper()
		d, err := register.ListDelivery(ctx, fy, "")
		if err != nil {
			t.Fatal(err)
		}
		return len(d)
	}
	seededUntouched := func() {
		t.Helper()
		if s := listed("2026-27"); len(s) != 1 || s[0].Title != "Seeded row" {
			t.Fatalf("2026-27 changed: %+v", s)
		}
	}

	// Pending: hidden everywhere.
	if added, re, err := queue.ImportCandidates(ctx, cs); err != nil || added != 2 || re != 0 {
		t.Fatalf("import: added %d resubmitted %d err %v", added, re, err)
	}
	if added, re, err := queue.ImportCandidates(ctx, cs); err != nil || added != 0 || re != 0 {
		t.Fatalf("unchanged re-import: added %d resubmitted %d err %v", added, re, err)
	}
	if got := listed("2027-28"); len(got) != 0 || deliveries("2027-28") != 0 {
		t.Fatalf("pending candidates are public: %+v", got)
	}
	pending, err := queue.List(ctx, "pending", "2027-28")
	if err != nil || len(pending) != 2 || pending[0].RegistryID != "A-001" || pending[0].SourceText != "fixture text" {
		t.Fatalf("pending = %+v, %v", pending, err)
	}

	// Approved: public for its year, with the stated meanings.
	for _, p := range pending {
		if err := queue.Review(ctx, p.ID, true, "matches the speech", "7"); err != nil {
			t.Fatal(err)
		}
	}
	if err := queue.Review(ctx, pending[0].ID, false, "", "8"); !errors.Is(err, ErrAnnouncementCandidateNotPending) {
		t.Fatalf("second review: %v", err)
	}
	pub := listed("2027-28")
	if len(pub) != 2 || deliveries("2027-28") != 2 {
		t.Fatalf("published = %+v", pub)
	}
	a, b := pub[0], pub[1]
	if a.CurrentYearProvision == nil || *a.CurrentYearProvision != 2.5 || a.RBEAmount == nil || *a.RBEAmount != 2.5 ||
		a.AmountType != "current_year_rbe" || a.FundingStatus != "confirmed" || a.Stage != StageFunded ||
		a.DistrictSlug != "madurai" || a.GeographyScope != "district" || a.SourceURL != "https://financedept.tn.gov.in/test-fixture-speech.pdf#page=2" {
		t.Fatalf("A-001 = %+v", a)
	}
	if b.CurrentYearProvision != nil || b.RBEAmount != nil || b.TotalProjectCost == nil || *b.TotalProjectCost != 100 ||
		b.AmountType != "programme_total" || b.FundingStatus != "not_stated" || b.Stage != StageAnnounced ||
		b.GeographyScope != "statewide" || b.SpeechReference != "PDF page 3" || b.DemandNo != nil {
		t.Fatalf("A-002 = %+v", b)
	}
	seededUntouched()

	// Edited: withdrawn from the public register and pending again; the
	// unchanged one stays published.
	cs[0].CurrentYearAmount = &budgetdata.AnnouncementAmount{Value: 300, Unit: budgetdata.UnitINRLakh}
	if added, re, err := queue.ImportCandidates(ctx, cs); err != nil || added != 0 || re != 1 {
		t.Fatalf("changed import: added %d resubmitted %d err %v", added, re, err)
	}
	if got := listed("2027-28"); len(got) != 1 || got[0].RegistryID != "A-002" || deliveries("2027-28") != 1 {
		t.Fatalf("changed candidate still public: %+v", got)
	}
	again, _ := queue.List(ctx, "pending", "")
	if len(again) != 1 || !again[0].Resubmitted || again[0].ReviewedBy != "" || again[0].CurrentYearAmount.Value != 300 {
		t.Fatalf("resubmitted = %+v", again)
	}
	if err := queue.Review(ctx, again[0].ID, true, "", "7"); err != nil {
		t.Fatal(err)
	}
	if got := listed("2027-28"); len(got) != 2 || *got[0].CurrentYearProvision != 3 {
		t.Fatalf("re-approved = %+v", got)
	}
	seededUntouched()

	// Rejected candidates stay hidden; an unknown department cannot publish.
	extra := cs[1]
	extra.RegistryID, extra.DepartmentSlug = "A-003", "no-such-department"
	rejected := cs[1]
	rejected.RegistryID = "A-004"
	if _, _, err := queue.ImportCandidates(ctx, []budgetdata.AnnouncementCandidate{extra, rejected}); err != nil {
		t.Fatal(err)
	}
	two, _ := queue.List(ctx, "pending", "")
	if err := queue.Review(ctx, two[0].ID, true, "", "7"); !errors.Is(err, ErrAnnouncementCandidateUnpublishable) {
		t.Fatalf("unknown department: %v", err)
	}
	if err := queue.Review(ctx, two[1].ID, false, "not in the speech", "7"); err != nil {
		t.Fatal(err)
	}
	counts, _ := queue.Counts(ctx)
	if counts["approved"] != 2 || counts["pending"] != 1 || counts["rejected"] != 1 || len(listed("2027-28")) != 2 {
		t.Fatalf("counts = %v, public %d", counts, len(listed("2027-28")))
	}

	// The seeded year is refused at import.
	seeded := cs[0]
	seeded.FiscalYear = "2026-27"
	if _, _, err := queue.ImportCandidates(ctx, []budgetdata.AnnouncementCandidate{seeded}); err == nil {
		t.Fatal("a 2026-27 candidate was imported")
	}
	seededUntouched()
}
