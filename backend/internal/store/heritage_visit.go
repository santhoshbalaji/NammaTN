package store

import (
	"context"
	"math"
	"slices"
	"time"

	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/heritagedata"
)

// conditionItems are the facilities a visitor can rate at a place. There is no
// free text, so nothing here needs moderation.
var conditionItems = []string{"toilets", "water", "clean", "access", "lights"}

// conditionDays is how far back the answers shown on a place page go.
const conditionDays = 30

// IsConditionItem reports whether item can be rated.
func IsConditionItem(item string) bool { return slices.Contains(conditionItems, item) }

// PlaceStop is a railway station or airport. Km is the straight-line distance;
// it is absent where hills make the figure misleading.
type PlaceStop struct {
	Code      string  `json:"code"`
	Name      string  `json:"name"`
	NameLocal string  `json:"nameLocal"`
	Km        float64 `json:"km,omitempty"`
}

// PlaceHelp is the nearest government hospital or police station.
type PlaceHelp struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	NameLocal string  `json:"nameLocal,omitempty"`
	Km        float64 `json:"km"`
}

// PlaceCondition is what visitors answered about one facility lately.
type PlaceCondition struct {
	Item string `json:"item"`
	Good int    `json:"good"`
	Poor int    `json:"poor"`
	Last string `json:"last,omitempty"` // date of the latest answer
}

// PlaceVisit is the "plan your visit" payload of one place.
type PlaceVisit struct {
	Station       PlaceStop        `json:"station"`
	Airport       PlaceStop        `json:"airport"`
	Hospital      *PlaceHelp       `json:"hospital,omitempty"`
	Police        *PlaceHelp       `json:"police,omitempty"`
	ConditionDays int              `json:"conditionDays"`
	Condition     []PlaceCondition `json:"condition"`
	OpenReports   int              `json:"openReports"`  // public reports within 1 km, not yet fixed
	FixedReports  int              `json:"fixedReports"` // the same, confirmed fixed
}

