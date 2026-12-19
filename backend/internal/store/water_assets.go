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

// WaterAssetStore manages the PWD / Water Resources asset registry: dams,
// reservoirs and tanks (erys) ingested from the TNGIS WFS. Assets are the
// citizen-facing, mappable, linkable unit a waterbody report can be tagged to —
// the water-domain sibling of police_stations and hospitals.
type WaterAssetStore struct {
	pool *pgxpool.Pool
}

func NewWaterAssetStore(pool *pgxpool.Pool) *WaterAssetStore {
	return &WaterAssetStore{pool: pool}
}

// EnsureSchema creates the water_assets table and the soft issue link. Safe to
// re-run on every boot. Requires PostGIS (spatial.EnsureSchema) and the issues
// table to exist already.
func (s *WaterAssetStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS water_assets (
			id            SERIAL PRIMARY KEY,
			name          TEXT NOT NULL,
			name_local    TEXT NOT NULL DEFAULT '',
			asset_type    TEXT NOT NULL, -- 'reservoir' | 'tank'
			basin_name    TEXT NOT NULL DEFAULT '',
			custodian     TEXT NOT NULL DEFAULT '',
			capacity_mcft DOUBLE PRECISION,
			district_id   INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			taluk_id      INTEGER REFERENCES taluks (id) ON DELETE SET NULL,
			source        TEXT NOT NULL,
			source_ref    TEXT NOT NULL,
			geom          geometry(Point, 4326),
			area_ha       DOUBLE PRECISION,
			active        BOOLEAN NOT NULL DEFAULT TRUE,
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (source, source_ref)
		);
		CREATE INDEX IF NOT EXISTS idx_water_assets_district ON water_assets (district_id);
		CREATE INDEX IF NOT EXISTS idx_water_assets_type     ON water_assets (asset_type);
		CREATE INDEX IF NOT EXISTS idx_water_assets_geom     ON water_assets USING GIST (geom);

		-- Officials can add/correct assets and log storage levels. curated rows
		-- keep their hand-edited fields across TNGIS resyncs.
		ALTER TABLE water_assets ADD COLUMN IF NOT EXISTS curated BOOLEAN NOT NULL DEFAULT FALSE;
		ALTER TABLE water_assets ADD COLUMN IF NOT EXISTS current_storage_mcft DOUBLE PRECISION;
		ALTER TABLE water_assets ADD COLUMN IF NOT EXISTS storage_updated_at TIMESTAMPTZ;
		ALTER TABLE water_assets ADD COLUMN IF NOT EXISTS storage_updated_by TEXT NOT NULL DEFAULT '';

		-- Append-only storage readings, for level history / trends.
		CREATE TABLE IF NOT EXISTS water_asset_storage_readings (
			id           SERIAL PRIMARY KEY,
			asset_id     INTEGER NOT NULL REFERENCES water_assets (id) ON DELETE CASCADE,
			current_mcft DOUBLE PRECISION NOT NULL,
			total_mcft   DOUBLE PRECISION,
			recorded_by  TEXT NOT NULL DEFAULT '',
			recorded_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_wa_storage_asset ON water_asset_storage_readings (asset_id, recorded_at DESC);

		-- Soft link from an issue to the waterbody it is about (no cascade: an
		-- asset resync must never delete citizen reports). Mirrors hospital_id.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS water_asset_id BIGINT;
		CREATE INDEX IF NOT EXISTS idx_issues_water_asset ON issues (water_asset_id) WHERE water_asset_id IS NOT NULL;

		-- X1 (cross-department interlink, docs/nrd-hrm-departmental-portals.md
		-- §3.1): the canonical OWNING department (issues.department_slug pattern).
		-- Water Resources holds custody of every reservoir/tank; note this is a
		-- different axis from where waterbody GRIEVANCES route (issues.go routes
		-- them to public-works/PWD for the engineering work) — ownership and
		-- grievance-routing are deliberately not conflated.
		ALTER TABLE water_assets ADD COLUMN IF NOT EXISTS department_slug TEXT NOT NULL DEFAULT '';
		CREATE INDEX IF NOT EXISTS idx_water_assets_department ON water_assets (department_slug);
		UPDATE water_assets SET department_slug = '`+waterAssetOwnerSlug+`' WHERE department_slug = '';`)
	return err
}

// waterAssetOwnerSlug is the canonical owning department for every water
// asset (reservoirs and tanks alike) — Water Resources holds custody. See the
// ownership table in docs/nrd-hrm-departmental-portals.md §3.1.
const waterAssetOwnerSlug = "water-resources"

// WaterAssetInput is one asset to upsert from a TNGIS sync. Geometry arrives as
// the source polygon's raw GeoJSON; the store derives the centroid point and
// surface area in PostGIS so the importer stays geometry-agnostic.
type WaterAssetInput struct {
	SourceRef string // stable feature key within Source, e.g. "reservoir:4"
	Name      string
	NameLocal string
	AssetType string // 'reservoir' | 'tank'
	BasinName string
	Custodian string
	GeomJSON  string // raw GeoJSON geometry (polygon or point)
	Source    string // 'tngis' | 'manual'
}

// UpsertAssets writes a batch keyed by (source, source_ref). District/taluk are
// deliberately untouched on conflict so a resync never clobbers resolved
// jurisdiction; a resync also reactivates assets that had been marked inactive.
func (s *WaterAssetStore) UpsertAssets(ctx context.Context, inputs []WaterAssetInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	n, err := upsertReferenceWater(ctx, tx, inputs)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// upsertReferenceWater shares the live-sync mapping with the atomic reviewed refresh.
func upsertReferenceWater(ctx context.Context, tx pgx.Tx, inputs []WaterAssetInput) (int, error) {
	n := 0
	for _, in := range inputs {
		if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.SourceRef) == "" || in.GeomJSON == "" {
			continue
		}
		src := in.Source
		if src == "" {
			src = "tngis"
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO water_assets
				(name, name_local, asset_type, basin_name, custodian, source, source_ref,
				 geom, area_ha, active, updated_at, department_slug)
			SELECT $1, $2, $3, $4, $5, $6, $7,
			       ST_Centroid(g.geom), ST_Area(g.geom::geography)/10000.0, TRUE, now(), $9
			FROM (SELECT ST_SetSRID(ST_GeomFromGeoJSON($8), 4326) AS geom) g
			ON CONFLICT (source, source_ref) DO UPDATE SET
				-- Hand-curated rows keep their edited identity across resyncs;
				-- geometry/area always refresh from source.
				name       = CASE WHEN water_assets.curated THEN water_assets.name ELSE EXCLUDED.name END,
				name_local = CASE WHEN water_assets.curated THEN water_assets.name_local
				                  WHEN EXCLUDED.name_local <> '' THEN EXCLUDED.name_local ELSE water_assets.name_local END,
				asset_type = CASE WHEN water_assets.curated THEN water_assets.asset_type ELSE EXCLUDED.asset_type END,
				basin_name = CASE WHEN water_assets.curated THEN water_assets.basin_name ELSE EXCLUDED.basin_name END,
				custodian  = CASE WHEN water_assets.curated THEN water_assets.custodian ELSE EXCLUDED.custodian END,
				geom       = EXCLUDED.geom,
				area_ha    = EXCLUDED.area_ha,
				active     = TRUE,
				updated_at = now()`,
			in.Name, in.NameLocal, in.AssetType, in.BasinName, in.Custodian, src, in.SourceRef, in.GeomJSON, waterAssetOwnerSlug); err != nil {
			return 0, fmt.Errorf("upsert water asset %s: %w", in.SourceRef, err)
		}
		n++
	}
	return n, nil
}

