package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RoadAssetStore manages the Highways & Minor Ports asset registry: H&MP
// division jurisdictions (from the TNGIS WFS) and the state's government minor
// ports (hand-curated from the TN Maritime Board). The highways-domain sibling
// of water_assets / police_stations.
type RoadAssetStore struct {
	pool *pgxpool.Pool
}

func NewRoadAssetStore(pool *pgxpool.Pool) *RoadAssetStore {
	return &RoadAssetStore{pool: pool}
}

// EnsureSchema creates the road_assets table and the soft issue link. Safe to
// re-run on every boot. Requires PostGIS and the issues table to exist already.
func (s *RoadAssetStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS road_assets (
			id          SERIAL PRIMARY KEY,
			name        TEXT NOT NULL,
			name_local  TEXT NOT NULL DEFAULT '',
			asset_type  TEXT NOT NULL, -- 'division' | 'minor_port'
			circle_name TEXT NOT NULL DEFAULT '', -- H&MP circle (divisions only)
			address     TEXT NOT NULL DEFAULT '',
			phone       TEXT NOT NULL DEFAULT '',
			district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			taluk_id    INTEGER REFERENCES taluks (id) ON DELETE SET NULL,
			source      TEXT NOT NULL,
			source_ref  TEXT NOT NULL,
			geom        geometry(Point, 4326),
			active      BOOLEAN NOT NULL DEFAULT TRUE,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (source, source_ref)
		);
		CREATE INDEX IF NOT EXISTS idx_road_assets_district ON road_assets (district_id);
		CREATE INDEX IF NOT EXISTS idx_road_assets_type     ON road_assets (asset_type);
		CREATE INDEX IF NOT EXISTS idx_road_assets_geom     ON road_assets USING GIST (geom);

		-- Soft link from an issue to the road asset it is about (a port-facilities
		-- report picking its port). Explicit-id linking only — a pothole is not
		-- "at" a division office, so there is no nearest-asset auto-tag here.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS road_asset_id BIGINT;
		CREATE INDEX IF NOT EXISTS idx_issues_road_asset ON issues (road_asset_id) WHERE road_asset_id IS NOT NULL;

		-- X1 (cross-department interlink, docs/nrd-hrm-departmental-portals.md
		-- §3.1): canonical OWNING department. Both asset_type values map to
		-- Highways today — divisions are the H&MP directorate itself, and minor
		-- ports are the TN Maritime Board, which sits under Highways too
		-- (ownerSlugForRoadAssetType). A future asset_type could map elsewhere.
		ALTER TABLE road_assets ADD COLUMN IF NOT EXISTS department_slug TEXT NOT NULL DEFAULT '';
		CREATE INDEX IF NOT EXISTS idx_road_assets_department ON road_assets (department_slug);
		UPDATE road_assets SET department_slug = 'highways' WHERE department_slug = '' AND asset_type IN ('division', 'minor_port');`)
	return err
}

// ownerSlugForRoadAssetType returns the canonical owning department for a
// road asset type (§3.1 ownership table). Both known types resolve to
// Highways today — kept as a function (not a bare constant) so a future
// asset_type with a different owner is a one-line change here, and so the
// mapping is independently table-driven-testable.
func ownerSlugForRoadAssetType(assetType string) string {
	switch assetType {
	case "division", "minor_port":
		return "highways"
	default:
		return ""
	}
}

// RoadAssetInput is one asset to upsert. Geometry arrives as raw GeoJSON (a
// division polygon from TNGIS or a port point from the manual seed); the store
// derives the centroid point.
type RoadAssetInput struct {
	SourceRef  string
	Name       string
	NameLocal  string
	AssetType  string // 'division' | 'minor_port'
	CircleName string
	Address    string
	Phone      string
	GeomJSON   string
	Source     string // 'tngis' | 'manual'
}

// UpsertAssets writes a batch keyed by (source, source_ref). District/taluk are
// untouched on conflict so a resync never clobbers resolved jurisdiction.
func (s *RoadAssetStore) UpsertAssets(ctx context.Context, inputs []RoadAssetInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	n, err := upsertReferenceRoads(ctx, tx, inputs)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// upsertReferenceRoads shares the live-sync mapping with the atomic reviewed refresh.
func upsertReferenceRoads(ctx context.Context, tx pgx.Tx, inputs []RoadAssetInput) (int, error) {
	n := 0
	for _, in := range inputs {
		if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.SourceRef) == "" || in.GeomJSON == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO road_assets
				(name, name_local, asset_type, circle_name, address, phone, source, source_ref, geom, active, updated_at, department_slug)
			SELECT $1, $2, $3, $4, $5, $6, $7, $8, ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON($9), 4326)), TRUE, now(), $10
			ON CONFLICT (source, source_ref) DO UPDATE SET
				name        = EXCLUDED.name,
				name_local  = CASE WHEN EXCLUDED.name_local <> '' THEN EXCLUDED.name_local ELSE road_assets.name_local END,
				asset_type  = EXCLUDED.asset_type,
				circle_name = EXCLUDED.circle_name,
				address     = CASE WHEN EXCLUDED.address <> '' THEN EXCLUDED.address ELSE road_assets.address END,
				phone       = CASE WHEN EXCLUDED.phone <> '' THEN EXCLUDED.phone ELSE road_assets.phone END,
				geom        = EXCLUDED.geom,
				active      = TRUE,
				updated_at  = now()`,
			in.Name, in.NameLocal, in.AssetType, in.CircleName, in.Address, in.Phone, in.Source, in.SourceRef, in.GeomJSON,
			ownerSlugForRoadAssetType(in.AssetType)); err != nil {
			return 0, fmt.Errorf("upsert road asset %s: %w", in.SourceRef, err)
		}
		n++
	}
	return n, nil
}

