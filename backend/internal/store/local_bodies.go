package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LocalBodyStore manages the urban-local-body registry — the City / Municipal
// Corporations, Municipalities and Town Panchayats that actually EXECUTE civic
// work (streetlights, water, drainage, garbage, town roads …). It is the
// executing-authority sibling of police_stations, hospitals and water_assets:
// the state department (municipal-admin) sets policy, but the local body holds
// the wrench. See docs analysis — Phase 1 seeds the 25 corporations and lets the
// TNGIS ULB layer backfill boundaries + discover the ~148 municipalities and
// ~490 town panchayats.
//
// A reported issue in a local-body category is resolved to the containing body
// (point-in-polygon once TNGIS boundaries are synced) or, before boundaries
// exist, the nearest corporation centroid within a proximity cap.
type LocalBodyStore struct {
	pool *pgxpool.Pool
}

func NewLocalBodyStore(pool *pgxpool.Pool) *LocalBodyStore {
	return &LocalBodyStore{pool: pool}
}

// localBodyOwnerSlug is the state department that administers every urban local
// body (Municipal Administration & Water Supply). The local body is the
// executing authority; this is its policy parent — the two are a different axis,
// exactly like water_assets.department_slug vs waterbody grievance routing.
const localBodyOwnerSlug = "municipal-admin"

// Local-body kinds. Corporations are hand-seeded (well-known, stable);
// municipalities and town panchayats arrive from the TNGIS ULB layer. The rural
// tiers (panchayat union / village panchayat) and corporation wards are part of
// the taxonomy for a future TNGIS/LGD sync — no hand-seeded data yet.
const (
	LocalBodyCorporation      = "corporation"
	LocalBodyMunicipality     = "municipality"
	LocalBodyTownPanch        = "town_panchayat"
	LocalBodyPanchayatUnion   = "panchayat_union"
	LocalBodyVillagePanchayat = "village_panchayat"
	LocalBodyWard             = "ward" // sub-unit of a corporation (parent_id set)
)