// DBNow returns the database clock. Sync freshness cutoffs must come from the
// same clock that stamps updated_at (now() in upserts) — comparing against the
// app clock breaks under host/DB clock skew.
func (s *WaterAssetStore) DBNow(ctx context.Context) (time.Time, error) {
	var t time.Time
	err := s.pool.QueryRow(ctx, `SELECT now()`).Scan(&t)
	return t, err
}

// MarkMissingInactive flags assets of a source that were NOT touched by the sync
// that started at syncStart (a DBNow timestamp) — they vanished from the upstream
// layer. Inactive assets keep their rows (issue links survive) but drop off maps
// and lists.
func (s *WaterAssetStore) MarkMissingInactive(ctx context.Context, source string, syncStart time.Time) (int, error) {
	ct, err := s.pool.Exec(ctx, `
		UPDATE water_assets SET active = FALSE, updated_at = now()
		WHERE source = $1 AND active AND updated_at < $2`, source, syncStart)
	if err != nil {
		return 0, err
	}
	return int(ct.RowsAffected()), nil
}

// AssetsSeeded reports whether any water assets exist yet.
func (s *WaterAssetStore) AssetsSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM water_assets`).Scan(&n)
	return n > 0, err
}

// ResolveWaterAssetJurisdiction backfills district/taluk from coordinates using
// the TNGIS boundary geometry — the same two-pass approach as police stations:
// exact point-in-polygon via taluks first, nearest district centroid as the
// fallback for border/ungeocoded cases. Re-runnable and self-healing.
func (s *WaterAssetStore) ResolveWaterAssetJurisdiction(ctx context.Context) (JurisdictionResult, error) {
	var jr JurisdictionResult
	ct, err := s.pool.Exec(ctx, `
		WITH resolved AS (
			SELECT wa.id,
			       (SELECT t.id FROM taluks t
			          WHERE t.geom IS NOT NULL AND ST_Contains(t.geom, wa.geom)
			          ORDER BY t.id LIMIT 1) AS taluk_id
			FROM water_assets wa
			WHERE wa.geom IS NOT NULL
		)
		UPDATE water_assets wa SET
			taluk_id    = COALESCE(r.taluk_id, wa.taluk_id),
			district_id = COALESCE((SELECT district_id FROM taluks WHERE id = r.taluk_id), wa.district_id),
			updated_at  = now()
		FROM resolved r
		WHERE wa.id = r.id
		  AND r.taluk_id IS NOT NULL
		  AND (wa.taluk_id IS DISTINCT FROM r.taluk_id OR wa.district_id IS NULL)`)
	if err != nil {
		return jr, err
	}
	jr.Updated = int(ct.RowsAffected())

	fb, err := s.pool.Exec(ctx, `
		WITH nearest AS (
			SELECT wa.id,
			       (SELECT d.id FROM districts d
			          WHERE d.geom IS NOT NULL
			          ORDER BY wa.geom <-> ST_Centroid(d.geom)
			          LIMIT 1) AS district_id
			FROM water_assets wa
			WHERE wa.geom IS NOT NULL AND wa.district_id IS NULL
		)
		UPDATE water_assets wa SET
			district_id = n.district_id,
			updated_at  = now()
		FROM nearest n
		WHERE wa.id = n.id
		  AND n.district_id IS NOT NULL
		  AND wa.district_id IS DISTINCT FROM n.district_id`)
	if err == nil {
		jr.FallbackResolved = int(fb.RowsAffected())
	}

	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM water_assets WHERE active AND district_id IS NULL`).Scan(&jr.Unresolved); err != nil {
		return jr, err
	}
	return jr, nil
}

