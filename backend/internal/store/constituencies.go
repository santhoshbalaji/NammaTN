package store

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/constituencydata"
)

// AssemblyConstituency is the API shape for one Legislative Assembly seat.
type AssemblyConstituency struct {
	ID           int    `json:"id"`
	Number       int    `json:"number"`
	Name         string `json:"name"`
	NameLocal    string `json:"nameLocal,omitempty"`
	Reservation  string `json:"reservation"`
	MLAName      string `json:"mlaName,omitempty"`
	MLAParty     string `json:"mlaParty,omitempty"`
	MLASource    string `json:"mlaSource,omitempty"`
	MLAPhotoURL  string `json:"mlaPhotoUrl,omitempty"`
	DistrictID   int    `json:"districtId,omitempty"`
	DistrictName string `json:"districtName,omitempty"`
}

// ConstituencyPortalMLA is the MLA branding shown on a per-constituency portal.
type ConstituencyPortalMLA struct {
	Name     string `json:"name,omitempty"`
	Party    string `json:"party,omitempty"`
	PhotoURL string `json:"photoUrl,omitempty"`
	Source   string `json:"source,omitempty"`
}

// ConstituencyPortalStats holds the public issue KPIs for one constituency. Uses
// the community-verification model: an issue counts as resolved once its fix is
// verified. Only publicly-visible issues are counted.
type ConstituencyPortalStats struct {
	Open     int `json:"open"`
	Resolved int `json:"resolved"`
	Total    int `json:"total"`
}

// ConstituencyPortal is the payload a subdomain portal boots from: the AC's
// identity, MLA branding and headline issue counts.
//
// Note the two ids: `id` is the assembly_constituencies row id — the value
// issues.ac_id FKs to, so it scopes issue queries (?acId=). `acNumber` is the
// ECI delimitation number, which the boundary layer keys on (?acNumber=). They
// are NOT interchangeable.
type ConstituencyPortal struct {
	ID          int    `json:"id"`
	ACNumber    int    `json:"acNumber"`
	Slug        string `json:"slug"`
	Name        string `json:"name"`
	NameLocal   string `json:"nameLocal,omitempty"`
	District    string `json:"district,omitempty"`
	DistrictID  int    `json:"districtId,omitempty"`
	Reservation string `json:"reservation"`
	HasBoundary bool   `json:"hasBoundary"`
	// Enabled is false for a real seat whose portal an admin hasn't turned on yet
	// — the client shows a branded "coming soon" rather than the full portal.
	Enabled bool                    `json:"enabled"`
	MLA     ConstituencyPortalMLA   `json:"mla"`
	Stats   ConstituencyPortalStats `json:"stats"`
}

// PortalBySlug resolves a portal subdomain slug to its constituency identity,
// MLA branding and public issue KPIs. Returns (nil, nil) when the slug is
// unknown so the caller can 404.
func (s *ConstituencyStore) PortalBySlug(ctx context.Context, slug string) (*ConstituencyPortal, error) {
	p := &ConstituencyPortal{}
	err := s.pool.QueryRow(ctx, `
		SELECT ac.id, ac.ac_number, COALESCE(ac.slug, ''), ac.name, COALESCE(ac.name_local, ''),
		       COALESCE(d.name, ''), COALESCE(ac.district_id, 0), ac.reservation,
		       COALESCE(ac.mla_name, ''), COALESCE(ac.mla_party, ''), COALESCE(ac.mla_photo_url, ''), COALESCE(ac.mla_source, ''),
		       ac.geom IS NOT NULL, ac.portal_enabled
		FROM assembly_constituencies ac
		LEFT JOIN districts d ON d.id = ac.district_id
		WHERE ac.slug = $1 AND ac.ac_number BETWEEN 1 AND 234`, slug).Scan(
		&p.ID, &p.ACNumber, &p.Slug, &p.Name, &p.NameLocal,
		&p.District, &p.DistrictID, &p.Reservation,
		&p.MLA.Name, &p.MLA.Party, &p.MLA.PhotoURL, &p.MLA.Source,
		&p.HasBoundary, &p.Enabled)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	// Public KPIs scoped to this AC (by row id — issues.ac_id). resolved = fix
	// verified (community model); open = everything else still public.
	if err := s.pool.QueryRow(ctx, `
		SELECT COUNT(*), COUNT(*) FILTER (WHERE fix_status = 'verified')
		FROM issues WHERE ac_id = $1 AND is_public`, p.ID).Scan(&p.Stats.Total, &p.Stats.Resolved); err != nil {
		return nil, err
	}
	p.Stats.Open = p.Stats.Total - p.Stats.Resolved
	return p, nil
}