// EnsureSchema creates the local_bodies table and the soft issue link. Safe to
// re-run every boot. Requires PostGIS (spatial.EnsureSchema), districts and the
// issues table to exist already.
func (s *LocalBodyStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS local_bodies (
			id              SERIAL PRIMARY KEY,
			name            TEXT NOT NULL,
			name_local      TEXT NOT NULL DEFAULT '',
			kind            TEXT NOT NULL, -- 'corporation' | 'municipality' | 'town_panchayat'
			district_id     INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			lgd_code        INTEGER,
			department_slug TEXT NOT NULL DEFAULT '`+localBodyOwnerSlug+`',
			source          TEXT NOT NULL, -- 'seed' | 'tngis'
			source_ref      TEXT NOT NULL,
			geom            geometry(MultiPolygon, 4326),
			centroid        geometry(Point, 4326),
			active          BOOLEAN NOT NULL DEFAULT TRUE,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (source, source_ref)
		);
		CREATE INDEX IF NOT EXISTS idx_local_bodies_district ON local_bodies (district_id);
		CREATE INDEX IF NOT EXISTS idx_local_bodies_kind     ON local_bodies (kind);
		CREATE INDEX IF NOT EXISTS idx_local_bodies_geom     ON local_bodies USING GIST (geom);
		CREATE INDEX IF NOT EXISTS idx_local_bodies_centroid ON local_bodies USING GIST (centroid);

		-- Parent local body, for ULB wards (kind='ward'). NULL for the top-level
		-- bodies. Populated by the ward-boundary snapshot import below.
		ALTER TABLE local_bodies ADD COLUMN IF NOT EXISTS parent_id INTEGER REFERENCES local_bodies (id) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_local_bodies_parent ON local_bodies (parent_id) WHERE parent_id IS NOT NULL;

		-- Ward-tier attributes (kind='ward' rows only; '' for top-level bodies):
		-- the ward number within its ULB and the corporation zone it belongs to
		-- (e.g. "Central Zone-III" in Madurai). From the TNGIS ward layers.
		ALTER TABLE local_bodies ADD COLUMN IF NOT EXISTS ward_number TEXT NOT NULL DEFAULT '';
		ALTER TABLE local_bodies ADD COLUMN IF NOT EXISTS zone_label  TEXT NOT NULL DEFAULT '';

		-- Soft link from an issue to the local body responsible for the location
		-- (no cascade: a registry resync must never delete citizen reports).
		-- Mirrors issues.hospital_id / water_asset_id.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS local_body_id BIGINT;
		CREATE INDEX IF NOT EXISTS idx_issues_local_body ON issues (local_body_id) WHERE local_body_id IS NOT NULL;

		-- The containing ULB ward for a located issue (soft link, kind='ward' row).
		-- Separate from local_body_id: the ward records fine-grained JURISDICTION for
		-- every located issue, while local_body_id records the executing AUTHORITY
		-- and only for the categories a local body carries out.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS ward_id BIGINT;
		CREATE INDEX IF NOT EXISTS idx_issues_ward ON issues (ward_id) WHERE ward_id IS NOT NULL;`)
	return err
}

// corporationSeed is one City / Municipal Corporation. District must match a
// districts.name row exactly (resolved to district_id at seed time). Lat/Lng is
// the city-centre centroid — stable, non-drift-prone, and used only for the
// nearest-body fallback until TNGIS boundary polygons are synced.
type corporationSeed struct {
	SourceRef string
	Name      string
	NameLocal string
	District  string
	Lat       float64
	Lng       float64
}

// seedCorporations is the authoritative list of Tamil Nadu's 25 City / Municipal
// Corporations (21 pre-2024 + the four created in 2024: Pudukkottai,
// Tiruvannamalai, Namakkal, Karaikudi). Source: TN Municipal Administration &
// Water Supply Dept / district portals. Municipalities and town panchayats are
// NOT hand-listed here — they are discovered from the TNGIS ULB layer to avoid
// drift-prone hand-typed data (repo data-sources principle).
var seedCorporations = []corporationSeed{
	{"corp:greater-chennai", "Greater Chennai Corporation", "பெருநகர சென்னை மாநகராட்சி", "Chennai", 13.0827, 80.2707},
	{"corp:coimbatore", "Coimbatore Corporation", "கோயம்புத்தூர் மாநகராட்சி", "Coimbatore", 11.0168, 76.9558},
	{"corp:madurai", "Madurai Corporation", "மதுரை மாநகராட்சி", "Madurai", 9.9252, 78.1198},
	{"corp:tiruchirappalli", "Tiruchirappalli Corporation", "திருச்சிராப்பள்ளி மாநகராட்சி", "Tiruchirappalli", 10.7905, 78.7047},
	{"corp:salem", "Salem Corporation", "சேலம் மாநகராட்சி", "Salem", 11.6643, 78.1460},
	{"corp:tirunelveli", "Tirunelveli Corporation", "திருநெல்வேலி மாநகராட்சி", "Tirunelveli", 8.7139, 77.7567},
	{"corp:tiruppur", "Tiruppur Corporation", "திருப்பூர் மாநகராட்சி", "Tiruppur", 11.1085, 77.3411},
	{"corp:erode", "Erode Corporation", "ஈரோடு மாநகராட்சி", "Erode", 11.3410, 77.7172},
	{"corp:vellore", "Vellore Corporation", "வேலூர் மாநகராட்சி", "Vellore", 12.9165, 79.1325},
	{"corp:thoothukudi", "Thoothukudi Corporation", "தூத்துக்குடி மாநகராட்சி", "Tuticorin", 8.7642, 78.1348},
	{"corp:thanjavur", "Thanjavur Corporation", "தஞ்சாவூர் மாநகராட்சி", "Thanjavur", 10.7870, 79.1378},
	{"corp:dindigul", "Dindigul Corporation", "திண்டுக்கல் மாநகராட்சி", "Dindigul", 10.3624, 77.9695},
	{"corp:nagercoil", "Nagercoil Corporation", "நாகர்கோவில் மாநகராட்சி", "Kanniyakumari", 8.1833, 77.4119},
	{"corp:hosur", "Hosur Corporation", "ஓசூர் மாநகராட்சி", "Krishnagiri", 12.7409, 77.8253},
	{"corp:avadi", "Avadi Corporation", "ஆவடி மாநகராட்சி", "Thiruvallur", 13.1147, 80.1099},
	{"corp:tambaram", "Tambaram Corporation", "தாம்பரம் மாநகராட்சி", "Chengalpattu", 12.9249, 80.1000},
	{"corp:kancheepuram", "Kancheepuram Corporation", "காஞ்சிபுரம் மாநகராட்சி", "Kanchipuram", 12.8342, 79.7036},
	{"corp:karur", "Karur Corporation", "கரூர் மாநகராட்சி", "Karur", 10.9601, 78.0766},
	{"corp:kumbakonam", "Kumbakonam Corporation", "கும்பகோணம் மாநகராட்சி", "Thanjavur", 10.9602, 79.3845},
	{"corp:cuddalore", "Cuddalore Corporation", "கடலூர் மாநகராட்சி", "Cuddalore", 11.7480, 79.7714},
	{"corp:sivakasi", "Sivakasi Corporation", "சிவகாசி மாநகராட்சி", "Virudhunagar", 9.4533, 77.7987},
	{"corp:pudukkottai", "Pudukkottai Corporation", "புதுக்கோட்டை மாநகராட்சி", "Pudukkottai", 10.3813, 78.8214},
	{"corp:tiruvannamalai", "Tiruvannamalai Corporation", "திருவண்ணாமலை மாநகராட்சி", "Tiruvannamalai", 12.2253, 79.0747},
	{"corp:namakkal", "Namakkal Corporation", "நாமக்கல் மாநகராட்சி", "Namakkal", 11.2189, 78.1674},
	{"corp:karaikudi", "Karaikudi Corporation", "காரைக்குடி மாநகராட்சி", "Sivaganga", 10.0735, 78.7734},
}

// SeedCorporations idempotently upserts the 25 corporations keyed by source_ref.
// Re-runnable every boot: it refreshes identity but never clobbers a TNGIS-synced
// boundary — the seed centroid is only applied while no polygon exists yet.
func (s *LocalBodyStore) SeedCorporations(ctx context.Context) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	n := 0
	for _, c := range seedCorporations {
		var districtID *int
		// Best-effort district link; a missing district leaves it NULL (self-heals
		// on the next boot once districts are seeded).
		_ = tx.QueryRow(ctx, `SELECT id FROM districts WHERE name = $1`, c.District).Scan(&districtID)
		if _, err := tx.Exec(ctx, `
			INSERT INTO local_bodies
				(name, name_local, kind, district_id, department_slug, source, source_ref, centroid, updated_at)
			VALUES ($1, $2, '`+LocalBodyCorporation+`', $3, '`+localBodyOwnerSlug+`', 'seed', $4,
			        ST_SetSRID(ST_MakePoint($5, $6), 4326), now())
			ON CONFLICT (source, source_ref) DO UPDATE SET
				name        = EXCLUDED.name,
				name_local  = EXCLUDED.name_local,
				kind        = EXCLUDED.kind,
				district_id = COALESCE(EXCLUDED.district_id, local_bodies.district_id),
				-- Keep the TNGIS polygon-derived centroid once we have a boundary.
				centroid    = CASE WHEN local_bodies.geom IS NULL THEN EXCLUDED.centroid ELSE local_bodies.centroid END,
				active      = TRUE,
				updated_at  = now()`,
			c.Name, c.NameLocal, districtID, c.SourceRef, c.Lng, c.Lat); err != nil {
			return 0, fmt.Errorf("seed corporation %s: %w", c.SourceRef, err)
		}
		n++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// LocalBodiesSeeded reports whether any local bodies exist yet.
func (s *LocalBodyStore) LocalBodiesSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM local_bodies`).Scan(&n)
	return n > 0, err
}

