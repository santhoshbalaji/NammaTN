package store

import (
	"context"
	"testing"
)

// One-time rebuilds are recorded once and then reported as applied.
// Database-backed (TEST_DATABASE_URL).
func TestPoliceDataRefreshRecord(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewPoliceStore(pool)
	const v = "test-police-roster-refresh"
	cleanup := func() { _, _ = pool.Exec(ctx, `DELETE FROM reference_data_refreshes WHERE version=$1`, v) }
	cleanup()
	t.Cleanup(cleanup)

	if done, err := s.DataRefreshApplied(ctx, v); err != nil || done {
		t.Fatalf("before: done=%v err=%v", done, err)
	}
	for range 2 { // recording twice is harmless
		if err := s.RecordDataRefresh(ctx, v, []string{"https://www.police.tn.gov.in/citizenportal/contact-us/dist"}); err != nil {
			t.Fatal(err)
		}
	}
	if done, err := s.DataRefreshApplied(ctx, v); err != nil || !done {
		t.Fatalf("after: done=%v err=%v", done, err)
	}
}
