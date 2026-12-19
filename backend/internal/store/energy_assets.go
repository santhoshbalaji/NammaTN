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

// EnergyStore manages the Energy Department's operational registry — power
// substations (transmission/distribution infrastructure), generation stations
// (the state's power-source mix), and the statewide grid KPI snapshots that the
// public transparency page and the departmental portal both read. Substations
// are the citizen-facing, mappable, linkable unit a power/outage report can be
// tagged to — the energy-domain sibling of water_assets and hospitals.
//
// Everything is keyed to departments.slug = 'energy' (the canonical owner, X1
// interlink pattern in docs/nrd-hrm-departmental-portals.md §3.1).
type EnergyStore struct {
	pool *pgxpool.Pool
}

func NewEnergyStore(pool *pgxpool.Pool) *EnergyStore {
	return &EnergyStore{pool: pool}
}

// energyOwnerSlug is the canonical owning department for every energy asset —
// the Energy Department holds custody of the grid. Distinct from where
// electricity GRIEVANCES route (which is also 'energy', via the electricity
// issue category), but kept as an explicit owner column for symmetry with the
// water/road registries.
const energyOwnerSlug = "energy"

// EnsureSchema creates the power_substations, power_generation and energy_kpis
// tables plus the soft issue link. Safe to re-run on every boot. Requires
// PostGIS (spatial.EnsureSchema) and the issues/districts/taluks tables.
func (s *EnergyStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		-- Transmission & distribution substations (grid infrastructure).
		CREATE TABLE IF NOT EXISTS power_substations (
			id            SERIAL PRIMARY KEY,
			name          TEXT NOT NULL,
			name_local    TEXT NOT NULL DEFAULT '',
			voltage_kv    INTEGER, -- 400 | 230 | 110 | 33 ...
			utility       TEXT NOT NULL DEFAULT '', -- 'TANTRANSCO' | 'TNPDCL'
			capacity_mva  DOUBLE PRECISION,
			circle_name   TEXT NOT NULL DEFAULT '', -- transmission/distribution circle
			district_id   INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			taluk_id      INTEGER REFERENCES taluks (id) ON DELETE SET NULL,
			source        TEXT NOT NULL,
			source_ref    TEXT NOT NULL,
			geom          geometry(Point, 4326),
			active        BOOLEAN NOT NULL DEFAULT TRUE,
			curated       BOOLEAN NOT NULL DEFAULT FALSE,
			department_slug TEXT NOT NULL DEFAULT '`+energyOwnerSlug+`',
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (source, source_ref)
		);
		CREATE INDEX IF NOT EXISTS idx_substations_district   ON power_substations (district_id);
		CREATE INDEX IF NOT EXISTS idx_substations_voltage    ON power_substations (voltage_kv);
		CREATE INDEX IF NOT EXISTS idx_substations_geom       ON power_substations USING GIST (geom);
		CREATE INDEX IF NOT EXISTS idx_substations_department ON power_substations (department_slug);

		-- Operational attributes ingested from the TNGIS tn_substation layer
		-- (max_d_mva / no_pr_tr / number_of_in|out_feeder). Nullable — manual
		-- entries and older syncs leave them blank.
		ALTER TABLE power_substations ADD COLUMN IF NOT EXISTS max_demand_mva    DOUBLE PRECISION;
		ALTER TABLE power_substations ADD COLUMN IF NOT EXISTS transformer_count INTEGER;
		ALTER TABLE power_substations ADD COLUMN IF NOT EXISTS in_feeder_count   INTEGER;
		ALTER TABLE power_substations ADD COLUMN IF NOT EXISTS out_feeder_count  INTEGER;
		-- Incoming feeder names (the upstream sources this substation draws from),
		-- from TNGIS in_feeder / in_feeder_one / in_feeder_two.
		ALTER TABLE power_substations ADD COLUMN IF NOT EXISTS in_feeders        TEXT[];

		-- Generation stations — the state's power-source mix (thermal, hydro,
		-- wind, solar, nuclear share). Curated from public capacity statements;
		-- installed_mw is a nameplate figure, not a drift-prone live output.
		CREATE TABLE IF NOT EXISTS power_generation (
			id            SERIAL PRIMARY KEY,
			name          TEXT NOT NULL,
			name_local    TEXT NOT NULL DEFAULT '',
			fuel_type     TEXT NOT NULL, -- 'thermal'|'lignite'|'gas'|'hydro'|'wind'|'solar'|'nuclear'|'biomass'
			utility       TEXT NOT NULL DEFAULT '', -- 'TNPGCL'|'TNGECL'|'NLC'|'NTPC'|'NPCIL'|'private'
			installed_mw  DOUBLE PRECISION,
			commissioned_year INTEGER,
			district_id   INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			taluk_id      INTEGER REFERENCES taluks (id) ON DELETE SET NULL,
			source        TEXT NOT NULL,
			source_ref    TEXT NOT NULL,
			geom          geometry(Point, 4326),
			active        BOOLEAN NOT NULL DEFAULT TRUE,
			curated       BOOLEAN NOT NULL DEFAULT FALSE,
			department_slug TEXT NOT NULL DEFAULT '`+energyOwnerSlug+`',
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (source, source_ref)
		);
		CREATE INDEX IF NOT EXISTS idx_generation_fuel     ON power_generation (fuel_type);
		CREATE INDEX IF NOT EXISTS idx_generation_district ON power_generation (district_id);
		CREATE INDEX IF NOT EXISTS idx_generation_geom     ON power_generation USING GIST (geom);

		-- Statewide grid KPI snapshots, one row per as_of date. Ministry-tier
		-- officials maintain these; the latest row powers the public overview and
		-- the portal home. Never fabricated — each carries a source + note.
		CREATE TABLE IF NOT EXISTS energy_kpis (
			id                       SERIAL PRIMARY KEY,
			as_of                    DATE NOT NULL UNIQUE,
			peak_demand_met_mw       DOUBLE PRECISION,
			peak_demand_mw           DOUBLE PRECISION,
			energy_shortfall_pct     DOUBLE PRECISION,
			at_c_losses_pct          DOUBLE PRECISION,
			renewable_share_pct      DOUBLE PRECISION,
			collection_efficiency_pct DOUBLE PRECISION,
			source                   TEXT NOT NULL DEFAULT '',
			note                     TEXT NOT NULL DEFAULT '',
			updated_by               TEXT NOT NULL DEFAULT '',
			created_at               TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at               TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_energy_kpis_as_of ON energy_kpis (as_of DESC);

		-- Soft link from an issue to the substation it is about (no cascade: an
		-- asset resync must never delete citizen reports). Mirrors water_asset_id.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS substation_id BIGINT;
		CREATE INDEX IF NOT EXISTS idx_issues_substation ON issues (substation_id) WHERE substation_id IS NOT NULL;`)
	if err != nil {
		return err
	}
	return s.EnsureStatsSchema(ctx)
}

// ── Substations: TNGIS ingest ────────────────────────────────────────────────

// SubstationInput is one substation to upsert from a TNGIS sync. Geometry
// arrives as raw GeoJSON; the store derives the centroid point so the importer
// stays geometry-agnostic (a substation layer may be points or footprints).
type SubstationInput struct {
	SourceRef        string // stable feature key within Source, e.g. "substation:41"
	Name             string
	NameLocal        string
	VoltageKV        *int
	Utility          string
	CircleName       string
	CapacityMVA      *float64
	MaxDemandMVA     *float64 // max_d_mva
	TransformerCount *int     // no_pr_tr
	InFeederCount    *int     // number_of_in_feeder
	OutFeederCount   *int     // number_of_out_feeder
	InFeeders        []string // in_feeder / in_feeder_one / in_feeder_two (upstream sources)
	GeomJSON         string   // raw GeoJSON geometry (point or polygon)
	Source           string   // 'tngis' | 'manual' | 'curated'
}

// UpsertSubstations writes a batch keyed by (source, source_ref). District/taluk
// are untouched on conflict so a resync never clobbers resolved jurisdiction;
// hand-curated rows keep their edited identity across resyncs.
func (s *EnergyStore) UpsertSubstations(ctx context.Context, inputs []SubstationInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	n, err := upsertReferenceSubstations(ctx, tx, inputs)
	if err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// upsertReferenceSubstations shares the live-sync mapping with the atomic reviewed refresh.
func upsertReferenceSubstations(ctx context.Context, tx pgx.Tx, inputs []SubstationInput) (int, error) {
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
			INSERT INTO power_substations
				(name, name_local, voltage_kv, utility, circle_name, capacity_mva,
				 max_demand_mva, transformer_count, in_feeder_count, out_feeder_count, in_feeders,
				 source, source_ref, geom, active, updated_at, department_slug)
			SELECT $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11::text[], $12, $13,
			       ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON($14), 4326)), TRUE, now(), $15
			ON CONFLICT (source, source_ref) DO UPDATE SET
				name        = CASE WHEN power_substations.curated THEN power_substations.name ELSE EXCLUDED.name END,
				name_local  = CASE WHEN power_substations.curated THEN power_substations.name_local
				                   WHEN EXCLUDED.name_local <> '' THEN EXCLUDED.name_local ELSE power_substations.name_local END,
				voltage_kv  = CASE WHEN power_substations.curated THEN power_substations.voltage_kv ELSE COALESCE(EXCLUDED.voltage_kv, power_substations.voltage_kv) END,
				utility     = CASE WHEN power_substations.curated THEN power_substations.utility
				                   WHEN EXCLUDED.utility <> '' THEN EXCLUDED.utility ELSE power_substations.utility END,
				circle_name = CASE WHEN power_substations.curated THEN power_substations.circle_name
				                   WHEN EXCLUDED.circle_name <> '' THEN EXCLUDED.circle_name ELSE power_substations.circle_name END,
				capacity_mva = CASE WHEN power_substations.curated THEN power_substations.capacity_mva ELSE COALESCE(EXCLUDED.capacity_mva, power_substations.capacity_mva) END,
				-- Operational attributes always refresh from source (not identity fields).
				max_demand_mva    = COALESCE(EXCLUDED.max_demand_mva, power_substations.max_demand_mva),
				transformer_count = COALESCE(EXCLUDED.transformer_count, power_substations.transformer_count),
				in_feeder_count   = COALESCE(EXCLUDED.in_feeder_count, power_substations.in_feeder_count),
				out_feeder_count  = COALESCE(EXCLUDED.out_feeder_count, power_substations.out_feeder_count),
				in_feeders        = COALESCE(EXCLUDED.in_feeders, power_substations.in_feeders),
				geom        = EXCLUDED.geom,
				active      = TRUE,
				updated_at  = now()`,
			in.Name, in.NameLocal, in.VoltageKV, in.Utility, in.CircleName, in.CapacityMVA,
			in.MaxDemandMVA, in.TransformerCount, in.InFeederCount, in.OutFeederCount, in.InFeeders,
			src, in.SourceRef, in.GeomJSON, energyOwnerSlug); err != nil {
			return 0, fmt.Errorf("upsert substation %s: %w", in.SourceRef, err)
		}
		n++
	}
	return n, nil
}

