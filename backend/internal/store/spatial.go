package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// detailedBoundarySnapshot is the ward/village-dissolved geom_detailed for all 234
// assembly constituencies — captured offline so hosts that can't reach the TNGIS
// GeoServer (the prod VPS is firewalled from it) still get street-accurate boundaries.
// Each seat is dissolved from its TNGIS urban-local-body wards (finest for cities) and
// revenue villages (finest for rural): the ward/village units that are majority-inside
// the seat are unioned, then area-scaled ST_SimplifyPreserveTopology keeps small urban
// seats crisp while trimming huge rural ones (~3 MB). Regenerate via
// scripts/detailed-boundaries/ (pull TNGIS -> dissolve -> export).
//
//go:embed detailed_boundaries_snapshot.json
var detailedBoundarySnapshot []byte

// SpatialStore manages PostGIS geometry columns on the jurisdiction tables and
// serves boundary GeoJSON. Geometry is sourced from the TNGIS WFS sync.
type SpatialStore struct {
	pool *pgxpool.Pool
}

func NewSpatialStore(pool *pgxpool.Pool) *SpatialStore {
	return &SpatialStore{pool: pool}
}

// EnsureSchema enables PostGIS and adds geometry columns + GiST indexes. Safe to
// run repeatedly; existing volumes bootstrap here (db/init only runs on a fresh DB).
func (s *SpatialStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE EXTENSION IF NOT EXISTS postgis;
		ALTER TABLE districts               ADD COLUMN IF NOT EXISTS geom geometry(MultiPolygon, 4326);
		ALTER TABLE revenue_divisions       ADD COLUMN IF NOT EXISTS geom geometry(MultiPolygon, 4326);
		ALTER TABLE taluks                  ADD COLUMN IF NOT EXISTS geom geometry(MultiPolygon, 4326);
		ALTER TABLE villages                ADD COLUMN IF NOT EXISTS geom geometry(MultiPolygon, 4326);
		ALTER TABLE assembly_constituencies ADD COLUMN IF NOT EXISTS geom geometry(MultiPolygon, 4326);
		-- Street-accurate boundary for URBAN seats, built by dissolving their
		-- corporation wards (the TNGIS assembly_constituency layer is generalised to
		-- ~10 vertices for dense city seats). Kept SEPARATE from geom so geom stays
		-- the stable authentic source used for ward assignment; display reads
		-- COALESCE(geom_detailed, geom). NULL for rural/partly-rural seats.
		ALTER TABLE assembly_constituencies ADD COLUMN IF NOT EXISTS geom_detailed geometry(MultiPolygon, 4326);
		-- Corporation/GCC ward polygons (TNGIS), the raw material for geom_detailed.
		CREATE TABLE IF NOT EXISTS corporation_wards (
			id SERIAL PRIMARY KEY,
			source TEXT NOT NULL,                       -- 'gcc' | 'corp'
			corporation TEXT NOT NULL DEFAULT '',
			ward_no TEXT NOT NULL DEFAULT '',
			geom geometry(MultiPolygon, 4326),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_districts_geom               ON districts               USING GIST (geom);
		CREATE INDEX IF NOT EXISTS idx_revenue_divisions_geom       ON revenue_divisions       USING GIST (geom);
		CREATE INDEX IF NOT EXISTS idx_taluks_geom                  ON taluks                  USING GIST (geom);
		CREATE INDEX IF NOT EXISTS idx_villages_geom                ON villages                USING GIST (geom);
		CREATE INDEX IF NOT EXISTS idx_assembly_constituencies_geom ON assembly_constituencies USING GIST (geom);
		CREATE INDEX IF NOT EXISTS idx_assembly_constituencies_geom_detailed ON assembly_constituencies USING GIST (geom_detailed);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_corp_wards_key ON corporation_wards (source, corporation, ward_no);
		CREATE INDEX IF NOT EXISTS idx_corp_wards_geom ON corporation_wards USING GIST (geom);`)
	return err
}

// GeomCounts reports how many rows in each table currently carry geometry.
type GeomCounts struct {
	Districts              int `json:"districts"`
	Taluks                 int `json:"taluks"`
	Villages               int `json:"villages"`
	AssemblyConstituencies int `json:"assemblyConstituencies"`
}

func (s *SpatialStore) GeomCounts(ctx context.Context) (*GeomCounts, error) {
	var c GeomCounts
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM districts               WHERE geom IS NOT NULL),
			(SELECT COUNT(*) FROM taluks                  WHERE geom IS NOT NULL),
			(SELECT COUNT(*) FROM villages                WHERE geom IS NOT NULL),
			(SELECT COUNT(*) FROM assembly_constituencies WHERE geom IS NOT NULL)`).
		Scan(&c.Districts, &c.Taluks, &c.Villages, &c.AssemblyConstituencies)
	if err != nil {
		return nil, err
	}
	return &c, nil
}

