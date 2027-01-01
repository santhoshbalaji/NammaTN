package store

import (
	"context"
	"encoding/json"
	"errors"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/policedata"
)

// enrichOfficer fills derived display fields on a scanned officer (the rank
// abbreviation from its designation).
func enrichOfficer(o *PoliceOfficer) {
	o.RankAbbr = policedata.RankAbbr(o.Designation)
}

// PoliceStore manages the Tamil Nadu Police units and officers, mirroring the
// official citizen-portal contact directory (police.tn.gov.in).
type PoliceStore struct {
	pool *pgxpool.Pool
}

func NewPoliceStore(pool *pgxpool.Pool) *PoliceStore {
	return &PoliceStore{pool: pool}
}

// EnsureSchema idempotently creates the police tables (and drops the earlier
// guessed zone/range model) so existing DB volumes match a fresh db/init run.
func (s *PoliceStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		DROP TABLE IF EXISTS police_unit_officers;
		DROP TABLE IF EXISTS police_districts;
		DROP TABLE IF EXISTS police_ranges;
		DROP TABLE IF EXISTS police_zones;

		CREATE TABLE IF NOT EXISTS police_units (
			id                  SERIAL PRIMARY KEY,
			org_id              TEXT NOT NULL UNIQUE,
			name                TEXT NOT NULL,
			unit_type           TEXT NOT NULL DEFAULT 'District',
			revenue_district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			sort_order          INTEGER NOT NULL DEFAULT 0,
			created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_police_units_type    ON police_units (unit_type);
		CREATE INDEX IF NOT EXISTS idx_police_units_revenue ON police_units (revenue_district_id);
		-- Richer taxonomy: the wing category + display abbreviation + friendly name,
		-- and the zone (for district offices). Classified from the org name at sync.
		ALTER TABLE police_units ADD COLUMN IF NOT EXISTS category     TEXT NOT NULL DEFAULT '';
		ALTER TABLE police_units ADD COLUMN IF NOT EXISTS abbreviation TEXT NOT NULL DEFAULT '';
		ALTER TABLE police_units ADD COLUMN IF NOT EXISTS display_name TEXT NOT NULL DEFAULT '';
		ALTER TABLE police_units ADD COLUMN IF NOT EXISTS zone         TEXT NOT NULL DEFAULT '';
		-- A second portal organisation with the same name + unit type is kept (its
		-- official org_id stays traceable) but hidden behind the main office; see
		-- policedata.DuplicateUnits / HideDuplicateUnits.
		ALTER TABLE police_units ADD COLUMN IF NOT EXISTS duplicate_of  INTEGER REFERENCES police_units (id) ON DELETE SET NULL;
		ALTER TABLE police_units ADD COLUMN IF NOT EXISTS hidden_reason TEXT NOT NULL DEFAULT '';
		-- The public Contact Us block (police.tn.gov.in citizenportal/contact-us)
		-- this unit is: the source of the unit and of its officers.
		ALTER TABLE police_units ADD COLUMN IF NOT EXISTS public_section_code TEXT;
		CREATE UNIQUE INDEX IF NOT EXISTS uq_police_units_public_section ON police_units (public_section_code);

		CREATE TABLE IF NOT EXISTS police_officers (
			id             SERIAL PRIMARY KEY,
			unit_id        INTEGER NOT NULL REFERENCES police_units (id) ON DELETE CASCADE,
			name           TEXT NOT NULL,
			designation    TEXT NOT NULL DEFAULT '',
			rank_order     INTEGER NOT NULL DEFAULT 99,
			is_command     BOOLEAN NOT NULL DEFAULT FALSE,
			is_ips         BOOLEAN NOT NULL DEFAULT FALSE,
			station        TEXT,
			taluk_id       INTEGER REFERENCES taluks (id) ON DELETE SET NULL,
			police_station TEXT,
			phone          TEXT,
			email          TEXT,
			address        TEXT,
			officer_id     INTEGER REFERENCES ais_officers (id) ON DELETE SET NULL,
			sort_order     INTEGER NOT NULL DEFAULT 0,
			updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		-- Existing volumes (table pre-dates the station layer): add the columns.
		ALTER TABLE police_officers ADD COLUMN IF NOT EXISTS station  TEXT;
		ALTER TABLE police_officers ADD COLUMN IF NOT EXISTS taluk_id INTEGER REFERENCES taluks (id) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_police_officers_unit    ON police_officers (unit_id);
		CREATE INDEX IF NOT EXISTS idx_police_officers_command ON police_officers (is_command);
		CREATE INDEX IF NOT EXISTS idx_police_officers_officer ON police_officers (officer_id);
		CREATE INDEX IF NOT EXISTS idx_police_officers_taluk   ON police_officers (taluk_id);
		CREATE INDEX IF NOT EXISTS idx_police_officers_station ON police_officers (station);

		-- First-class police stations: the citizen-facing, mappable, linkable unit.
		-- Sourced from OpenStreetMap (coordinates), with district/taluk resolved by
		-- PostGIS point-in-polygon and the parent unit linked by district. Unlike the
		-- officer-derived station view, these carry a stable id so an issue can be
		-- routed to (or reported about) a specific station.
		CREATE TABLE IF NOT EXISTS police_stations (
			id           SERIAL PRIMARY KEY,
			source_key   TEXT NOT NULL UNIQUE,
			name         TEXT NOT NULL,
			name_local   TEXT NOT NULL DEFAULT '',
			station_type TEXT NOT NULL DEFAULT 'law_and_order',
			unit_id      INTEGER REFERENCES police_units (id) ON DELETE SET NULL,
			district_id  INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			taluk_id     INTEGER REFERENCES taluks (id) ON DELETE SET NULL,
			address      TEXT NOT NULL DEFAULT '',
			phone        TEXT NOT NULL DEFAULT '',
			email        TEXT NOT NULL DEFAULT '',
			latitude     DOUBLE PRECISION,
			longitude    DOUBLE PRECISION,
			geom         geometry(Point, 4326),
			source       TEXT NOT NULL DEFAULT 'osm',
			created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at   TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_police_stations_district ON police_stations (district_id);
		CREATE INDEX IF NOT EXISTS idx_police_stations_taluk    ON police_stations (taluk_id);
		CREATE INDEX IF NOT EXISTS idx_police_stations_type     ON police_stations (station_type);
		CREATE INDEX IF NOT EXISTS idx_police_stations_geom     ON police_stations USING GIST (geom);

		-- Best-effort link from an officer to the physical station they're posted at
		-- (the portal directory has no station id, so this is filled by name-reconcile;
		-- soft reference, added after police_stations exists).
		ALTER TABLE police_officers ADD COLUMN IF NOT EXISTS police_station_id INTEGER;
		CREATE INDEX IF NOT EXISTS idx_police_officers_pstation ON police_officers (police_station_id) WHERE police_station_id IS NOT NULL;
		-- How the station link was established: 'exact' | 'normalized' | 'global' | 'unmatched'.
		-- '' means the reconcile has not yet run for this officer.
		ALTER TABLE police_officers ADD COLUMN IF NOT EXISTS station_match_method TEXT NOT NULL DEFAULT '';

		-- Second entries of a station, merged into the one that stays
		-- (police_station_merges.go), with the whole removed row.
		CREATE TABLE IF NOT EXISTS police_station_merges (
			old_id     INTEGER PRIMARY KEY,
			station_id INTEGER NOT NULL,
			old_row    JSONB NOT NULL,
			merged_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		);

		-- Places that are not police stations (police_places_hidden.go), with the
		-- whole row, so each can come back.
		CREATE TABLE IF NOT EXISTS police_places_hidden (
			old_id     INTEGER PRIMARY KEY,
			source_key TEXT NOT NULL UNIQUE,
			old_row    JSONB NOT NULL,
			hidden_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		);

		-- Where a removed office's page now lives (police_redirects.go): Google
		-- keeps ranking /police/offices/<id> after the unit is gone, so the URL
		-- answers a 301 to the office (or structure page) that covers it.
		CREATE TABLE IF NOT EXISTS police_office_redirects (
			old_id      INTEGER PRIMARY KEY,
			old_name    TEXT NOT NULL DEFAULT '',
			target_path TEXT NOT NULL,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
		);`)
	return err
}

// DistrictKeyMap returns NormalizeName(district name) → districts.id, for
// linking police units to revenue districts during sync.
func (s *PoliceStore) DistrictKeyMap(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name FROM districts`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[string]int{}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		m[NormalizeName(name)] = id
	}
	return m, rows.Err()
}

// ---- Sync write model ----

// PoliceUnitInput is one organisation discovered from the portal.
type PoliceUnitInput struct {
	OrgID             string
	Name              string
	UnitType          string
	Category          string // wing taxonomy key (district | crime_branch | …)
	Abbreviation      string // display abbreviation (CB-CID, EOW, …); "" for plain district/city
	DisplayName       string // friendly expansion; "" when uncertain
	Zone              string // North | West | Central | South (district offices)
	RevenueDistrictID int    // 0 when unmatched
	SortOrder         int
}

// PoliceOfficerInput is one officer row in a unit's contact grid.
type PoliceOfficerInput struct {
	Name          string
	Designation   string
	RankOrder     int
	IsCommand     bool
	IsIPS         bool
	Station       string // sub-unit / police station (the grid's unitName)
	TalukID       int    // resolved from the address; 0 when unmatched
	PoliceStation string
	Address       string
	SortOrder     int
}

// ReplaceOfficers wholesale-replaces a unit's officers (the portal is
// authoritative, so a sync mirrors its current roster exactly).
// CorrectImplausibleRanks fixes stored officers whose source designation is a
// state-level rank (DGP/ADGP/IGP/DIG) but whose posting is station-level (see
// policedata.PlausibleDesignation). Idempotent: corrected rows drop below rank 4.
// The source's wording is kept in source_designation for audit.
func (s *PoliceStore) CorrectImplausibleRanks(ctx context.Context) (int, error) {
	if _, err := s.pool.Exec(ctx, `ALTER TABLE police_officers ADD COLUMN IF NOT EXISTS source_designation TEXT`); err != nil {
		return 0, err
	}
	rows, err := s.pool.Query(ctx, `SELECT id, designation, COALESCE(station,'') FROM police_officers WHERE rank_order <= 4`)
	if err != nil {
		return 0, err
	}
	type fix struct {
		id       int
		from, to string
	}
	var fixes []fix
	for rows.Next() {
		var id int
		var d, st string
		if err := rows.Scan(&id, &d, &st); err != nil {
			rows.Close()
			return 0, err
		}
		if to, ok := policedata.PlausibleDesignation(d, st); ok {
			fixes = append(fixes, fix{id, d, to})
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	for _, f := range fixes {
		rank := policedata.RankOrder(f.to)
		if _, err := s.pool.Exec(ctx, `UPDATE police_officers SET designation=$2, rank_order=$3, is_command=$4,
			source_designation=COALESCE(source_designation,$5), updated_at=now() WHERE id=$1`,
			f.id, f.to, rank, policedata.IsCommand(rank), f.from); err != nil {
			return 0, err
		}
	}
	// Re-derive rank_order for DIG rows mis-ranked as IGP by the old matcher.
	if _, err := s.pool.Exec(ctx, `UPDATE police_officers SET rank_order=4 WHERE rank_order=3 AND upper(designation) LIKE '%DEPUTY INSPECTOR GENERAL%'`); err != nil {
		return 0, err
	}
	// Rows stored before RankOrder read abbreviated posts ("ADGP Operations").
	unranked, err := s.pool.Query(ctx, `SELECT DISTINCT designation FROM police_officers WHERE rank_order = 99`)
	if err != nil {
		return 0, err
	}
	desigs, err := pgx.CollectRows(unranked, pgx.RowTo[string])
	if err != nil {
		return 0, err
	}
	for _, d := range desigs {
		rank := policedata.RankOrder(d)
		if rank == 99 {
			continue
		}
		if _, err := s.pool.Exec(ctx, `UPDATE police_officers SET rank_order=$2, is_command=$3, updated_at=now()
			WHERE rank_order=99 AND designation=$1`, d, rank, policedata.IsCommand(rank)); err != nil {
			return 0, err
		}
	}
	return len(fixes), nil
}

func (s *PoliceStore) ReplaceOfficers(ctx context.Context, unitID int, officers []PoliceOfficerInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM police_officers WHERE unit_id = $1`, unitID); err != nil {
		return 0, err
	}
	n := 0
	for _, o := range officers {
		if strings.TrimSpace(o.Name) == "" {
			continue
		}
		var talukParam *int
		if o.TalukID != 0 {
			talukParam = &o.TalukID
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO police_officers
				(unit_id, name, designation, rank_order, is_command, is_ips,
				 station, taluk_id, police_station, address, sort_order, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6, NULLIF($7,''), $8, NULLIF($9,''), NULLIF($10,''), $11, now())`,
			unitID, o.Name, o.Designation, o.RankOrder, o.IsCommand, o.IsIPS,
			o.Station, talukParam, o.PoliceStation, o.Address, o.SortOrder); err != nil {
			return 0, err
		}
		n++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// DataRefreshApplied reports whether a one-time data rebuild (recorded in
// reference_data_refreshes, shared with the reviewed reference snapshots) has
// run.
func (s *PoliceStore) DataRefreshApplied(ctx context.Context, version string) (bool, error) {
	if _, err := s.pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS reference_data_refreshes (version TEXT PRIMARY KEY, checked_on DATE NOT NULL, sources JSONB NOT NULL, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return false, err
	}
	var done bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reference_data_refreshes WHERE version=$1)`, version).Scan(&done)
	return done, err
}

// RecordDataRefresh marks a one-time data rebuild as done.
func (s *PoliceStore) RecordDataRefresh(ctx context.Context, version string, sources []string) error {
	b, err := json.Marshal(sources)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO reference_data_refreshes(version,checked_on,sources) VALUES($1,CURRENT_DATE,$2) ON CONFLICT(version) DO NOTHING`, version, b)
	return err
}

// PoliceUnitRef is an existing unit, as the public-unit sync sees it.
type PoliceUnitRef struct {
	ID                int
	Name              string
	Section           string // public_section_code; "" until the sync adopts it
	Hidden            bool   // hidden behind a same-name main office
	Officers          int
	RevenueDistrictID int
	Zone              string
}

// UnitRefs lists every unit for the public-unit sync.
func (s *PoliceStore) UnitRefs(ctx context.Context) ([]PoliceUnitRef, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.name, COALESCE(u.public_section_code,''), u.duplicate_of IS NOT NULL,
		       (SELECT count(*) FROM police_officers o WHERE o.unit_id = u.id),
		       COALESCE(u.revenue_district_id,0), u.zone
		FROM police_units u ORDER BY u.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []PoliceUnitRef
	for rows.Next() {
		var r PoliceUnitRef
		if err := rows.Scan(&r.ID, &r.Name, &r.Section, &r.Hidden, &r.Officers, &r.RevenueDistrictID, &r.Zone); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// PublicUnitInput is one police unit taken from a public Contact Us block.
// AdoptID is the existing unit that becomes it (keeping its id, page URL,
// station links and staff assignments); 0 creates a new unit.
type PublicUnitInput struct {
	PoliceUnitInput
	Section string
	AdoptID int
}

// PublicUnitsResult reports ApplyPublicUnits.
type PublicUnitsResult struct {
	IDs        map[string]int // section code → unit id
	Created    int
	Removed    int
	Reassigned int      // staff assignments moved to the unit that now covers them
	Kept       []string // units with no public block kept for active staff assignments
}

// ApplyPublicUnits makes the police units exactly the public Contact Us
// blocks, in one transaction. Every other unit is removed with its officers.
// Before that, staff assignments on it move to the unit of the block that
// covers it (familyOf: unit id → section code, e.g. a CB-CID branch → CB CID);
// a unit that still has active assignments is kept and reported.
func (s *PoliceStore) ApplyPublicUnits(ctx context.Context, units []PublicUnitInput, familyOf map[int]string) (PublicUnitsResult, error) {
	res := PublicUnitsResult{IDs: map[string]int{}}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer tx.Rollback(ctx)
	for _, u := range units {
		var rev *int
		if u.RevenueDistrictID != 0 {
			rev = &u.RevenueDistrictID
		}
		var id int
		var inserted bool
		if u.AdoptID != 0 {
			if _, err := tx.Exec(ctx, `UPDATE police_units SET public_section_code = NULL WHERE public_section_code = $1 AND id <> $2`, u.Section, u.AdoptID); err != nil {
				return res, err
			}
			err = tx.QueryRow(ctx, `
				UPDATE police_units SET public_section_code = $2, name = $3, unit_type = $4, category = $5,
					abbreviation = $6, display_name = $7, zone = $8, revenue_district_id = $9, sort_order = $10,
					duplicate_of = NULL, hidden_reason = '', updated_at = now()
				WHERE id = $1 RETURNING id`,
				u.AdoptID, u.Section, u.Name, u.UnitType, u.Category, u.Abbreviation, u.DisplayName, u.Zone, rev, u.SortOrder).Scan(&id)
		} else {
			err = tx.QueryRow(ctx, `
				INSERT INTO police_units (org_id, public_section_code, name, unit_type, category, abbreviation, display_name, zone, revenue_district_id, sort_order)
				VALUES ('public:' || $1::text, $1, $2, $3, $4, $5, $6, $7, $8, $9)
				ON CONFLICT (public_section_code) DO UPDATE SET name = EXCLUDED.name, unit_type = EXCLUDED.unit_type,
					category = EXCLUDED.category, abbreviation = EXCLUDED.abbreviation, display_name = EXCLUDED.display_name,
					zone = EXCLUDED.zone, revenue_district_id = EXCLUDED.revenue_district_id, sort_order = EXCLUDED.sort_order,
					duplicate_of = NULL, hidden_reason = '', updated_at = now()
				RETURNING id, (xmax::text = '0')`,
				u.Section, u.Name, u.UnitType, u.Category, u.Abbreviation, u.DisplayName, u.Zone, rev, u.SortOrder).Scan(&id, &inserted)
			if err == nil && inserted {
				res.Created++
			}
		}
		if err != nil {
			return res, err
		}
		res.IDs[u.Section] = id
	}
	keep := make([]int, 0, len(res.IDs))
	for _, id := range res.IDs {
		keep = append(keep, id)
	}
	rows, err := tx.Query(ctx, `SELECT id, name FROM police_units WHERE NOT (id = ANY($1)) ORDER BY id`, keep)
	if err != nil {
		return res, err
	}
	type stale struct {
		id   int
		name string
	}
	var olds []stale
	for rows.Next() {
		var o stale
		if err := rows.Scan(&o.id, &o.name); err != nil {
			rows.Close()
			return res, err
		}
		olds = append(olds, o)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}
	for _, o := range olds {
		target, hasTarget := res.IDs[familyOf[o.id]]
		if hasTarget {
			ct, err := tx.Exec(ctx, `UPDATE police_assignments SET unit_id = $1 WHERE unit_id = $2`, target, o.id)
			if err != nil {
				return res, err
			}
			res.Reassigned += int(ct.RowsAffected())
		}
		var active bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM police_assignments WHERE unit_id = $1 AND active)`, o.id).Scan(&active); err != nil {
			return res, err
		}
		if active {
			res.Kept = append(res.Kept, o.name)
			continue
		}
		if _, err := tx.Exec(ctx, `DELETE FROM police_units WHERE id = $1`, o.id); err != nil {
			return res, err
		}
		newPath := ""
		if hasTarget {
			newPath = PoliceOfficePath(target)
		}
		if err := recordPoliceOfficeRedirect(ctx, tx, o.id, o.name, newPath); err != nil {
			return res, err
		}
		res.Removed++
	}
	return res, tx.Commit(ctx)
}

// ---- Read model ----

type PoliceOfficer struct {
	ID            int    `json:"id"`
	Name          string `json:"name"`
	Designation   string `json:"designation"`
	RankAbbr      string `json:"rankAbbr,omitempty"` // DSP, SI, IGP … (derived from Designation)
	RankOrder     int    `json:"rankOrder"`
	IsCommand     bool   `json:"isCommand"`
	IsIPS         bool   `json:"isIps"`
	Station       string `json:"station,omitempty"` // sub-unit / police station the officer is posted at
	PoliceStation string `json:"policeStation,omitempty"`
	Phone         string `json:"phone,omitempty"`
	Email         string `json:"email,omitempty"`
	Address       string `json:"address,omitempty"`
	OfficerID     *int   `json:"officerId,omitempty"`
}

type PoliceUnit struct {
	ID                int             `json:"id"`
	OrgID             string          `json:"orgId"`
	Name              string          `json:"name"`
	UnitType          string          `json:"unitType"`
	Category          string          `json:"category,omitempty"`     // wing taxonomy key
	Abbreviation      string          `json:"abbreviation,omitempty"` // CB-CID, EOW, …
	DisplayName       string          `json:"displayName,omitempty"`  // friendly wing expansion
	Zone              string          `json:"zone,omitempty"`         // North | West | Central | South
	RevenueDistrictID *int            `json:"revenueDistrictId,omitempty"`
	DistrictName      string          `json:"districtName,omitempty"` // revenue district this office covers
	StationCount      int             `json:"stationCount"`           // stations mapped to this office's structure node (police district / commissionerate); 0 when unmapped or not the node's main office
	OfficerCount      int             `json:"officerCount"`
	CommandCount      int             `json:"commandCount"`
	IPSCount          int             `json:"ipsCount"`
	Head              *PoliceOfficer  `json:"head,omitempty"`         // the unit's SP / Commissioner of Police
	OrgUnitSlug       string          `json:"orgUnitSlug,omitempty"`  // its node in the official structure (police_org_units), when mapped
	DuplicateOf       *int            `json:"duplicateOf,omitempty"`  // set on a hidden second portal organisation: the office it duplicates
	HiddenReason      string          `json:"hiddenReason,omitempty"` // why it is hidden (official org IDs kept)
	Officers          []PoliceOfficer `json:"officers"`
	Hierarchy         *UnitHierarchy  `json:"hierarchy,omitempty"` // one office: its chain of posts, vacant ones included
	UpdatedAt         time.Time       `json:"updatedAt"`
}

// isPlaceholderOfficer reports a non-real incumbent row (vacancy placeholders).
func isPlaceholderOfficer(name string) bool {
	u := strings.ToUpper(strings.TrimSpace(name))
	if u == "" {
		return true
	}
	for _, k := range []string{"NOMINATED", "VACANT", "VACCANT", "VACATN", "NOT FILLED", "CONTROL ROOM"} {
		if strings.Contains(u, k) {
			return true
		}
	}
	for _, w := range strings.FieldsFunc(u, func(r rune) bool { return r < 'A' || r > 'Z' }) {
		if w == "NIL" { // the word, not "ANIL" or "SUNIL"
			return true
		}
	}
	return false
}

// pickHead chooses the officer who heads a unit: the Superintendent of Police
// for a district, or the Commissioner of Police for a city commissionerate.
// It prefers the canonical head post with a real (non-placeholder) incumbent,
// then the additional head, then the senior-most relevant officer — deliberately
// ignoring stray range-rank rows (IGP/DIG) inside a district, which are data
// quirks rather than the district head. officers must be command-rank, sorted
// by rank_order ascending. Returns nil when nothing suitable exists.
func pickHead(unitType string, officers []PoliceOfficer) *PoliceOfficer {
	if unitType == "Special Unit" {
		return pickWingHead(officers)
	}
	city := unitType == "City"
	headPost := func(d string) bool {
		u := strings.ToUpper(d)
		if city {
			return strings.Contains(u, "COMMISSIONER OF POLICE") &&
				!strings.Contains(u, "ADDITIONAL") && !strings.Contains(u, "DEPUTY") &&
				!strings.Contains(u, "ASSISTANT") && !strings.Contains(u, "JOINT")
		}
		return u == "SUPERINTENDENT OF POLICE"
	}
	// 1) canonical head post, real incumbent
	for i := range officers {
		if headPost(officers[i].Designation) && !isPlaceholderOfficer(officers[i].Name) {
			return &officers[i]
		}
	}
	// 2) additional head, real incumbent
	for i := range officers {
		u := strings.ToUpper(officers[i].Designation)
		add := city && strings.Contains(u, "ADDITIONAL COMMISSIONER") ||
			!city && strings.Contains(u, "ADDITIONAL SUPERINTENDENT")
		if add && !isPlaceholderOfficer(officers[i].Name) {
			return &officers[i]
		}
	}
	// 3) senior-most real incumbent. For a district, skip range/zone ranks
	// (rank < 5: DGP/ADGP/IGP/DIG) so a stray range officer is not shown as head.
	for i := range officers {
		if isPlaceholderOfficer(officers[i].Name) {
			continue
		}
		if !city && officers[i].RankOrder < 5 {
			continue
		}
		return &officers[i]
	}
	// 4) anything real
	for i := range officers {
		if !isPlaceholderOfficer(officers[i].Name) {
			return &officers[i]
		}
	}
	return nil
}

// pickWingHead is the senior-most officer of a wing or headquarters office.
// Two or more officers sharing the top rank (the DCRB lists one DSP per
// district) means the page names no single head. A lone unranked officer heads
// the office only as its "Director" (Forensic Laboratory).
func pickWingHead(officers []PoliceOfficer) *PoliceOfficer {
	var top *PoliceOfficer
	tied := false
	for i := range officers {
		o := &officers[i]
		if isPlaceholderOfficer(o.Name) {
			continue
		}
		if o.RankOrder == 99 && !strings.EqualFold(strings.TrimSpace(o.Designation), "Director") {
			continue
		}
		switch {
		case top == nil || o.RankOrder < top.RankOrder:
			top, tied = o, false
		case o.RankOrder == top.RankOrder:
			tied = true
		}
	}
	if tied {
		return nil
	}
	return top
}

// ListUnits returns every unit with its officers nested (command-first).
func (s *PoliceStore) ListUnits(ctx context.Context) ([]PoliceUnit, error) {
	urows, err := s.pool.Query(ctx, `
		SELECT u.id, u.org_id, u.name, u.unit_type, u.revenue_district_id, u.updated_at,
		       COALESCE(d.name,''),
		       `+unitStationCountSQL+`,
		       u.category, u.abbreviation, u.display_name, u.zone
		FROM police_units u
		LEFT JOIN districts d ON d.id = u.revenue_district_id
		WHERE u.duplicate_of IS NULL
		ORDER BY
			CASE u.unit_type WHEN 'District' THEN 0 WHEN 'City' THEN 1 ELSE 2 END,
			u.sort_order, u.name`)
	if err != nil {
		return nil, err
	}
	defer urows.Close()

	var units []PoliceUnit
	index := map[int]int{} // unit id → slice index
	for urows.Next() {
		var u PoliceUnit
		if err := urows.Scan(&u.ID, &u.OrgID, &u.Name, &u.UnitType, &u.RevenueDistrictID, &u.UpdatedAt,
			&u.DistrictName, &u.StationCount, &u.Category, &u.Abbreviation, &u.DisplayName, &u.Zone); err != nil {
			return nil, err
		}
		u.Officers = []PoliceOfficer{}
		index[u.ID] = len(units)
		units = append(units, u)
	}
	urows.Close()
	if err := urows.Err(); err != nil {
		return nil, err
	}
	if len(units) == 0 {
		return units, nil
	}

	orows, err := s.pool.Query(ctx, `
		SELECT unit_id, id, name, designation, rank_order, is_command, is_ips,
		       COALESCE(station,''), COALESCE(police_station,''), COALESCE(phone,''), COALESCE(email,''),
		       COALESCE(address,''), officer_id
		FROM police_officers
		ORDER BY rank_order, name`)
	if err != nil {
		return nil, err
	}
	defer orows.Close()
	for orows.Next() {
		var unitID int
		var o PoliceOfficer
		if err := orows.Scan(&unitID, &o.ID, &o.Name, &o.Designation, &o.RankOrder,
			&o.IsCommand, &o.IsIPS, &o.Station, &o.PoliceStation, &o.Phone, &o.Email, &o.Address, &o.OfficerID); err != nil {
			return nil, err
		}
		idx, ok := index[unitID]
		if !ok {
			continue
		}
		units[idx].Officers = append(units[idx].Officers, o)
		units[idx].OfficerCount++
		if o.IsCommand {
			units[idx].CommandCount++
		}
		if o.IsIPS {
			units[idx].IPSCount++
		}
	}
	for i := range units {
		for j := range units[i].Officers {
			enrichOfficer(&units[i].Officers[j])
		}
	}
	if err := orows.Err(); err != nil {
		return nil, err
	}
	return units, s.attachOrgSlugs(ctx, units)
}

// attachOrgSlugs sets OrgUnitSlug on each unit mapped to the structure.
func (s *PoliceStore) attachOrgSlugs(ctx context.Context, units []PoliceUnit) error {
	m, err := s.orgSlugsByUnit(ctx)
	if err != nil {
		return err
	}
	for i := range units {
		units[i].OrgUnitSlug = m[units[i].ID]
	}
	return nil
}

// UnitByID returns one police office (unit) with all its officers nested, the name
// of the district it covers, and the count of mappable stations under it. Returns
// (nil, nil) when not found.
func (s *PoliceStore) UnitByID(ctx context.Context, id int) (*PoliceUnit, error) {
	var u PoliceUnit
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.org_id, u.name, u.unit_type, u.revenue_district_id, u.updated_at,
		       COALESCE(d.name,''),
		       `+unitStationCountSQL+`,
		       u.category, u.abbreviation, u.display_name, u.zone, u.duplicate_of, u.hidden_reason
		FROM police_units u
		LEFT JOIN districts d ON d.id = u.revenue_district_id
		WHERE u.id = $1`, id).Scan(&u.ID, &u.OrgID, &u.Name, &u.UnitType, &u.RevenueDistrictID,
		&u.UpdatedAt, &u.DistrictName, &u.StationCount, &u.Category, &u.Abbreviation, &u.DisplayName, &u.Zone,
		&u.DuplicateOf, &u.HiddenReason)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}
	u.Officers = []PoliceOfficer{}

	orows, err := s.pool.Query(ctx, `
		SELECT id, name, designation, rank_order, is_command, is_ips,
		       COALESCE(station,''), COALESCE(police_station,''), COALESCE(phone,''),
		       COALESCE(email,''), COALESCE(address,''), officer_id
		FROM police_officers
		WHERE unit_id = $1 AND name <> ''
		ORDER BY rank_order, name`, id)
	if err != nil {
		return nil, err
	}
	defer orows.Close()
	for orows.Next() {
		var o PoliceOfficer
		if err := orows.Scan(&o.ID, &o.Name, &o.Designation, &o.RankOrder, &o.IsCommand,
			&o.IsIPS, &o.Station, &o.PoliceStation, &o.Phone, &o.Email, &o.Address, &o.OfficerID); err != nil {
			return nil, err
		}
		u.Officers = append(u.Officers, o)
		u.OfficerCount++
		if o.IsCommand {
			u.CommandCount++
		}
		if o.IsIPS {
			u.IPSCount++
		}
	}
	if err := orows.Err(); err != nil {
		return nil, err
	}
	for i := range u.Officers {
		enrichOfficer(&u.Officers[i])
	}
	u.Head = pickHead(u.UnitType, u.Officers)
	if u.Hierarchy, err = s.unitHierarchy(ctx, id); err != nil {
		return nil, err
	}
	one := []PoliceUnit{u}
	if err := s.attachOrgSlugs(ctx, one); err != nil {
		return nil, err
	}
	return &one[0], nil
}

// ListUnitsByDistrict returns the police units mapped to a revenue district
// (its police district + any city commissionerate), each carrying only its
// command officers (DSP/ACP and above — the jurisdiction in-charge) nested,
// while OfficerCount/CommandCount/IPSCount reflect the full roster. The full
// rank list stays on the dedicated Police page. Special units (no revenue
// district) are excluded.
func (s *PoliceStore) ListUnitsByDistrict(ctx context.Context, districtID int) ([]PoliceUnit, error) {
	urows, err := s.pool.Query(ctx, `
		SELECT id, org_id, name, unit_type, revenue_district_id, updated_at
		FROM police_units
		WHERE revenue_district_id = $1 AND duplicate_of IS NULL
		ORDER BY CASE unit_type WHEN 'District' THEN 0 WHEN 'City' THEN 1 ELSE 2 END, sort_order, name`,
		districtID)
	if err != nil {
		return nil, err
	}
	defer urows.Close()

	var units []PoliceUnit
	index := map[int]int{}
	for urows.Next() {
		var u PoliceUnit
		if err := urows.Scan(&u.ID, &u.OrgID, &u.Name, &u.UnitType, &u.RevenueDistrictID, &u.UpdatedAt); err != nil {
			return nil, err
		}
		u.Officers = []PoliceOfficer{}
		index[u.ID] = len(units)
		units = append(units, u)
	}
	urows.Close()
	if err := urows.Err(); err != nil {
		return nil, err
	}
	if len(units) == 0 {
		return units, nil
	}

	// One pass over the district's officers: tally full counts, nest command only.
	orows, err := s.pool.Query(ctx, `
		SELECT po.unit_id, po.id, po.name, po.designation, po.rank_order,
		       po.is_command, po.is_ips, COALESCE(po.station,''), COALESCE(po.police_station,''),
		       COALESCE(po.phone,''), COALESCE(po.email,''), COALESCE(po.address,''), po.officer_id
		FROM police_officers po
		JOIN police_units u ON u.id = po.unit_id
		WHERE u.revenue_district_id = $1 AND u.duplicate_of IS NULL
		ORDER BY po.rank_order, po.name`, districtID)
	if err != nil {
		return nil, err
	}
	defer orows.Close()
	for orows.Next() {
		var unitID int
		var o PoliceOfficer
		if err := orows.Scan(&unitID, &o.ID, &o.Name, &o.Designation, &o.RankOrder,
			&o.IsCommand, &o.IsIPS, &o.Station, &o.PoliceStation, &o.Phone, &o.Email, &o.Address, &o.OfficerID); err != nil {
			return nil, err
		}
		idx, ok := index[unitID]
		if !ok {
			continue
		}
		units[idx].OfficerCount++
		if o.IsCommand {
			units[idx].CommandCount++
			units[idx].Officers = append(units[idx].Officers, o)
		}
		if o.IsIPS {
			units[idx].IPSCount++
		}
	}
	if err := orows.Err(); err != nil {
		return nil, err
	}
	// Identify each unit's head (SP / Commissioner) and drop empty units (the
	// portal occasionally lists a duplicate unit with no published officers).
	out := units[:0]
	for i := range units {
		if units[i].OfficerCount == 0 {
			continue
		}
		for j := range units[i].Officers {
			enrichOfficer(&units[i].Officers[j])
		}
		units[i].Head = pickHead(units[i].UnitType, units[i].Officers)
		out = append(out, units[i])
	}
	return out, s.attachOrgSlugs(ctx, out)
}

// ---- Police stations (derived from the per-officer station + taluk) ----

// PoliceStation is one police station / sub-unit within a district, with the
// officer currently in charge (the senior-most officer posted there) and the
// taluk it sits in (resolved from the office address).
type PoliceStation struct {
	Name          string `json:"name"`
	TalukID       *int   `json:"talukId,omitempty"`
	TalukName     string `json:"talukName,omitempty"`
	OfficerCount  int    `json:"officerCount"`
	InChargeName  string `json:"inChargeName,omitempty"`
	InChargeDesig string `json:"inChargeDesignation,omitempty"`
	InChargePhone string `json:"inChargePhone,omitempty"`
	InChargeIsIPS bool   `json:"inChargeIsIps,omitempty"`
	Address       string `json:"address,omitempty"`
}

// ListStationsByDistrict groups a district's officers by station, returning each
// station with its taluk and the in-charge (senior-most) officer. Stations are
// ordered by taluk then name so the UI can group them by location.
func (s *PoliceStore) ListStationsByDistrict(ctx context.Context, districtID int) ([]PoliceStation, error) {
	// DISTINCT ON picks the senior-most officer (lowest rank_order) per station
	// as the in-charge; counts come from a window so one pass suffices.
	rows, err := s.pool.Query(ctx, `
		WITH dist_officers AS (
			SELECT po.station, po.taluk_id, t.name AS taluk_name,
			       po.name, po.designation, COALESCE(po.phone,'') AS phone,
			       po.is_ips, COALESCE(po.address,'') AS address, po.rank_order,
			       count(*) OVER (PARTITION BY po.station) AS officer_count
			FROM police_officers po
			JOIN police_units u ON u.id = po.unit_id
			LEFT JOIN taluks t ON t.id = po.taluk_id
			WHERE u.revenue_district_id = $1 AND u.duplicate_of IS NULL AND po.station IS NOT NULL AND po.station <> ''
		)
		SELECT DISTINCT ON (station)
		       station, taluk_id, COALESCE(taluk_name,''), officer_count,
		       name, designation, phone, is_ips, address
		FROM dist_officers
		-- In-charge = the Station House Officer: prefer station-level ranks
		-- (Circle Inspector/Inspector/SI/SSI, rank 13-16) over supervisory
		-- officers (DSP and above) whose office merely sits at this station,
		-- and over constables (17+).
		ORDER BY station,
		         CASE WHEN rank_order BETWEEN 13 AND 16 THEN 0
		              WHEN rank_order < 13 THEN 1 ELSE 2 END,
		         rank_order, name`, districtID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var stations []PoliceStation
	for rows.Next() {
		var st PoliceStation
		var talukID *int
		if err := rows.Scan(&st.Name, &talukID, &st.TalukName, &st.OfficerCount,
			&st.InChargeName, &st.InChargeDesig, &st.InChargePhone, &st.InChargeIsIPS, &st.Address); err != nil {
			return nil, err
		}
		st.TalukID = talukID
		stations = append(stations, st)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	// Sort by taluk (named first, blanks last) then station name for grouped display.
	sortStations(stations)
	return stations, nil
}

func sortStations(st []PoliceStation) {
	sort.SliceStable(st, func(i, j int) bool {
		ti, tj := st[i].TalukName, st[j].TalukName
		if (ti == "") != (tj == "") {
			return tj == "" // non-empty taluk sorts before empty
		}
		if ti != tj {
			return ti < tj
		}
		return st[i].Name < st[j].Name
	})
}

// ---- AIS reconcile ----

// PruneUnlistedPoliceIPSOfficers deletes IPS roster entries that only a police
// sync created (ReconcilePoliceOfficers, sort_order 800) and that no police
// roster lists any more: officers who came from the DigiGov feed, or who left
// the public pages. An entry anyone has enriched or mapped to a post is kept.
func (s *PoliceStore) PruneUnlistedPoliceIPSOfficers(ctx context.Context) (int64, error) {
	ct, err := s.pool.Exec(ctx, `
		DELETE FROM ais_officers a
		WHERE a.service = 'IPS' AND a.sort_order = 800
		  AND a.batch_year IS NULL AND a.phone IS NULL AND a.email IS NULL AND a.photo_url IS NULL
		  AND a.posting_source_url = ''
		  AND NOT EXISTS (SELECT 1 FROM police_officers po WHERE po.officer_id = a.id)
		  AND NOT EXISTS (SELECT 1 FROM officer_assignments oa WHERE oa.officer_id = a.id)
		  AND NOT EXISTS (SELECT 1 FROM offices o WHERE o.current_officer_id = a.id)
		  AND NOT EXISTS (SELECT 1 FROM district_collectors dc WHERE dc.officer_id = a.id)`)
	if err != nil {
		return 0, err
	}
	return ct.RowsAffected(), nil
}

// ReconcilePoliceOfficers folds command-rank and IPS-tagged police officers into
// the shared AIS roster and links police_officers.officer_id. Lower ranks
// (inspectors and below) stay in police_officers only.
// Collisions are detected when two distinct source officers share the same
// (clean name, service) key, which would cause them to merge into one AIS row.
func (s *PoliceStore) ReconcilePoliceOfficers(ctx context.Context) (ReconcileResult, error) {
	var res ReconcileResult
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer tx.Rollback(ctx)

	// Only IPS-tagged officers join the AIS (IPS) roster. Command officers who
	// are not IPS (state-service DSPs etc.) are skipped to keep the roster clean.
	rows, err := tx.Query(ctx, `
		SELECT po.id, po.name, po.designation, COALESCE(u.name,'')
		FROM police_officers po
		JOIN police_units u ON u.id = po.unit_id
		WHERE po.is_ips = TRUE AND po.name <> ''`)
	if err != nil {
		return res, err
	}
	type row struct {
		id          int
		name        string
		designation string
		unit        string
	}
	var officers []row
	for rows.Next() {
		var r row
		if err := rows.Scan(&r.id, &r.name, &r.designation, &r.unit); err != nil {
			rows.Close()
			return res, err
		}
		officers = append(officers, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}

	// Pre-pass: count how many source officers share the same clean name (collision
	// detection). A name that appears more than once will silently merge into one AIS
	// row; we expose the count so operators can inspect the portal's duplicates.
	nameCount := map[string]int{}
	for _, r := range officers {
		n := cleanPostName(r.name)
		if n != "" {
			nameCount[n]++
		}
	}
	collisionNames := map[string]bool{}
	for n, cnt := range nameCount {
		if cnt > 1 {
			collisionNames[n] = true
		}
	}

	for _, r := range officers {
		name := cleanPostName(r.name)
		if name == "" {
			continue
		}
		res.Scanned++
		if collisionNames[name] {
			res.Collisions++
		}

		var officerID int
		var inserted bool
		if err := tx.QueryRow(ctx, `
			INSERT INTO ais_officers (name, service, designation, current_posting, status, sort_order)
			VALUES ($1, 'IPS', $2, $3, 'Active', 800)
			ON CONFLICT (name, service) DO UPDATE SET
				designation     = CASE WHEN EXCLUDED.designation     <> '' THEN EXCLUDED.designation     ELSE ais_officers.designation END,
				current_posting = CASE WHEN EXCLUDED.current_posting <> '' THEN EXCLUDED.current_posting ELSE ais_officers.current_posting END,
				updated_at = now()
			RETURNING id, (xmax::text = '0')`,
			name, r.designation, r.unit).Scan(&officerID, &inserted); err != nil {
			return res, err
		}
		if inserted {
			res.OfficersAdded++
		}

		ct, err := tx.Exec(ctx, `
			UPDATE police_officers SET officer_id = $1, updated_at = now()
			WHERE id = $2 AND (officer_id IS DISTINCT FROM $1)`, officerID, r.id)
		if err != nil {
			return res, err
		}
		if ct.RowsAffected() > 0 {
			res.Linked++
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return res, err
	}
	return res, nil
}

// IsSeeded reports whether any police units exist (used to skip an empty UI).
func (s *PoliceStore) IsSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM police_units`).Scan(&n)
	return n > 0, err
}

// UnitForWingSlug resolves a curated wing slug (from policedata.Wings()) to the
// matching synced police_units row, by looking up the ClassifyWing category the wing
// maps to. Returns (unit, true, nil) when a match exists, (zero, false, nil) when
// the wing has no synced counterpart (DVAC, TNUSRB, forensics, singappenn-padai),
// and (zero, false, err) on a query error.
func (s *PoliceStore) UnitForWingSlug(ctx context.Context, slug string) (PoliceUnit, bool, error) {
	category := policedata.WingUnitCategory(slug)
	if category == "" {
		return PoliceUnit{}, false, nil
	}
	var u PoliceUnit
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.org_id, u.name, u.unit_type, u.revenue_district_id, u.updated_at,
		       COALESCE(d.name,''),
		       `+unitStationCountSQL+`,
		       u.category, u.abbreviation, u.display_name, u.zone
		FROM police_units u
		LEFT JOIN districts d ON d.id = u.revenue_district_id
		WHERE u.category = $1 AND u.duplicate_of IS NULL
		ORDER BY u.sort_order, u.name
		LIMIT 1`, category).Scan(
		&u.ID, &u.OrgID, &u.Name, &u.UnitType, &u.RevenueDistrictID, &u.UpdatedAt,
		&u.DistrictName, &u.StationCount, &u.Category, &u.Abbreviation, &u.DisplayName, &u.Zone)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return PoliceUnit{}, false, nil
		}
		return PoliceUnit{}, false, err
	}
	return u, true, nil
}

// unitStationCountSQL counts an office's stations (u = police_units) without
// double counting: stations are linked to the official structure node
// (police_stations.org_unit_id — the police district / commissionerate), and
// only the node's main office (most officers, then lowest id, hidden duplicates
// excluded — the same office the structure API links as officeId) claims them.
// A district police and a city commissionerate in the same revenue district
// therefore no longer both claim every station in it.
const unitStationCountSQL = `(CASE WHEN u.org_unit_id IS NOT NULL AND u.duplicate_of IS NULL AND u.id = (
		SELECT u2.id FROM police_units u2
		WHERE u2.org_unit_id = u.org_unit_id AND u2.duplicate_of IS NULL
		ORDER BY (SELECT count(*) FROM police_officers po WHERE po.unit_id = u2.id) DESC, u2.id
		LIMIT 1)
	THEN (SELECT count(*) FROM police_stations ps WHERE ps.org_unit_id = u.org_unit_id)
	ELSE 0 END)`

// HideDuplicateUnits applies policedata.DuplicateUnits: a second portal
// organisation with the same name + unit type as another is kept (official
// org_id traceable, hidden_reason recorded) but hidden behind the main office,
// and any station linked to it is re-pointed at the main office. Idempotent;
// re-run on boot and after every police sync. Returns how many are hidden.
func (s *PoliceStore) HideDuplicateUnits(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.id, u.org_id, u.name, u.unit_type,
		       (SELECT count(*) FROM police_officers po WHERE po.unit_id = u.id AND po.name <> ''),
		       (SELECT count(*) FROM police_stations ps WHERE ps.unit_id = u.id)
		FROM police_units u`)
	if err != nil {
		return 0, err
	}
	var refs []policedata.UnitRef
	for rows.Next() {
		var r policedata.UnitRef
		if err := rows.Scan(&r.ID, &r.OrgID, &r.Name, &r.UnitType, &r.Officers, &r.Stations); err != nil {
			rows.Close()
			return 0, err
		}
		refs = append(refs, r)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	dups := policedata.DuplicateUnits(refs)

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `UPDATE police_units SET duplicate_of = NULL, hidden_reason = '' WHERE duplicate_of IS NOT NULL OR hidden_reason <> ''`); err != nil {
		return 0, err
	}
	for _, d := range dups {
		if _, err := tx.Exec(ctx, `UPDATE police_units SET duplicate_of = $2, hidden_reason = $3 WHERE id = $1`, d.ID, d.PrimaryID, d.Reason); err != nil {
			return 0, err
		}
		if _, err := tx.Exec(ctx, `UPDATE police_stations SET unit_id = $2, updated_at = now() WHERE unit_id = $1`, d.ID, d.PrimaryID); err != nil {
			return 0, err
		}
	}
	return len(dups), tx.Commit(ctx)
}

// StationsOnRecord is the number of distinct police stations NammaTN has
// mapped (police_stations rows) — not a sum over offices.
func (s *PoliceStore) StationsOnRecord(ctx context.Context) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM police_stations`).Scan(&n)
	return n, err
}
