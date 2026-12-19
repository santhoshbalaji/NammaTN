package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// EntityDepartmentLinkStore manages entity_department_links — the polymorphic
// cross-department interlink table (docs/nrd-hrm-departmental-portals.md
// §3.1). Every natural-asset gets exactly one canonical OWNER via its own
// table's department_slug column (the issues.department_slug pattern); this
// table carries every OTHER typed relation ('regulator' | 'stakeholder'), so
// one asset can surface, correctly attributed, in more than one department's
// portal. Modelled exactly on officer_assignments (ais_officers.go).
type EntityDepartmentLinkStore struct {
	pool *pgxpool.Pool
}

func NewEntityDepartmentLinkStore(pool *pgxpool.Pool) *EntityDepartmentLinkStore {
	return &EntityDepartmentLinkStore{pool: pool}
}

// EntityDepartmentLink is one typed relation between a target entity (an
// asset today; the target_type set is open-ended for future entities such as
// mineral_asset) and a department.
type EntityDepartmentLink struct {
	ID             int       `json:"id"`
	TargetType     string    `json:"targetType"` // 'water_asset' | 'road_asset' | 'river_segment' | 'mineral_asset'
	TargetID       int64     `json:"targetId"`
	DepartmentSlug string    `json:"departmentSlug"`
	Relation       string    `json:"relation"` // 'owner' | 'regulator' | 'stakeholder'
	Source         string    `json:"source,omitempty"`
	SyncedAt       time.Time `json:"syncedAt"`
}

// EnsureSchema creates the entity_department_links table. Safe to re-run on
// every boot. Deliberately NO foreign keys and NO cascade to any asset table
// — the same rationale as issues.water_asset_id (water_assets.go): an asset
// resync, deactivation, or delete must never silently orphan a department's
// link to it.
func (s *EntityDepartmentLinkStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS entity_department_links (
			id              SERIAL PRIMARY KEY,
			target_type     TEXT NOT NULL,
			target_id       BIGINT NOT NULL,
			department_slug TEXT NOT NULL,
			relation        TEXT NOT NULL,
			source          TEXT NOT NULL DEFAULT '',
			synced_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (target_type, target_id, department_slug, relation)
		);
		CREATE INDEX IF NOT EXISTS idx_entity_department_links_department ON entity_department_links (department_slug);
		CREATE INDEX IF NOT EXISTS idx_entity_department_links_target ON entity_department_links (target_type, target_id);`)
	return err
}

// SetLink idempotently upserts one typed department relation on a target
// entity. Re-running with the same (targetType, targetID, departmentSlug,
// relation) just refreshes source/synced_at.
func (s *EntityDepartmentLinkStore) SetLink(ctx context.Context, targetType string, targetID int64, departmentSlug, relation, source string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO entity_department_links (target_type, target_id, department_slug, relation, source, synced_at)
		VALUES ($1, $2, $3, $4, $5, now())
		ON CONFLICT (target_type, target_id, department_slug, relation)
		DO UPDATE SET source = EXCLUDED.source, synced_at = now()`,
		targetType, targetID, departmentSlug, relation, source)
	return err
}

// ClearLink removes one typed relation. Not an error if it does not exist.
func (s *EntityDepartmentLinkStore) ClearLink(ctx context.Context, targetType string, targetID int64, departmentSlug, relation string) error {
	_, err := s.pool.Exec(ctx, `
		DELETE FROM entity_department_links
		WHERE target_type = $1 AND target_id = $2 AND department_slug = $3 AND relation = $4`,
		targetType, targetID, departmentSlug, relation)
	return err
}