// DeriveDivisionGeom populates revenue_divisions.geom as the union of each
// division's taluks, so a revenue division is spatially exactly the merge of its
// taluks (nesting: taluk ⊆ division ⊆ district). Gated: returns immediately once
// every division already carries geometry — the statewide taluk union is
// expensive (~20s) and only needs recomputing after a taluk boundary re-sync, so
// this is safe to call in the background at boot. Returns rows updated.
func (s *SpatialStore) DeriveDivisionGeom(ctx context.Context) (int64, error) {
	var missing int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM revenue_divisions WHERE geom IS NULL`).Scan(&missing); err != nil {
		return 0, err
	}
	if missing == 0 {
		return 0, nil // already derived — nothing to do
	}
	tag, err := s.pool.Exec(ctx, `
		WITH u AS (
			SELECT revenue_division_id AS rid,
			       ST_Multi(ST_CollectionExtract(ST_UnaryUnion(ST_Collect(ST_MakeValid(geom))), 3)) AS g
			FROM taluks
			WHERE geom IS NOT NULL AND revenue_division_id IS NOT NULL
			GROUP BY revenue_division_id)
		UPDATE revenue_divisions rd SET geom = u.g FROM u WHERE u.rid = rd.id`)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// DistrictLGD returns the LGD code for one of our district ids.
func (s *SpatialStore) DistrictLGD(ctx context.Context, districtID int) (int, error) {
	var lgd int
	err := s.pool.QueryRow(ctx, `SELECT lgd_code FROM districts WHERE id = $1`, districtID).Scan(&lgd)
	return lgd, err
}

// DistrictRef identifies a district — used by the spatial village sync and the
// health portal context to report the officer's assigned district(s).
type DistrictRef struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	LGD  int    `json:"lgd"`
}

// ListDistrictsForSync returns every district (id, name, LGD code), ordered by name.
func (s *SpatialStore) ListDistrictsForSync(ctx context.Context) ([]DistrictRef, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name, lgd_code FROM districts ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DistrictRef
	for rows.Next() {
		var d DistrictRef
		if err := rows.Scan(&d.ID, &d.Name, &d.LGD); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// UpdateDistrictGeom sets a district's boundary and, when TNGIS supplies one, its
// official Tamil name (TNGIS wins over whatever was seeded), matched by LGD code.
func (s *SpatialStore) UpdateDistrictGeom(ctx context.Context, lgdCode int, geojson, nameLocal string) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE districts
		SET geom = ST_Multi(ST_Force2D(ST_SetSRID(ST_GeomFromGeoJSON($2), 4326))),
			name_local = COALESCE(NULLIF($3, ''), name_local)
		WHERE lgd_code = $1`, lgdCode, geojson, nameLocal)
	return tag.RowsAffected(), err
}