// DBNow returns the database clock (sync freshness cutoffs must use the same
// clock that stamps updated_at).
func (s *EnergyStore) DBNow(ctx context.Context) (time.Time, error) {
	var t time.Time
	err := s.pool.QueryRow(ctx, `SELECT now()`).Scan(&t)
	return t, err
}

// MarkMissingSubstationsInactive flags substations of a source not touched by
// the sync that started at syncStart — they vanished upstream. Rows are kept
// (issue links survive) but drop off maps and lists.
func (s *EnergyStore) MarkMissingSubstationsInactive(ctx context.Context, source string, syncStart time.Time) (int, error) {
	ct, err := s.pool.Exec(ctx, `
		UPDATE power_substations SET active = FALSE, updated_at = now()
		WHERE source = $1 AND active AND updated_at < $2`, source, syncStart)
	if err != nil {
		return 0, err
	}
	return int(ct.RowsAffected()), nil
}

// SubstationsSeeded reports whether any substations exist yet.
func (s *EnergyStore) SubstationsSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM power_substations`).Scan(&n)
	return n > 0, err
}

// ResolveSubstationJurisdiction backfills district/taluk from coordinates using
// the TNGIS boundary geometry — exact point-in-polygon via taluks first, nearest
// district centroid as the fallback. Re-runnable and self-healing.
func (s *EnergyStore) ResolveSubstationJurisdiction(ctx context.Context) (JurisdictionResult, error) {
	var jr JurisdictionResult
	ct, err := s.pool.Exec(ctx, `
		WITH resolved AS (
			SELECT ps.id,
			       (SELECT t.id FROM taluks t
			          WHERE t.geom IS NOT NULL AND ST_Contains(t.geom, ps.geom)
			          ORDER BY t.id LIMIT 1) AS taluk_id
			FROM power_substations ps
			WHERE ps.geom IS NOT NULL
		)
		UPDATE power_substations ps SET
			taluk_id    = COALESCE(r.taluk_id, ps.taluk_id),
			district_id = COALESCE((SELECT district_id FROM taluks WHERE id = r.taluk_id), ps.district_id),
			updated_at  = now()
		FROM resolved r
		WHERE ps.id = r.id
		  AND r.taluk_id IS NOT NULL
		  AND (ps.taluk_id IS DISTINCT FROM r.taluk_id OR ps.district_id IS NULL)`)
	if err != nil {
		return jr, err
	}
	jr.Updated = int(ct.RowsAffected())

	fb, err := s.pool.Exec(ctx, `
		WITH nearest AS (
			SELECT ps.id,
			       (SELECT d.id FROM districts d
			          WHERE d.geom IS NOT NULL
			          ORDER BY ps.geom <-> ST_Centroid(d.geom)
			          LIMIT 1) AS district_id
			FROM power_substations ps
			WHERE ps.geom IS NOT NULL AND ps.district_id IS NULL
		)
		UPDATE power_substations ps SET
			district_id = n.district_id,
			updated_at  = now()
		FROM nearest n
		WHERE ps.id = n.id
		  AND n.district_id IS NOT NULL
		  AND ps.district_id IS DISTINCT FROM n.district_id`)
	if err == nil {
		jr.FallbackResolved = int(fb.RowsAffected())
	}

	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM power_substations WHERE active AND district_id IS NULL`).Scan(&jr.Unresolved); err != nil {
		return jr, err
	}
	return jr, nil
}

