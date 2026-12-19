package handler

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/livecontacts"
	"nammatn/backend/internal/store"
)

// TestOfficerRefreshLive runs one real refresh against the official pages
// (police.tn.gov.in, tn.gov.in) into TEST_DATABASE_URL. Opt-in with
// TEST_LIVE_SOURCES=1: it makes ~100 requests to government sites.
func TestOfficerRefreshLive(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" || os.Getenv("TEST_LIVE_SOURCES") != "1" {
		t.Skip("set TEST_DATABASE_URL and TEST_LIVE_SOURCES=1")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Minute)
	defer cancel()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	ais := store.NewAISOfficerStore(pool)
	police := NewPoliceHandler(store.NewPoliceStore(pool), ais).WithPublicRoster(livecontacts.New())
	dir := NewDirectoryHandler(store.NewDepartmentStore(pool), store.NewDirectoryStore(pool), ais)
	st := store.NewOfficerRefreshStore(pool)
	if err := st.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	r := NewOfficerRefresher(police, dir, st)
	id, err := r.Run(ctx, "test")
	if err != nil {
		t.Fatal(err)
	}
	runs, _ := st.Runs(ctx, 1)
	changes, _ := st.Changes(ctx, id)
	t.Logf("run %d: status=%s changes=%d error=%q summary=%v", id, runs[0].Status, len(changes), runs[0].Error, runs[0].Summary)
	for i, c := range changes {
		if i == 15 {
			break
		}
		t.Logf("  %s | %s | %s | %s: %q → %q", c.Source, c.Scope, c.Post, c.Change, c.OldName, c.NewName)
	}
	if runs[0].Status == "failed" {
		t.Fatalf("run failed: %s", runs[0].Error)
	}
	// A second run right after must find no changes.
	id2, err := r.Run(ctx, "test")
	if err != nil {
		t.Fatal(err)
	}
	if c2, _ := st.Changes(ctx, id2); len(c2) != 0 {
		t.Errorf("second run found %d changes, want 0 (first: %+v)", len(c2), c2[:min(5, len(c2))])
	}
}