// PointWithinAC reports whether (lat, lng) falls inside assembly constituency
// acID. It tests the street-accurate boundary (geom_detailed), falling back to
// the coarser geom, with a small tolerance (~165m) so a legitimate point right
// on the boundary isn't rejected over floating-point/simplification differences.
// Fail-open: returns true when the seat has no geometry or doesn't exist, so a
// missing boundary never blocks a report — this is a backstop for the portal
// report's client-side lock, not the primary gate.
func (s *ConstituencyStore) PointWithinAC(ctx context.Context, acID int, lat, lng float64) (bool, error) {
	var inside bool
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(
		         ST_DWithin(COALESCE(geom_detailed, geom),
		                    ST_SetSRID(ST_MakePoint($3, $2), 4326),
		                    0.0015),
		         TRUE)
		FROM assembly_constituencies
		WHERE id = $1`, acID, lat, lng).Scan(&inside)
	if errors.Is(err, pgx.ErrNoRows) {
		return true, nil // unknown AC — don't block here; FK/validation handles it
	}
	if err != nil {
		return false, err
	}
	return inside, nil
}

// PortalListItem is one live constituency portal, for the public switcher list.
type PortalListItem struct {
	ACNumber int    `json:"acNumber"`
	Slug     string `json:"slug"`
	Name     string `json:"name"`
	District string `json:"district,omitempty"`
}

// ListEnabledPortals returns every constituency whose portal an admin has turned
// on (has a slug + portal_enabled), for the scope switcher / "my constituency" jump.
func (s *ConstituencyStore) ListEnabledPortals(ctx context.Context) ([]PortalListItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ac.ac_number, ac.slug, ac.name, COALESCE(d.name, '')
		FROM assembly_constituencies ac
		LEFT JOIN districts d ON d.id = ac.district_id
		WHERE ac.portal_enabled AND ac.slug IS NOT NULL AND ac.ac_number BETWEEN 1 AND 234
		ORDER BY ac.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PortalListItem{}
	for rows.Next() {
		var it PortalListItem
		if err := rows.Scan(&it.ACNumber, &it.Slug, &it.Name, &it.District); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// PortalAdminItem is one row of the admin enable/disable grid over all 234 seats.
type PortalAdminItem struct {
	ACNumber   int    `json:"acNumber"`
	Slug       string `json:"slug"`
	Name       string `json:"name"`
	District   string `json:"district,omitempty"`
	MLAName    string `json:"mlaName,omitempty"`
	MLAParty   string `json:"mlaParty,omitempty"`
	Enabled    bool   `json:"enabled"`
	IssueTotal int    `json:"issueTotal"`
}

// ListPortalsAdmin returns every AC with its portal on/off state + public issue
// count, for the admin toggle grid.
func (s *ConstituencyStore) ListPortalsAdmin(ctx context.Context) ([]PortalAdminItem, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ac.ac_number, COALESCE(ac.slug, ''), ac.name, COALESCE(d.name, ''),
		       COALESCE(ac.mla_name, ''), COALESCE(ac.mla_party, ''), ac.portal_enabled,
		       COALESCE(ic.cnt, 0)
		FROM assembly_constituencies ac
		LEFT JOIN districts d ON d.id = ac.district_id
		LEFT JOIN (SELECT ac_id, count(*) cnt FROM issues WHERE is_public GROUP BY ac_id) ic ON ic.ac_id = ac.id
		ORDER BY ac.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PortalAdminItem{}
	for rows.Next() {
		var it PortalAdminItem
		if err := rows.Scan(&it.ACNumber, &it.Slug, &it.Name, &it.District, &it.MLAName, &it.MLAParty, &it.Enabled, &it.IssueTotal); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// SetPortalEnabled turns a constituency's portal on/off by ECI ac_number. Returns
// pgx.ErrNoRows when the seat is unknown so the caller can 404.
func (s *ConstituencyStore) SetPortalEnabled(ctx context.Context, acNumber int, enabled bool) error {
	tag, err := s.pool.Exec(ctx, `
		UPDATE assembly_constituencies SET portal_enabled = $2, updated_at = now()
		WHERE ac_number = $1`, acNumber, enabled)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	return nil
}

// ParliamentaryConstituency is the API shape for one Lok Sabha seat.
type ParliamentaryConstituency struct {
	Number      int    `json:"number"`
	Name        string `json:"name"`
	Reservation string `json:"reservation"`
	MPName      string `json:"mpName,omitempty"`
	MPParty     string `json:"mpParty,omitempty"`
	MPSource    string `json:"mpSource,omitempty"`
}

// DistrictRepresentatives is the payload for a district's elected representatives.
type DistrictRepresentatives struct {
	Assembly      []AssemblyConstituency      `json:"assembly"`
	Parliamentary []ParliamentaryConstituency `json:"parliamentary"`
}

// ElectionRecord is one synced winner (MLA or MP) from an external source.
type ElectionRecord struct {
	Constituency string `json:"constituency"`
	District     string `json:"district"` // optional, disambiguates same-named seats
	Name         string `json:"name"`
	Party        string `json:"party"`
	Source       string `json:"source"`
}

// ministerSource marks MLA names prefilled from the Council of Ministers list, so a
// later election sync can overwrite them but re-running the prefill won't clobber a sync.
const ministerSource = "Tamil Nadu Council of Ministers"

type ConstituencyStore struct {
	pool *pgxpool.Pool
}

func NewConstituencyStore(pool *pgxpool.Pool) *ConstituencyStore {
	return &ConstituencyStore{pool: pool}
}

func (s *ConstituencyStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS assembly_constituencies (
			id SERIAL PRIMARY KEY,
			ac_number INTEGER NOT NULL UNIQUE,
			name TEXT NOT NULL,
			name_local TEXT,
			district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			reservation TEXT NOT NULL DEFAULT 'GEN',
			mla_name TEXT,
			mla_party TEXT,
			mla_source TEXT,
			mla_photo_url TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE TABLE IF NOT EXISTS parliamentary_constituencies (
			id SERIAL PRIMARY KEY,
			pc_number INTEGER NOT NULL UNIQUE,
			name TEXT NOT NULL,
			reservation TEXT NOT NULL DEFAULT 'GEN',
			mp_name TEXT,
			mp_party TEXT,
			mp_source TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE TABLE IF NOT EXISTS pc_districts (
			pc_id INTEGER NOT NULL REFERENCES parliamentary_constituencies (id) ON DELETE CASCADE,
			district_id INTEGER NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
			PRIMARY KEY (pc_id, district_id)
		);
		CREATE INDEX IF NOT EXISTS idx_assembly_constituencies_district ON assembly_constituencies (district_id);
		CREATE INDEX IF NOT EXISTS idx_pc_districts_district ON pc_districts (district_id);
		-- mla_photo_url shipped after the table; ALTER brings existing volumes in line.
		ALTER TABLE assembly_constituencies ADD COLUMN IF NOT EXISTS mla_photo_url TEXT;
		-- URL slug for per-constituency portals (e.g. perambur.nammatn.in). Populated
		-- by BackfillSlugs; unique among non-null values so a subdomain maps to one AC.
		ALTER TABLE assembly_constituencies ADD COLUMN IF NOT EXISTS slug TEXT;
		CREATE UNIQUE INDEX IF NOT EXISTS idx_assembly_constituencies_slug
			ON assembly_constituencies (slug) WHERE slug IS NOT NULL;
		-- Per-constituency portal on/off. Opt-in: every seat is a branded
		-- "coming soon" until an admin flips it on (staged MLA rollout).
		ALTER TABLE assembly_constituencies ADD COLUMN IF NOT EXISTS portal_enabled BOOLEAN NOT NULL DEFAULT FALSE;`)
	return err
}