// ── Substations: reads ───────────────────────────────────────────────────────

// SubstationPoint is one active substation for the map + the register table:
// a lean marker (id/name/voltage/location) enriched with the operational
// attributes the Substations subpage shows.
type SubstationPoint struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	NameLocal        string   `json:"nameLocal,omitempty"`
	VoltageKV        *int     `json:"voltageKv,omitempty"`
	Utility          string   `json:"utility,omitempty"`
	CircleName       string   `json:"circleName,omitempty"`
	CapacityMVA      *float64 `json:"capacityMva,omitempty"`
	MaxDemandMVA     *float64 `json:"maxDemandMva,omitempty"`
	TransformerCount *int     `json:"transformerCount,omitempty"`
	InFeederCount    *int     `json:"inFeederCount,omitempty"`
	OutFeederCount   *int     `json:"outFeederCount,omitempty"`
	DistrictName     string   `json:"districtName,omitempty"`
	Latitude         float64  `json:"latitude"`
	Longitude        float64  `json:"longitude"`
	OpenIssues       int      `json:"openIssues"`
}

// SubstationFilter narrows the substation query.
type SubstationFilter struct {
	DistrictID int
	MinVoltage int // 0 = any
	Limit      int
}

// ListSubstationPoints returns active geotagged substations matching the filter.
func (s *EnergyStore) ListSubstationPoints(ctx context.Context, f SubstationFilter) ([]SubstationPoint, error) {
	var conds []string
	var args []any
	conds = append(conds, "ps.active", "ps.geom IS NOT NULL")
	if f.DistrictID > 0 {
		args = append(args, f.DistrictID)
		conds = append(conds, fmt.Sprintf("ps.district_id = $%d", len(args)))
	}
	if f.MinVoltage > 0 {
		args = append(args, f.MinVoltage)
		conds = append(conds, fmt.Sprintf("ps.voltage_kv >= $%d", len(args)))
	}
	limit := f.Limit
	if limit <= 0 || limit > 5000 {
		limit = 2000
	}
	args = append(args, limit)
	query := fmt.Sprintf(`
		SELECT ps.id, ps.name, ps.name_local, ps.voltage_kv, ps.utility,
		       ps.circle_name, ps.capacity_mva, ps.max_demand_mva, ps.transformer_count,
		       ps.in_feeder_count, ps.out_feeder_count, COALESCE(dt.name, ''),
		       ST_Y(ps.geom), ST_X(ps.geom),
		       (SELECT count(*) FROM issues i
		          WHERE i.substation_id = ps.id AND i.is_public
		            AND i.status NOT IN ('resolved','closed','rejected')) AS open_issues
		FROM power_substations ps
		LEFT JOIN districts dt ON dt.id = ps.district_id
		WHERE %s
		ORDER BY ps.voltage_kv DESC NULLS LAST, ps.capacity_mva DESC NULLS LAST, ps.name
		LIMIT $%d`, strings.Join(conds, " AND "), len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SubstationPoint{}
	for rows.Next() {
		var p SubstationPoint
		if err := rows.Scan(&p.ID, &p.Name, &p.NameLocal, &p.VoltageKV, &p.Utility,
			&p.CircleName, &p.CapacityMVA, &p.MaxDemandMVA, &p.TransformerCount,
			&p.InFeederCount, &p.OutFeederCount, &p.DistrictName,
			&p.Latitude, &p.Longitude, &p.OpenIssues); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// SubstationDetail is one substation with its issue track record.
type SubstationDetail struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	NameLocal        string   `json:"nameLocal,omitempty"`
	VoltageKV        *int     `json:"voltageKv,omitempty"`
	Utility          string   `json:"utility,omitempty"`
	CircleName       string   `json:"circleName,omitempty"`
	CapacityMVA      *float64 `json:"capacityMva,omitempty"`
	MaxDemandMVA     *float64 `json:"maxDemandMva,omitempty"`
	TransformerCount *int     `json:"transformerCount,omitempty"`
	InFeederCount    *int     `json:"inFeederCount,omitempty"`
	OutFeederCount   *int     `json:"outFeederCount,omitempty"`
	InFeeders        []string `json:"inFeeders,omitempty"`
	DistrictID       *int     `json:"districtId,omitempty"`
	DistrictName     string   `json:"districtName,omitempty"`
	TalukID          *int     `json:"talukId,omitempty"`
	TalukName        string   `json:"talukName,omitempty"`
	Latitude         *float64 `json:"latitude,omitempty"`
	Longitude        *float64 `json:"longitude,omitempty"`
	OpenIssues       int      `json:"openIssues"`
	ResolvedIssues   int      `json:"resolvedIssues"`
	// OwnerDepartmentSlug/Name — canonical owning department (X1 interlink).
	OwnerDepartmentSlug string `json:"ownerDepartmentSlug"`
	OwnerDepartmentName string `json:"ownerDepartmentName"`
}

// SubstationByID returns one active substation with issue stats, or (nil, nil).
func (s *EnergyStore) SubstationByID(ctx context.Context, id int) (*SubstationDetail, error) {
	var d SubstationDetail
	err := s.pool.QueryRow(ctx, `
		SELECT ps.id, ps.name, ps.name_local, ps.voltage_kv, ps.utility, ps.circle_name,
		       ps.capacity_mva, ps.max_demand_mva, ps.transformer_count, ps.in_feeder_count, ps.out_feeder_count,
		       COALESCE(ps.in_feeders, '{}'),
		       ps.district_id, COALESCE(dt.name,''), ps.taluk_id, COALESCE(t.name,''),
		       ST_Y(ps.geom), ST_X(ps.geom),
		       (SELECT count(*) FROM issues i WHERE i.substation_id = ps.id AND i.is_public
		          AND i.status NOT IN ('resolved','closed','rejected')),
		       (SELECT count(*) FROM issues i WHERE i.substation_id = ps.id AND i.is_public
		          AND i.status IN ('resolved','closed')),
		       ps.department_slug, COALESCE(owner_dep.name, '')
		FROM power_substations ps
		LEFT JOIN districts dt ON dt.id = ps.district_id
		LEFT JOIN taluks    t  ON t.id = ps.taluk_id
		LEFT JOIN departments owner_dep ON owner_dep.slug = ps.department_slug
		WHERE ps.id = $1 AND ps.active`, id).Scan(
		&d.ID, &d.Name, &d.NameLocal, &d.VoltageKV, &d.Utility, &d.CircleName,
		&d.CapacityMVA, &d.MaxDemandMVA, &d.TransformerCount, &d.InFeederCount, &d.OutFeederCount,
		&d.InFeeders,
		&d.DistrictID, &d.DistrictName, &d.TalukID, &d.TalukName,
		&d.Latitude, &d.Longitude, &d.OpenIssues, &d.ResolvedIssues,
		&d.OwnerDepartmentSlug, &d.OwnerDepartmentName)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &d, nil
}

// ── Substations: official write ──────────────────────────────────────────────

// ManualSubstationInput is one officially-entered substation (or correction).
type ManualSubstationInput struct {
	Name        string
	NameLocal   string
	VoltageKV   *int
	Utility     string
	CircleName  string
	CapacityMVA *float64
	Latitude    float64
	Longitude   float64
}

func validManualSubstation(in ManualSubstationInput) string {
	if strings.TrimSpace(in.Name) == "" {
		return "name is required"
	}
	if in.Latitude < 8.0 || in.Latitude > 13.6 || in.Longitude < 76.2 || in.Longitude > 80.4 {
		return "coordinates must be within Tamil Nadu"
	}
	if in.VoltageKV != nil && *in.VoltageKV <= 0 {
		return "voltageKv must be positive"
	}
	if in.CapacityMVA != nil && *in.CapacityMVA < 0 {
		return "capacityMva must be non-negative"
	}
	return ""
}

// CreateManualSubstation inserts an officially-entered substation (source
// 'manual', curated) and resolves its jurisdiction. Returns the new id or a
// non-empty validation message.
func (s *EnergyStore) CreateManualSubstation(ctx context.Context, in ManualSubstationInput) (int, string, error) {
	if msg := validManualSubstation(in); msg != "" {
		return 0, msg, nil
	}
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO power_substations
			(name, name_local, voltage_kv, utility, circle_name, capacity_mva,
			 source, source_ref, geom, curated, active, updated_at, department_slug)
		VALUES ($1, $2, $3, $4, $5, $6,
		        'manual', 'manual:'||gen_random_uuid()::text,
		        ST_SetSRID(ST_MakePoint($7, $8), 4326), TRUE, TRUE, now(), $9)
		RETURNING id`,
		strings.TrimSpace(in.Name), strings.TrimSpace(in.NameLocal), in.VoltageKV,
		strings.TrimSpace(in.Utility), strings.TrimSpace(in.CircleName), in.CapacityMVA,
		in.Longitude, in.Latitude, energyOwnerSlug).Scan(&id)
	if err != nil {
		return 0, "", err
	}
	_, _ = s.ResolveSubstationJurisdiction(ctx)
	return id, "", nil
}

// UpdateSubstation applies an official's correction and marks the row curated so
// TNGIS resyncs never rewrite the edits. Only non-nil fields change. Returns
// false when the substation does not exist.
func (s *EnergyStore) UpdateSubstation(ctx context.Context, id int, name, nameLocal, utility, circleName *string, voltageKV *int, capacityMVA *float64) (bool, error) {
	ct, err := s.pool.Exec(ctx, `
		UPDATE power_substations SET
			name         = COALESCE(NULLIF(TRIM($2), ''), name),
			name_local   = COALESCE($3, name_local),
			utility      = COALESCE($4, utility),
			circle_name  = COALESCE($5, circle_name),
			voltage_kv   = COALESCE($6, voltage_kv),
			capacity_mva = COALESCE($7, capacity_mva),
			curated      = TRUE,
			updated_at   = now()
		WHERE id = $1 AND active`,
		id, coalesceStr(name), nameLocal, utility, circleName, voltageKV, capacityMVA)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() > 0, nil
}

// ── Generation: seed, ingest, reads ──────────────────────────────────────────

// GenerationInput is one generation station to upsert (TNGIS or curated seed).
type GenerationInput struct {
	SourceRef        string
	Name             string
	NameLocal        string
	FuelType         string
	Utility          string
	InstalledMW      *float64
	CommissionedYear *int
	Latitude         float64
	Longitude        float64
	Source           string // 'curated' | 'tngis'
}

// UpsertGeneration writes a batch keyed by (source, source_ref). Curated rows
// are marked curated so a resync never rewrites them.
func (s *EnergyStore) UpsertGeneration(ctx context.Context, inputs []GenerationInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	n := 0
	for _, in := range inputs {
		if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.SourceRef) == "" || strings.TrimSpace(in.FuelType) == "" {
			continue
		}
		src := in.Source
		if src == "" {
			src = "curated"
		}
		curated := src == "curated"
		if _, err := tx.Exec(ctx, `
			INSERT INTO power_generation
				(name, name_local, fuel_type, utility, installed_mw, commissioned_year,
				 source, source_ref, geom, curated, active, updated_at, department_slug)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
			        ST_SetSRID(ST_MakePoint($9, $10), 4326), $11, TRUE, now(), $12)
			ON CONFLICT (source, source_ref) DO UPDATE SET
				name             = EXCLUDED.name,
				name_local       = CASE WHEN EXCLUDED.name_local <> '' THEN EXCLUDED.name_local ELSE power_generation.name_local END,
				fuel_type        = EXCLUDED.fuel_type,
				utility          = EXCLUDED.utility,
				installed_mw     = COALESCE(EXCLUDED.installed_mw, power_generation.installed_mw),
				commissioned_year = COALESCE(EXCLUDED.commissioned_year, power_generation.commissioned_year),
				geom             = EXCLUDED.geom,
				active           = TRUE,
				updated_at       = now()`,
			strings.TrimSpace(in.Name), strings.TrimSpace(in.NameLocal), in.FuelType, in.Utility,
			in.InstalledMW, in.CommissionedYear, src, in.SourceRef, in.Longitude, in.Latitude,
			curated, energyOwnerSlug); err != nil {
			return 0, fmt.Errorf("upsert generation %s: %w", in.SourceRef, err)
		}
		n++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// GenerationSeeded reports whether any generation stations exist yet.
func (s *EnergyStore) GenerationSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM power_generation`).Scan(&n)
	return n > 0, err
}

