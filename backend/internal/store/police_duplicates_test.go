package store

import (
	"context"
	"testing"
)

// Two portal organisations with the same name + unit type show as one office,
// and an office's station count is the stations mapped to its structure node
// (claimed only by the node's main office) — so offices never double count.
// Database-backed (TEST_DATABASE_URL); uses its own TEST-DUP-* rows.
func TestHideDuplicateUnitsAndStationCounts(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewPoliceStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureStructureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.LoadStructure(ctx); err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		_, _ = pool.Exec(ctx, `DELETE FROM police_stations WHERE source_key LIKE 'TEST-DUP-%'`)
		_, _ = pool.Exec(ctx, `DELETE FROM police_units WHERE org_id LIKE 'TEST-DUP-%'`)
	}
	cleanup()
	t.Cleanup(cleanup)

	// A node no live office maps to, so the test office is its main office.
	var node int
	if err := pool.QueryRow(ctx, `SELECT id FROM police_org_units WHERE slug = 'cp-avadi-ld-red-hills'`).Scan(&node); err != nil {
		t.Fatal(err)
	}
	unit := func(org, name, typ string, officers int) int {
		var id int
		if err := pool.QueryRow(ctx, `INSERT INTO police_units (org_id, name, unit_type, org_unit_id) VALUES ($1,$2,$3,$4) RETURNING id`,
			org, name, typ, node).Scan(&id); err != nil {
			t.Fatal(err)
		}
		for i := 0; i < officers; i++ {
			if _, err := pool.Exec(ctx, `INSERT INTO police_officers (unit_id, name, designation) VALUES ($1, 'Test Officer', 'INSPECTOR OF POLICE')`, id); err != nil {
				t.Fatal(err)
			}
		}
		return id
	}
	main := unit("TEST-DUP-1", "TEST DUP DISTRICT", "District", 3)
	dup := unit("TEST-DUP-2", "Test  Dup District", "District", 1)
	other := unit("TEST-DUP-3", "TEST DUP DISTRICT", "City", 1) // same node, other type: not a duplicate
	for i, k := range []string{"TEST-DUP-S1", "TEST-DUP-S2"} {
		if _, err := pool.Exec(ctx, `INSERT INTO police_stations (source_key, name, unit_id, org_unit_id) VALUES ($1, $2, $3, $4)`,
			k, "Test Dup Station", []int{dup, main}[i], node); err != nil {
			t.Fatal(err)
		}
	}
	var nodeStations int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM police_stations WHERE org_unit_id = $1`, node).Scan(&nodeStations); err != nil {
		t.Fatal(err)
	}

	for pass := 0; pass < 2; pass++ { // idempotent
		if _, err := s.HideDuplicateUnits(ctx); err != nil {
			t.Fatal(err)
		}
	}
	var dupOf *int
	var reason string
	if err := pool.QueryRow(ctx, `SELECT duplicate_of, hidden_reason FROM police_units WHERE id = $1`, dup).Scan(&dupOf, &reason); err != nil {
		t.Fatal(err)
	}
	if dupOf == nil || *dupOf != main || reason == "" {
		t.Fatalf("duplicate_of %v reason %q, want %d", dupOf, reason, main)
	}
	var moved int
	_ = pool.QueryRow(ctx, `SELECT count(*) FROM police_stations WHERE source_key LIKE 'TEST-DUP-%' AND unit_id = $1`, main).Scan(&moved)
	if moved != 2 {
		t.Errorf("stations re-pointed at the main office: %d, want 2", moved)
	}

	units, err := s.ListUnits(ctx)
	if err != nil {
		t.Fatal(err)
	}
	seen := map[int]PoliceUnit{}
	sum, distinct := 0, 0
	for _, u := range units {
		seen[u.ID] = u
		sum += u.StationCount
	}
	if _, ok := seen[dup]; ok {
		t.Error("hidden duplicate is still listed")
	}
	if seen[main].StationCount != nodeStations || seen[other].StationCount != 0 {
		t.Errorf("station counts main %d (want %d) other %d (want 0)", seen[main].StationCount, nodeStations, seen[other].StationCount)
	}
	if distinct, err = s.StationsOnRecord(ctx); err != nil {
		t.Fatal(err)
	}
	if sum > distinct {
		t.Errorf("offices claim %d stations, only %d exist", sum, distinct)
	}
	// The hidden office stays reachable by id, pointing at the main one.
	if u, err := s.UnitByID(ctx, dup); err != nil || u == nil || u.DuplicateOf == nil || *u.DuplicateOf != main || u.OrgID != "TEST-DUP-2" {
		t.Errorf("UnitByID(dup) = %+v, %v", u, err)
	}
}
