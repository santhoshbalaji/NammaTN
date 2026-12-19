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

// MineralAssetStore manages the Natural Resources mineral-asset registry:
// quarries, mineral leases and DMF (District Mineral Foundation) works. Unlike
// water_assets / road_assets, the TNGIS WFS has NO geology/mining layer
// (verified — docs/nrd-hrm-departmental-portals.md §10.2), so this is a
// CURATED-ONLY store: officials add/correct rows through the portal, and a
// small starter seed is hand-extracted from DGM District Survey Reports. There
// is no TNGIS sync for mineral assets and none is planned.
type MineralAssetStore struct {
	pool *pgxpool.Pool
}

func NewMineralAssetStore(pool *pgxpool.Pool) *MineralAssetStore {
	return &MineralAssetStore{pool: pool}
}

// mineralAssetOwnerSlug is the canonical owning department for every mineral
// asset — Natural Resources (Directorate of Geology & Mining). See the
// ownership table in docs/nrd-hrm-departmental-portals.md §3.1.
const mineralAssetOwnerSlug = "natural-resources"

// EnsureSchema creates the mineral_assets table and the soft issue link. Safe
// to re-run on every boot. Requires PostGIS and the issues table already.
func (s *MineralAssetStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS mineral_assets (
			id              SERIAL PRIMARY KEY,
			name            TEXT NOT NULL,
			name_local      TEXT NOT NULL DEFAULT '',
			kind            TEXT NOT NULL, -- 'quarry' | 'lease' | 'dmf_work'
			mineral         TEXT NOT NULL DEFAULT '', -- 'river_sand'|'rough_stone'|'gravel'|'limestone'|'granite'|'other'
			status          TEXT NOT NULL DEFAULT 'active', -- 'active' | 'expired' | 'suspended'
			lessee_masked   TEXT NOT NULL DEFAULT '',
			valid_from      DATE,
			valid_to        DATE,
			district_id     INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			taluk_id        INTEGER REFERENCES taluks (id) ON DELETE SET NULL,
			source          TEXT NOT NULL,
			source_ref      TEXT NOT NULL,
			geom            geometry(Point, 4326),
			department_slug TEXT NOT NULL DEFAULT '`+mineralAssetOwnerSlug+`',
			curated         BOOLEAN NOT NULL DEFAULT FALSE,
			active          BOOLEAN NOT NULL DEFAULT TRUE,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (source, source_ref)
		);
		CREATE INDEX IF NOT EXISTS idx_mineral_assets_district   ON mineral_assets (district_id);
		CREATE INDEX IF NOT EXISTS idx_mineral_assets_kind       ON mineral_assets (kind);
		CREATE INDEX IF NOT EXISTS idx_mineral_assets_status     ON mineral_assets (status);
		CREATE INDEX IF NOT EXISTS idx_mineral_assets_department ON mineral_assets (department_slug);
		CREATE INDEX IF NOT EXISTS idx_mineral_assets_geom       ON mineral_assets USING GIST (geom);

		-- as_of stamps how fresh the row's underlying source is (a DSR vintage, a
		-- PARIVESH pull date, or the day an official entered it). It lets the UI
		-- decay visibly instead of pretending to be current — the cheapest honesty
		-- signal in the domain (closes G12: "expired lease but still active").
		ALTER TABLE mineral_assets ADD COLUMN IF NOT EXISTS as_of DATE;

		-- Enforcement trace (closes G6): every status transition is appended here so
		-- "who changed a quarry's status, when, why, and did it return" is
		-- answerable. changed_by records the acting user for the internal record but
		-- is never served publicly (plan §05 — no officer-named scoreboards). No
		-- cascade concern: assets are soft-deleted (active flag), never dropped.
		CREATE TABLE IF NOT EXISTS mineral_asset_status_history (
			id          SERIAL PRIMARY KEY,
			asset_id    INTEGER NOT NULL REFERENCES mineral_assets (id) ON DELETE CASCADE,
			old_status  TEXT NOT NULL,
			new_status  TEXT NOT NULL,
			reason      TEXT NOT NULL DEFAULT '',
			changed_by  TEXT,
			changed_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_mineral_status_history_asset ON mineral_asset_status_history (asset_id, changed_at DESC);

		-- Soft link from an issue to the mineral asset it is about (an illegal-
		-- mining report near a known quarry/lease). No cascade — an asset edit
		-- or deactivation must never delete a citizen report. Mirrors water_asset_id.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS mineral_asset_id BIGINT;
		CREATE INDEX IF NOT EXISTS idx_issues_mineral_asset ON issues (mineral_asset_id) WHERE mineral_asset_id IS NOT NULL;`)
	return err
}

// validMineralKinds / validMinerals / validMineralStatuses are the closed
// enums for mineral_assets.kind / .mineral / .status. Kept as maps (not a DB
// CHECK constraint) so Go validation and the OpenAPI enum documentation stay
// the single source of truth, matching the categoryFields select pattern.
var validMineralKinds = map[string]bool{"quarry": true, "lease": true, "dmf_work": true}

var validMinerals = map[string]bool{
	"river_sand": true, "rough_stone": true, "gravel": true,
	"limestone": true, "granite": true, "other": true,
}

var validMineralStatuses = map[string]bool{"active": true, "expired": true, "suspended": true}

// MineralAssetPoint is a lean map marker for one active mineral asset.
type MineralAssetPoint struct {
	ID         int     `json:"id"`
	Name       string  `json:"name"`
	NameLocal  string  `json:"nameLocal,omitempty"`
	Kind       string  `json:"kind"`
	Mineral    string  `json:"mineral,omitempty"`
	Status     string  `json:"status"`
	Latitude   float64 `json:"latitude"`
	Longitude  float64 `json:"longitude"`
	OpenIssues int     `json:"openIssues"`
	// LeaseExpired flags a still-"active" row whose validity window has closed —
	// the cheapest accountability signal in the domain (G12). Computed, never
	// stored, so it can never drift from the dates.
	LeaseExpired bool `json:"leaseExpired"`
}

// MineralAssetPointFilter narrows the points query. The registry is small
// (curated, dozens of rows statewide) so — unlike water_assets tanks — no
// district gate is required before serving points; mirrors road_assets.
type MineralAssetPointFilter struct {
	Kind       string // '' | 'quarry' | 'lease' | 'dmf_work'
	Status     string // '' | 'active' | 'expired' | 'suspended'
	DistrictID int
}

// ListPoints returns active geotagged mineral assets matching the filter.
func (s *MineralAssetStore) ListPoints(ctx context.Context, f MineralAssetPointFilter) ([]MineralAssetPoint, error) {
	var conds []string
	var args []any
	conds = append(conds, "ma.active", "ma.geom IS NOT NULL")
	if k := strings.TrimSpace(f.Kind); k != "" {
		args = append(args, k)
		conds = append(conds, fmt.Sprintf("ma.kind = $%d", len(args)))
	}
	if st := strings.TrimSpace(f.Status); st != "" {
		args = append(args, st)
		conds = append(conds, fmt.Sprintf("ma.status = $%d", len(args)))
	}
	if f.DistrictID > 0 {
		args = append(args, f.DistrictID)
		conds = append(conds, fmt.Sprintf("ma.district_id = $%d", len(args)))
	}
	query := fmt.Sprintf(`
		SELECT ma.id, ma.name, ma.name_local, ma.kind, ma.mineral, ma.status,
		       ST_Y(ma.geom), ST_X(ma.geom),
		       (SELECT count(*) FROM issues i
		          WHERE i.mineral_asset_id = ma.id AND i.is_public
		            AND i.status NOT IN ('resolved','closed','rejected')) AS open_issues,
		       (ma.valid_to IS NOT NULL AND ma.valid_to < CURRENT_DATE AND ma.status = 'active') AS lease_expired
		FROM mineral_assets ma
		WHERE %s
		ORDER BY ma.status, ma.name`, strings.Join(conds, " AND "))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MineralAssetPoint{}
	for rows.Next() {
		var p MineralAssetPoint
		if err := rows.Scan(&p.ID, &p.Name, &p.NameLocal, &p.Kind, &p.Mineral, &p.Status, &p.Latitude, &p.Longitude, &p.OpenIssues, &p.LeaseExpired); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// MineralAssetDetail is one asset with its issue track record, for the asset
// page / portal edit form.
type MineralAssetDetail struct {
	ID             int        `json:"id"`
	Name           string     `json:"name"`
	NameLocal      string     `json:"nameLocal,omitempty"`
	Kind           string     `json:"kind"`
	Mineral        string     `json:"mineral,omitempty"`
	Status         string     `json:"status"`
	LesseeMasked   string     `json:"lesseeMasked,omitempty"`
	ValidFrom      *time.Time `json:"validFrom,omitempty"`
	ValidTo        *time.Time `json:"validTo,omitempty"`
	DistrictID     *int       `json:"districtId,omitempty"`
	DistrictName   string     `json:"districtName,omitempty"`
	TalukID        *int       `json:"talukId,omitempty"`
	TalukName      string     `json:"talukName,omitempty"`
	Latitude       *float64   `json:"latitude,omitempty"`
	Longitude      *float64   `json:"longitude,omitempty"`
	OpenIssues     int        `json:"openIssues"`
	ResolvedIssues int        `json:"resolvedIssues"`
	// AsOf stamps how fresh the underlying source is (DSR vintage / PARIVESH pull
	// / official entry date). Lets the UI decay visibly (G12).
	AsOf *time.Time `json:"asOf,omitempty"`
	// LeaseExpired is computed (valid_to < today AND status still 'active') — the
	// "expired lease but still active" signal, never stored (G12).
	LeaseExpired bool `json:"leaseExpired"`
	// OwnerDepartmentSlug/Name is the canonical owning department (X1 interlink
	// layer, docs/nrd-hrm-departmental-portals.md §3.1) — "natural-resources"
	// for every mineral asset today.
	OwnerDepartmentSlug string `json:"ownerDepartmentSlug"`
	OwnerDepartmentName string `json:"ownerDepartmentName"`
	// RelatedDepartments are the OTHER departments typed-linked to this asset
	// (entity_department_links), e.g. Environment & Forests as a regulator
	// near a forest/waterbody. The owner itself is excluded.
	RelatedDepartments []AssetDepartmentRelation `json:"relatedDepartments"`
	// StatusHistory is the enforcement trace (G6): every lifecycle transition,
	// newest first. The acting official (changed_by) is deliberately NOT included
	// — public accountability answers "when, why and did it return", never names
	// an individual officer (plan §05).
	StatusHistory []MineralAssetStatusChange `json:"statusHistory"`
}

// MineralAssetStatusChange is one entry in an asset's status-transition trail
// (G6). Officer identity is intentionally absent (see StatusHistory).
type MineralAssetStatusChange struct {
	OldStatus string    `json:"oldStatus"`
	NewStatus string    `json:"newStatus"`
	Reason    string    `json:"reason,omitempty"`
	ChangedAt time.Time `json:"changedAt"`
}

// AssetByID returns one active mineral asset with issue stats, or (nil, nil)
// when absent.
func (s *MineralAssetStore) AssetByID(ctx context.Context, id int) (*MineralAssetDetail, error) {
	var d MineralAssetDetail
	err := s.pool.QueryRow(ctx, `
		SELECT ma.id, ma.name, ma.name_local, ma.kind, ma.mineral, ma.status, ma.lessee_masked,
		       ma.valid_from, ma.valid_to,
		       ma.district_id, COALESCE(dt.name,''), ma.taluk_id, COALESCE(t.name,''),
		       ST_Y(ma.geom), ST_X(ma.geom),
		       (SELECT count(*) FROM issues i WHERE i.mineral_asset_id = ma.id AND i.is_public
		          AND i.status NOT IN ('resolved','closed','rejected')),
		       (SELECT count(*) FROM issues i WHERE i.mineral_asset_id = ma.id AND i.is_public
		          AND i.status IN ('resolved','closed')),
		       ma.department_slug, COALESCE(owner_dep.name, ''),
		       ma.as_of,
		       (ma.valid_to IS NOT NULL AND ma.valid_to < CURRENT_DATE AND ma.status = 'active')
		FROM mineral_assets ma
		LEFT JOIN districts dt ON dt.id = ma.district_id
		LEFT JOIN taluks    t  ON t.id = ma.taluk_id
		LEFT JOIN departments owner_dep ON owner_dep.slug = ma.department_slug
		WHERE ma.id = $1 AND ma.active`, id).Scan(
		&d.ID, &d.Name, &d.NameLocal, &d.Kind, &d.Mineral, &d.Status, &d.LesseeMasked,
		&d.ValidFrom, &d.ValidTo,
		&d.DistrictID, &d.DistrictName, &d.TalukID, &d.TalukName,
		&d.Latitude, &d.Longitude,
		&d.OpenIssues, &d.ResolvedIssues,
		&d.OwnerDepartmentSlug, &d.OwnerDepartmentName,
		&d.AsOf, &d.LeaseExpired)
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
		WHERE e.target_type = 'mineral_asset' AND e.target_id = $1 AND e.department_slug <> $2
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

	// Enforcement trace (G6), newest first. changed_by is never selected — the
	// public detail must not name the acting officer (plan §05).
	hist, err := s.pool.Query(ctx, `
		SELECT old_status, new_status, reason, changed_at
		FROM mineral_asset_status_history
		WHERE asset_id = $1
		ORDER BY changed_at DESC, id DESC`, id)
	if err != nil {
		return nil, err
	}
	defer hist.Close()
	d.StatusHistory = []MineralAssetStatusChange{}
	for hist.Next() {
		var c MineralAssetStatusChange
		if err := hist.Scan(&c.OldStatus, &c.NewStatus, &c.Reason, &c.ChangedAt); err != nil {
			return nil, err
		}
		d.StatusHistory = append(d.StatusHistory, c)
	}
	if err := hist.Err(); err != nil {
		return nil, err
	}
	return &d, nil
}

// ManualMineralAssetInput is one officially-entered mineral asset (or
// correction).
type ManualMineralAssetInput struct {
	Name         string
	NameLocal    string
	Kind         string // 'quarry' | 'lease' | 'dmf_work'
	Mineral      string // '' | 'river_sand' | 'rough_stone' | 'gravel' | 'limestone' | 'granite' | 'other'
	Status       string // '' (defaults to 'active') | 'active' | 'expired' | 'suspended'
	LesseeMasked string
	ValidFrom    *time.Time
	ValidTo      *time.Time
	Latitude     float64
	Longitude    float64
}

func validManualMineralAsset(in ManualMineralAssetInput) string {
	if strings.TrimSpace(in.Name) == "" {
		return "name is required"
	}
	if !validMineralKinds[in.Kind] {
		return "kind must be 'quarry', 'lease' or 'dmf_work'"
	}
	if in.Mineral != "" && !validMinerals[in.Mineral] {
		return "mineral must be one of river_sand, rough_stone, gravel, limestone, granite, other"
	}
	if in.Status != "" && !validMineralStatuses[in.Status] {
		return "status must be 'active', 'expired' or 'suspended'"
	}
	if in.Latitude < 8.0 || in.Latitude > 13.6 || in.Longitude < 76.2 || in.Longitude > 80.4 {
		return "coordinates must be within Tamil Nadu"
	}
	return ""
}

// CreateManualAsset inserts an officially-entered mineral asset (source
// 'manual', curated so it is never touched by any bulk process) and resolves
// its jurisdiction. Returns the new asset id, or a non-empty validation message.
func (s *MineralAssetStore) CreateManualAsset(ctx context.Context, in ManualMineralAssetInput) (int, string, error) {
	if msg := validManualMineralAsset(in); msg != "" {
		return 0, msg, nil
	}
	status := in.Status
	if status == "" {
		status = "active"
	}
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO mineral_assets
			(name, name_local, kind, mineral, status, lessee_masked, valid_from, valid_to,
			 source, source_ref, geom, curated, active, updated_at, department_slug, as_of)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
		        'manual', 'manual:'||gen_random_uuid()::text,
		        ST_SetSRID(ST_MakePoint($9, $10), 4326), TRUE, TRUE, now(), $11, CURRENT_DATE)
		RETURNING id`,
		strings.TrimSpace(in.Name), strings.TrimSpace(in.NameLocal), in.Kind, in.Mineral, status,
		strings.TrimSpace(in.LesseeMasked), in.ValidFrom, in.ValidTo,
		in.Longitude, in.Latitude, mineralAssetOwnerSlug).Scan(&id)
	if err != nil {
		return 0, "", err
	}
	// Best-effort jurisdiction for the new point (self-heals at next boot anyway).
	_, _ = s.ResolveMineralAssetJurisdiction(ctx)
	return id, "", nil
}