// DBNow returns the database clock (see WaterAssetStore.DBNow — sync freshness
// cutoffs must come from the clock that stamps updated_at).
func (s *RoadAssetStore) DBNow(ctx context.Context) (time.Time, error) {
	var t time.Time
	err := s.pool.QueryRow(ctx, `SELECT now()`).Scan(&t)
	return t, err
}

// MarkMissingInactive flags assets of a source untouched by the sync that
// started at syncStart (a DBNow timestamp). The manual port seed is a different
// source, so a TNGIS division resync can never deactivate ports.
func (s *RoadAssetStore) MarkMissingInactive(ctx context.Context, source string, syncStart time.Time) (int, error) {
	ct, err := s.pool.Exec(ctx, `
		UPDATE road_assets SET active = FALSE, updated_at = now()
		WHERE source = $1 AND active AND updated_at < $2`, source, syncStart)
	if err != nil {
		return 0, err
	}
	return int(ct.RowsAffected()), nil
}

// minorPorts is the hand-curated seed of Tamil Nadu's government (minor) ports
// operated by the TN Maritime Board — the 6 ports listed on tnmaritime.tn.gov.in
// (Chennai / Ennore-Kamarajar / Thoothukudi are MAJOR ports under the centre and
// deliberately absent; the board's ~17 "identified sites" are future locations,
// not operating ports). Coordinates geocoded from OpenStreetMap (Nominatim).
var minorPorts = []RoadAssetInput{
	{SourceRef: "port:cuddalore", Name: "Cuddalore Port", NameLocal: "கடலூர் துறைமுகம்", AssetType: "minor_port", GeomJSON: `{"type":"Point","coordinates":[79.7737,11.7059]}`, Source: "manual"},
	{SourceRef: "port:nagapattinam", Name: "Nagapattinam Port", NameLocal: "நாகப்பட்டினம் துறைமுகம்", AssetType: "minor_port", GeomJSON: `{"type":"Point","coordinates":[79.8499,10.7599]}`, Source: "manual"},
	{SourceRef: "port:pamban", Name: "Pamban Port", NameLocal: "பாம்பன் துறைமுகம்", AssetType: "minor_port", GeomJSON: `{"type":"Point","coordinates":[79.2127,9.2820]}`, Source: "manual"},
	{SourceRef: "port:rameswaram", Name: "Rameswaram Port", NameLocal: "இராமேசுவரம் துறைமுகம்", AssetType: "minor_port", GeomJSON: `{"type":"Point","coordinates":[79.3160,9.2812]}`, Source: "manual"},
	{SourceRef: "port:kanyakumari", Name: "Kanyakumari Port", NameLocal: "கன்னியாகுமரி துறைமுகம்", AssetType: "minor_port", GeomJSON: `{"type":"Point","coordinates":[77.5499,8.0793]}`, Source: "manual"},
	{SourceRef: "port:colachel", Name: "Colachel Port", NameLocal: "கொளச்சல் துறைமுகம்", AssetType: "minor_port", GeomJSON: `{"type":"Point","coordinates":[77.2519,8.1753]}`, Source: "manual"},
}

