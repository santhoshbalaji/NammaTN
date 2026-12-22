package store

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestVisitWeeksCountReturningDevices(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	s := NewVisitStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	latest := func() VisitWeek {
		w, err := s.Weeks(ctx, 1)
		if err != nil {
			t.Fatal(err)
		}
		if len(w) == 0 {
			return VisitWeek{}
		}
		return w[0]
	}
	before := latest()
	// The apps send nothing and a made-up answer must not count or fail.
	for _, seen := range []SeenBefore{SeenNever, SeenWeek, SeenWeek, SeenMonth, SeenOlder, "", "hits = 0; --"} {
		if _, err := s.Record(ctx, "203.0.113.7", "test", seen); err != nil {
			t.Fatalf("%q: %v", seen, err)
		}
	}
	a := latest()
	got := [5]int64{a.Visits - before.Visits, a.New - before.New, a.Week - before.Week, a.Month - before.Month, a.Older - before.Older}
	if want := [5]int64{7, 1, 2, 1, 1}; got != want {
		t.Errorf("visits/new/week/month/older = %v, want %v", got, want)
	}
}
