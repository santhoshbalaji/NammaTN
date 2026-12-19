package store

import (
	"context"
	"errors"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// policyNoteFixture runs the real policy_note_tables schema in a throwaway
// Postgres schema. Needs TEST_DATABASE_URL (CI has no database).
func policyNoteFixture(t *testing.T) *PolicyNoteStore {
	t.Helper()
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is required for policy note integration tests")
	}
	ctx := context.Background()
	root, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	schema := fmt.Sprintf("pn_test_%d", time.Now().UnixNano())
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
	s := NewPolicyNoteStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureSchema(ctx); err != nil { // idempotent
		t.Fatal(err)
	}
	return s
}

func pnCandidate(title string, rows [][]string) PolicyNoteCandidate {
	return PolicyNoteCandidate{
		DepartmentSlug: "agriculture", NoteURL: "https://cms.tn.gov.in/cms_migrated/document/docfiles/agri_e_pn_2026_27.pdf",
		NoteYear: "2026-27", PDFPage: 55, PDFPageEnd: 55, Title: title, Unit: "Nos.", Scope: "Seed Certification",
		Columns: []string{"District", "Units"}, Rows: rows, SourceText: "Ariyalur 3", Checks: "no total row",
	}
}

func TestPolicyNoteQueueAgainstPostgres(t *testing.T) {
	s := policyNoteFixture(t)
	ctx := context.Background()
	a := pnCandidate("Seed processing units", [][]string{{"Ariyalur", "3"}, {"Chengalpattu", "2"}})
	b := pnCandidate("Soil testing laboratories", [][]string{{"Ariyalur", "1"}})
	b.PDFPage, b.PDFPageEnd = 64, 64

	// New candidates enter as pending; nothing is public.
	if added, re, err := s.ImportCandidates(ctx, []PolicyNoteCandidate{a, b}); err != nil || added != 2 || re != 0 {
		t.Fatalf("first import: added %d resubmitted %d err %v", added, re, err)
	}
	if added, re, err := s.ImportCandidates(ctx, []PolicyNoteCandidate{a, b}); err != nil || added != 0 || re != 0 {
		t.Fatalf("unchanged re-import: added %d resubmitted %d err %v", added, re, err)
	}
	if pub, _ := s.Published(ctx, "agriculture", "2026-27"); len(pub) != 0 {
		t.Fatalf("published before review: %d", len(pub))
	}
	pending, err := s.List(ctx, "pending", "agriculture")
	if err != nil || len(pending) != 2 || pending[0].PDFPage != 55 || len(pending[0].Rows) != 2 || pending[0].Rows[1][0] != "Chengalpattu" {
		t.Fatalf("pending = %+v, %v", pending, err)
	}

	// Approve one, reject the other; a second review conflicts.
	if err := s.Review(ctx, pending[0].ID, true, "matches p.55", "admin-1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Review(ctx, pending[1].ID, false, "columns shifted", "admin-1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Review(ctx, pending[0].ID, false, "", "admin-2"); !errors.Is(err, ErrPolicyNoteNotPending) {
		t.Fatalf("second review: %v", err)
	}
	pub, err := s.Published(ctx, "agriculture", "2026-27")
	if err != nil || len(pub) != 1 || pub[0].Title != a.Title || pub[0].ReviewedAt.IsZero() {
		t.Fatalf("published = %+v, %v", pub, err)
	}
	counts, _ := s.Counts(ctx)
	if counts["approved"] != 1 || counts["rejected"] != 1 || counts["pending"] != 0 {
		t.Fatalf("counts = %v", counts)
	}

	// A changed approved table goes back to pending and off the public page.
	a.Rows[0][1] = "4"
	if added, re, err := s.ImportCandidates(ctx, []PolicyNoteCandidate{a, b}); err != nil || added != 0 || re != 1 {
		t.Fatalf("changed import: added %d resubmitted %d err %v", added, re, err)
	}
	if pub, _ := s.Published(ctx, "agriculture", "2026-27"); len(pub) != 0 {
		t.Fatalf("changed table still published: %+v", pub)
	}
	again, _ := s.List(ctx, "pending", "")
	if len(again) != 1 || !again[0].Resubmitted || again[0].ReviewedBy != "" || again[0].Rows[0][1] != "4" {
		t.Fatalf("resubmitted = %+v", again)
	}

	// Malformed candidates never reach the queue.
	bad := pnCandidate("Ragged", [][]string{{"only one cell"}})
	if _, _, err := s.ImportCandidates(ctx, []PolicyNoteCandidate{bad}); err == nil {
		t.Fatal("ragged rows imported")
	}
	bad = pnCandidate("Off-site", [][]string{{"a", "b"}})
	bad.NoteURL = "https://example.com/pn.pdf"
	if _, _, err := s.ImportCandidates(ctx, []PolicyNoteCandidate{bad}); err == nil {
		t.Fatal("non-government URL imported")
	}
}
