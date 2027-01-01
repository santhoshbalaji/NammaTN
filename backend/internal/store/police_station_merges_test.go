package store

import (
	"context"
	"testing"

	"nammatn/backend/internal/policedata"
)

// Two entries of one official station become one: links and missing details move
// to the government map's entry, the old id leads to it, and a new import does
// not bring the removed entry back. Entries far apart stay two stations.
// Database-backed (TEST_DATABASE_URL); uses its own TEST-MERGE-* rows.
func TestMergeDuplicateStations(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewPoliceStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.EnsureStructureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	cleanup := func() {
		_, _ = pool.Exec(ctx, `DELETE FROM police_units WHERE org_id LIKE 'TEST-MERGE-%'`)
		_, _ = pool.Exec(ctx, `DELETE FROM police_station_merges WHERE old_row->>'source_key' LIKE '%TEST-MERGE-%'`)
		_, _ = pool.Exec(ctx, `DELETE FROM police_stations WHERE source_key LIKE '%TEST-MERGE-%'`)
	}
	cleanup()
	t.Cleanup(cleanup)

	station := func(key, name, phone string, lat float64) int {
		var id int
		if err := pool.QueryRow(ctx, `INSERT INTO police_stations (source_key, name, phone, latitude, longitude, geom, official_org_id)
			VALUES ($1, $2, $3, $4::float8, 78, ST_SetSRID(ST_MakePoint(78, $4::float8), 4326), 'TEST-MERGE') RETURNING id`,
			key, name, phone, lat).Scan(&id); err != nil {
			t.Fatal(err)
		}
		return id
	}
	osm := station("osm:TEST-MERGE-1", "Test Merge Police Station", "044-1", 11)
	kept := station("tngis:TEST-MERGE-2", "Test Merge", "", 11.005) // about 550 m
	far := station("osm:TEST-MERGE-3", "Test Merge", "", 11.5)

	var unit, officer int
	if err := pool.QueryRow(ctx, `INSERT INTO police_units (org_id, name, unit_type) VALUES ('TEST-MERGE-U', 'TEST MERGE', 'District') RETURNING id`).Scan(&unit); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO police_officers (unit_id, name, designation, police_station_id)
		VALUES ($1, 'Test Officer', 'INSPECTOR OF POLICE', $2) RETURNING id`, unit, osm).Scan(&officer); err != nil {
		t.Fatal(err)
	}

	if _, err := s.MergeDuplicateStations(ctx); err != nil {
		t.Fatal(err)
	}
	if n, err := s.MergeDuplicateStations(ctx); err != nil || n != 0 {
		t.Fatalf("second run merged %d (%v), want 0", n, err)
	}

	var at int
	if err := pool.QueryRow(ctx, `SELECT police_station_id FROM police_officers WHERE id = $1`, officer).Scan(&at); err != nil || at != kept {
		t.Errorf("officer at station %d (%v), want %d", at, err, kept)
	}
	for id, want := range map[int]int{osm: kept, kept: 0, far: 0} {
		if to, err := s.StationMergedInto(ctx, id); err != nil || to != want {
			t.Errorf("station %d leads to %d (%v), want %d", id, to, err, want)
		}
	}
	d, err := s.StationByID(ctx, osm)
	if err != nil || d == nil || d.ID != kept || d.Phone != "044-1" {
		t.Errorf("old id gives %+v (%v), want station %d with the phone", d, err, kept)
	}

	lat, lng := 11.0, 78.0
	if _, err := s.UpsertStations(ctx, []PoliceStationInput{{SourceKey: "osm:TEST-MERGE-1", Name: "Test Merge Police Station",
		StationType: "police_station", Latitude: lat, Longitude: lng, Source: "osm"}}); err != nil {
		t.Fatal(err)
	}
	var back int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM police_stations WHERE source_key = 'osm:TEST-MERGE-1'`).Scan(&back); err != nil || back != 0 {
		t.Errorf("the import brought the merged entry back (%d, %v)", back, err)
	}
}

// A station whose office is known shows that office's officers, never those of
// the district around it.
func TestStationsBelongToTheirOffice(t *testing.T) {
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
	if _, err := s.ApplyStructureMapping(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := s.ResolveStationJurisdiction(ctx); err != nil { // must not undo it
		t.Fatal(err)
	}
	var wrong int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM police_stations ps JOIN police_units u ON u.id = ps.unit_id
		WHERE u.org_unit_id <> ps.org_unit_id
		  AND EXISTS (SELECT 1 FROM police_units o WHERE o.org_unit_id = ps.org_unit_id AND o.duplicate_of IS NULL)`).Scan(&wrong); err != nil {
		t.Fatal(err)
	}
	if wrong != 0 {
		t.Errorf("%d stations show another office's officers", wrong)
	}
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM police_stations WHERE org_unit_id IS NULL AND unit_id IS NOT NULL`).Scan(&wrong); err != nil {
		t.Fatal(err)
	}
	if wrong != 0 {
		t.Errorf("%d stations of an unknown office still name one", wrong)
	}
}