// UpdateAsset applies an official's correction to an asset's identity fields
// and marks the row curated. Only non-nil string fields change. Validity dates
// use explicit presence flags (validFromSet/validToSet) so the caller can
// distinguish three intents: not-provided (keep), provided-nil (clear to NULL),
// provided-value (set) — the plain COALESCE pattern can only express keep/set.
// Returns false when the asset does not exist.
func (s *MineralAssetStore) UpdateAsset(ctx context.Context, id int, name, nameLocal, kind, mineral, lesseeMasked *string, validFrom, validTo *time.Time, validFromSet, validToSet bool) (bool, error) {
	if kind != nil && !validMineralKinds[*kind] {
		return false, fmt.Errorf("kind must be 'quarry', 'lease' or 'dmf_work'")
	}
	if mineral != nil && *mineral != "" && !validMinerals[*mineral] {
		return false, fmt.Errorf("mineral must be one of river_sand, rough_stone, gravel, limestone, granite, other")
	}
	ct, err := s.pool.Exec(ctx, `
		UPDATE mineral_assets SET
			name          = COALESCE(NULLIF(TRIM($2), ''), name),
			name_local    = COALESCE($3, name_local),
			kind          = COALESCE($4, kind),
			mineral       = COALESCE($5, mineral),
			lessee_masked = COALESCE($6, lessee_masked),
			valid_from    = CASE WHEN $9  THEN $7::date ELSE valid_from END,
			valid_to      = CASE WHEN $10 THEN $8::date ELSE valid_to END,
			curated       = TRUE,
			updated_at    = now()
		WHERE id = $1 AND active`,
		id, coalesceStr(name), nameLocal, kind, mineral, lesseeMasked, validFrom, validTo, validFromSet, validToSet)
	if err != nil {
		return false, err
	}
	return ct.RowsAffected() > 0, nil
}