// BackfillSlugs derives a URL slug for every assembly constituency from its name,
// so per-constituency portals can be reached at {slug}.nammatn.in. Deterministic
// and idempotent: it only writes rows whose computed slug differs from the stored
// one, so re-running is a no-op once aligned. Slugs are unique — a bare name that
// repeats across districts (a handful do) is disambiguated by appending the
// district slug, and any residual collision by a numeric suffix. Returns the
// number of rows whose slug changed.
func (s *ConstituencyStore) BackfillSlugs(ctx context.Context) (int, error) {
	tag, err := s.pool.Exec(ctx, `
		WITH base AS (
			SELECT ac.id,
				TRIM(BOTH '-' FROM LOWER(REGEXP_REPLACE(ac.name, '[^a-z0-9]+', '-', 'gi'))) AS base_slug,
				TRIM(BOTH '-' FROM LOWER(REGEXP_REPLACE(COALESCE(d.name, ''), '[^a-z0-9]+', '-', 'gi'))) AS dist_slug
			FROM assembly_constituencies ac
			LEFT JOIN districts d ON d.id = ac.district_id
		),
		dup AS (
			SELECT base_slug FROM base GROUP BY base_slug HAVING count(*) > 1
		),
		resolved AS (
			SELECT b.id,
				CASE
					WHEN dup.base_slug IS NULL THEN b.base_slug
					WHEN NULLIF(b.dist_slug, '') IS NULL THEN b.base_slug
					ELSE b.base_slug || '-' || b.dist_slug
				END AS slug0
			FROM base b
			LEFT JOIN dup ON dup.base_slug = b.base_slug
		),
		final AS (
			SELECT id, slug0,
				row_number() OVER (PARTITION BY slug0 ORDER BY id) AS rn
			FROM resolved
		)
		UPDATE assembly_constituencies a
		SET slug = CASE WHEN f.rn = 1 THEN f.slug0 ELSE f.slug0 || '-' || f.rn END,
			updated_at = now()
		FROM final f
		WHERE a.id = f.id
		  AND NULLIF(f.slug0, '') IS NOT NULL
		  AND a.slug IS DISTINCT FROM (CASE WHEN f.rn = 1 THEN f.slug0 ELSE f.slug0 || '-' || f.rn END)`)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

func (s *ConstituencyStore) IsSeeded(ctx context.Context) (bool, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM assembly_constituencies`).Scan(&count)
	return count > 0, err
}

// ConstituencySeedResult reports how the curated structure matched the districts table.
type ConstituencySeedResult struct {
	Assembly      int
	ACUnmatched   []string // AC names with no matching district
	Parliamentary int
}

// Seed upserts the AC + PC structure (matched to districts by NormalizeName) without
// touching mla_name/mp_name, so re-seeding the structure preserves synced winners.
func (s *ConstituencyStore) Seed(ctx context.Context, acs []constituencydata.Assembly, pcs []constituencydata.Parliamentary) (*ConstituencySeedResult, error) {
	districtByName, err := s.districtLookup(ctx)
	if err != nil {
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	res := &ConstituencySeedResult{}
	for _, ac := range acs {
		var districtID any
		if id, ok := districtByName[NormalizeName(ac.District)]; ok {
			districtID = id
		} else {
			res.ACUnmatched = append(res.ACUnmatched, ac.Name)
		}
		reservation := ac.Reservation
		if reservation == "" {
			reservation = "GEN"
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO assembly_constituencies (ac_number, name, district_id, reservation, updated_at)
			VALUES ($1, $2, $3, $4, now())
			ON CONFLICT (ac_number) DO UPDATE SET
				name = EXCLUDED.name,
				district_id = EXCLUDED.district_id,
				reservation = EXCLUDED.reservation,
				updated_at = now()`,
			ac.Number, ac.Name, districtID, reservation); err != nil {
			return nil, err
		}
		res.Assembly++
	}

	for _, pc := range pcs {
		var pcID int
		if err := tx.QueryRow(ctx, `
			INSERT INTO parliamentary_constituencies (pc_number, name, updated_at)
			VALUES ($1, $2, now())
			ON CONFLICT (pc_number) DO UPDATE SET
				name = EXCLUDED.name,
				updated_at = now()
			RETURNING id`, pc.Number, pc.Name).Scan(&pcID); err != nil {
			return nil, err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM pc_districts WHERE pc_id = $1`, pcID); err != nil {
			return nil, err
		}
		for _, dName := range pc.Districts {
			if id, ok := districtByName[NormalizeName(dName)]; ok {
				if _, err := tx.Exec(ctx, `
					INSERT INTO pc_districts (pc_id, district_id) VALUES ($1, $2)
					ON CONFLICT DO NOTHING`, pcID, id); err != nil {
					return nil, err
				}
			}
		}
		res.Parliamentary++
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return res, nil
}

// ReconcileACNumbers brings an already-seeded database's assembly_constituencies.ac_number
// in line with the curated official ECI numbers (constituencydata.acNumberFor) and
// re-aligns the TNGIS boundary geometry to the corrected numbers. Existing volumes were
// seeded with a legacy surrogate numbering that did NOT match the TNGIS
// assembly_constituency_code, so every boundary had landed on the wrong-named row (and
// the GPS auto-detect returned the wrong constituency); this repairs it in place. Fresh
// DBs seed the correct numbers directly, so the pre-check finds nothing and it is a no-op.
//
// Matching is by (name, district) — the same key Seed uses — so it survives the id churn.
// It is transactional and idempotent: once aligned, re-running changes nothing. Returns
// the number of AC rows whose ac_number was corrected.
func (s *ConstituencyStore) ReconcileACNumbers(ctx context.Context, acs []constituencydata.Assembly) (int, error) {
	districtByName, err := s.districtLookup(ctx)
	if err != nil {
		return 0, err
	}
	// (name, district_id, eci) triples for ACs whose district resolves.
	names := make([]string, 0, len(acs))
	dids := make([]int, 0, len(acs))
	ecis := make([]int, 0, len(acs))
	for _, ac := range acs {
		did, ok := districtByName[NormalizeName(ac.District)]
		if !ok {
			continue
		}
		names = append(names, ac.Name)
		dids = append(dids, did)
		ecis = append(ecis, ac.Number)
	}

	// Cheap pre-check so aligned DBs (every fresh DB, and every boot after the first
	// reconcile) skip the renumber + geometry churn entirely.
	var mismatches int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*)
		FROM assembly_constituencies a
		JOIN (SELECT unnest($1::text[]) name, unnest($2::int[]) district_id, unnest($3::int[]) eci) v
		  ON a.name = v.name AND a.district_id = v.district_id
		WHERE a.ac_number IS DISTINCT FROM v.eci`, names, dids, ecis).Scan(&mismatches); err != nil {
		return 0, err
	}
	if mismatches == 0 {
		return 0, nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// Snapshot geometry keyed by its CURRENT ac_number. The TNGIS sync attaches each
	// polygon by assembly_constituency_code, so g.code identifies the ECI the polygon is.
	if _, err := tx.Exec(ctx, `CREATE TEMP TABLE _ac_geom ON COMMIT DROP AS
		SELECT ac_number AS code, geom FROM assembly_constituencies WHERE geom IS NOT NULL`); err != nil {
		return 0, err
	}
	// Two-phase renumber to dodge the UNIQUE(ac_number) constraint during the permutation:
	// park every row at a unique negative, then set the real ECI numbers.
	if _, err := tx.Exec(ctx, `UPDATE assembly_constituencies SET ac_number = -id`); err != nil {
		return 0, err
	}
	tag, err := tx.Exec(ctx, `
		UPDATE assembly_constituencies a
		SET ac_number = v.eci, updated_at = now()
		FROM (SELECT unnest($1::text[]) name, unnest($2::int[]) district_id, unnest($3::int[]) eci) v
		WHERE a.name = v.name AND a.district_id = v.district_id AND a.ac_number < 0`, names, dids, ecis)
	if err != nil {
		return 0, err
	}
	// Refuse to realign if any row was left unmatched (curated map drifted from the DB):
	// rolling back is safer than realigning geometry against a half-renumbered table.
	var orphans int
	if err := tx.QueryRow(ctx, `SELECT count(*) FROM assembly_constituencies WHERE ac_number < 0`).Scan(&orphans); err != nil {
		return 0, err
	}
	if orphans > 0 {
		return 0, fmt.Errorf("reconcile ac numbers: %d AC row(s) not covered by the curated map; aborted", orphans)
	}
	// Re-attach geometry to the corrected numbers. Rows with no source polygon (Kodumudi,
	// which TNGIS folds into Modakkurichi) are left without geometry.
	if _, err := tx.Exec(ctx, `
		UPDATE assembly_constituencies a SET geom = g.geom
		FROM _ac_geom g WHERE g.code = a.ac_number`); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE assembly_constituencies SET geom = NULL
		WHERE geom IS NOT NULL AND ac_number NOT IN (SELECT code FROM _ac_geom)`); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// PrefillMLAsFromMinisters fills mla_name/party for ACs whose name matches a sitting
// minister's constituency. Idempotent; never overwrites a row already set by a sync
// (only NULL names or rows still marked with ministerSource are touched).
func (s *ConstituencyStore) PrefillMLAsFromMinisters(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT name, party, constituency FROM government_officials WHERE COALESCE(constituency,'') <> ''`)
	if err != nil {
		return 0, err
	}
	type m struct{ name, party string }
	byConstituency := map[string]m{}
	for rows.Next() {
		var name, party, constituency string
		if err := rows.Scan(&name, &party, &constituency); err != nil {
			rows.Close()
			return 0, err
		}
		byConstituency[NormalizeName(constituency)] = m{name, party}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	acRows, err := s.pool.Query(ctx, `SELECT id, name FROM assembly_constituencies`)
	if err != nil {
		return 0, err
	}
	type ac struct {
		id   int
		name string
	}
	var acsList []ac
	for acRows.Next() {
		var a ac
		if err := acRows.Scan(&a.id, &a.name); err != nil {
			acRows.Close()
			return 0, err
		}
		acsList = append(acsList, a)
	}
	acRows.Close()
	if err := acRows.Err(); err != nil {
		return 0, err
	}

	batch := &pgx.Batch{}
	queued := 0
	for _, a := range acsList {
		if mm, ok := byConstituency[NormalizeName(a.name)]; ok {
			batch.Queue(`
				UPDATE assembly_constituencies
				SET mla_name = $2, mla_party = $3, mla_source = $4, updated_at = now()
				WHERE id = $1 AND (mla_name IS NULL OR mla_source = $4 OR COALESCE(mla_party,'') = '')`,
				a.id, mm.name, mm.party, ministerSource)
			queued++
		}
	}
	if queued == 0 {
		return 0, nil
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	n := 0
	for i := 0; i < queued; i++ {
		tag, err := br.Exec()
		if err != nil {
			return n, err
		}
		n += int(tag.RowsAffected())
	}
	return n, nil
}

// ReconcileOfficialMLAs keeps every seat in line with the official roster
// (constituencydata, checked against the Legislative Assembly and Election
// Commission). It is idempotent and safe on every boot:
//
//   - A seat the Assembly lists as vacant is marked "Vacant" only while the
//     member who resigned is still on record, so a by-election winner synced
//     later is never overwritten.
//   - Each seat gets its official photo (/mla-photos/{ac}.jpg) only while the
//     member on record is the one the photo was reviewed for; otherwise any
//     self-hosted photo is cleared, so a new member never shows a predecessor's face.
//
// It never changes a sitting member's name or party.
func (s *ConstituencyStore) ReconcileOfficialMLAs(ctx context.Context) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	changed := 0
	for _, v := range constituencydata.OfficialVacancies() {
		var name string
		err := tx.QueryRow(ctx, `SELECT COALESCE(mla_name,'') FROM assembly_constituencies WHERE ac_number=$1`, v.AC).Scan(&name)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return 0, err
		}
		if name == "" || referenceOfficerKey(name) != referenceOfficerKey(v.FormerMember) {
			continue
		}
		tag, err := tx.Exec(ctx, `UPDATE assembly_constituencies SET mla_name='Vacant', mla_party=NULL, mla_source=$2, mla_photo_url=NULL, updated_at=now() WHERE ac_number=$1`, v.AC, v.Source)
		if err != nil {
			return 0, err
		}
		changed += int(tag.RowsAffected())
	}

	rows, err := tx.Query(ctx, `SELECT id, ac_number, COALESCE(mla_name,''), COALESCE(mla_photo_url,'') FROM assembly_constituencies`)
	if err != nil {
		return 0, err
	}
	type photoUpdate struct {
		id  int
		url string
	}
	updates := []photoUpdate{}
	photos := constituencydata.OfficialMLAPhotos()
	for rows.Next() {
		var id, ac int
		var name, photo string
		if err = rows.Scan(&id, &ac, &name, &photo); err != nil {
			rows.Close()
			return 0, err
		}
		url := photo
		if p, ok := photos[ac]; ok && name != "" && referenceOfficerKey(name) == referenceOfficerKey(p.Member) {
			url = fmt.Sprintf("/mla-photos/%d.jpg", ac)
		} else if strings.HasPrefix(photo, "/mla-photos/") {
			url = ""
		}
		if url != photo {
			updates = append(updates, photoUpdate{id, url})
		}
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return 0, err
	}
	for _, u := range updates {
		if _, err = tx.Exec(ctx, `UPDATE assembly_constituencies SET mla_photo_url=NULLIF($2,''), updated_at=now() WHERE id=$1`, u.id, u.url); err != nil {
			return 0, err
		}
	}
	return changed + len(updates), tx.Commit(ctx)
}

