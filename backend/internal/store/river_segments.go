package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// RiverSegmentStore manages the river / channel line geometry ingested from the
// TNGIS WFS. Segments are a DISPLAY layer only — the source carries no reliable
// per-river naming (most segments are unnamed bank/channel fragments), so they
// are never assets and never linked to issues. They give the water and roads
// maps their hydrological context.
type RiverSegmentStore struct {
	pool *pgxpool.Pool
}

func NewRiverSegmentStore(pool *pgxpool.Pool) *RiverSegmentStore {
	return &RiverSegmentStore{pool: pool}
}

// EnsureSchema creates the river_segments table. Safe to re-run on every boot.
func (s *RiverSegmentStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS river_segments (
			id         SERIAL PRIMARY KEY,
			name       TEXT NOT NULL DEFAULT '', -- '' for the (majority) unnamed segments
			source_ref TEXT NOT NULL UNIQUE,
			geom       geometry(Geometry, 4326), -- MultiLineString from source
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_river_segments_geom ON river_segments USING GIST (geom);

		-- X1 (cross-department interlink, docs/nrd-hrm-departmental-portals.md
		-- §3.1): canonical OWNING department. Water Resources holds custody of
		-- every river reach; Natural Resources' riverbed sand-mining role is a
		-- typed REGULATOR link (entity_department_links), never ownership — the
		-- flagship "one row, two portals" interlink example.
		ALTER TABLE river_segments ADD COLUMN IF NOT EXISTS department_slug TEXT NOT NULL DEFAULT '';
		CREATE INDEX IF NOT EXISTS idx_river_segments_department ON river_segments (department_slug);
		UPDATE river_segments SET department_slug = '`+riverSegmentOwnerSlug+`' WHERE department_slug = '';`)
	return err
}

// riverSegmentOwnerSlug is the canonical owning department for every river
// segment — Water Resources holds custody. See docs/nrd-hrm-departmental-portals.md §3.1.
const riverSegmentOwnerSlug = "water-resources"

// RiverSegmentInput is one segment to upsert from a TNGIS sync.
type RiverSegmentInput struct {
	SourceRef string
	Name      string
	GeomJSON  string
}

// UpsertSegments writes a batch keyed by source_ref.
func (s *RiverSegmentStore) UpsertSegments(ctx context.Context, inputs []RiverSegmentInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	n := 0
	for _, in := range inputs {
		if strings.TrimSpace(in.SourceRef) == "" || in.GeomJSON == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO river_segments (name, source_ref, geom, updated_at, department_slug)
			VALUES ($1, $2, ST_SetSRID(ST_GeomFromGeoJSON($3), 4326), now(), $4)
			ON CONFLICT (source_ref) DO UPDATE SET
				name = EXCLUDED.name, geom = EXCLUDED.geom, updated_at = now()`,
			in.Name, in.SourceRef, in.GeomJSON, riverSegmentOwnerSlug); err != nil {
			return 0, fmt.Errorf("upsert river segment %s: %w", in.SourceRef, err)
		}
		n++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// DBNow returns the database clock (sync freshness cutoff — see WaterAssetStore).
func (s *RiverSegmentStore) DBNow(ctx context.Context) (time.Time, error) {
	var t time.Time
	err := s.pool.QueryRow(ctx, `SELECT now()`).Scan(&t)
	return t, err
}

// DeleteMissing removes segments untouched by the sync that started at
// syncStart. Unlike assets, segments carry no issue links, so hard delete is
// safe and keeps the display layer exactly mirroring the source.
func (s *RiverSegmentStore) DeleteMissing(ctx context.Context, syncStart time.Time) (int, error) {
	ct, err := s.pool.Exec(ctx, `DELETE FROM river_segments WHERE updated_at < $1`, syncStart)
	if err != nil {
		return 0, err
	}
	return int(ct.RowsAffected()), nil
}

// SegmentsSeeded reports whether any river segments exist yet.
func (s *RiverSegmentStore) SegmentsSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM river_segments`).Scan(&n)
	return n > 0, err
}

// DistrictGeoJSON returns the river segments intersecting a district's boundary
// as one GeoJSON FeatureCollection, geometry simplified for map display
// (~0.0005° tolerance ≈ 50 m — invisible at district zoom, big payload win).
// Returns "" when the district has no boundary geometry.
func (s *RiverSegmentStore) DistrictGeoJSON(ctx context.Context, districtID int) (string, error) {
	var out *string
	err := s.pool.QueryRow(ctx, `
		SELECT json_build_object(
			'type', 'FeatureCollection',
			'features', COALESCE(json_agg(json_build_object(
				'type', 'Feature',
				'properties', json_build_object('id', rs.id, 'name', rs.name),
				'geometry', ST_AsGeoJSON(ST_Simplify(rs.geom, 0.0005), 5)::json
			)), '[]'::json)
		)::text
		FROM river_segments rs, districts d
		WHERE d.id = $1 AND d.geom IS NOT NULL AND ST_Intersects(rs.geom, d.geom)`,
		districtID).Scan(&out)
	if err != nil {
		return "", err
	}
	if out == nil {
		return "", nil
	}
	return *out, nil
}