// ListLinksFor returns every department relation recorded against one target
// entity (e.g. every department related to one specific water asset).
func (s *EntityDepartmentLinkStore) ListLinksFor(ctx context.Context, targetType string, targetID int64) ([]EntityDepartmentLink, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, target_type, target_id, department_slug, relation, source, synced_at
		FROM entity_department_links
		WHERE target_type = $1 AND target_id = $2
		ORDER BY relation, department_slug`, targetType, targetID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEntityDepartmentLinks(rows)
}

// ListLinkedAssets returns every (target_type, target_id, relation) linked to
// a department — the raw link rows. DepartmentAssets (below) is the richer,
// joined composition that backs the public GET /departments/{slug}/assets
// endpoint; this is the lean lookup for callers that only need the links.
func (s *EntityDepartmentLinkStore) ListLinkedAssets(ctx context.Context, departmentSlug string) ([]EntityDepartmentLink, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, target_type, target_id, department_slug, relation, source, synced_at
		FROM entity_department_links
		WHERE department_slug = $1
		ORDER BY target_type, target_id`, departmentSlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanEntityDepartmentLinks(rows)
}

func scanEntityDepartmentLinks(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
}) ([]EntityDepartmentLink, error) {
	out := []EntityDepartmentLink{}
	for rows.Next() {
		var l EntityDepartmentLink
		if err := rows.Scan(&l.ID, &l.TargetType, &l.TargetID, &l.DepartmentSlug, &l.Relation, &l.Source, &l.SyncedAt); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// ---- Curated seed: sand-mining regulator links (§3.1 flagship interlink) ----

// sandMiningBasins are the river basins DGM district survey reports identify
// as having material riverbed sand-mining activity — the curated, DELIBERATELY
// LIMITED starter set for the interlink (not every river basin has an active
// mining regulatory footprint, and this is not a substitute for the DSR
// annexures). Matched case-insensitively against water_assets name/basin_name,
// including the common alternate transliteration ("Kaveri"/"Cauvery",
// "Thamirabarani"/"Tamiraparani").
var sandMiningBasins = []string{
	"Cauvery", "Kaveri", "Palar", "Vaigai", "Thamirabarani", "Tamiraparani",
	"Bhavani", "Noyyal", "Amaravathi", "Ponnaiyar", "Vellar",
}

const sandMiningRegulatorSource = "curated: major sand-mining river basins"

// sandMiningLikePatterns builds the ILIKE ANY() pattern list from
// sandMiningBasins ("Cauvery" -> "%Cauvery%"). Extracted so the matching
// logic is unit-testable without a database.
func sandMiningLikePatterns() []string {
	patterns := make([]string, len(sandMiningBasins))
	for i, b := range sandMiningBasins {
		patterns[i] = "%" + b + "%"
	}
	return patterns
}

// SeedSandMiningRegulatorLinks adds a curated 'regulator' link from
// natural-resources to every active water_asset whose name or basin_name
// matches a known sand-mining river basin. Riverbed sand mining is regulated
// by the Natural Resources Department (Directorate of Geology & Mining) while
// Water Resources owns the waterbody itself — one row (the asset), two
// portals. Idempotent (ON CONFLICT DO NOTHING) and safe to re-run every boot;
// returns the number of NEW links inserted.
func (s *EntityDepartmentLinkStore) SeedSandMiningRegulatorLinks(ctx context.Context) (int, error) {
	patterns := sandMiningLikePatterns()
	ct, err := s.pool.Exec(ctx, `
		INSERT INTO entity_department_links (target_type, target_id, department_slug, relation, source)
		SELECT 'water_asset', wa.id, 'natural-resources', 'regulator', $2
		FROM water_assets wa
		WHERE wa.active AND (wa.name ILIKE ANY($1::text[]) OR wa.basin_name ILIKE ANY($1::text[]))
		ON CONFLICT (target_type, target_id, department_slug, relation) DO NOTHING`,
		patterns, sandMiningRegulatorSource)
	if err != nil {
		return 0, err
	}
	return int(ct.RowsAffected()), nil
}

// ---- Public endpoint composition: GET /departments/{slug}/assets ----

// DepartmentAsset is one asset a department either OWNS (asset.department_slug
// = slug) or is LINKED to (entity_department_links), tagged with which. This
// is the shape the public interlink endpoint returns.
type DepartmentAsset struct {
	AssetType           string `json:"assetType"` // 'water_asset' | 'road_asset' | 'river_segment'
	ID                  int64  `json:"id"`
	Name                string `json:"name"`
	District            string `json:"district,omitempty"`
	Relation            string `json:"relation"` // 'owner' | 'regulator' | 'stakeholder'
	OwnerDepartmentSlug string `json:"ownerDepartmentSlug"`
}

// DepartmentAssets returns the union of assets a department OWNS (its slug is
// the asset's canonical department_slug) and assets it is LINKED to
// (entity_department_links) — the read path for GET
// /departments/{slug}/assets. Covers water_assets, road_assets,
// river_segments and mineral_assets (N2 — the mineral-asset registry).
func (s *EntityDepartmentLinkStore) DepartmentAssets(ctx context.Context, departmentSlug string) ([]DepartmentAsset, error) {
	rows, err := s.pool.Query(ctx, `
		WITH owned AS (
			SELECT 'water_asset'::text AS asset_type, wa.id::bigint AS id, wa.name AS name,
			       COALESCE(dt.name, '') AS district, 'owner'::text AS relation, wa.department_slug AS owner_slug
			FROM water_assets wa
			LEFT JOIN districts dt ON dt.id = wa.district_id
			WHERE wa.active AND wa.department_slug = $1
			UNION ALL
			SELECT 'road_asset', ra.id::bigint, ra.name,
			       COALESCE(dt.name, ''), 'owner', ra.department_slug
			FROM road_assets ra
			LEFT JOIN districts dt ON dt.id = ra.district_id
			WHERE ra.active AND ra.department_slug = $1
			UNION ALL
			SELECT 'river_segment', rs.id::bigint, rs.name, '', 'owner', rs.department_slug
			FROM river_segments rs
			WHERE rs.department_slug = $1
			UNION ALL
			SELECT 'mineral_asset', ma.id::bigint, ma.name,
			       COALESCE(dt.name, ''), 'owner', ma.department_slug
			FROM mineral_assets ma
			LEFT JOIN districts dt ON dt.id = ma.district_id
			WHERE ma.active AND ma.department_slug = $1
		),
		linked AS (
			SELECT 'water_asset'::text AS asset_type, wa.id::bigint AS id, wa.name AS name,
			       COALESCE(dt.name, '') AS district, edl.relation AS relation, wa.department_slug AS owner_slug
			FROM entity_department_links edl
			JOIN water_assets wa ON wa.id = edl.target_id AND edl.target_type = 'water_asset'
			LEFT JOIN districts dt ON dt.id = wa.district_id
			WHERE wa.active AND edl.department_slug = $1
			UNION ALL
			SELECT 'road_asset', ra.id::bigint, ra.name,
			       COALESCE(dt.name, ''), edl.relation, ra.department_slug
			FROM entity_department_links edl
			JOIN road_assets ra ON ra.id = edl.target_id AND edl.target_type = 'road_asset'
			LEFT JOIN districts dt ON dt.id = ra.district_id
			WHERE ra.active AND edl.department_slug = $1
			UNION ALL
			SELECT 'river_segment', rs.id::bigint, rs.name, '', edl.relation, rs.department_slug
			FROM entity_department_links edl
			JOIN river_segments rs ON rs.id = edl.target_id AND edl.target_type = 'river_segment'
			WHERE edl.department_slug = $1
			UNION ALL
			SELECT 'mineral_asset', ma.id::bigint, ma.name,
			       COALESCE(dt.name, ''), edl.relation, ma.department_slug
			FROM entity_department_links edl
			JOIN mineral_assets ma ON ma.id = edl.target_id AND edl.target_type = 'mineral_asset'
			LEFT JOIN districts dt ON dt.id = ma.district_id
			WHERE ma.active AND edl.department_slug = $1
		)
		SELECT asset_type, id, name, district, relation, owner_slug FROM owned
		UNION ALL
		SELECT asset_type, id, name, district, relation, owner_slug FROM linked
		ORDER BY asset_type, name`, departmentSlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DepartmentAsset{}
	for rows.Next() {
		var a DepartmentAsset
		if err := rows.Scan(&a.AssetType, &a.ID, &a.Name, &a.District, &a.Relation, &a.OwnerDepartmentSlug); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}
