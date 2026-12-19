package store

import (
	"context"
	"testing"
)

// TestNearCounts pins the feed-hero pulse query: a freshly created public issue
// increments both the overall total and the per-district near count, and the
// near count is scoped to the requested district. Gated on TEST_DATABASE_URL.
func TestNearCounts(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)

	// Pick a seeded AC whose district we can scope to.
	var acID, districtID int
	if err := pool.QueryRow(ctx,
		`SELECT id, district_id FROM assembly_constituencies WHERE district_id IS NOT NULL ORDER BY id LIMIT 1`).
		Scan(&acID, &districtID); err != nil {
		t.Fatalf("need a seeded AC with a district: %v", err)
	}
	var reporterID string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&reporterID); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}

	total0, near0, err := s.NearCounts(ctx, districtID)
	if err != nil {
		t.Fatalf("baseline NearCounts: %v", err)
	}

	id, err := s.Create(ctx, CreateIssueInput{
		Title:        "near-pulse count test",
		CategorySlug: "other",
		AcID:         acID,
		ReporterID:   reporterID,
		ReporterName: "Pulse Test",
		IsPublic:     true,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })

	total1, near1, err := s.NearCounts(ctx, districtID)
	if err != nil {
		t.Fatalf("post-create NearCounts: %v", err)
	}
	if total1 != total0+1 {
		t.Errorf("total = %d, want %d", total1, total0+1)
	}
	if near1 != near0+1 {
		t.Errorf("near = %d, want %d (district %d)", near1, near0+1, districtID)
	}

	// A district with no issues (id 0) must report near = 0 while total is unchanged.
	totalAll, nearNone, err := s.NearCounts(ctx, 0)
	if err != nil {
		t.Fatalf("NearCounts(0): %v", err)
	}
	if nearNone != 0 {
		t.Errorf("near for district 0 = %d, want 0", nearNone)
	}
	if totalAll != total1 {
		t.Errorf("total for district 0 = %d, want %d", totalAll, total1)
	}
}