// SetStatus transitions an asset's lifecycle status (e.g. a lease expiring, or
// enforcement suspending a quarry). Marks the row curated AND appends the
// transition to mineral_asset_status_history — the G6 enforcement trace. reason
// is a short public justification; changedBy is the acting user's id (recorded
// but never served publicly), "" for an unattributed/system change. A no-op
// transition (same status) succeeds without writing a history row. Returns
// false when the asset does not exist.
func (s *MineralAssetStore) SetStatus(ctx context.Context, id int, status, reason, changedBy string) (bool, error) {
	if !validMineralStatuses[status] {
		return false, fmt.Errorf("status must be 'active', 'expired' or 'suspended'")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	var oldStatus string
	err = tx.QueryRow(ctx,
		`SELECT status FROM mineral_assets WHERE id = $1 AND active FOR UPDATE`, id).Scan(&oldStatus)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	if oldStatus == status {
		// Idempotent no-op — don't manufacture a spurious history entry.
		return true, nil
	}
	if _, err := tx.Exec(ctx, `
		UPDATE mineral_assets SET status = $2, curated = TRUE, updated_at = now()
		WHERE id = $1`, id, status); err != nil {
		return false, err
	}
	var changer any
	if strings.TrimSpace(changedBy) != "" {
		changer = strings.TrimSpace(changedBy)
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO mineral_asset_status_history (asset_id, old_status, new_status, reason, changed_by)
		VALUES ($1, $2, $3, $4, $5)`,
		id, oldStatus, status, strings.TrimSpace(reason), changer); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

// AssetsSeeded reports whether any mineral assets exist yet.
func (s *MineralAssetStore) AssetsSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM mineral_assets`).Scan(&n)
	return n > 0, err
}

// ResolveMineralAssetJurisdiction backfills district/taluk from coordinates —
// the standard two-pass spatial join (taluk ST_Contains, district-centroid
// fallback) used by water_assets / road_assets / police_stations.
func (s *MineralAssetStore) ResolveMineralAssetJurisdiction(ctx context.Context) (JurisdictionResult, error) {
	var jr JurisdictionResult
	ct, err := s.pool.Exec(ctx, `
		WITH resolved AS (
			SELECT ma.id,
			       (SELECT t.id FROM taluks t
			          WHERE t.geom IS NOT NULL AND ST_Contains(t.geom, ma.geom)
			          ORDER BY t.id LIMIT 1) AS taluk_id
			FROM mineral_assets ma
			WHERE ma.geom IS NOT NULL
		)
		UPDATE mineral_assets ma SET
			taluk_id    = COALESCE(r.taluk_id, ma.taluk_id),
			district_id = COALESCE((SELECT district_id FROM taluks WHERE id = r.taluk_id), ma.district_id),
			updated_at  = now()
		FROM resolved r
		WHERE ma.id = r.id
		  AND r.taluk_id IS NOT NULL
		  AND (ma.taluk_id IS DISTINCT FROM r.taluk_id OR ma.district_id IS NULL)`)
	if err != nil {
		return jr, err
	}
	jr.Updated = int(ct.RowsAffected())

	fb, err := s.pool.Exec(ctx, `
		WITH nearest AS (
			SELECT ma.id,
			       (SELECT d.id FROM districts d
			          WHERE d.geom IS NOT NULL
			          ORDER BY ma.geom <-> ST_Centroid(d.geom)
			          LIMIT 1) AS district_id
			FROM mineral_assets ma
			WHERE ma.geom IS NOT NULL AND ma.district_id IS NULL
		)
		UPDATE mineral_assets ma SET
			district_id = n.district_id,
			updated_at  = now()
		FROM nearest n
		WHERE ma.id = n.id
		  AND n.district_id IS NOT NULL
		  AND ma.district_id IS DISTINCT FROM n.district_id`)
	if err == nil {
		jr.FallbackResolved = int(fb.RowsAffected())
	}

	if err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM mineral_assets WHERE active AND district_id IS NULL`).Scan(&jr.Unresolved); err != nil {
		return jr, err
	}
	return jr, nil
}

// ---- Curated starter seed (DGM District Survey Reports) ----

// mineralAssetSeed is one hand-extracted row for the curated starter set.
type mineralAssetSeed struct {
	SourceRef string
	Name      string
	NameLocal string
	Kind      string
	Mineral   string
	Status    string
	Lat, Lng  float64
}

// curatedMineralAssets is a DELIBERATELY LIMITED starter set of quarries /
// leases / DMF works spread across a handful of districts, hand-extracted
// from DGM District Survey Reports (tnmines.tn.gov.in/district-survey-reports.php).
// It is NOT a replica of the full DSR annexures — those list hundreds of
// leases per district as PDF tables; this seed exists to prove the registry
// end-to-end and give officials real rows to correct/extend from the portal.
// No lessee names (PII — lessee_masked is a generic placeholder) and no
// revenue/royalty figures (drift-prone — docs/nrd-hrm-departmental-portals.md §7;
// there is no revenue column on this table at all). Coordinates are
// approximate town/taluk centroids, not surveyed lease boundaries.
var curatedMineralAssets = []mineralAssetSeed{
	{SourceRef: "dsr-madurai-1", Name: "Melur rough-stone quarry cluster", NameLocal: "மேலூர் கருங்கல் குவாரி தொகுதி", Kind: "quarry", Mineral: "rough_stone", Status: "active", Lat: 10.0407, Lng: 78.3406},
	{SourceRef: "dsr-madurai-2", Name: "Melur DMF work: check-dam desilting", NameLocal: "மேலூர் மாவட்ட கனிம நிதி பணி", Kind: "dmf_work", Mineral: "other", Status: "active", Lat: 10.0500, Lng: 78.3500},
	{SourceRef: "dsr-karur-1", Name: "Cauvery riverbed sand reach, Karur", NameLocal: "காவிரி ஆற்று மணல் பகுதி, கரூர்", Kind: "lease", Mineral: "river_sand", Status: "active", Lat: 10.9601, Lng: 78.0766},
	{SourceRef: "dsr-tiruchi-1", Name: "Cauvery riverbed sand reach, Tiruchirappalli", NameLocal: "காவிரி ஆற்று மணல் பகுதி, திருச்சிராப்பள்ளி", Kind: "lease", Mineral: "river_sand", Status: "active", Lat: 10.7905, Lng: 78.7047},
	{SourceRef: "dsr-salem-1", Name: "Salem granite lease cluster", NameLocal: "சேலம் கிரானைட் குத்தகை தொகுதி", Kind: "lease", Mineral: "granite", Status: "active", Lat: 11.6643, Lng: 78.1460},
	{SourceRef: "dsr-vellore-1", Name: "Vellore rough-stone quarry", NameLocal: "வேலூர் கருங்கல் குவாரி", Kind: "quarry", Mineral: "rough_stone", Status: "active", Lat: 12.9165, Lng: 79.1325},
	{SourceRef: "dsr-tirunelveli-1", Name: "Thamirabarani riverbed sand reach", NameLocal: "தாமிரபரணி ஆற்று மணல் பகுதி", Kind: "lease", Mineral: "river_sand", Status: "active", Lat: 8.7139, Lng: 77.7567},
	{SourceRef: "dsr-namakkal-1", Name: "Namakkal gravel quarry", NameLocal: "நாமக்கல் சரளை குவாரி", Kind: "quarry", Mineral: "gravel", Status: "active", Lat: 11.2189, Lng: 78.1677},
}

// mineralAssetSeedSource is the curated-provenance tag stamped on every seed
// row's `source` column (dam-storage-levels pattern: curated + resync-proof).
const mineralAssetSeedSource = "curated: DGM District Survey Reports"

// SeedCuratedMineralAssets upserts the embedded starter set. Idempotent
// (ON CONFLICT DO NOTHING) and cheap — safe to run on every boot like the
// minor-port seed. There is no sync to race against for this store (TNGIS has
// no geology/mining layer), so curated rows are simply the only rows.
// Returns the number of NEWLY inserted rows.
func (s *MineralAssetStore) SeedCuratedMineralAssets(ctx context.Context) (int, error) {
	n := 0
	for _, m := range curatedMineralAssets {
		ct, err := s.pool.Exec(ctx, `
			INSERT INTO mineral_assets
				(name, name_local, kind, mineral, status, lessee_masked, source, source_ref,
				 geom, curated, active, updated_at, department_slug, as_of)
			VALUES ($1, $2, $3, $4, $5, 'M/s ***', $6, $7,
			        ST_SetSRID(ST_MakePoint($8, $9), 4326), TRUE, TRUE, now(), $10, DATE '2019-01-01')
			ON CONFLICT (source, source_ref) DO NOTHING`,
			m.Name, m.NameLocal, m.Kind, m.Mineral, m.Status, mineralAssetSeedSource, m.SourceRef,
			m.Lng, m.Lat, mineralAssetOwnerSlug)
		if err != nil {
			return n, fmt.Errorf("seed mineral asset %s: %w", m.SourceRef, err)
		}
		if ct.RowsAffected() > 0 {
			n++
		}
	}
	// Backfill as_of on rows seeded before the column existed (ON CONFLICT above
	// never touches an existing row). The DSRs were published in 2019 — stamping
	// that vintage is what lets the UI flag the register as stale (plan §04).
	if _, err := s.pool.Exec(ctx,
		`UPDATE mineral_assets SET as_of = DATE '2019-01-01' WHERE source = $1 AND as_of IS NULL`,
		mineralAssetSeedSource); err != nil {
		return n, fmt.Errorf("backfill mineral asset as_of: %w", err)
	}
	return n, nil
}