// LocalBodyRef is the lean display projection for a resolved local body.
type LocalBodyRef struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal,omitempty"`
	Kind      string `json:"kind"`
}

// LocalBodyInput is one body to upsert from a TNGIS sync. Geometry arrives as raw
// GeoJSON (polygon or multipolygon); the store normalises to MultiPolygon and
// derives the centroid in PostGIS so the importer stays geometry-agnostic.
type LocalBodyInput struct {
	SourceRef string
	Name      string
	NameLocal string
	Kind      string
	LGDCode   int
	GeomJSON  string
}

// UpsertLocalBodies writes a batch of TNGIS-sourced bodies. Boundary geometry is
// matched onto an existing hand-seeded corporation by normalised name first (so
// the 25 seeds gain real polygons without duplicating), otherwise a new
// source='tngis' row is inserted (municipalities / town panchayats). District is
// backfilled by point-in-polygon in a separate resolve pass, mirroring
// water_assets. Best-effort per row; returns the number processed.
func (s *LocalBodyStore) UpsertLocalBodies(ctx context.Context, inputs []LocalBodyInput) (matched, inserted int, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, err
	}
	defer tx.Rollback(ctx)
	for _, in := range inputs {
		if strings.TrimSpace(in.Name) == "" || in.GeomJSON == "" {
			continue
		}
		// 1) Backfill boundary onto a seeded corporation with the same normalised
		//    name (e.g. TNGIS "COIMBATORE" → seed "Coimbatore Corporation").
		var updated int
		if err := tx.QueryRow(ctx, `
			UPDATE local_bodies SET
				geom     = ST_Multi(ST_SetSRID(ST_GeomFromGeoJSON($1), 4326)),
				centroid = ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON($1), 4326)),
				lgd_code = COALESCE(NULLIF($3, 0), lgd_code),
				active   = TRUE,
				updated_at = now()
			WHERE source = 'seed'
			  AND replace(lower(name), ' corporation', '') = lower($2)
			RETURNING 1`, in.GeomJSON, NormalizeLocalBodyName(in.Name), in.LGDCode).Scan(&updated); err == nil {
			matched++
			continue
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return matched, inserted, fmt.Errorf("match local body %s: %w", in.Name, err)
		}
		// 2) Otherwise insert / refresh the TNGIS row.
		kind := in.Kind
		if kind == "" {
			kind = LocalBodyMunicipality
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO local_bodies
				(name, name_local, kind, department_slug, source, source_ref, lgd_code, geom, centroid, updated_at)
			VALUES ($1, $2, $3, '`+localBodyOwnerSlug+`', 'tngis', $4, NULLIF($5, 0),
			        ST_Multi(ST_SetSRID(ST_GeomFromGeoJSON($6), 4326)),
			        ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON($6), 4326)), now())
			ON CONFLICT (source, source_ref) DO UPDATE SET
				name       = EXCLUDED.name,
				name_local = CASE WHEN EXCLUDED.name_local <> '' THEN EXCLUDED.name_local ELSE local_bodies.name_local END,
				kind       = EXCLUDED.kind,
				lgd_code   = COALESCE(EXCLUDED.lgd_code, local_bodies.lgd_code),
				geom       = EXCLUDED.geom,
				centroid   = EXCLUDED.centroid,
				active     = TRUE,
				updated_at = now()`,
			in.Name, in.NameLocal, kind, in.SourceRef, in.LGDCode, in.GeomJSON); err != nil {
			return matched, inserted, fmt.Errorf("upsert local body %s: %w", in.SourceRef, err)
		}
		inserted++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, 0, err
	}
	return matched, inserted, nil
}

// ResolveLocalBodyJurisdiction backfills district_id from each body's boundary
// (or centroid) using taluk/district point-in-polygon, the same self-healing
// approach as water assets. Re-runnable; returns rows updated.
func (s *LocalBodyStore) ResolveLocalBodyJurisdiction(ctx context.Context) (int, error) {
	ct, err := s.pool.Exec(ctx, `
		WITH resolved AS (
			SELECT lb.id,
			       (SELECT d.id FROM districts d
			          WHERE d.geom IS NOT NULL
			            AND ST_Contains(d.geom, COALESCE(ST_Centroid(lb.geom), lb.centroid))
			          ORDER BY d.id LIMIT 1) AS district_id
			FROM local_bodies lb
			WHERE (lb.geom IS NOT NULL OR lb.centroid IS NOT NULL)
		)
		UPDATE local_bodies lb SET
			district_id = r.district_id,
			updated_at  = now()
		FROM resolved r
		WHERE lb.id = r.id
		  AND r.district_id IS NOT NULL
		  AND lb.district_id IS DISTINCT FROM r.district_id
		  AND lb.district_id IS NULL`)
	if err != nil {
		return 0, err
	}
	return int(ct.RowsAffected()), nil
}

// NormalizeLocalBodyName lowercases and trims a body name for fuzzy matching,
// dropping the trailing governance suffix so "COIMBATORE" and "Coimbatore
// Corporation" collide.
func NormalizeLocalBodyName(name string) string {
	n := strings.ToLower(strings.TrimSpace(name))
	for _, suffix := range []string{" corporation", " municipality", " municipal corporation", " town panchayat"} {
		n = strings.TrimSuffix(n, suffix)
	}
	return strings.TrimSpace(n)
}

// LocalBodySearchResult is one row of the local-body / ward picker search
// (admin responsible-official scoping). Label is the ready display string —
// "Ward 52 — Madurai Corporation (Madurai)".
type LocalBodySearchResult struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	NameLocal    string `json:"nameLocal,omitempty"`
	Kind         string `json:"kind"`
	ParentName   string `json:"parentName,omitempty"`
	DistrictName string `json:"districtName,omitempty"`
	Label        string `json:"label"`
}

// SearchLocalBodies finds ULBs and their wards by fuzzy name. Every query word
// must appear (in order) across the parent + own name, so "madurai 52" finds
// Madurai's Ward 52. Top-level bodies rank before wards.
func (s *LocalBodyStore) SearchLocalBodies(ctx context.Context, q string, limit int) ([]LocalBodySearchResult, error) {
	q = strings.TrimSpace(strings.ToLower(q))
	if q == "" {
		return []LocalBodySearchResult{}, nil
	}
	if limit <= 0 || limit > 50 {
		limit = 20
	}
	pattern := "%" + strings.Join(strings.Fields(q), "%") + "%"
	rows, err := s.pool.Query(ctx, `
		SELECT lb.id, lb.name, COALESCE(lb.name_local, ''), lb.kind,
			COALESCE(p.name, ''), COALESCE(d.name, '')
		FROM local_bodies lb
		LEFT JOIN local_bodies p ON p.id = lb.parent_id
		LEFT JOIN districts d ON d.id = lb.district_id
		WHERE lb.active AND (
			lower(lb.name) LIKE $1
			OR lower(COALESCE(p.name, '') || ' ' || lb.name) LIKE $1
			OR lower(lb.name || ' ' || COALESCE(p.name, '')) LIKE $1
		)
		ORDER BY (lb.kind = '`+LocalBodyWard+`'), lb.name, lb.id
		LIMIT $2`, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	items := []LocalBodySearchResult{}
	for rows.Next() {
		var r LocalBodySearchResult
		if err := rows.Scan(&r.ID, &r.Name, &r.NameLocal, &r.Kind, &r.ParentName, &r.DistrictName); err != nil {
			return nil, err
		}
		r.Label = r.Name
		if r.ParentName != "" {
			r.Label += " — " + r.ParentName
		}
		if r.DistrictName != "" {
			r.Label += " (" + r.DistrictName + ")"
		}
		items = append(items, r)
	}
	return items, rows.Err()
}

// wardBoundarySnapshot is the offline merged TNGIS ward registry: every urban
// local body outline (649 towns) plus 3,000+ ward polygons for the 76 ULBs the
// TNGIS layers map ward-by-ward (all 25 corporations incl. Chennai's 200 wards,
// plus the larger municipalities). Captured offline because the prod VPS is
// firewalled from the TNGIS GeoServer. Regenerate via scripts/ward-boundaries/
// (pull the two ward layers -> merge -> export).
//
//go:embed ward_boundaries_snapshot.json
var wardBoundarySnapshot []byte

// wardSnapshotDoc mirrors the JSON written by scripts/ward-boundaries/build.sh.
type wardSnapshotDoc struct {
	ULBs []struct {
		Key         string          `json:"key"` // LGD code, or name|districtLgd when LGD unknown
		Name        string          `json:"name"`
		LGD         int64           `json:"lgd"`
		Type        string          `json:"type"` // Corporation | Municipality | Town Panchayat
		District    string          `json:"district"`
		DistrictLGD int             `json:"districtLgd"`
		Geometry    json.RawMessage `json:"geometry"`
	} `json:"ulbs"`
	Wards []struct {
		ULBKey   string          `json:"ulbKey"`
		Ward     string          `json:"ward"` // ward number within the ULB, e.g. "52"
		WardLGD  string          `json:"wardLgd"`
		Zone     string          `json:"zone"` // corporation zone label, e.g. "Central Zone-III"
		Geometry json.RawMessage `json:"geometry"`
	} `json:"wards"`
}

// snapshotKindToLocalBodyKind maps the TNGIS ulb_type label to our kind constant.
func snapshotKindToLocalBodyKind(t string) string {
	switch {
	case strings.Contains(strings.ToLower(t), "corp"):
		return LocalBodyCorporation
	case strings.Contains(strings.ToLower(t), "town"):
		return LocalBodyTownPanch
	default:
		return LocalBodyMunicipality
	}
}

// WardSnapshotImported reports whether the embedded ward snapshot is already in
// local_bodies, so boot can skip the (heavy, one-time) import.
func (s *LocalBodyStore) WardSnapshotImported(ctx context.Context) (bool, error) {
	var snap wardSnapshotDoc
	if err := json.Unmarshal(wardBoundarySnapshot, &snap); err != nil {
		return false, fmt.Errorf("parse ward snapshot: %w", err)
	}
	var n int
	err := s.pool.QueryRow(ctx,
		`SELECT count(*) FROM local_bodies WHERE kind = '`+LocalBodyWard+`' AND source = 'wardsnap'`).Scan(&n)
	return n >= len(snap.Wards), err
}

// ImportWardSnapshot loads the embedded ward registry into local_bodies:
//
//  1. Every ULB entry is matched onto an existing top-level body — by LGD code,
//     then normalised name, then spatially (an existing row whose centroid lies
//     inside the snapshot outline; this is what pairs TNGIS "Chennai" with the
//     seeded "Greater Chennai Corporation"). A match only FILLS missing fields
//     (geom / lgd_code / district) so a TNGIS-synced boundary is never
//     clobbered; an unmatched entry is inserted as a new source='wardsnap' row.
//     Statewide outlines also upgrade local-body issue routing from the
//     25-corporation centroid heuristic to true containment for all 649 towns.
//  2. Every ward entry is upserted as a kind='ward' row under its parent ULB
//     (name "Ward N", ward_number, corporation zone, boundary polygon).
//
// Idempotent (keyed by source+source_ref); callers gate on WardSnapshotImported
// to keep reboots cheap. Returns counts of matched/inserted ULBs and wards.
func (s *LocalBodyStore) ImportWardSnapshot(ctx context.Context) (matchedULBs, insertedULBs, wards int, err error) {
	var snap wardSnapshotDoc
	if err := json.Unmarshal(wardBoundarySnapshot, &snap); err != nil {
		return 0, 0, 0, fmt.Errorf("parse ward snapshot: %w", err)
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, 0, 0, err
	}
	defer tx.Rollback(ctx)

	idByKey := make(map[string]int, len(snap.ULBs))
	for _, u := range snap.ULBs {
		if u.Name == "" || len(u.Geometry) == 0 {
			continue
		}
		geo := string(u.Geometry)
		var id int
		found := false
		// (a) LGD code — the strongest key.
		if u.LGD > 0 {
			if err := tx.QueryRow(ctx, `
				SELECT id FROM local_bodies
				WHERE kind <> '`+LocalBodyWard+`' AND lgd_code = $1
				ORDER BY (source = 'seed') DESC, id LIMIT 1`, u.LGD).Scan(&id); err == nil {
				found = true
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return matchedULBs, insertedULBs, wards, fmt.Errorf("match ULB %s by lgd: %w", u.Name, err)
			}
		}
		// (b) Normalised name.
		if !found {
			if err := tx.QueryRow(ctx, `
				SELECT id FROM local_bodies
				WHERE kind <> '`+LocalBodyWard+`'
				  AND replace(replace(replace(lower(name), ' corporation', ''), ' municipality', ''), ' town panchayat', '') = $1
				ORDER BY (source = 'seed') DESC, id LIMIT 1`, NormalizeLocalBodyName(u.Name)).Scan(&id); err == nil {
				found = true
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return matchedULBs, insertedULBs, wards, fmt.Errorf("match ULB %s by name: %w", u.Name, err)
			}
		}
		// (c) Spatial — an existing body whose centroid falls inside this outline.
		if !found {
			if err := tx.QueryRow(ctx, `
				SELECT id FROM local_bodies
				WHERE kind <> '`+LocalBodyWard+`' AND centroid IS NOT NULL
				  AND ST_Contains(ST_SetSRID(ST_GeomFromGeoJSON($1), 4326), centroid)
				ORDER BY (source = 'seed') DESC, id LIMIT 1`, geo).Scan(&id); err == nil {
				found = true
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return matchedULBs, insertedULBs, wards, fmt.Errorf("match ULB %s spatially: %w", u.Name, err)
			}
		}
		if found {
			// Fill-only: never overwrite a boundary or identity a live TNGIS sync owns.
			if _, err := tx.Exec(ctx, `
				UPDATE local_bodies SET
					geom        = COALESCE(geom, ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_SetSRID(ST_GeomFromGeoJSON($2), 4326)), 3))),
					centroid    = COALESCE(centroid, ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON($2), 4326))),
					lgd_code    = COALESCE(lgd_code, NULLIF($3, 0)),
					district_id = COALESCE(district_id, (SELECT d.id FROM districts d WHERE d.lgd_code = $4)),
					active      = TRUE,
					updated_at  = now()
				WHERE id = $1`, id, geo, u.LGD, u.DistrictLGD); err != nil {
				return matchedULBs, insertedULBs, wards, fmt.Errorf("fill ULB %s: %w", u.Name, err)
			}
			matchedULBs++
		} else {
			if err := tx.QueryRow(ctx, `
				INSERT INTO local_bodies
					(name, kind, district_id, department_slug, source, source_ref, lgd_code, geom, centroid, updated_at)
				VALUES ($1, $2, (SELECT d.id FROM districts d WHERE d.lgd_code = $3), '`+localBodyOwnerSlug+`',
				        'wardsnap', $4, NULLIF($5, 0),
				        ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_SetSRID(ST_GeomFromGeoJSON($6), 4326)), 3)),
				        ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON($6), 4326)), now())
				ON CONFLICT (source, source_ref) DO UPDATE SET
					name = EXCLUDED.name, kind = EXCLUDED.kind,
					geom = EXCLUDED.geom, centroid = EXCLUDED.centroid,
					active = TRUE, updated_at = now()
				RETURNING id`,
				u.Name, snapshotKindToLocalBodyKind(u.Type), u.DistrictLGD, "ulb:"+u.Key, u.LGD, geo).Scan(&id); err != nil {
				return matchedULBs, insertedULBs, wards, fmt.Errorf("insert ULB %s: %w", u.Name, err)
			}
			insertedULBs++
		}
		idByKey[u.Key] = id
	}

	// Ward rows, batched under their parent ULB.
	const chunk = 300
	for start := 0; start < len(snap.Wards); start += chunk {
		end := start + chunk
		if end > len(snap.Wards) {
			end = len(snap.Wards)
		}
		batch := &pgx.Batch{}
		queued := 0
		for _, w := range snap.Wards[start:end] {
			parent := idByKey[w.ULBKey]
			if parent == 0 || w.Ward == "" || len(w.Geometry) == 0 {
				continue
			}
			batch.Queue(`
				INSERT INTO local_bodies
					(name, name_local, kind, district_id, department_slug, source, source_ref,
					 parent_id, ward_number, zone_label, geom, centroid, updated_at)
				VALUES ('Ward ' || $1::text, 'வார்டு ' || $1::text, '`+LocalBodyWard+`',
				        (SELECT p.district_id FROM local_bodies p WHERE p.id = $2), '`+localBodyOwnerSlug+`',
				        'wardsnap', $3, $2, $1, $4,
				        ST_Multi(ST_CollectionExtract(ST_MakeValid(ST_SetSRID(ST_GeomFromGeoJSON($5), 4326)), 3)),
				        ST_Centroid(ST_SetSRID(ST_GeomFromGeoJSON($5), 4326)), now())
				ON CONFLICT (source, source_ref) DO UPDATE SET
					parent_id = EXCLUDED.parent_id, ward_number = EXCLUDED.ward_number,
					zone_label = EXCLUDED.zone_label, district_id = EXCLUDED.district_id,
					geom = EXCLUDED.geom, centroid = EXCLUDED.centroid,
					active = TRUE, updated_at = now()`,
				w.Ward, parent, "ward:"+w.ULBKey+":"+w.Ward, w.Zone, string(w.Geometry))
			queued++
		}
		br := tx.SendBatch(ctx, batch)
		for i := 0; i < queued; i++ {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return matchedULBs, insertedULBs, wards, fmt.Errorf("upsert ward batch: %w", err)
			}
		}
		br.Close()
		wards += queued
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, 0, 0, err
	}
	return matchedULBs, insertedULBs, wards, nil
}