func (s *HeritageStore) ensureConditionSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		-- Visitors' answers about a place: totals per day, no per-visitor row.
		CREATE TABLE IF NOT EXISTS heritage_condition_daily (
			site_id INTEGER NOT NULL REFERENCES heritage_sites(id) ON DELETE CASCADE,
			item    TEXT NOT NULL,
			day     DATE NOT NULL,
			good    INTEGER NOT NULL DEFAULT 0,
			poor    INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (site_id, item, day)
		);
		-- Today's one-way digests, only to count a visitor once (see VisitStore);
		-- older rows are deleted.
		CREATE TABLE IF NOT EXISTS heritage_condition_seen (
			day    DATE NOT NULL,
			digest BYTEA NOT NULL,
			PRIMARY KEY (day, digest)
		);`)
	return err
}

func placeStop(n heritagedata.NearStop) PlaceStop {
	return PlaceStop{Code: n.Code, Name: n.Name, NameLocal: n.NameTa, Km: roundKm(n.Km)}
}

func roundKm(km float64) float64 { return math.Round(km*10) / 10 }

// Visit collects the travel, help and condition facts of one place.
func (s *HeritageStore) Visit(ctx context.Context, site *HeritageSite) (*PlaceVisit, error) {
	out := &PlaceVisit{
		Station:       placeStop(heritagedata.StationFor(site.Slug, site.Latitude, site.Longitude)),
		Airport:       placeStop(heritagedata.AirportFor(site.Latitude, site.Longitude)),
		ConditionDays: conditionDays,
	}
	var err error
	// Hospitals that treat emergencies: not health centres, and not the women's
	// and children's teaching hospitals.
	if out.Hospital, err = s.nearestHelp(ctx, site, `
		SELECT id, name, COALESCE(name_local,''), latitude, longitude FROM hospitals
		WHERE latitude IS NOT NULL AND longitude IS NOT NULL
		  AND hospital_type IN ('Government Hospital', 'District', 'Medical College')
		  AND name !~* '(women|child|obst|maternity|tb |leprosy|mental)'`); err != nil {
		return nil, err
	}
	if out.Police, err = s.nearestHelp(ctx, site, `
		SELECT id, name, COALESCE(name_local,''), latitude, longitude FROM police_stations
		WHERE latitude IS NOT NULL AND longitude IS NOT NULL
		  AND station_type = 'law_and_order' AND source = 'tngis'`); err != nil {
		return nil, err
	}
	if out.Condition, err = s.Condition(ctx, site.ID); err != nil {
		return nil, err
	}
	err = s.pool.QueryRow(ctx, `
		SELECT COUNT(*) FILTER (WHERE fix_status <> 'verified'), COUNT(*) FILTER (WHERE fix_status = 'verified')
		FROM issues
		WHERE is_public AND geom IS NOT NULL
		  AND ST_DWithin(geom::geography, ST_SetSRID(ST_MakePoint($1,$2),4326)::geography, 1000)`,
		site.Longitude, site.Latitude).Scan(&out.OpenReports, &out.FixedReports)
	return out, err
}

// nearestHelp picks the closest row of a (id, name, name_local, lat, lng) query.
func (s *HeritageStore) nearestHelp(ctx context.Context, site *HeritageSite, query string) (*PlaceHelp, error) {
	var h PlaceHelp
	var lat, lng float64
	err := s.pool.QueryRow(ctx, `SELECT * FROM (`+query+`) f
		ORDER BY power(latitude - $1, 2) + power((longitude - $2) * cos(radians($1)), 2) LIMIT 1`,
		site.Latitude, site.Longitude).Scan(&h.ID, &h.Name, &h.NameLocal, &lat, &lng)
	if err == pgx.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	h.Km = roundKm(heritagedata.DistanceKm(site.Latitude, site.Longitude, lat, lng))
	return &h, nil
}

// Condition returns every facility with the answers of the last 30 days, in a
// fixed order; one nobody rated has zero counts.
func (s *HeritageStore) Condition(ctx context.Context, siteID int) ([]PlaceCondition, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT item, SUM(good)::int, SUM(poor)::int, MAX(day)
		FROM heritage_condition_daily
		WHERE site_id = $1 AND day > (now() AT TIME ZONE 'UTC')::date - $2::int
		GROUP BY item`, siteID, conditionDays)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	got := map[string]PlaceCondition{}
	for rows.Next() {
		var c PlaceCondition
		var last time.Time
		if err := rows.Scan(&c.Item, &c.Good, &c.Poor, &last); err != nil {
			return nil, err
		}
		c.Last = last.Format("2006-01-02")
		got[c.Item] = c
	}
	out := make([]PlaceCondition, len(conditionItems))
	for i, item := range conditionItems {
		out[i] = got[item]
		out[i].Item = item
	}
	return out, rows.Err()
}

// RecordCondition adds one answer to the day's totals and reports whether it was
// counted: the digest makes it one answer per visitor, facility and day.
func (s *HeritageStore) RecordCondition(ctx context.Context, siteID int, item string, good bool, day string, digest []byte) (bool, error) {
	g, p := 0, 1
	if good {
		g, p = 1, 0
	}
	tag, err := s.pool.Exec(ctx, `
		WITH fresh AS (
			INSERT INTO heritage_condition_seen (day, digest) VALUES ($3, $4)
			ON CONFLICT DO NOTHING RETURNING 1
		)
		INSERT INTO heritage_condition_daily (site_id, item, day, good, poor)
		SELECT $1, $2, $3, $5, $6 FROM fresh
		ON CONFLICT (site_id, item, day) DO UPDATE SET
			good = heritage_condition_daily.good + EXCLUDED.good,
			poor = heritage_condition_daily.poor + EXCLUDED.poor`,
		siteID, item, day, digest, g, p)
	if err != nil {
		return false, err
	}
	_, _ = s.pool.Exec(ctx, `DELETE FROM heritage_condition_seen WHERE day < $1`, day)
	return tag.RowsAffected() == 1, nil
}
