package store

import (
	"context"
	"testing"
)

func TestDiffRoster(t *testing.T) {
	before := []RosterEntry{
		{RosterCollector, "Madurai", "District Collector", "A. Kumar"},
		{RosterPolice, "NAGAPATTINAM", "Inspector of Police · Nagore", "K.Singaravelu"},
		{RosterPolice, "NAGAPATTINAM", "Inspector of Police", "P. One"},
		{RosterPolice, "NAGAPATTINAM", "Inspector of Police", "P. Two"},
		{RosterDepartment, "Finance", "Secretary", "T. Udhayachandran"},
		{RosterHOD, "Health", "Director", "Dr. S. Old"},
	}
	after := []RosterEntry{
		{RosterCollector, "Madurai", "District Collector", "B. Rani"},                    // transfer
		{RosterPolice, "NAGAPATTINAM", "Inspector of Police · Nagore", "K. SINGARAVELU"}, // reformatted only
		{RosterPolice, "NAGAPATTINAM", "Inspector of Police", "P. One"},                  // one left, two came
		{RosterPolice, "NAGAPATTINAM", "Inspector of Police", "P. Three"},
		{RosterPolice, "NAGAPATTINAM", "Inspector of Police", "P. Four"},
		{RosterDepartment, "Finance", "Secretary", "T. Udhayachandran"},
		{RosterConstitutional, "Governor", "Governor of Tamil Nadu", "R. N. Ravi"}, // new post
	}
	got := DiffRoster(before, after)
	want := []OfficerChange{
		{RosterPolice, "NAGAPATTINAM", "Inspector of Police", "removed", "P. Two", ""},
		{RosterPolice, "NAGAPATTINAM", "Inspector of Police", "added", "", "P. Four"},
		{RosterPolice, "NAGAPATTINAM", "Inspector of Police", "added", "", "P. Three"},
		{RosterCollector, "Madurai", "District Collector", "changed", "A. Kumar", "B. Rani"},
		{RosterHOD, "Health", "Director", "removed", "Dr. S. Old", ""},
		{RosterConstitutional, "Governor", "Governor of Tamil Nadu", "added", "", "R. N. Ravi"},
	}
	if len(got) != len(want) {
		t.Fatalf("got %d changes: %+v", len(got), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("change %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	if len(DiffRoster(before, before)) != 0 {
		t.Error("identical snapshots must not differ")
	}
}

// TestOfficerRefreshStoreAgainstPostgres: a collector transfer shows up as one
// change, the run lists it, and marking it reviewed sticks.
func TestOfficerRefreshStoreAgainstPostgres(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewOfficerRefreshStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	const district = "Zz Test District"
	if _, err := pool.Exec(ctx, `INSERT INTO district_collectors (district, name) VALUES ($1, 'Old Collector')`, district); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM district_collectors WHERE district = $1`, district)
	})

	before, err := s.RosterSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(ctx, `UPDATE district_collectors SET name = 'New Collector' WHERE district = $1`, district); err != nil {
		t.Fatal(err)
	}
	after, err := s.RosterSnapshot(ctx)
	if err != nil {
		t.Fatal(err)
	}
	changes := DiffRoster(before, after)
	if len(changes) != 1 || changes[0].Change != "changed" || changes[0].OldName != "Old Collector" || changes[0].NewName != "New Collector" {
		t.Fatalf("changes = %+v", changes)
	}

	id, err := s.StartRun(ctx, "test")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM officer_refresh_runs WHERE id = $1`, id) })
	if err := s.FinishRun(ctx, id, "ok", map[string]any{"after": len(after)}, "", changes); err != nil {
		t.Fatal(err)
	}
	runs, err := s.Runs(ctx, 5)
	if err != nil || len(runs) == 0 || runs[0].ID != id || runs[0].Changes != 1 || runs[0].ReviewedAt != nil || runs[0].Status != "ok" {
		t.Fatalf("runs = %+v, %v", runs, err)
	}
	got, err := s.Changes(ctx, id)
	if err != nil || len(got) != 1 || got[0] != changes[0] {
		t.Fatalf("stored changes = %+v, %v", got, err)
	}
	if last, err := s.LastCompleted(ctx); err != nil || last.IsZero() {
		t.Fatalf("last completed = %v, %v", last, err)
	}
	if err := s.MarkReviewed(ctx, id, ""); err != nil {
		t.Fatal(err)
	}
	if runs, _ = s.Runs(ctx, 5); runs[0].ReviewedAt == nil {
		t.Error("run not marked reviewed")
	}
	if err := s.MarkReviewed(ctx, -1, ""); err != ErrRunNotFound {
		t.Errorf("unknown run: %v", err)
	}

	// A run with no changes needs no review.
	id2, _ := s.StartRun(ctx, "test")
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM officer_refresh_runs WHERE id = $1`, id2) })
	if err := s.FinishRun(ctx, id2, "ok", map[string]any{}, "", nil); err != nil {
		t.Fatal(err)
	}
	if runs, _ = s.Runs(ctx, 1); runs[0].ReviewedAt == nil {
		t.Error("an empty run should be reviewed automatically")
	}
}
