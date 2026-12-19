package store

import (
	"context"
	"testing"
)

// TestCreateBackfillsDistrictFromAC pins the AC→district backfill: a report
// filed with only the mandatory constituency picker (no details expander) must
// still land in that constituency's district — district scoping drives board
// filters, stats, the routing heuristic and local-contact joins.
func TestCreateBackfillsDistrictFromAC(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)

	var acID, wantDistrict int
	if err := pool.QueryRow(ctx,
		`SELECT id, district_id FROM assembly_constituencies WHERE district_id IS NOT NULL ORDER BY id LIMIT 1`).
		Scan(&acID, &wantDistrict); err != nil {
		t.Fatalf("need a seeded AC with a district: %v", err)
	}
	var reporterID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&reporterID); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}

	id, err := s.Create(ctx, CreateIssueInput{
		Title:        "district-backfill test",
		CategorySlug: "other",
		AcID:         acID,
		ReporterID:   reporterID,
		ReporterName: "Backfill Test",
		IsPublic:     true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })

	var gotDistrict *int
	if err := pool.QueryRow(ctx, `SELECT district_id FROM issues WHERE id = $1`, id).Scan(&gotDistrict); err != nil {
		t.Fatalf("read back: %v", err)
	}
	if gotDistrict == nil || *gotDistrict != wantDistrict {
		got := -1
		if gotDistrict != nil {
			got = *gotDistrict
		}
		t.Errorf("district_id = %d, want %d (backfilled from AC %d)", got, wantDistrict, acID)
	}
}

// TestVoteAutoFollows pins the engagement loop: confirming (or disputing) an
// issue subscribes the voter, so threshold-crossing notifications reach the
// citizens whose votes produced the crossing.
func TestVoteAutoFollows(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)

	var reporterID, voterID string
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, display_name)
		VALUES ('autofollow-reporter@test.local', 'x', 'Reporter')
		ON CONFLICT (email) DO UPDATE SET display_name = EXCLUDED.display_name
		RETURNING id::text`).Scan(&reporterID); err != nil {
		t.Fatalf("seed reporter: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO users (email, password_hash, display_name)
		VALUES ('autofollow-voter@test.local', 'x', 'Voter')
		ON CONFLICT (email) DO UPDATE SET display_name = EXCLUDED.display_name
		RETURNING id::text`).Scan(&voterID); err != nil {
		t.Fatalf("seed voter: %v", err)
	}

	id, err := s.Create(ctx, CreateIssueInput{
		Title: "autofollow test", CategorySlug: "other",
		ReporterID: reporterID, ReporterName: "Reporter", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })

	if _, err := s.Vote(ctx, id, voterID, "report", "confirm"); err != nil {
		t.Fatalf("vote: %v", err)
	}
	var follows bool
	if err := pool.QueryRow(ctx,
		`SELECT EXISTS(SELECT 1 FROM issue_follows WHERE issue_id = $1 AND user_id = $2)`,
		id, voterID).Scan(&follows); err != nil {
		t.Fatalf("check follow: %v", err)
	}
	if !follows {
		t.Error("voting did not auto-follow the issue")
	}
}

// TestListKeywordSearch pins the q filter: words from the title or description
// find the issue; non-matching words don't.
func TestListKeywordSearch(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)

	var reporterID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&reporterID); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}
	id, err := s.Create(ctx, CreateIssueInput{
		Title: "kwsearch zebra crossing faded", Description: "the qqxyzzy paint is gone",
		CategorySlug: "other", ReporterID: reporterID, ReporterName: "KW", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })

	find := func(q string) bool {
		items, _, _, err := s.List(ctx, IssueFilter{Q: q, Limit: 50}, "")
		if err != nil {
			t.Fatalf("list q=%q: %v", q, err)
		}
		for _, it := range items {
			if it.ID == id {
				return true
			}
		}
		return false
	}
	if !find("zebra crossing") {
		t.Error("title keyword did not match")
	}
	if !find("qqxyzzy") {
		t.Error("description keyword did not match")
	}
	if find("nonexistentkeyword999") {
		t.Error("unrelated keyword matched")
	}
}