// ListByDistrictSlug returns the ACs (and the PCs that cover the district) for a slug.
func (s *ConstituencyStore) ListByDistrictSlug(ctx context.Context, slug string) (*DistrictRepresentatives, error) {
	out := &DistrictRepresentatives{Assembly: []AssemblyConstituency{}, Parliamentary: []ParliamentaryConstituency{}}

	acRows, err := s.pool.Query(ctx, `
		SELECT ac.id, ac.ac_number, ac.name, COALESCE(ac.name_local,''), ac.reservation,
			COALESCE(ac.mla_name,''), COALESCE(ac.mla_party,''), COALESCE(ac.mla_source,''),
			COALESCE(ac.mla_photo_url,'')
		FROM assembly_constituencies ac
		JOIN districts d ON d.id = ac.district_id
		WHERE `+slugExpr+` = $1 AND ac.ac_number BETWEEN 1 AND 234
		ORDER BY ac.name`, slug)
	if err != nil {
		return nil, err
	}
	defer acRows.Close()
	for acRows.Next() {
		var a AssemblyConstituency
		if err := acRows.Scan(&a.ID, &a.Number, &a.Name, &a.NameLocal, &a.Reservation, &a.MLAName, &a.MLAParty, &a.MLASource, &a.MLAPhotoURL); err != nil {
			return nil, err
		}
		out.Assembly = append(out.Assembly, a)
	}
	if err := acRows.Err(); err != nil {
		return nil, err
	}

	pcRows, err := s.pool.Query(ctx, `
		SELECT DISTINCT pc.pc_number, pc.name, pc.reservation,
			COALESCE(pc.mp_name,''), COALESCE(pc.mp_party,''), COALESCE(pc.mp_source,'')
		FROM parliamentary_constituencies pc
		JOIN pc_districts pcd ON pcd.pc_id = pc.id
		JOIN districts d ON d.id = pcd.district_id
		WHERE `+slugExpr+` = $1
		ORDER BY pc.name`, slug)
	if err != nil {
		return nil, err
	}
	defer pcRows.Close()
	for pcRows.Next() {
		var p ParliamentaryConstituency
		if err := pcRows.Scan(&p.Number, &p.Name, &p.Reservation, &p.MPName, &p.MPParty, &p.MPSource); err != nil {
			return nil, err
		}
		out.Parliamentary = append(out.Parliamentary, p)
	}
	return out, pcRows.Err()
}