// SeedMinorPorts upserts the embedded government-port seed. Idempotent and
// cheap (6 rows) — run on every boot like the police station seed.
func (s *RoadAssetStore) SeedMinorPorts(ctx context.Context) (int, error) {
	return s.UpsertAssets(ctx, minorPorts)
}

// ResolveRoadAssetJurisdiction backfills district/taluk from coordinates — the
// standard two-pass spatial join (taluk ST_Contains, district-centroid fallback).
func (s *RoadAssetStore) ResolveRoadAssetJurisdiction(ctx context.Context) (JurisdictionResult, error) {
	var jr JurisdictionResult
	ct, err := s.pool.Exec(ctx, `
		WITH resolved AS (
			SELECT ra.id,
			       (SELECT t.id FROM taluks t
			          WHERE t.geom IS NOT NULL AND ST_Contains(t.geom, ra.geom)
			          ORDER BY t.id LIMIT 1) AS taluk_id
			FROM road_assets ra
			WHERE ra.geom IS NOT NULL
		)
		UPDATE road_assets ra SET
			taluk_id    = COALESCE(r.taluk_id, ra.taluk_id),
			district_id = COALESCE((SELECT district_id FROM taluks WHERE id = r.taluk_id), ra.district_id),
			updated_at  = now()
		FROM resolved r
		WHERE ra.id = r.id
		  AND r.taluk_id IS NOT NULL
		  AND (ra.taluk_id IS DISTINCT FROM r.taluk_id OR ra.district_id IS NULL)`)
	if err != nil {
		return jr, err
	}
	jr.Updated = int(ct.RowsAffected())

	fb, err := s.pool.Exec(ctx, `
		WITH nearest AS (
			SELECT ra.id,
			       (SELECT d.id FROM districts d
			          WHERE d.geom IS NOT NULL
			          ORDER BY ra.geom <-> ST_Centroid(d.geom)
			          LIMIT 1) AS district_id
			FROM road_assets ra
			WHERE ra.geom IS NOT NULL AND ra.district_id IS NULL
		)
		UPDATE road_assets ra SET
			district_id = n.district_id,
			updated_at  = now()
		FROM nearest n
		WHERE ra.id = n.id
		  AND n.district_id IS NOT NULL
		  AND ra.district_id IS DISTINCT FROM n.district_id`)
	if err == nil {
		jr.FallbackResolved = int(fb.RowsAffected())
	}

	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM road_assets WHERE active AND district_id IS NULL`).Scan(&jr.Unresolved); err != nil {
		return jr, err
	}
	return jr, nil
}

// RoadAssetPoint is a lean map marker for one active road asset.
type RoadAssetPoint struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	NameLocal  string  `json:"nameLocal,omitempty"`
	Type       string  `json:"type"`
	CircleName string  `json:"circleName,omitempty"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	OpenIssues int     `json:"openIssues"`
}