// UpdateTalukGeom sets a taluk's boundary and, when TNGIS supplies one, its
// official Tamil name (TNGIS wins over whatever was seeded), matched by LGD code.
func (s *SpatialStore) UpdateTalukGeom(ctx context.Context, lgdCode int, geojson, nameLocal string) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE taluks
		SET geom = ST_Multi(ST_Force2D(ST_SetSRID(ST_GeomFromGeoJSON($2), 4326))),
			name_local = COALESCE(NULLIF($3, ''), name_local)
		WHERE lgd_code = $1`, lgdCode, geojson, nameLocal)
	return tag.RowsAffected(), err
}

// VillageGeom is one village boundary keyed by its LGD code (TEXT in our schema).
type VillageGeom struct {
	LGDCode string
	GeoJSON string
}

// UpdateVillageGeomBatch sets village boundaries matched by LGD code, in one batch.
// Returns the number of village rows actually updated (matched).
func (s *SpatialStore) UpdateVillageGeomBatch(ctx context.Context, rows []VillageGeom) (int, error) {
	return s.writeVillageGeomBatch(ctx, rows, false)
}

// FillVillageGeomBatch is UpdateVillageGeomBatch restricted to villages that have
// no boundary yet. Used for fallback sources, which must never overwrite geometry
// from the authoritative layer — only fill the holes it leaves.
func (s *SpatialStore) FillVillageGeomBatch(ctx context.Context, rows []VillageGeom) (int, error) {
	return s.writeVillageGeomBatch(ctx, rows, true)
}

func (s *SpatialStore) writeVillageGeomBatch(ctx context.Context, rows []VillageGeom, onlyMissing bool) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	// Guard against the non-unique '0' bucket (caller also filters it out).
	sql := `
		UPDATE villages SET geom = ST_Multi(ST_Force2D(ST_SetSRID(ST_GeomFromGeoJSON($2), 4326)))
		WHERE lgd_code = $1 AND lgd_code <> '0'`
	if onlyMissing {
		sql += ` AND geom IS NULL`
	}
	batch := &pgx.Batch{}
	for _, r := range rows {
		batch.Queue(sql, r.LGDCode, r.GeoJSON)
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	matched := 0
	for range rows {
		tag, err := br.Exec()
		if err != nil {
			return matched, err
		}
		matched += int(tag.RowsAffected())
	}
	return matched, nil
}

// ACGeom is one assembly constituency boundary keyed by its ECI ac_number.
type ACGeom struct {
	ACNumber int
	GeoJSON  string
}

// UpdateACGeomBatch sets assembly constituency boundaries matched by ac_number, in one batch.
func (s *SpatialStore) UpdateACGeomBatch(ctx context.Context, rows []ACGeom) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	batch := &pgx.Batch{}
	for _, r := range rows {
		batch.Queue(`
			UPDATE assembly_constituencies
			SET geom = ST_Multi(ST_Force2D(ST_SetSRID(ST_GeomFromGeoJSON($2), 4326)))
			WHERE ac_number = $1`, r.ACNumber, r.GeoJSON)
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	matched := 0
	for range rows {
		tag, err := br.Exec()
		if err != nil {
			return matched, err
		}
		matched += int(tag.RowsAffected())
	}
	return matched, nil
}

// WardGeom is one corporation/GCC ward polygon from the TNGIS ward layers.
type WardGeom struct {
	Source      string // 'gcc' | 'corp'
	Corporation string
	WardNo      string
	GeoJSON     string
}

// UpsertWardsBatch stores corporation ward polygons (idempotent by
// source+corporation+ward_no). Geometry is Force2D'd (the TNGIS ward layers carry
// a Z=0 third ordinate) and MakeValid'd so the later ST_Union is clean.
func (s *SpatialStore) UpsertWardsBatch(ctx context.Context, rows []WardGeom) (int, error) {
	if len(rows) == 0 {
		return 0, nil
	}
	batch := &pgx.Batch{}
	for _, r := range rows {
		batch.Queue(`
			INSERT INTO corporation_wards (source, corporation, ward_no, geom, updated_at)
			VALUES ($1, $2, $3,
				ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_Force2D(ST_SetSRID(ST_GeomFromGeoJSON($4), 4326))), 3)),
				now())
			ON CONFLICT (source, corporation, ward_no) DO UPDATE
				SET geom = EXCLUDED.geom, updated_at = now()`,
			r.Source, r.Corporation, r.WardNo, r.GeoJSON)
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	n := 0
	for range rows {
		tag, err := br.Exec()
		if err != nil {
			return n, err
		}
		n += int(tag.RowsAffected())
	}
	return n, nil
}

// ReconcileDetailedACBoundaries rebuilds assembly_constituencies.geom_detailed for
// URBAN seats by dissolving their corporation wards — a street-accurate boundary
// where the generalised TNGIS assembly_constituency layer is only ~10 vertices.
//
// The TNGIS ward layers carry no AC mapping, so each ward is assigned to the AC it
// overlaps MOST (robust to the generalised AC outline), then the wards are unioned
// per AC. The union REPLACES the coarse boundary only when it plausibly covers the
// whole seat — at least 2 wards AND the union area is within 0.9–1.3× the coarse
// area. That deliberately skips partly-rural seats (whose wards cover only their
// urban core, ~0.2–0.5×) so we never shrink a boundary. Idempotent: assignment and
// the ratio test always read the stable coarse geom, never geom_detailed. Returns
// the number of seats now carrying a detailed boundary.
func (s *SpatialStore) ReconcileDetailedACBoundaries(ctx context.Context) (int, error) {
	// No wards yet (fresh DB before a TNGIS ward sync) → nothing to do.
	var wardCount int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM corporation_wards WHERE geom IS NOT NULL`).Scan(&wardCount); err != nil {
		return 0, err
	}
	if wardCount == 0 {
		return 0, nil
	}
	if _, err := s.pool.Exec(ctx, `
		WITH best AS (
			-- each ward → the AC it overlaps most
			SELECT DISTINCT ON (w.id) w.id AS ward_id, ac.id AS ac_id
			FROM corporation_wards w
			JOIN assembly_constituencies ac ON ac.geom IS NOT NULL AND ST_Intersects(w.geom, ac.geom)
			ORDER BY w.id, ST_Area(ST_Intersection(w.geom, ac.geom)) DESC
		),
		uni AS (
			SELECT b.ac_id, count(*) AS wards,
			       ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_Buffer(ST_Union(w.geom), 0.0)), 3)) AS g
			FROM best b JOIN corporation_wards w ON w.id = b.ward_id
			GROUP BY b.ac_id
		),
		scored AS (
			SELECT uni.ac_id, uni.wards, uni.g,
			       ST_Area(uni.g) / NULLIF(ST_Area(ac.geom), 0) AS ratio
			FROM uni JOIN assembly_constituencies ac ON ac.id = uni.ac_id
		)
		UPDATE assembly_constituencies ac
		SET geom_detailed = CASE WHEN s.wards >= 2 AND s.ratio BETWEEN 0.90 AND 1.30 THEN s.g ELSE NULL END,
		    updated_at = now()
		FROM scored s
		WHERE ac.id = s.ac_id`); err != nil {
		return 0, err
	}
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM assembly_constituencies WHERE geom_detailed IS NOT NULL`).Scan(&n)
	return n, err
}

// ImportDetailedBoundarySnapshot fills geom_detailed for urban seats from the
// bundled offline snapshot, for hosts that can't reach the TNGIS GeoServer to build
// it live (the prod VPS is firewalled from TNGIS, so ReconcileDetailedACBoundaries
// no-ops there and the coarse ~10-vertex boundary would otherwise be served).
// Non-destructive and idempotent: only fills seats whose geom_detailed IS NULL, so a
// live ward dissolve (local/dev) always wins and reruns are cheap. Runs AFTER
// ReconcileDetailedACBoundaries at boot. Returns the number of seats filled.
func (s *SpatialStore) ImportDetailedBoundarySnapshot(ctx context.Context) (int, error) {
	var snap []struct {
		ACNumber int             `json:"acNumber"`
		Geometry json.RawMessage `json:"geometry"`
	}
	if err := json.Unmarshal(detailedBoundarySnapshot, &snap); err != nil {
		return 0, fmt.Errorf("parse detailed-boundary snapshot: %w", err)
	}
	n := 0
	for _, e := range snap {
		if e.ACNumber == 0 || len(e.Geometry) == 0 {
			continue
		}
		tag, err := s.pool.Exec(ctx, `
			UPDATE assembly_constituencies
			SET geom_detailed = ST_Multi(ST_SetSRID(ST_GeomFromGeoJSON($1), 4326)),
			    updated_at = now()
			WHERE ac_number = $2 AND geom_detailed IS NULL`, string(e.Geometry), e.ACNumber)
		if err != nil {
			return n, fmt.Errorf("import detailed boundary for ac %d: %w", e.ACNumber, err)
		}
		n += int(tag.RowsAffected())
	}
	return n, nil
}

// AssemblyConstituenciesGeoJSON returns a GeoJSON FeatureCollection of every
// assembly constituency that carries boundary geometry (from the TNGIS sync),
// simplified for a web basemap. Public reference data — safe to cache.
func (s *SpatialStore) AssemblyConstituenciesGeoJSON(ctx context.Context) (string, error) {
	var out string
	err := s.pool.QueryRow(ctx, `
		SELECT jsonb_build_object(
			'type', 'FeatureCollection',
			'features', COALESCE(jsonb_agg(jsonb_build_object(
				'type', 'Feature',
				'geometry', ST_AsGeoJSON(ST_SimplifyPreserveTopology(COALESCE(ac.geom_detailed, ac.geom), 0.0008))::jsonb,
				'properties', jsonb_build_object(
					'id', ac.id,
					'acNumber', ac.ac_number,
					'name', ac.name,
					'district', COALESCE(d.name, ''),
					'mlaName', COALESCE(ac.mla_name, ''),
					'mlaParty', COALESCE(ac.mla_party, ''),
					'reservation', ac.reservation
				)
			)), '[]'::jsonb)
		)::text
		FROM assembly_constituencies ac
		LEFT JOIN districts d ON d.id = ac.district_id
		WHERE ac.geom IS NOT NULL`).Scan(&out)
	return out, err
}

// AssemblyConstituencyBoundary returns a GeoJSON FeatureCollection with the
// single constituency identified by ECI ac_number (0 or 1 features). Returns the
// FULL-fidelity TNGIS geometry (no simplification — the statewide layer decimates
// to keep 234 polygons light, but a single AC's boundary is small and the portal
// map is zoomed right in, so every vertex matters for an authentic outline).
// Coordinates are emitted at 6 decimals (~0.1 m) to bound payload. Public
// reference data — safe to cache.
func (s *SpatialStore) AssemblyConstituencyBoundary(ctx context.Context, acNumber int) (string, error) {
	var out string
	err := s.pool.QueryRow(ctx, `
		SELECT jsonb_build_object(
			'type', 'FeatureCollection',
			'features', COALESCE(jsonb_agg(jsonb_build_object(
				'type', 'Feature',
				'geometry', ST_AsGeoJSON(COALESCE(ac.geom_detailed, ac.geom), 6)::jsonb,
				'properties', jsonb_build_object(
					'id', ac.id,
					'acNumber', ac.ac_number,
					'name', ac.name,
					'district', COALESCE(d.name, ''),
					'mlaName', COALESCE(ac.mla_name, ''),
					'mlaParty', COALESCE(ac.mla_party, ''),
					'reservation', ac.reservation
				)
			)), '[]'::jsonb)
		)::text
		FROM assembly_constituencies ac
		LEFT JOIN districts d ON d.id = ac.district_id
		WHERE ac.ac_number = $1 AND ac.geom IS NOT NULL`, acNumber).Scan(&out)
	return out, err
}

// TalukVillagesGeoJSON returns a GeoJSON FeatureCollection of the villages in a
// taluk that have geometry, lightly simplified for the web.
// TalukVillagesGeoJSON serves a taluk's villages, each CLIPPED to the taluk
// boundary so the village layer nests inside its parent (villages come from a
// separate TNGIS layer and otherwise spill across taluk edges). Clipping happens
// at serve time — only ~40-60 villages per taluk — rather than mutating the
// stored geometry, which keeps the raw sync data intact. The parent taluk is
// validated once (CROSS JOIN); villages are validated only when invalid. A
// village that lies entirely outside its assigned taluk clips to empty and is
// dropped (it isn't part of this taluk).
func (s *SpatialStore) TalukVillagesGeoJSON(ctx context.Context, talukID int) (string, error) {
	var out string
	err := s.pool.QueryRow(ctx, `
		WITH tv AS (SELECT ST_MakeValid(geom) AS g FROM taluks WHERE id = $1 AND geom IS NOT NULL)
		SELECT jsonb_build_object(
			'type', 'FeatureCollection',
			'features', COALESCE(jsonb_agg(jsonb_build_object(
				'type', 'Feature',
				'geometry', ST_AsGeoJSON(ST_SimplifyPreserveTopology(clipped, 0.0001))::jsonb,
				'properties', jsonb_build_object('id', id, 'name', name, 'lgdCode', lgd_code)
			)) FILTER (WHERE clipped IS NOT NULL AND NOT ST_IsEmpty(clipped)), '[]'::jsonb)
		)::text
		FROM (
			SELECT v.id, v.name, v.lgd_code,
				ST_CollectionExtract(
					ST_Intersection(
						CASE WHEN ST_IsValid(v.geom) THEN v.geom ELSE ST_MakeValid(v.geom) END,
						(SELECT g FROM tv)), 3) AS clipped
			FROM villages v
			WHERE v.taluk_id = $1 AND v.geom IS NOT NULL
		) s`, talukID).Scan(&out)
	return out, err
}