// WaterAssetPoint is a lean map marker for one active water asset, for the
// citizen map and the portal overlay layer. OpenIssues lets the map color
// assets that need attention.
type WaterAssetPoint struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	NameLocal  string  `json:"nameLocal,omitempty"`
	Type       string  `json:"type"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	OpenIssues int     `json:"openIssues"`
	// StoragePercent is current/total storage where officials have logged levels.
	StoragePercent *float64 `json:"storagePercent,omitempty"`
}

// WaterAssetPointFilter narrows the points query. Tanks number ~20k statewide,
// so the handler requires a district (or the small 'reservoir' type) before
// serving points.
type WaterAssetPointFilter struct {
	Type       string // '' | 'reservoir' | 'tank'
	DistrictID int
	Limit      int
}

// ListPoints returns active geotagged assets matching the filter.
func (s *WaterAssetStore) ListPoints(ctx context.Context, f WaterAssetPointFilter) ([]WaterAssetPoint, error) {
	var conds []string
	var args []any
	conds = append(conds, "wa.active", "wa.geom IS NOT NULL")
	if t := strings.TrimSpace(f.Type); t != "" {
		args = append(args, t)
		conds = append(conds, fmt.Sprintf("wa.asset_type = $%d", len(args)))
	}
	if f.DistrictID > 0 {
		args = append(args, f.DistrictID)
		conds = append(conds, fmt.Sprintf("wa.district_id = $%d", len(args)))
	}
	limit := f.Limit
	if limit <= 0 || limit > 5000 {
		limit = 2000
	}
	args = append(args, limit)
	query := fmt.Sprintf(`
		SELECT wa.id, wa.name, wa.name_local, wa.asset_type, ST_Y(wa.geom), ST_X(wa.geom),
		       (SELECT count(*) FROM issues i
		          WHERE i.water_asset_id = wa.id AND i.is_public
		            AND i.status NOT IN ('resolved','closed','rejected')) AS open_issues,
		       CASE WHEN wa.current_storage_mcft IS NOT NULL AND wa.capacity_mcft > 0
		            THEN wa.current_storage_mcft * 100 / wa.capacity_mcft END AS storage_percent
		FROM water_assets wa
		WHERE %s
		ORDER BY wa.area_ha DESC NULLS LAST, wa.name
		LIMIT $%d`, strings.Join(conds, " AND "), len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []WaterAssetPoint{}
	for rows.Next() {
		var p WaterAssetPoint
		if err := rows.Scan(&p.ID, &p.Name, &p.NameLocal, &p.Type, &p.Latitude, &p.Longitude, &p.OpenIssues, &p.StoragePercent); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// WaterAssetDetail is one asset with its issue track record, for the asset page.
type WaterAssetDetail struct {
	ID           int      `json:"id"`
	Name         string   `json:"name"`
	NameLocal    string   `json:"nameLocal,omitempty"`
	Type         string   `json:"type"`
	BasinName    string   `json:"basinName,omitempty"`
	Custodian    string   `json:"custodian,omitempty"`
	CapacityMcft *float64 `json:"capacityMcft,omitempty"`
	AreaHa       *float64 `json:"areaHa,omitempty"`
	DistrictID   *int     `json:"districtId,omitempty"`
	DistrictName string   `json:"districtName,omitempty"`
	TalukID      *int     `json:"talukId,omitempty"`
	TalukName    string   `json:"talukName,omitempty"`
	Latitude     *float64 `json:"latitude,omitempty"`
	Longitude    *float64 `json:"longitude,omitempty"`
	// Storage levels — total capacity is capacity_mcft; current level and its
	// freshness are entered by PWD/WRD officials.
	CurrentStorageMcft *float64   `json:"currentStorageMcft,omitempty"`
	StoragePercent     *float64   `json:"storagePercent,omitempty"`
	StorageUpdatedAt   *time.Time `json:"storageUpdatedAt,omitempty"`
	OpenIssues         int        `json:"openIssues"`
	ResolvedIssues     int        `json:"resolvedIssues"`
	// EncroachmentReports counts public water-bodies issues at this asset whose
	// citizen-declared issue type is encroachment — the signal the waterbody
	// pages exist to surface.
	EncroachmentReports int      `json:"encroachmentReports"`
	AvgRating           *float64 `json:"avgRating,omitempty"`
	// OwnerDepartmentSlug/Name is the canonical owning department (X1 interlink
	// layer, docs/nrd-hrm-departmental-portals.md §3.1) — "water-resources"
	// for every water asset today.
	OwnerDepartmentSlug string `json:"ownerDepartmentSlug"`
	OwnerDepartmentName string `json:"ownerDepartmentName"`
	// RelatedDepartments are the OTHER departments typed-linked to this asset
	// (entity_department_links), e.g. Natural Resources as the sand-mining
	// regulator on a river reach. The owner itself is excluded.
	RelatedDepartments []AssetDepartmentRelation `json:"relatedDepartments"`
}

// AssetDepartmentRelation is one typed relation from an asset to a
// non-owning department, joined to the department's display name.
type AssetDepartmentRelation struct {
	DepartmentSlug string `json:"departmentSlug"`
	DepartmentName string `json:"departmentName"`
	Relation       string `json:"relation"` // 'regulator' | 'stakeholder'
}

// AssetByID returns one active asset with issue stats, or (nil, nil) when absent.
func (s *WaterAssetStore) AssetByID(ctx context.Context, id int) (*WaterAssetDetail, error) {
	var d WaterAssetDetail
	err := s.pool.QueryRow(ctx, `
		SELECT wa.id, wa.name, wa.name_local, wa.asset_type, wa.basin_name, wa.custodian,
		       wa.capacity_mcft, wa.area_ha, wa.current_storage_mcft, wa.storage_updated_at,
		       wa.district_id, COALESCE(dt.name,''), wa.taluk_id, COALESCE(t.name,''),
		       ST_Y(wa.geom), ST_X(wa.geom),
		       (SELECT count(*) FROM issues i WHERE i.water_asset_id = wa.id AND i.is_public
		          AND i.status NOT IN ('resolved','closed','rejected')),
		       (SELECT count(*) FROM issues i WHERE i.water_asset_id = wa.id AND i.is_public
		          AND i.status IN ('resolved','closed')),
		       (SELECT count(*) FROM issues i WHERE i.water_asset_id = wa.id AND i.is_public
		          AND i.attributes->>'issueType' = 'Encroachment'),
		       (SELECT AVG(i.citizen_rating)::float8 FROM issues i
		          WHERE i.water_asset_id = wa.id AND i.citizen_rating IS NOT NULL),
		       wa.department_slug, COALESCE(owner_dep.name, '')
		FROM water_assets wa
		LEFT JOIN districts dt ON dt.id = wa.district_id
		LEFT JOIN taluks    t  ON t.id = wa.taluk_id
		LEFT JOIN departments owner_dep ON owner_dep.slug = wa.department_slug
		WHERE wa.id = $1 AND wa.active`, id).Scan(
		&d.ID, &d.Name, &d.NameLocal, &d.Type, &d.BasinName, &d.Custodian,
		&d.CapacityMcft, &d.AreaHa, &d.CurrentStorageMcft, &d.StorageUpdatedAt,
		&d.DistrictID, &d.DistrictName, &d.TalukID, &d.TalukName,
		&d.Latitude, &d.Longitude,
		&d.OpenIssues, &d.ResolvedIssues, &d.EncroachmentReports, &d.AvgRating,
		&d.OwnerDepartmentSlug, &d.OwnerDepartmentName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	related, err := s.pool.Query(ctx, `
		SELECT e.relation, e.department_slug, dep.name
		FROM entity_department_links e
		JOIN departments dep ON dep.slug = e.department_slug
		WHERE e.target_type = 'water_asset' AND e.target_id = $1 AND e.department_slug <> $2
		ORDER BY e.relation, dep.name`, id, d.OwnerDepartmentSlug)
	if err != nil {
		return nil, err
	}
	defer related.Close()
	d.RelatedDepartments = []AssetDepartmentRelation{}
	for related.Next() {
		var rel AssetDepartmentRelation
		if err := related.Scan(&rel.Relation, &rel.DepartmentSlug, &rel.DepartmentName); err != nil {
			return nil, err
		}
		d.RelatedDepartments = append(d.RelatedDepartments, rel)
	}
	if err := related.Err(); err != nil {
		return nil, err
	}
	if d.CurrentStorageMcft != nil && d.CapacityMcft != nil && *d.CapacityMcft > 0 {
		pct := *d.CurrentStorageMcft * 100 / *d.CapacityMcft
		d.StoragePercent = &pct
	}
	return &d, nil
}

// ManualWaterAssetInput is one officially-entered asset (or correction).
type ManualWaterAssetInput struct {
	Name         string
	NameLocal    string
	AssetType    string // 'reservoir' | 'tank'
	BasinName    string
	Custodian    string
	CapacityMcft *float64
	Latitude     float64
	Longitude    float64
}

func validManualAsset(in ManualWaterAssetInput) string {
	if strings.TrimSpace(in.Name) == "" {
		return "name is required"
	}
	if in.AssetType != "reservoir" && in.AssetType != "tank" {
		return "assetType must be 'reservoir' or 'tank'"
	}
	if in.Latitude < 8.0 || in.Latitude > 13.6 || in.Longitude < 76.2 || in.Longitude > 80.4 {
		return "coordinates must be within Tamil Nadu"
	}
	if in.CapacityMcft != nil && *in.CapacityMcft < 0 {
		return "capacityMcft must be non-negative"
	}
	return ""
}

// CreateManualAsset inserts an officially-entered water asset (source 'manual',
// curated so no sync ever rewrites it) and resolves its jurisdiction. Returns
// the new asset id, or a non-empty validation message.
func (s *WaterAssetStore) CreateManualAsset(ctx context.Context, in ManualWaterAssetInput) (int, string, error) {
	if msg := validManualAsset(in); msg != "" {
		return 0, msg, nil
	}
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO water_assets
			(name, name_local, asset_type, basin_name, custodian, capacity_mcft,
			 source, source_ref, geom, curated, active, updated_at, department_slug)
		VALUES ($1, $2, $3, $4, $5, $6,
		        'manual', 'manual:'||gen_random_uuid()::text,
		        ST_SetSRID(ST_MakePoint($7, $8), 4326), TRUE, TRUE, now(), $9)
		RETURNING id`,
		strings.TrimSpace(in.Name), strings.TrimSpace(in.NameLocal), in.AssetType,
		strings.TrimSpace(in.BasinName), strings.TrimSpace(in.Custodian), in.CapacityMcft,
		in.Longitude, in.Latitude, waterAssetOwnerSlug).Scan(&id)
	if err != nil {
		return 0, "", err
	}
	// Best-effort jurisdiction for the new point (self-heals at next boot anyway).
	_, _ = s.ResolveWaterAssetJurisdiction(ctx)
	return id, "", nil
}