// ListPoints returns active geotagged road assets, optionally by type. The
// registry is small (dozens), so no district gate is needed.
func (s *RoadAssetStore) ListPoints(ctx context.Context, assetType string) ([]RoadAssetPoint, error) {
	var conds []string
	var args []any
	conds = append(conds, "ra.active", "ra.geom IS NOT NULL")
	if t := strings.TrimSpace(assetType); t != "" {
		args = append(args, t)
		conds = append(conds, fmt.Sprintf("ra.asset_type = $%d", len(args)))
	}
	query := fmt.Sprintf(`
		SELECT ra.id, ra.name, ra.name_local, ra.asset_type, ra.circle_name,
		       ST_Y(ra.geom), ST_X(ra.geom),
		       (SELECT count(*) FROM issues i
		          WHERE i.road_asset_id = ra.id AND i.is_public
		            AND i.status NOT IN ('resolved','closed','rejected')) AS open_issues
		FROM road_assets ra
		WHERE %s
		ORDER BY ra.asset_type, ra.name`, strings.Join(conds, " AND "))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []RoadAssetPoint{}
	for rows.Next() {
		var p RoadAssetPoint
		if err := rows.Scan(&p.ID, &p.Name, &p.NameLocal, &p.Type, &p.CircleName, &p.Latitude, &p.Longitude, &p.OpenIssues); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// RoadAssetDetail is one asset with its issue track record.
type RoadAssetDetail struct {
	ID             int      `json:"id"`
	Name           string   `json:"name"`
	NameLocal      string   `json:"nameLocal,omitempty"`
	Type           string   `json:"type"`
	CircleName     string   `json:"circleName,omitempty"`
	Address        string   `json:"address,omitempty"`
	Phone          string   `json:"phone,omitempty"`
	DistrictID     *int     `json:"districtId,omitempty"`
	DistrictName   string   `json:"districtName,omitempty"`
	TalukID        *int     `json:"talukId,omitempty"`
	TalukName      string   `json:"talukName,omitempty"`
	Latitude       *float64 `json:"latitude,omitempty"`
	Longitude      *float64 `json:"longitude,omitempty"`
	OpenIssues     int      `json:"openIssues"`
	ResolvedIssues int      `json:"resolvedIssues"`
	AvgRating      *float64 `json:"avgRating,omitempty"`
}

// AssetByID returns one active road asset with issue stats, or (nil, nil).
func (s *RoadAssetStore) AssetByID(ctx context.Context, id int) (*RoadAssetDetail, error) {
	var d RoadAssetDetail
	err := s.pool.QueryRow(ctx, `
		SELECT ra.id, ra.name, ra.name_local, ra.asset_type, ra.circle_name, ra.address, ra.phone,
		       ra.district_id, COALESCE(dt.name,''), ra.taluk_id, COALESCE(t.name,''),
		       ST_Y(ra.geom), ST_X(ra.geom),
		       (SELECT count(*) FROM issues i WHERE i.road_asset_id = ra.id AND i.is_public
		          AND i.status NOT IN ('resolved','closed','rejected')),
		       (SELECT count(*) FROM issues i WHERE i.road_asset_id = ra.id AND i.is_public
		          AND i.status IN ('resolved','closed')),
		       (SELECT AVG(i.citizen_rating)::float8 FROM issues i
		          WHERE i.road_asset_id = ra.id AND i.citizen_rating IS NOT NULL)
		FROM road_assets ra
		LEFT JOIN districts dt ON dt.id = ra.district_id
		LEFT JOIN taluks    t  ON t.id = ra.taluk_id
		WHERE ra.id = $1 AND ra.active`, id).Scan(
		&d.ID, &d.Name, &d.NameLocal, &d.Type, &d.CircleName, &d.Address, &d.Phone,
		&d.DistrictID, &d.DistrictName, &d.TalukID, &d.TalukName,
		&d.Latitude, &d.Longitude,
		&d.OpenIssues, &d.ResolvedIssues, &d.AvgRating)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &d, nil
}
