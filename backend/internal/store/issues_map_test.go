package store

import (
	"context"
	"testing"
)

func seedAt(t *testing.T, s *IssueStore, reporter string, lat, lng float64) int {
	t.Helper()
	id, err := s.Create(context.Background(), CreateIssueInput{
		Title: "map test", CategorySlug: "other", ReporterID: reporter, ReporterName: "Map Test",
		Latitude: lat, Longitude: lng, IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create at (%f,%f): %v", lat, lng, err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })
	return id
}

// TestMapBBoxFilters pins the viewport bounding box: an issue inside the box is
// returned, one outside is not. Gated on TEST_DATABASE_URL.
func TestMapBBoxFilters(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)
	reporter := makeUser(t, pool, "mapper")
	cleanupUsers(t, pool, []string{reporter})

	chennai := seedAt(t, s, reporter, 13.0827, 80.2707) // inside the box below
	delhi := seedAt(t, s, reporter, 28.6139, 77.2090)   // far outside

	// A box around Chennai/Tamil Nadu.
	f := IssueFilter{HasBBox: true, MinLng: 78, MinLat: 8, MaxLng: 81, MaxLat: 14}
	pts, err := s.Points(ctx, f)
	if err != nil {
		t.Fatalf("points: %v", err)
	}
	in, out := false, false
	for _, p := range pts {
		if p.ID == chennai {
			in = true
		}
		if p.ID == delhi {
			out = true
		}
	}
	if !in {
		t.Error("issue inside bbox was not returned")
	}
	if out {
		t.Error("issue outside bbox leaked into the viewport result")
	}

	n, err := s.CountPoints(ctx, f)
	if err != nil || n < 1 {
		t.Fatalf("CountPoints = %d, err=%v (want >=1)", n, err)
	}
}

// TestIdempotentCreate verifies a repeated submission with the same idempotency
// key returns the original issue instead of creating a duplicate.
func TestIdempotentCreate(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)
	if err := s.EnsureSchema(ctx); err != nil { // ensure issue_idempotency exists
		t.Fatalf("ensure schema: %v", err)
	}
	reporter := makeUser(t, pool, "idem")
	cleanupUsers(t, pool, []string{reporter})

	key := uniqueType("idem-key")
	in := CreateIssueInput{
		Title: "idempotent report", CategorySlug: "other",
		ReporterID: reporter, ReporterName: "Idem", IsPublic: true, IdempotencyKey: key,
	}
	id1, err := s.Create(ctx, in)
	if err != nil {
		t.Fatalf("first create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id1) })

	id2, err := s.Create(ctx, in) // same key
	if err != nil {
		t.Fatalf("retry create: %v", err)
	}
	if id2 != id1 {
		t.Fatalf("retry created a duplicate: id1=%d id2=%d", id1, id2)
	}

	// A different key creates a distinct issue.
	in.IdempotencyKey = uniqueType("idem-key2")
	id3, err := s.Create(ctx, in)
	if err != nil {
		t.Fatalf("third create: %v", err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id3) })
	if id3 == id1 {
		t.Error("a different idempotency key should create a new issue")
	}
}

// TestClusterPoints verifies grid clustering aggregates points without losing
// any. Gated on TEST_DATABASE_URL.
func TestClusterPoints(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewIssueStore(pool)
	reporter := makeUser(t, pool, "cluster")
	cleanupUsers(t, pool, []string{reporter})

	// Three points very close together should collapse into one coarse-grid cell.
	for _, d := range []float64{0, 0.001, 0.002} {
		seedAt(t, s, reporter, 11.0+d, 78.0+d)
	}
	f := IssueFilter{HasBBox: true, MinLng: 77.9, MinLat: 10.9, MaxLng: 78.2, MaxLat: 11.2}
	clusters, err := s.ClusterPoints(ctx, f, 1.0) // 1° grid → all three in one cell
	if err != nil {
		t.Fatalf("cluster: %v", err)
	}
	total := 0
	for _, c := range clusters {
		total += c.Count
	}
	if total < 3 {
		t.Errorf("clusters lost points: total=%d want>=3", total)
	}
}