// UpdateAsset applies an official's correction to an asset's identity fields
// and marks the row curated so TNGIS resyncs never rewrite the edits. Only
// non-nil fields change. Returns false when the asset does not exist.
func (s *WaterAssetStore) UpdateAsset(ctx context.Context, id int, name, nameLocal, assetType, basinName, custodian *string, capacityMcft *float64) (bool, error) {
	if assetType != nil && *assetType != "reservoir" && *assetType != "tank" {
		return false, fmt.Errorf("assetType must be 'reservoir' or 'tank'")
	}
	ct, err := s.pool.Exec(ctx, `
		UPDATE water_assets SET
			name          = COALESCE(NULLIF(TRIM($2), ''), name),
			name_local    = COALESCE($3, name_local),
			asset_type    = COALESCE($4, asset_type),
			basin_name    = COALESCE($5, basin_name),
			custodian     = COALESCE($6, custodian),
			capacity_mcft = COALESCE($7, capacity_mcft),
			curated       = TRUE,
			updated_at    = now()
		WHERE id = $1 AND active`,
		id, coalesceStr(name), nameLocal, assetType, basinName, custodian, capacityMcft)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() > 0, nil
}

func coalesceStr(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

// UpdateStorage records a storage-level reading for an asset: sets the live
// current level (and optionally corrects total capacity), stamps who/when, and
// appends to the readings history. Returns false when the asset does not exist.
func (s *WaterAssetStore) UpdateStorage(ctx context.Context, id int, currentMcft float64, totalMcft *float64, updatedBy string) (bool, error) {
	if currentMcft < 0 {
		return false, fmt.Errorf("currentStorageMcft must be non-negative")
	}
	if totalMcft != nil && *totalMcft <= 0 {
		return false, fmt.Errorf("totalStorageMcft must be positive")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	ct, err := tx.Exec(ctx, `
		UPDATE water_assets SET
			current_storage_mcft = $2,
			capacity_mcft        = COALESCE($3, capacity_mcft),
			storage_updated_at   = now(),
			storage_updated_by   = $4,
			updated_at           = now()
		WHERE id = $1 AND active`, id, currentMcft, totalMcft, updatedBy)
	if err != nil {
		return false, err
	}
	if ct.RowsAffected() == 0 {
		return false, nil
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO water_asset_storage_readings (asset_id, current_mcft, total_mcft, recorded_by)
		VALUES ($1, $2, COALESCE($3, (SELECT capacity_mcft FROM water_assets WHERE id = $1)), $4)`,
		id, currentMcft, totalMcft, updatedBy); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

// StorageReading is one historical level entry for an asset.
type StorageReading struct {
	CurrentMcft float64   `json:"currentMcft"`
	TotalMcft   *float64  `json:"totalMcft,omitempty"`
	RecordedAt  time.Time `json:"recordedAt"`
}

// StorageHistory returns the most recent readings for an asset, newest first.
func (s *WaterAssetStore) StorageHistory(ctx context.Context, id, limit int) ([]StorageReading, error) {
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	rows, err := s.pool.Query(ctx, `
		SELECT current_mcft, total_mcft, recorded_at
		FROM water_asset_storage_readings
		WHERE asset_id = $1
		ORDER BY recorded_at DESC
		LIMIT $2`, id, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []StorageReading{}
	for rows.Next() {
		var r StorageReading
		if err := rows.Scan(&r.CurrentMcft, &r.TotalMcft, &r.RecordedAt); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