// SyncAssembly updates MLA name/party for ACs matched by normalized constituency name.
func (s *ConstituencyStore) SyncAssembly(ctx context.Context, records []ElectionRecord) (int, error) {
	return s.syncWinners(ctx, records, true)
}

// SyncParliamentary updates MP name/party for PCs matched by normalized name.
func (s *ConstituencyStore) SyncParliamentary(ctx context.Context, records []ElectionRecord) (int, error) {
	return s.syncWinners(ctx, records, false)
}

func (s *ConstituencyStore) syncWinners(ctx context.Context, records []ElectionRecord, assembly bool) (int, error) {
	table, nameCol, partyCol, srcCol := "assembly_constituencies", "mla_name", "mla_party", "mla_source"
	if !assembly {
		table, nameCol, partyCol, srcCol = "parliamentary_constituencies", "mp_name", "mp_party", "mp_source"
	}

	// Build lookups: a name→ids map (a name may be shared by seats in different
	// districts, e.g. the two "Tirupattur" ACs) plus, for assembly, a precise
	// district+name→id map. Matching prefers district+name, then falls back to a
	// name match only when it's unambiguous — so seats whose seeded district differs
	// from Wikipedia's still match by their (unique) name.
	idByName := map[string][]int{}
	idByDistrictName := map[string]int{}
	var rows pgx.Rows
	var err error
	if assembly {
		rows, err = s.pool.Query(ctx, `
			SELECT ac.id, ac.name, COALESCE(d.name, '')
			FROM assembly_constituencies ac LEFT JOIN districts d ON d.id = ac.district_id`)
	} else {
		rows, err = s.pool.Query(ctx, `SELECT id, name, '' FROM `+table)
	}
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var id int
		var name, district string
		if err := rows.Scan(&id, &name, &district); err != nil {
			rows.Close()
			return 0, err
		}
		nn := NormalizeName(name)
		idByName[nn] = append(idByName[nn], id)
		if district != "" {
			idByDistrictName[NormalizeName(district)+"|"+nn] = id
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	batch := &pgx.Batch{}
	queued := 0
	for _, r := range records {
		if r.Name == "" {
			continue
		}
		id, ok := 0, false
		if r.District != "" {
			if v, found := idByDistrictName[NormalizeName(r.District)+"|"+NormalizeName(r.Constituency)]; found {
				id, ok = v, true
			}
		}
		if !ok {
			if ids := idByName[NormalizeName(r.Constituency)]; len(ids) == 1 {
				id, ok = ids[0], true
			}
		}
		if !ok {
			continue
		}
		source := r.Source
		if source == "" {
			source = "election sync"
		}
		batch.Queue(`UPDATE `+table+` SET `+nameCol+` = $2, `+partyCol+` = $3, `+srcCol+` = $4, updated_at = now() WHERE id = $1`,
			id, r.Name, r.Party, source)
		queued++
	}
	if queued == 0 {
		return 0, nil
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	n := 0
	for i := 0; i < queued; i++ {
		tag, err := br.Exec()
		if err != nil {
			return n, err
		}
		n += int(tag.RowsAffected())
	}
	return n, nil
}

// ListByDistrictID returns all assembly constituencies for a given district id,
// ordered by ac_number. Used by the profile page to populate the AC dropdown.
func (s *ConstituencyStore) ListByDistrictID(ctx context.Context, districtID int) ([]AssemblyConstituency, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, ac_number, name, COALESCE(name_local,''), reservation,
		       COALESCE(mla_name,''), COALESCE(mla_party,'')
		FROM assembly_constituencies
		WHERE district_id = $1 AND ac_number BETWEEN 1 AND 234
		ORDER BY ac_number`, districtID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AssemblyConstituency
	for rows.Next() {
		var a AssemblyConstituency
		if err := rows.Scan(&a.ID, &a.Number, &a.Name, &a.NameLocal, &a.Reservation, &a.MLAName, &a.MLAParty); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if out == nil {
		out = []AssemblyConstituency{}
	}
	return out, rows.Err()
}

// GetByID returns one assembly constituency (with its district) by numeric id, or
// pgx.ErrNoRows if it doesn't exist. Used by the /home aggregator to resolve the
// MLA (and the district, to also resolve the MP) when only acId is given.
func (s *ConstituencyStore) GetByID(ctx context.Context, acID int) (*AssemblyConstituency, error) {
	var a AssemblyConstituency
	err := s.pool.QueryRow(ctx, `
		SELECT ac.id, ac.ac_number, ac.name, COALESCE(ac.name_local,''), ac.reservation,
		       COALESCE(ac.mla_name,''), COALESCE(ac.mla_party,''),
		       COALESCE(ac.district_id,0), COALESCE(d.name,'')
		FROM assembly_constituencies ac
		LEFT JOIN districts d ON d.id = ac.district_id
		WHERE ac.id = $1 AND ac.ac_number BETWEEN 1 AND 234`, acID).Scan(
		&a.ID, &a.Number, &a.Name, &a.NameLocal, &a.Reservation,
		&a.MLAName, &a.MLAParty, &a.DistrictID, &a.DistrictName)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// MPByDistrictID returns the (first) parliamentary constituency covering a
// district id, or an empty ParliamentaryConstituency if none is mapped. Mirrors
// the district-scoped half of ListByDistrictSlug, keyed by id instead of slug —
// used by the /home aggregator alongside GetByID.
func (s *ConstituencyStore) MPByDistrictID(ctx context.Context, districtID int) (*ParliamentaryConstituency, error) {
	var p ParliamentaryConstituency
	err := s.pool.QueryRow(ctx, `
		SELECT pc.pc_number, pc.name, pc.reservation,
			COALESCE(pc.mp_name,''), COALESCE(pc.mp_party,''), COALESCE(pc.mp_source,'')
		FROM parliamentary_constituencies pc
		JOIN pc_districts pcd ON pcd.pc_id = pc.id
		WHERE pcd.district_id = $1
		ORDER BY pc.name
		LIMIT 1`, districtID).Scan(&p.Number, &p.Name, &p.Reservation, &p.MPName, &p.MPParty, &p.MPSource)
	if err != nil {
		return nil, err
	}
	return &p, nil
}

// ListAll returns every assembly constituency with its district, for the report
// form's mandatory constituency picker (manual selection without GPS).
func (s *ConstituencyStore) ListAll(ctx context.Context) ([]AssemblyConstituency, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ac.id, ac.ac_number, ac.name, COALESCE(ac.name_local,''), ac.reservation,
		       COALESCE(ac.mla_name,''), COALESCE(ac.mla_party,''),
		       COALESCE(ac.district_id,0), COALESCE(d.name,'')
		FROM assembly_constituencies ac
		LEFT JOIN districts d ON d.id = ac.district_id
		WHERE ac.ac_number BETWEEN 1 AND 234
		ORDER BY d.name NULLS LAST, ac.ac_number`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AssemblyConstituency
	for rows.Next() {
		var a AssemblyConstituency
		if err := rows.Scan(&a.ID, &a.Number, &a.Name, &a.NameLocal, &a.Reservation,
			&a.MLAName, &a.MLAParty, &a.DistrictID, &a.DistrictName); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	if out == nil {
		out = []AssemblyConstituency{}
	}
	return out, rows.Err()
}

// PCOption is a parliamentary constituency for the admin MP-assignment picker.
type PCOption struct {
	ID      int    `json:"id"`
	Number  int    `json:"number"`
	Name    string `json:"name"`
	MPName  string `json:"mpName,omitempty"`
	MPParty string `json:"mpParty,omitempty"`
}

// ListAllPCs returns every parliamentary constituency (with id) for the picker.
func (s *ConstituencyStore) ListAllPCs(ctx context.Context) ([]PCOption, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, pc_number, name, COALESCE(mp_name,''), COALESCE(mp_party,'')
		FROM parliamentary_constituencies ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PCOption
	for rows.Next() {
		var p PCOption
		if err := rows.Scan(&p.ID, &p.Number, &p.Name, &p.MPName, &p.MPParty); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	if out == nil {
		out = []PCOption{}
	}
	return out, rows.Err()
}

func (s *ConstituencyStore) districtLookup(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name FROM districts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[NormalizeName(name)] = id
	}
	return out, rows.Err()
}
