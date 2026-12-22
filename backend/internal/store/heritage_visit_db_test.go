package store

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// A schema of its own with just the columns the visit query reads.
func TestPlaceVisitAndCondition(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		t.Fatal(err)
	}
	cfg.AfterConnect = func(ctx context.Context, c *pgx.Conn) error {
		_, err := c.Exec(ctx, `SET search_path = place_visit_test, public`)
		return err
	}
	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	exec := func(sql string) {
		t.Helper()
		if _, err := pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	exec(`DROP SCHEMA IF EXISTS place_visit_test CASCADE; CREATE SCHEMA place_visit_test`)
	defer exec(`DROP SCHEMA place_visit_test CASCADE`)
	exec(`
		CREATE TABLE place_visit_test.districts (id SERIAL PRIMARY KEY, name TEXT);
		INSERT INTO place_visit_test.districts (name) VALUES ('Tuticorin'), ('The Nilgiris');
		CREATE TABLE place_visit_test.hospitals (id SERIAL PRIMARY KEY, name TEXT, name_local TEXT, hospital_type TEXT, latitude FLOAT8, longitude FLOAT8);
		INSERT INTO place_visit_test.hospitals (name, hospital_type, latitude, longitude) VALUES
			('Nearest health centre', 'PHC', 8.4959, 78.1290),
			('Govt Hospital for Women', 'Medical College', 8.4960, 78.1280),
			('Tiruchendur', 'Government Hospital', 8.4960, 78.1190),
			('Thoothukudi Medical College Hospital', 'Medical College', 8.79, 78.13);
		CREATE TABLE place_visit_test.police_stations (id SERIAL PRIMARY KEY, name TEXT, name_local TEXT, station_type TEXT, source TEXT, latitude FLOAT8, longitude FLOAT8);
		INSERT INTO place_visit_test.police_stations (name, station_type, source, latitude, longitude) VALUES
			('Police Booth', 'law_and_order', 'osm', 8.4958, 78.1292),
			('Tiruchendur Temple', 'law_and_order', 'tngis', 8.4950, 78.1280);
		CREATE TABLE place_visit_test.issues (id SERIAL PRIMARY KEY, is_public BOOL, fix_status TEXT, geom geometry(Point, 4326));
		INSERT INTO place_visit_test.issues (is_public, fix_status, geom) VALUES
			(true, 'none', ST_SetSRID(ST_MakePoint(78.129, 8.495), 4326)),
			(true, 'verified', ST_SetSRID(ST_MakePoint(78.129, 8.495), 4326)),
			(false, 'none', ST_SetSRID(ST_MakePoint(78.129, 8.495), 4326)),
			(true, 'none', ST_SetSRID(ST_MakePoint(78.2, 8.6), 4326));`)

	s, visits := NewHeritageStore(pool), NewVisitStore(pool)
	for range 2 { // every boot runs both again
		if err := s.EnsureSchema(ctx); err != nil {
			t.Fatal(err)
		}
		if err := s.SeedReconcile(ctx); err != nil {
			t.Fatal(err)
		}
	}
	if err := visits.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	site, err := s.GetBySlug(ctx, "tiruchendur-murugan-temple")
	if err != nil || site == nil || site.DistrictID == 0 || site.VisitHours == "" || site.VisitNoteLocal == "" || site.VisitCheckedOn == "" {
		t.Fatalf("site %+v, %v", site, err)
	}
	v, err := s.Visit(ctx, site)
	if err != nil {
		t.Fatal(err)
	}
	if v.Station.Code != "TCN" || v.Airport.Code != "TCR" || v.OpenReports != 1 || v.FixedReports != 1 {
		t.Errorf("visit %+v", v)
	}
	if v.Hospital == nil || v.Hospital.Name != "Tiruchendur" || v.Hospital.Km != 1.1 || v.Police == nil || v.Police.Name != "Tiruchendur Temple" {
		t.Errorf("hospital %+v, police %+v", v.Hospital, v.Police)
	}

	answer := func(ip, item string, good bool) bool {
		t.Helper()
		day, digest, err := visits.Digest(ctx, ip, "ua", "condition", site.Slug, item)
		if err != nil {
			t.Fatal(err)
		}
		counted, err := s.RecordCondition(ctx, site.ID, item, good, day, digest)
		if err != nil {
			t.Fatal(err)
		}
		return counted
	}
	if !answer("203.0.113.1", "toilets", false) || !answer("203.0.113.2", "toilets", true) || !answer("203.0.113.1", "water", true) {
		t.Error("a first answer was not counted")
	}
	if answer("203.0.113.1", "toilets", true) {
		t.Error("a second answer from the same visitor was counted")
	}
	exec(`INSERT INTO heritage_condition_daily (site_id, item, day, good, poor)
		SELECT id, 'water', current_date - 40, 9, 9 FROM heritage_sites WHERE slug = 'tiruchendur-murugan-temple'`)
	c, err := s.Condition(ctx, site.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(c) != len(conditionItems) || c[0].Item != "toilets" || c[0].Good != 1 || c[0].Poor != 1 || c[0].Last == "" || c[1].Good != 1 || c[1].Poor != 0 || c[2] != (PlaceCondition{Item: "clean"}) {
		t.Errorf("condition %+v", c)
	}
}
