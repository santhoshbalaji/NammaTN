package store

import (
	"context"
	"testing"

	"nammatn/backend/internal/policedata"
)

// An office's posts are stored whole (vacant ones too), its stations link to
// the ones on record, an unmapped station is placed from the page, and a
// station knows its sub-division. Database-backed; uses TEST-POST-* rows.
func TestUnitPostsHierarchy(t *testing.T) {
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
		_, _ = pool.Exec(ctx, `DELETE FROM police_stations WHERE source_key LIKE 'TEST-POST-%'`)
		_, _ = pool.Exec(ctx, `DELETE FROM police_units WHERE org_id LIKE 'TEST-POST-%'`)
	}
	cleanup()
	t.Cleanup(cleanup)

	var node, unit, station int
	if err := pool.QueryRow(ctx, `SELECT id FROM police_org_units WHERE slug = 'cp-avadi-ld-red-hills'`).Scan(&node); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO police_units (org_id, name, unit_type, org_unit_id) VALUES ('TEST-POST-1','TEST POST DISTRICT','District',$1) RETURNING id`, node).Scan(&unit); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO police_stations (source_key, name, unit_id, org_unit_id) VALUES ('TEST-POST-S1','Testpur Taluk Police Station',$1,$2) RETURNING id`, unit, node).Scan(&station); err != nil {
		t.Fatal(err)
	}
	posts := []policedata.UnitPost{
		{Post: "SUPERINTENDENT OF POLICE", Place: "Test Post", Vacant: true},
		{Post: "DEPUTY SUPERINTENDENT OF POLICE", Place: "Testpur", Holder: "Officer A"},
		{Post: "Station House Officer", Place: "Testpur Taluk", SubDivision: "TESTPUR", Station: true, Holder: "Officer B"},
		{Post: "Station House Officer", Place: "Elsewhere", SubDivision: "TESTPUR", Station: true, Vacant: true},
	}
	if err := s.ReplaceUnitPosts(ctx, unit, posts); err != nil {
		t.Fatal(err)
	}
	// A page read without a post keeps the last list.
	if err := s.ReplaceUnitPosts(ctx, unit, nil); err != nil {
		t.Fatal(err)
	}
	h, err := s.unitHierarchy(ctx, unit)
	if err != nil || h == nil {
		t.Fatalf("hierarchy: %+v, %v", h, err)
	}
	if h.PostCount != 4 || h.VacantCount != 2 || h.StationCount != 2 || !h.HeadVacant() || len(h.Divisions) != 1 {
		t.Fatalf("hierarchy: %+v", h)
	}
	d := h.Divisions[0]
	if d.Officers[0].Name != "Officer A" || d.Stations[0].StationID == nil || *d.Stations[0].StationID != station || d.Stations[1].StationID != nil {
		t.Errorf("division: %+v", d)
	}
	sub, err := s.stationSubDivision(ctx, station, "Testpur Taluk Police Station")
	if err != nil || sub == nil || sub.Name != d.Name || sub.Station.Officer != "Officer B" || sub.UnitID != unit {
		t.Errorf("sub-division: %+v, %v", sub, err)
	}
	if sub, err := s.stationSubDivision(ctx, station, "Nowhere Police Station"); err != nil || sub != nil {
		t.Errorf("a station the page does not list: %+v, %v", sub, err)
	}
}