// SeedGenerationStations inserts a curated set of Tamil Nadu's major power
// stations when the table is empty. Figures are nameplate installed capacity
// from public capacity statements (resync-proof, source 'curated'); no
// drift-prone live-output numbers are stored. Jurisdiction is resolved after.
func (s *EnergyStore) SeedGenerationStations(ctx context.Context) (int, error) {
	seeded, err := s.GenerationSeeded(ctx)
	if err != nil {
		return 0, err
	}
	if seeded {
		return 0, nil
	}
	n, err := s.UpsertGeneration(ctx, curatedGenerationStations)
	if err != nil {
		return 0, err
	}
	_, _ = s.ResolveGenerationJurisdiction(ctx)
	return n, nil
}

// ImportCEAGeneration ingests the CEA-derived station list (source 'cea') and
// makes it the authoritative register: it upserts every CEA row, then retires
// (active=false) all curated seed rows so the two sources never both show — the
// CEA set is a superset that includes the curated flagships. Officials' manual
// stations (source 'manual') are never touched. Jurisdiction is resolved after.
// Returns (imported, retiredCurated).
func (s *EnergyStore) ImportCEAGeneration(ctx context.Context, inputs []GenerationInput) (int, int, error) {
	n, err := s.UpsertGeneration(ctx, inputs)
	if err != nil {
		return 0, 0, err
	}
	var retired int
	if n > 0 {
		ct, err := s.pool.Exec(ctx, `
			UPDATE power_generation SET active = FALSE, updated_at = now()
			WHERE source = 'curated' AND active`)
		if err != nil {
			return n, 0, err
		}
		retired = int(ct.RowsAffected())
	}
	_, _ = s.ResolveGenerationJurisdiction(ctx)
	return n, retired, nil
}