// The hand-checked lists name real offices and official stations, and do not
// contradict each other: nothing is both kept and removed.
func TestReviewedStationsAreConsistent(t *testing.T) {
	st, err := policedata.Structure()
	if err != nil {
		t.Fatal(err)
	}
	listed := map[string]map[string]bool{}
	for _, u := range st.Units {
		listed[u.Slug] = map[string]bool{}
	}
	ps, err := policedata.OfficialStationLists()
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range ps.Lists {
		for _, s := range l.Stations {
			if listed[l.Unit] != nil {
				listed[l.Unit][s.OrgID] = true
			}
		}
	}
	dropped, kept := map[string]bool{}, map[string]bool{}
	for _, m := range reviewedStationMerges {
		if dropped[m.drop] {
			t.Errorf("%s is removed twice", m.drop)
		}
		dropped[m.drop], kept[m.keep] = true, true
	}
	for k := range kept {
		if dropped[k] {
			t.Errorf("%s is both kept and removed", k)
		}
	}
	keys, ids := map[string]bool{}, map[string]bool{}
	for _, r := range reviewedStations {
		if keys[r.key] || dropped[r.key] {
			t.Errorf("%s is listed twice, or removed as a double", r.key)
		}
		keys[r.key] = true
		stations, ok := listed[r.unit]
		if !ok {
			t.Errorf("%s: no office %q", r.key, r.unit)
		}
		if r.orgID != "" && (!stations[r.orgID] || ids[r.orgID]) {
			t.Errorf("%s: %s is not a station of %s, or is used twice", r.key, r.orgID, r.unit)
		}
		ids[r.orgID] = true
	}
}

// A place that is not a police station leaves the directory with its row kept,
// an import does not bring it back, and taking it off the list does.
func TestHidePolicePlaces(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewPoliceStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if err := NewIssueStore(pool).EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	const key = "osm:TEST-HIDE-1"
	list := hiddenPolicePlaces
	cleanup := func() {
		hiddenPolicePlaces = list
		_, _ = pool.Exec(ctx, `DELETE FROM police_places_hidden WHERE source_key = $1`, key)
		_, _ = pool.Exec(ctx, `DELETE FROM police_stations WHERE source_key = $1`, key)
	}
	cleanup()
	t.Cleanup(cleanup)
	in := []PoliceStationInput{{SourceKey: key, Name: "Test Booth", StationType: "police_station", Latitude: 11, Longitude: 78, Source: "osm"}}
	if _, err := s.UpsertStations(ctx, in); err != nil {
		t.Fatal(err)
	}
	var id int
	if err := pool.QueryRow(ctx, `SELECT id FROM police_stations WHERE source_key = $1`, key).Scan(&id); err != nil {
		t.Fatal(err)
	}
	// A report made from it does not keep it in the directory, and is not changed.
	var report int
	if err := pool.QueryRow(ctx, `INSERT INTO issues (title, police_station_id) VALUES ('TEST-HIDE', $1) RETURNING id`, id).Scan(&report); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(ctx, `DELETE FROM issues WHERE id = $1`, report) })
	hiddenPolicePlaces = append([]string{key}, list...)
	for range 2 {
		if err := s.HidePolicePlaces(ctx); err != nil {
			t.Fatal(err)
		}
		if _, err := s.UpsertStations(ctx, in); err != nil {
			t.Fatal(err)
		}
	}
	if d, err := s.StationByID(ctx, id); err != nil || d != nil {
		t.Errorf("a hidden place still has a page: %+v (%v)", d, err)
	}
	var link int
	if err := pool.QueryRow(ctx, `SELECT police_station_id FROM issues WHERE id = $1`, report).Scan(&link); err != nil || link != id {
		t.Errorf("the report now points to %d (%v), want %d", link, err, id)
	}
	hiddenPolicePlaces = list
	if err := s.HidePolicePlaces(ctx); err != nil {
		t.Fatal(err)
	}
	var back int
	var point bool
	if err := pool.QueryRow(ctx, `SELECT id, geom IS NOT NULL FROM police_stations WHERE source_key = $1`, key).Scan(&back, &point); err != nil || back != id || !point {
		t.Errorf("came back as %d with a point %v (%v), want %d", back, point, err, id)
	}
}
