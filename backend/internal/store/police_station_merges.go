package store

import (
	"context"
	"errors"
	"fmt"
	"log/slog"

	"github.com/jackc/pgx/v5"
)

// One page per police station. The directory joins the government map (TNGIS)
// and OpenStreetMap, so a station could have a page from each ("Podanur" and
// "Podanur Police Station"). Entries that stand for the same station of the
// official station lists are merged: the government map's entry stays, every
// link to the other moves to it, and the old address answers with a 301.
// The removed row is kept whole in police_station_merges.

// stationMergeMetres is how far apart two entries of one official station may
// be on the map. Further apart, one of them is a different station or wrongly
// placed, which only a person can tell (reviewedStationMerges).
const stationMergeMetres = 1500

// reviewedStationMerges were compared by hand on 2026-12-31. The government
// map has the points of R.S.Puram and Peelamedu swapped, so those two take the
// OpenStreetMap point. Ammapet's third point is 2 km off, with the same address.
var reviewedStationMerges = []struct {
	keep, drop string // source keys
	takePoint  bool
}{
	{"tngis:police_stations:835", "osm:node/13001849060", true},
	{"tngis:police_stations:838", "osm:node/12473835683", true},
	{"tngis:police_stations:458", "osm:node/4446290798", false},
}

// MergeDuplicateStations merges the entries of one official station and returns
// how many were removed. It needs the structure mapping and is idempotent.
func (s *PoliceStore) MergeDuplicateStations(ctx context.Context) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	type pair struct {
		keep, drop int
		takePoint  bool
	}
	var pairs []pair
	for _, r := range reviewedStationMerges {
		p := pair{takePoint: r.takePoint}
		err := tx.QueryRow(ctx, `SELECT k.id, d.id FROM police_stations k, police_stations d
			WHERE k.source_key = $1 AND d.source_key = $2`, r.keep, r.drop).Scan(&p.keep, &p.drop)
		if errors.Is(err, pgx.ErrNoRows) {
			continue // merged already
		}
		if err != nil {
			return 0, err
		}
		pairs = append(pairs, p)
	}
	reviewed := map[int]bool{}
	for _, p := range pairs {
		reviewed[p.drop] = true
	}

	// The government map's entry first, then the oldest.
	rows, err := tx.Query(ctx, `
		SELECT id, official_org_id || '/' || station_type, ST_Y(geom), ST_X(geom)
		FROM police_stations ps
		WHERE official_org_id <> '' AND geom IS NOT NULL
		ORDER BY 2, (source_key LIKE 'tngis:%') DESC, (source = 'tngis') DESC, id`)
	if err != nil {
		return 0, err
	}
	kept := map[string][]facilityPoint{}
	for rows.Next() {
		var p facilityPoint
		var official string
		if err := rows.Scan(&p.id, &official, &p.lat, &p.lng); err != nil {
			rows.Close()
			return 0, err
		}
		if reviewed[p.id] {
			continue
		}
		into := 0
		for _, k := range kept[official] {
			if metresApart(k, p) <= stationMergeMetres {
				into = k.id
				break
			}
		}
		if into == 0 {
			kept[official] = append(kept[official], p)
			continue
		}
		pairs = append(pairs, pair{keep: into, drop: p.id})
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, p := range pairs {
		if err := mergeStation(ctx, tx, p.keep, p.drop, p.takePoint); err != nil {
			return 0, err
		}
		slog.Info("merged duplicate police station", "kept", p.keep, "removed", p.drop)
	}
	return len(pairs), tx.Commit(ctx)
}

func mergeStation(ctx context.Context, tx pgx.Tx, keep, drop int, takePoint bool) error {
	steps := []struct{ table, sql string }{
		{"police_station_merges", `INSERT INTO police_station_merges (old_id, station_id, old_row)
			SELECT id, $1, to_jsonb(d) - 'geom' FROM police_stations d WHERE id = $2`},
		// An older page that led to the removed one now leads to the kept one.
		{"police_station_merges", `UPDATE police_station_merges SET station_id = $1 WHERE station_id = $2`},
		{"police_stations", `UPDATE police_stations k SET
			address    = COALESCE(NULLIF(k.address, ''), d.address),
			phone      = COALESCE(NULLIF(k.phone, ''), d.phone),
			email      = COALESCE(NULLIF(k.email, ''), d.email),
			name_local = COALESCE(NULLIF(k.name_local, ''), d.name_local),
			updated_at = now()
			FROM police_stations d WHERE k.id = $1 AND d.id = $2`},
		{"issues", `UPDATE issues SET police_station_id = $1 WHERE police_station_id = $2`},
		{"police_assignments", `UPDATE police_assignments SET station_id = $1 WHERE station_id = $2`},
		{"police_officers", `UPDATE police_officers SET police_station_id = $1 WHERE police_station_id = $2`},
		{"police_station_source_links", `UPDATE police_station_source_links SET station_id = $1 WHERE station_id = $2`},
		// The same link on both entries is one link.
		{"petition_links", `DELETE FROM petition_links d WHERE target_type = 'police_station' AND target_id = $2::int::text
			AND EXISTS (SELECT 1 FROM petition_links k WHERE k.proposal_id = d.proposal_id AND k.target_type = d.target_type
				AND k.target_id = $1::int::text AND k.relation = d.relation AND k.source_url = d.source_url)`},
		{"petition_links", `UPDATE petition_links SET target_id = $1::int::text WHERE target_type = 'police_station' AND target_id = $2::int::text`},
	}
	if takePoint {
		steps = append(steps, struct{ table, sql string }{"police_stations", `UPDATE police_stations k
			SET latitude = d.latitude, longitude = d.longitude, geom = d.geom
			FROM police_stations d WHERE k.id = $1 AND d.id = $2`})
	}
	for _, st := range steps {
		// On a new database some of these tables are created after the first run.
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, st.table).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			continue
		}
		if _, err := tx.Exec(ctx, st.sql, keep, drop); err != nil {
			return fmt.Errorf("%s: %w", st.table, err)
		}
	}
	_, err := tx.Exec(ctx, `DELETE FROM police_stations WHERE id = $1`, drop)
	return err
}

// StationMergedInto returns the station that now stands for a removed one, or 0.
func (s *PoliceStore) StationMergedInto(ctx context.Context, id int) (int, error) {
	var to int
	err := s.pool.QueryRow(ctx, `
		SELECT m.station_id FROM police_station_merges m
		JOIN police_stations k ON k.id = m.station_id
		WHERE m.old_id = $1 AND NOT EXISTS (SELECT 1 FROM police_stations ps WHERE ps.id = m.old_id)`, id).Scan(&to)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, nil
	}
	return to, err
}