// ResolveGenerationJurisdiction backfills district/taluk for generation points.
func (s *EnergyStore) ResolveGenerationJurisdiction(ctx context.Context) (JurisdictionResult, error) {
	var jr JurisdictionResult
	ct, err := s.pool.Exec(ctx, `
		WITH resolved AS (
			SELECT pg.id,
			       (SELECT t.id FROM taluks t
			          WHERE t.geom IS NOT NULL AND ST_Contains(t.geom, pg.geom)
			          ORDER BY t.id LIMIT 1) AS taluk_id
			FROM power_generation pg
			WHERE pg.geom IS NOT NULL
		)
		UPDATE power_generation pg SET
			taluk_id    = COALESCE(r.taluk_id, pg.taluk_id),
			district_id = COALESCE((SELECT district_id FROM taluks WHERE id = r.taluk_id), pg.district_id),
			updated_at  = now()
		FROM resolved r
		WHERE pg.id = r.id AND r.taluk_id IS NOT NULL
		  AND (pg.taluk_id IS DISTINCT FROM r.taluk_id OR pg.district_id IS NULL)`)
	if err != nil {
		return jr, err
	}
	jr.Updated = int(ct.RowsAffected())

	fb, err := s.pool.Exec(ctx, `
		WITH nearest AS (
			SELECT pg.id,
			       (SELECT d.id FROM districts d
			          WHERE d.geom IS NOT NULL
			          ORDER BY pg.geom <-> ST_Centroid(d.geom) LIMIT 1) AS district_id
			FROM power_generation pg
			WHERE pg.geom IS NOT NULL AND pg.district_id IS NULL
		)
		UPDATE power_generation pg SET district_id = n.district_id, updated_at = now()
		FROM nearest n
		WHERE pg.id = n.id AND n.district_id IS NOT NULL
		  AND pg.district_id IS DISTINCT FROM n.district_id`)
	if err == nil {
		jr.FallbackResolved = int(fb.RowsAffected())
	}
	return jr, nil
}

// GenerationStation is one generation station for the public list and map.
type GenerationStation struct {
	ID               int      `json:"id"`
	Name             string   `json:"name"`
	NameLocal        string   `json:"nameLocal,omitempty"`
	FuelType         string   `json:"fuelType"`
	Utility          string   `json:"utility,omitempty"`
	InstalledMW      *float64 `json:"installedMw,omitempty"`
	CommissionedYear *int     `json:"commissionedYear,omitempty"`
	DistrictName     string   `json:"districtName,omitempty"`
	Latitude         *float64 `json:"latitude,omitempty"`
	Longitude        *float64 `json:"longitude,omitempty"`
}

// ListGeneration returns all active generation stations, largest first.
func (s *EnergyStore) ListGeneration(ctx context.Context) ([]GenerationStation, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT pg.id, pg.name, pg.name_local, pg.fuel_type, pg.utility, pg.installed_mw,
		       pg.commissioned_year, COALESCE(dt.name,''), ST_Y(pg.geom), ST_X(pg.geom)
		FROM power_generation pg
		LEFT JOIN districts dt ON dt.id = pg.district_id
		WHERE pg.active
		ORDER BY pg.installed_mw DESC NULLS LAST, pg.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []GenerationStation{}
	for rows.Next() {
		var g GenerationStation
		if err := rows.Scan(&g.ID, &g.Name, &g.NameLocal, &g.FuelType, &g.Utility,
			&g.InstalledMW, &g.CommissionedYear, &g.DistrictName, &g.Latitude, &g.Longitude); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

// GenerationByID returns one active generation station, or (nil, nil) when absent.
func (s *EnergyStore) GenerationByID(ctx context.Context, id int) (*GenerationStation, error) {
	var g GenerationStation
	err := s.pool.QueryRow(ctx, `
		SELECT pg.id, pg.name, pg.name_local, pg.fuel_type, pg.utility, pg.installed_mw,
		       pg.commissioned_year, COALESCE(dt.name,''), ST_Y(pg.geom), ST_X(pg.geom)
		FROM power_generation pg
		LEFT JOIN districts dt ON dt.id = pg.district_id
		WHERE pg.id = $1 AND pg.active`, id).Scan(
		&g.ID, &g.Name, &g.NameLocal, &g.FuelType, &g.Utility,
		&g.InstalledMW, &g.CommissionedYear, &g.DistrictName, &g.Latitude, &g.Longitude)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &g, nil
}

// ── Generation: official write ───────────────────────────────────────────────

// GenerationFuelTypes is the accepted set for a generation station's fuel_type.
// 'biomass' covers bagasse cogeneration / waste-to-energy (as the CEA station
// list classifies them).
var GenerationFuelTypes = map[string]bool{
	"thermal": true, "lignite": true, "gas": true, "hydro": true,
	"wind": true, "solar": true, "nuclear": true, "biomass": true,
}

// ManualGenerationInput is one officially-entered generation station (or edit).
type ManualGenerationInput struct {
	Name             string
	NameLocal        string
	FuelType         string
	Utility          string
	InstalledMW      *float64
	CommissionedYear *int
	Latitude         float64
	Longitude        float64
}

func validManualGeneration(in ManualGenerationInput) string {
	if strings.TrimSpace(in.Name) == "" {
		return "name is required"
	}
	if !GenerationFuelTypes[in.FuelType] {
		return "fuelType must be one of thermal, lignite, gas, hydro, wind, solar, nuclear, biomass"
	}
	if in.Latitude < 8.0 || in.Latitude > 13.6 || in.Longitude < 76.2 || in.Longitude > 80.4 {
		return "coordinates must be within Tamil Nadu"
	}
	if in.InstalledMW != nil && *in.InstalledMW < 0 {
		return "installedMw must be non-negative"
	}
	if in.CommissionedYear != nil && (*in.CommissionedYear < 1900 || *in.CommissionedYear > 2100) {
		return "commissionedYear is out of range"
	}
	return ""
}

// CreateManualGeneration inserts an officially-entered generation station
// (source 'manual', curated so no resync rewrites it) and resolves its
// jurisdiction. Returns the new id or a non-empty validation message.
func (s *EnergyStore) CreateManualGeneration(ctx context.Context, in ManualGenerationInput) (int, string, error) {
	if msg := validManualGeneration(in); msg != "" {
		return 0, msg, nil
	}
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO power_generation
			(name, name_local, fuel_type, utility, installed_mw, commissioned_year,
			 source, source_ref, geom, curated, active, updated_at, department_slug)
		VALUES ($1, $2, $3, $4, $5, $6,
		        'manual', 'manual:'||gen_random_uuid()::text,
		        ST_SetSRID(ST_MakePoint($7, $8), 4326), TRUE, TRUE, now(), $9)
		RETURNING id`,
		strings.TrimSpace(in.Name), strings.TrimSpace(in.NameLocal), in.FuelType,
		strings.TrimSpace(in.Utility), in.InstalledMW, in.CommissionedYear,
		in.Longitude, in.Latitude, energyOwnerSlug).Scan(&id)
	if err != nil {
		return 0, "", err
	}
	_, _ = s.ResolveGenerationJurisdiction(ctx)
	return id, "", nil
}

// UpdateGeneration applies an official's edit to a generation station and marks
// the row curated. Only non-nil fields change. Returns false when the station
// does not exist; validates fuelType when provided.
func (s *EnergyStore) UpdateGeneration(ctx context.Context, id int, name, nameLocal, fuelType, utility *string, installedMW *float64, commissionedYear *int) (bool, error) {
	if fuelType != nil && !GenerationFuelTypes[*fuelType] {
		return false, fmt.Errorf("fuelType must be one of thermal, lignite, gas, hydro, wind, solar, nuclear")
	}
	if installedMW != nil && *installedMW < 0 {
		return false, fmt.Errorf("installedMw must be non-negative")
	}
	ct, err := s.pool.Exec(ctx, `
		UPDATE power_generation SET
			name              = COALESCE(NULLIF(TRIM($2), ''), name),
			name_local        = COALESCE($3, name_local),
			fuel_type         = COALESCE($4, fuel_type),
			utility           = COALESCE($5, utility),
			installed_mw      = COALESCE($6, installed_mw),
			commissioned_year = COALESCE($7, commissioned_year),
			curated           = TRUE,
			updated_at        = now()
		WHERE id = $1 AND active`,
		id, coalesceStr(name), nameLocal, fuelType, utility, installedMW, commissionedYear)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() > 0, nil
}

// DeactivateGeneration soft-removes a generation station (decommissioned or
// entered in error). The row is kept for history; it drops off the list, map and
// mix. Returns false when the station does not exist / was already inactive.
func (s *EnergyStore) DeactivateGeneration(ctx context.Context, id int) (bool, error) {
	ct, err := s.pool.Exec(ctx, `
		UPDATE power_generation SET active = FALSE, updated_at = now()
		WHERE id = $1 AND active`, id)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() > 0, nil
}

// GenerationMixSlice is installed capacity aggregated by fuel type.
type GenerationMixSlice struct {
	FuelType    string  `json:"fuelType"`
	InstalledMW float64 `json:"installedMw"`
	Stations    int     `json:"stations"`
}

// GenerationMix returns installed capacity grouped by fuel type — the public
// "where TN's power comes from" chart.
func (s *EnergyStore) GenerationMix(ctx context.Context) ([]GenerationMixSlice, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT fuel_type, COALESCE(SUM(installed_mw), 0), count(*)
		FROM power_generation
		WHERE active
		GROUP BY fuel_type
		ORDER BY SUM(installed_mw) DESC NULLS LAST`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []GenerationMixSlice{}
	for rows.Next() {
		var m GenerationMixSlice
		if err := rows.Scan(&m.FuelType, &m.InstalledMW, &m.Stations); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ── KPIs ─────────────────────────────────────────────────────────────────────

// EnergyKPIs is one statewide grid KPI snapshot.
type EnergyKPIs struct {
	AsOf                    time.Time `json:"asOf"`
	PeakDemandMetMW         *float64  `json:"peakDemandMetMw,omitempty"`
	PeakDemandMW            *float64  `json:"peakDemandMw,omitempty"`
	EnergyShortfallPct      *float64  `json:"energyShortfallPct,omitempty"`
	ATCLossesPct            *float64  `json:"atcLossesPct,omitempty"`
	RenewableSharePct       *float64  `json:"renewableSharePct,omitempty"`
	CollectionEfficiencyPct *float64  `json:"collectionEfficiencyPct,omitempty"`
	Source                  string    `json:"source,omitempty"`
	Note                    string    `json:"note,omitempty"`
}

func (s *EnergyStore) scanKPIs(row pgx.Row) (*EnergyKPIs, error) {
	var k EnergyKPIs
	err := row.Scan(&k.AsOf, &k.PeakDemandMetMW, &k.PeakDemandMW, &k.EnergyShortfallPct,
		&k.ATCLossesPct, &k.RenewableSharePct, &k.CollectionEfficiencyPct, &k.Source, &k.Note)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	return &k, nil
}

const kpiSelectCols = `as_of, peak_demand_met_mw, peak_demand_mw, energy_shortfall_pct,
	at_c_losses_pct, renewable_share_pct, collection_efficiency_pct, source, note`

// LatestKPIs returns the most recent KPI snapshot, or (nil, nil) when none exist.
func (s *EnergyStore) LatestKPIs(ctx context.Context) (*EnergyKPIs, error) {
	return s.scanKPIs(s.pool.QueryRow(ctx,
		`SELECT `+kpiSelectCols+` FROM energy_kpis ORDER BY as_of DESC LIMIT 1`))
}

// KPIHistory returns recent snapshots, newest first, for the trend chart.
func (s *EnergyStore) KPIHistory(ctx context.Context, limit int) ([]EnergyKPIs, error) {
	if limit <= 0 || limit > 120 {
		limit = 24
	}
	rows, err := s.pool.Query(ctx,
		`SELECT `+kpiSelectCols+` FROM energy_kpis ORDER BY as_of DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []EnergyKPIs{}
	for rows.Next() {
		var k EnergyKPIs
		if err := rows.Scan(&k.AsOf, &k.PeakDemandMetMW, &k.PeakDemandMW, &k.EnergyShortfallPct,
			&k.ATCLossesPct, &k.RenewableSharePct, &k.CollectionEfficiencyPct, &k.Source, &k.Note); err != nil {
			return nil, err
		}
		out = append(out, k)
	}
	return out, rows.Err()
}

// UpsertKPIs writes (or updates in place, keyed by as_of) one KPI snapshot.
func (s *EnergyStore) UpsertKPIs(ctx context.Context, k EnergyKPIs, updatedBy string) error {
	if k.AsOf.IsZero() {
		return fmt.Errorf("asOf date is required")
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO energy_kpis
			(as_of, peak_demand_met_mw, peak_demand_mw, energy_shortfall_pct,
			 at_c_losses_pct, renewable_share_pct, collection_efficiency_pct, source, note, updated_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)
		ON CONFLICT (as_of) DO UPDATE SET
			peak_demand_met_mw        = EXCLUDED.peak_demand_met_mw,
			peak_demand_mw            = EXCLUDED.peak_demand_mw,
			energy_shortfall_pct      = EXCLUDED.energy_shortfall_pct,
			at_c_losses_pct           = EXCLUDED.at_c_losses_pct,
			renewable_share_pct       = EXCLUDED.renewable_share_pct,
			collection_efficiency_pct = EXCLUDED.collection_efficiency_pct,
			source                    = EXCLUDED.source,
			note                      = EXCLUDED.note,
			updated_by                = EXCLUDED.updated_by,
			updated_at                = now()`,
		k.AsOf, k.PeakDemandMetMW, k.PeakDemandMW, k.EnergyShortfallPct,
		k.ATCLossesPct, k.RenewableSharePct, k.CollectionEfficiencyPct, k.Source, k.Note, updatedBy)
	return err
}

// ── Overview aggregate (public) ──────────────────────────────────────────────

// EnergyOverview is the headline aggregate for the public /energy page and the
// portal home: latest KPIs, generation totals by fuel, and asset/complaint counts.
type EnergyOverview struct {
	KPIs             *EnergyKPIs          `json:"kpis,omitempty"`
	GenerationMix    []GenerationMixSlice `json:"generationMix"`
	TotalInstalledMW float64              `json:"totalInstalledMw"`
	Substations      int                  `json:"substations"`
	GenerationSites  int                  `json:"generationSites"`
	OpenComplaints   int                  `json:"openComplaints"`
	Grid             GridSummary          `json:"grid"`
}

// GridSummary is the substation-network roll-up shown on the public "grid at a
// glance" strip: total installed substation capacity, the transmission vs
// distribution split (≥220 kV = transmission), and the average peak-load
// utilisation across substations that report both a peak demand and a capacity.
type GridSummary struct {
	SubstationCapacityMVA   float64  `json:"substationCapacityMva"`
	TransmissionCount       int      `json:"transmissionCount"`
	DistributionCount       int      `json:"distributionCount"`
	TransmissionCapacityMVA float64  `json:"transmissionCapacityMva"`
	DistributionCapacityMVA float64  `json:"distributionCapacityMva"`
	AvgLoadPct              *float64 `json:"avgLoadPct,omitempty"`
	LoadedSubstations       int      `json:"loadedSubstations"`
}

// Overview assembles the public headline aggregate in one round of queries.
func (s *EnergyStore) Overview(ctx context.Context) (*EnergyOverview, error) {
	o := &EnergyOverview{}
	kpis, err := s.LatestKPIs(ctx)
	if err != nil {
		return nil, err
	}
	o.KPIs = kpis
	mix, err := s.GenerationMix(ctx)
	if err != nil {
		return nil, err
	}
	o.GenerationMix = mix
	for _, m := range mix {
		o.TotalInstalledMW += m.InstalledMW
	}
	if err := s.pool.QueryRow(ctx, `SELECT
		(SELECT count(*) FROM power_substations WHERE active),
		(SELECT count(*) FROM power_generation WHERE active),
		(SELECT count(*) FROM issues i
		   JOIN issue_categories c ON c.id = i.category_id
		   WHERE c.slug IN ('electricity','streetlights') AND i.is_public
		     AND i.status NOT IN ('resolved','closed','rejected'))`).Scan(
		&o.Substations, &o.GenerationSites, &o.OpenComplaints); err != nil {
		return nil, err
	}

	// Substation-network summary (capacity, transmission/distribution split,
	// average peak-load utilisation). avg_load is NULL when no substation reports
	// both a peak demand and a capacity, so it is scanned into a *float64.
	var avgLoadFrac *float64
	if err := s.pool.QueryRow(ctx, `SELECT
		COALESCE(SUM(capacity_mva), 0),
		count(*) FILTER (WHERE voltage_kv >= 220),
		count(*) FILTER (WHERE voltage_kv IS NULL OR voltage_kv < 220),
		COALESCE(SUM(capacity_mva) FILTER (WHERE voltage_kv >= 220), 0),
		COALESCE(SUM(capacity_mva) FILTER (WHERE voltage_kv IS NULL OR voltage_kv < 220), 0),
		-- The TNGIS max_d_mva field is dirty for a minority of rows (impossible
		-- values, e.g. 41,611 MVA on a 16 MVA substation), so the load average and
		-- ranking guard against ratios above 1.5× capacity (implausible for a real
		-- transformer). ~97% of rows pass; the guard just drops the bad data.
		AVG(max_demand_mva / NULLIF(capacity_mva, 0))
		  FILTER (WHERE max_demand_mva IS NOT NULL AND capacity_mva > 0 AND max_demand_mva <= capacity_mva * 1.5),
		count(*) FILTER (WHERE max_demand_mva IS NOT NULL AND capacity_mva > 0 AND max_demand_mva <= capacity_mva * 1.5)
		FROM power_substations WHERE active`).Scan(
		&o.Grid.SubstationCapacityMVA, &o.Grid.TransmissionCount, &o.Grid.DistributionCount,
		&o.Grid.TransmissionCapacityMVA, &o.Grid.DistributionCapacityMVA,
		&avgLoadFrac, &o.Grid.LoadedSubstations); err != nil {
		return nil, err
	}
	if avgLoadFrac != nil {
		pct := *avgLoadFrac * 100
		o.Grid.AvgLoadPct = &pct
	}
	if err := s.applyOfficialStats(ctx, o); err != nil {
		return nil, err
	}
	return o, nil
}

// SubstationLoad is one substation ranked by peak-load utilisation, for the
// public "most-loaded substations" board.
type SubstationLoad struct {
	ID           int     `json:"id"`
	Name         string  `json:"name"`
	VoltageKV    *int    `json:"voltageKv,omitempty"`
	Utility      string  `json:"utility,omitempty"`
	CircleName   string  `json:"circleName,omitempty"`
	DistrictName string  `json:"districtName,omitempty"`
	CapacityMVA  float64 `json:"capacityMva"`
	MaxDemandMVA float64 `json:"maxDemandMva"`
	LoadPct      float64 `json:"loadPct"`
}

// MostLoadedSubstations returns the substations running closest to their rated
// capacity (peak demand ÷ capacity), highest first — the public headroom-risk
// view. Only substations reporting both figures qualify.
func (s *EnergyStore) MostLoadedSubstations(ctx context.Context, limit int) ([]SubstationLoad, error) {
	if limit <= 0 || limit > 100 {
		limit = 10
	}
	rows, err := s.pool.Query(ctx, `
		SELECT ps.id, ps.name, ps.voltage_kv, ps.utility, ps.circle_name, COALESCE(dt.name, ''),
		       ps.capacity_mva, ps.max_demand_mva,
		       ROUND((ps.max_demand_mva / ps.capacity_mva * 100)::numeric, 0)::float8
		FROM power_substations ps
		LEFT JOIN districts dt ON dt.id = ps.district_id
		WHERE ps.active AND ps.max_demand_mva IS NOT NULL AND ps.capacity_mva > 0
		  -- Guard against erroneous TNGIS max_d_mva values (see Overview).
		  AND ps.max_demand_mva <= ps.capacity_mva * 1.5
		ORDER BY ps.max_demand_mva / ps.capacity_mva DESC, ps.capacity_mva DESC
		LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []SubstationLoad{}
	for rows.Next() {
		var l SubstationLoad
		if err := rows.Scan(&l.ID, &l.Name, &l.VoltageKV, &l.Utility, &l.CircleName, &l.DistrictName,
			&l.CapacityMVA, &l.MaxDemandMVA, &l.LoadPct); err != nil {
			return nil, err
		}
		out = append(out, l)
	}
	return out, rows.Err()
}
