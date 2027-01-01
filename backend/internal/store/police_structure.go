package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/policedata"
)

// The official organisational structure of Tamil Nadu Police (zones, ranges,
// police districts, commissionerates, wings and units), loaded at boot from the
// curated, embedded Police Policy Note dataset (policedata.Structure) — the
// note is the source of truth. The live DigiGov offices (police_units) and the
// mapped stations (police_stations) are linked to it by org_unit_id.

// EnsureStructureSchema creates the structure tables and mapping columns.
// Idempotent; runs after EnsureSchema (police_units / police_stations exist).
func (s *PoliceStore) EnsureStructureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS police_org_units (
			id                  SERIAL PRIMARY KEY,
			slug                TEXT NOT NULL UNIQUE,
			name                TEXT NOT NULL,
			name_ta             TEXT NOT NULL DEFAULT '',
			kind                TEXT NOT NULL,
			parent_id           INTEGER REFERENCES police_org_units (id) ON DELETE SET NULL,
			head_rank           TEXT NOT NULL DEFAULT '',
			head_title          TEXT NOT NULL DEFAULT '',
			abbr                TEXT NOT NULL DEFAULT '',
			chart_group         TEXT NOT NULL DEFAULT '',
			summary             TEXT NOT NULL DEFAULT '',
			facts               JSONB NOT NULL DEFAULT '[]',
			revenue_district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			source_page         TEXT NOT NULL DEFAULT '',
			note_year           TEXT NOT NULL DEFAULT '',
			sort                INTEGER NOT NULL DEFAULT 0,
			updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_police_org_units_parent ON police_org_units (parent_id);
		CREATE TABLE IF NOT EXISTS police_org_posts (
			id          SERIAL PRIMARY KEY,
			unit_id     INTEGER NOT NULL REFERENCES police_org_units (id) ON DELETE CASCADE,
			title       TEXT NOT NULL,
			rank        TEXT NOT NULL DEFAULT '',
			sanctioned  INTEGER,
			source_page TEXT NOT NULL DEFAULT '',
			sort        INTEGER NOT NULL DEFAULT 0
		);
		CREATE INDEX IF NOT EXISTS idx_police_org_posts_unit ON police_org_posts (unit_id);
		CREATE TABLE IF NOT EXISTS police_strength (
			note_year   TEXT NOT NULL,
			rank        TEXT NOT NULL,
			abbr        TEXT NOT NULL DEFAULT '',
			sanctioned  INTEGER NOT NULL,
			source_page TEXT NOT NULL DEFAULT '',
			sort        INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (note_year, rank)
		);
		ALTER TABLE police_units    ADD COLUMN IF NOT EXISTS org_unit_id INTEGER REFERENCES police_org_units (id) ON DELETE SET NULL;
		ALTER TABLE police_stations ADD COLUMN IF NOT EXISTS org_unit_id INTEGER REFERENCES police_org_units (id) ON DELETE SET NULL;
		-- The station's ID in the official police.tn.gov.in station list, when matched by name.
		ALTER TABLE police_stations ADD COLUMN IF NOT EXISTS official_org_id TEXT;
		-- How org_unit_id was set: 'reviewed' | 'official_list' | 'official_list_spelling' | 'contact_page' | 'officer_roster' | 'revenue_district' | ''.
		ALTER TABLE police_stations ADD COLUMN IF NOT EXISTS org_match_method TEXT NOT NULL DEFAULT '';
		-- Every post an office's public Contact Us block lists, vacant ones included (police_unit_posts.go).
		CREATE TABLE IF NOT EXISTS police_unit_posts (
			unit_id      INTEGER NOT NULL REFERENCES police_units (id) ON DELETE CASCADE,
			sort         INTEGER NOT NULL,
			post         TEXT NOT NULL,
			place        TEXT NOT NULL DEFAULT '',
			sub_division TEXT NOT NULL DEFAULT '', -- station rows: the heading they are listed under
			holder       TEXT NOT NULL DEFAULT '', -- '' when vacant or not named
			is_station   BOOLEAN NOT NULL DEFAULT false,
			vacant       BOOLEAN NOT NULL DEFAULT false,
			updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (unit_id, sort)
		);
		CREATE INDEX IF NOT EXISTS idx_police_units_org    ON police_units (org_unit_id);
		CREATE INDEX IF NOT EXISTS idx_police_stations_org ON police_stations (org_unit_id);`)
	return err
}

// LoadStructure upserts the embedded dataset into police_org_units /
// police_org_posts / police_strength in one transaction (by slug, so ids stay
// stable for the mapping columns), dropping nodes the dataset no longer has.
// Returns the number of nodes.
func (s *PoliceStore) LoadStructure(ctx context.Context) (int, error) {
	st, err := policedata.Structure()
	if err != nil {
		return 0, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	districts := map[string]int{}
	rows, err := tx.Query(ctx, `SELECT id, name FROM districts`)
	if err != nil {
		return 0, err
	}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return 0, err
		}
		districts[NormalizeName(name)] = id
	}
	rows.Close()

	slugs := make([]string, 0, len(st.Units))
	ids := map[string]int{}
	for _, u := range st.Units {
		facts, _ := json.Marshal(u.Facts)
		if u.Facts == nil {
			facts = []byte("[]")
		}
		var rev *int
		if len(u.RevenueDistricts) > 0 {
			if id, ok := districts[NormalizeName(u.RevenueDistricts[0])]; ok {
				rev = &id
			}
		}
		var id int
		if err := tx.QueryRow(ctx, `
			INSERT INTO police_org_units (slug, name, kind, head_rank, head_title, abbr, chart_group, summary, facts,
			                              revenue_district_id, source_page, note_year, sort, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13, now())
			ON CONFLICT (slug) DO UPDATE SET
				name = EXCLUDED.name, kind = EXCLUDED.kind, head_rank = EXCLUDED.head_rank,
				head_title = EXCLUDED.head_title, abbr = EXCLUDED.abbr, chart_group = EXCLUDED.chart_group,
				summary = EXCLUDED.summary, facts = EXCLUDED.facts, revenue_district_id = EXCLUDED.revenue_district_id,
				source_page = EXCLUDED.source_page, note_year = EXCLUDED.note_year, sort = EXCLUDED.sort, updated_at = now()
			RETURNING id`,
			u.Slug, u.Name, u.Kind, u.HeadRank, u.HeadTitle, u.Abbr, u.Group, u.Summary, facts,
			rev, u.Page, st.NoteYear, u.Sort).Scan(&id); err != nil {
			return 0, fmt.Errorf("upsert %s: %w", u.Slug, err)
		}
		ids[u.Slug] = id
		slugs = append(slugs, u.Slug)
	}
	for _, u := range st.Units {
		var parent *int
		if u.Parent != "" {
			p := ids[u.Parent]
			parent = &p
		}
		if _, err := tx.Exec(ctx, `UPDATE police_org_units SET parent_id = $2 WHERE id = $1`, ids[u.Slug], parent); err != nil {
			return 0, err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM police_org_units WHERE NOT (slug = ANY($1))`, slugs); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM police_org_posts`); err != nil {
		return 0, err
	}
	for _, u := range st.Units {
		for i, p := range u.Posts {
			if _, err := tx.Exec(ctx, `INSERT INTO police_org_posts (unit_id, title, rank, sanctioned, source_page, sort) VALUES ($1,$2,$3,$4,$5,$6)`,
				ids[u.Slug], p.Title, p.Rank, p.Sanctioned, p.Page, i); err != nil {
				return 0, err
			}
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM police_strength WHERE note_year = $1`, st.NoteYear); err != nil {
		return 0, err
	}
	for i, r := range st.Strength {
		if _, err := tx.Exec(ctx, `INSERT INTO police_strength (note_year, rank, abbr, sanctioned, source_page, sort) VALUES ($1,$2,$3,$4,$5,$6)`,
			st.NoteYear, r.Rank, r.Abbr, r.Sanctioned, st.StrengthPage, i); err != nil {
			return 0, err
		}
	}
	return len(st.Units), tx.Commit(ctx)
}

// StructureMappingResult reports how many live rows were linked to the structure.
type StructureMappingResult struct {
	OfficesTotal    int            `json:"officesTotal"`
	OfficesMapped   int            `json:"officesMapped"`
	StationsTotal   int            `json:"stationsTotal"`
	StationsMapped  int            `json:"stationsMapped"`
	OfficialMatched int            `json:"officialMatched"` // stations that carry an official station org ID
	ByMethod        map[string]int `json:"byMethod"`
	StationsMerged  int            `json:"stationsMerged"`
}

// territorialKinds are the nodes that own police stations.
var territorialKinds = map[string]bool{"district": true, "commissionerate": true, "railway_district": true}

// ApplyStructureMapping links police_units and police_stations to the
// structure. Offices map by their official DigiGov organisation ID (listed per
// node in the dataset). Stations checked by hand (reviewedStations) take the
// office found then; the others map, in order of confidence:
//  1. official_list — the station's name matches exactly one entry of the
//     official station lists (police.tn.gov.in getPSListFromDistrict snapshot)
//     covering its revenue district; the official station org ID is kept.
//     A second pass (official_list_spelling) folds transliteration variants
//     (PATTY/PATTI, OO/U, TH/T) and still requires a single entry.
//  2. contact_page — exactly one district or city Contact Us block covering its
//     revenue district lists a station of that name (the official station lists
//     of Chennai, Tambaram and Avadi are empty).
//  3. officer_roster — officers linked to the station all belong to offices of
//     one police district / commissionerate.
//  4. revenue_district — a law-and-order / AWPS / traffic / outpost station in a
//     revenue district no commissionerate shares, under that district's police.
//
// Anything else stays NULL, and its page says so. Re-runnable (resets the mapping first).
func (s *PoliceStore) ApplyStructureMapping(ctx context.Context) (StructureMappingResult, error) {
	res := StructureMappingResult{ByMethod: map[string]int{}}
	st, err := policedata.Structure()
	if err != nil {
		return res, err
	}
	ps, err := policedata.OfficialStationLists()
	if err != nil {
		return res, err
	}

	// Node lookups (slug → id, kind).
	type nodeRef struct {
		id   int
		kind string
	}
	nodes := map[string]nodeRef{}
	rows, err := s.pool.Query(ctx, `SELECT id, slug, kind FROM police_org_units`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var n nodeRef
		var slug string
		if err := rows.Scan(&n.id, &slug, &n.kind); err != nil {
			rows.Close()
			return res, err
		}
		nodes[slug] = n
	}
	rows.Close()
	districtIDs := map[string]int{}
	rows, err = s.pool.Query(ctx, `SELECT id, name FROM districts`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return res, err
		}
		districtIDs[NormalizeName(name)] = id
	}
	rows.Close()

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// ── Offices, by official organisation ID ──
	var orgs, slugs []string
	for _, u := range st.Units {
		for _, id := range u.DigiGovOrgIDs {
			orgs = append(orgs, id)
			slugs = append(slugs, u.Slug)
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE police_units SET org_unit_id = NULL WHERE org_unit_id IS NOT NULL`); err != nil {
		return res, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE police_units u SET org_unit_id = o.id
		FROM unnest($1::text[], $2::text[]) AS m(org_id, slug)
		JOIN police_org_units o ON o.slug = m.slug
		WHERE u.org_id = m.org_id`, orgs, slugs); err != nil {
		return res, err
	}
	var secNames, secSlugs []string
	for slug, name := range policedata.StructurePublicSections() {
		secNames = append(secNames, name)
		secSlugs = append(secSlugs, slug)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE police_units u SET org_unit_id = o.id
		FROM unnest($1::text[], $2::text[]) AS m(name, slug)
		JOIN police_org_units o ON o.slug = m.slug
		WHERE u.public_section_code IS NOT NULL AND upper(u.name) = upper(m.name)`, secNames, secSlugs); err != nil {
		return res, err
	}

	// ── Stations ──
	if _, err := tx.Exec(ctx, `UPDATE police_stations SET org_unit_id = NULL, official_org_id = NULL, org_match_method = '' WHERE org_unit_id IS NOT NULL OR official_org_id IS NOT NULL OR org_match_method <> ''`); err != nil {
		return res, err
	}

	// 0) Stations checked by hand.
	var rKeys, rUnits, rOrgs, rNames []string
	for _, r := range reviewedStations {
		rKeys, rUnits = append(rKeys, r.key), append(rUnits, r.unit)
		rOrgs, rNames = append(rOrgs, r.orgID), append(rNames, r.name)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE police_stations ps SET org_unit_id = o.id, official_org_id = NULLIF(m.org, ''),
			org_match_method = 'reviewed', name = COALESCE(NULLIF(m.name, ''), ps.name)
		FROM unnest($1::text[], $2::text[], $3::text[], $4::text[]) AS m(key, slug, org, name)
		JOIN police_org_units o ON o.slug = m.slug
		WHERE ps.source_key = m.key`, rKeys, rUnits, rOrgs, rNames); err != nil {
		return res, err
	}

	// 1) Official lists. Index each list's entries under every revenue district
	// its node covers (railway lists cover railway stations statewide).
	type entry struct {
		orgID string
		node  int
	}
	byDistrict := map[int]map[string][]entry{} // revenue district → key → entries
	railway := map[string][]entry{}
	looseByDistrict := map[int]map[string][]entry{} // the same, by LooseStationKey
	looseRailway := map[string][]entry{}
	nodeBySlug := map[string]policedata.OrgNode{}
	for _, u := range st.Units {
		nodeBySlug[u.Slug] = u
	}
	for _, l := range ps.Lists {
		u, ok := nodeBySlug[l.Unit]
		n, okN := nodes[l.Unit]
		if !ok || !okN || !territorialKinds[u.Kind] {
			continue
		}
		for _, e := range l.Stations {
			k, lk := policedata.StationKey(e.Name), policedata.LooseStationKey(e.Name)
			if k == "" {
				continue
			}
			en := entry{e.OrgID, n.id}
			if u.Kind == "railway_district" {
				railway[k] = append(railway[k], en)
				looseRailway[lk] = append(looseRailway[lk], en)
				continue
			}
			for _, rd := range u.RevenueDistricts {
				did, ok := districtIDs[NormalizeName(rd)]
				if !ok {
					continue
				}
				if byDistrict[did] == nil {
					byDistrict[did] = map[string][]entry{}
					looseByDistrict[did] = map[string][]entry{}
				}
				byDistrict[did][k] = append(byDistrict[did][k], en)
				looseByDistrict[did][lk] = append(looseByDistrict[did][lk], en)
			}
		}
	}
	type station struct {
		id       int
		name     string
		district *int
		kind     string
	}
	var stations []station
	rows, err = tx.Query(ctx, `SELECT id, name, district_id, station_type FROM police_stations WHERE org_unit_id IS NULL`)
	if err != nil {
		return res, err
	}
	for rows.Next() {
		var x station
		if err := rows.Scan(&x.id, &x.name, &x.district, &x.kind); err != nil {
			rows.Close()
			return res, err
		}
		stations = append(stations, x)
	}
	rows.Close()
	// unique returns the single official entry among cands (by org ID), if any.
	unique := func(cands []entry) (entry, bool) {
		uniq := map[string]entry{}
		for _, c := range cands {
			uniq[c.orgID] = c
		}
		for _, c := range uniq {
			return c, len(uniq) == 1
		}
		return entry{}, false
	}
	var mIDs, mNodes []int
	var mOrgs, mMethods []string
	for _, x := range stations {
		k, lk := policedata.StationKey(x.name), policedata.LooseStationKey(x.name)
		var cands, loose []entry
		if x.kind == "railway" {
			cands, loose = railway[k], looseRailway[lk]
		} else if x.district != nil {
			cands, loose = byDistrict[*x.district][k], looseByDistrict[*x.district][lk]
		}
		method := "official_list"
		c, ok := unique(cands)
		if !ok && len(cands) == 0 && lk != "" {
			c, ok = unique(loose)
			method = "official_list_spelling"
		}
		if !ok {
			continue // no match, or the name is ambiguous across lists
		}
		mIDs = append(mIDs, x.id)
		mNodes = append(mNodes, c.node)
		mOrgs = append(mOrgs, c.orgID)
		mMethods = append(mMethods, method)
	}
	if len(mIDs) > 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE police_stations ps SET org_unit_id = m.node, official_org_id = m.org, org_match_method = m.method
			FROM unnest($1::int[], $2::int[], $3::text[], $4::text[]) AS m(id, node, org, method)
			WHERE ps.id = m.id`, mIDs, mNodes, mOrgs, mMethods); err != nil {
			return res, err
		}
	}

	// 2) Contact Us blocks: one office covering the revenue district lists the station.
	if err := mapStationsByContactPage(ctx, tx, st, districtIDs); err != nil {
		return res, err
	}

	// 3) Officer roster: every officer linked to the station sits in offices of one territorial node.
	if _, err := tx.Exec(ctx, `
		WITH votes AS (
			SELECT po.police_station_id AS sid, min(u.org_unit_id) AS node, count(DISTINCT u.org_unit_id) AS n
			FROM police_officers po
			JOIN police_units u ON u.id = po.unit_id
			JOIN police_org_units o ON o.id = u.org_unit_id AND o.kind IN ('district','commissionerate','railway_district')
			WHERE po.police_station_id IS NOT NULL
			GROUP BY po.police_station_id)
		UPDATE police_stations ps SET org_unit_id = v.node, org_match_method = 'officer_roster'
		FROM votes v
		WHERE ps.id = v.sid AND v.n = 1 AND ps.org_unit_id IS NULL`); err != nil {
		return res, err
	}

	// 4) Revenue district, where no commissionerate shares it.
	shared := map[int]bool{}
	for _, name := range st.SharedRevenueDistricts {
		if id, ok := districtIDs[NormalizeName(name)]; ok {
			shared[id] = true
		}
	}
	for _, u := range st.Units {
		if u.Kind != "commissionerate" {
			continue
		}
		for _, rd := range u.RevenueDistricts {
			if id, ok := districtIDs[NormalizeName(rd)]; ok {
				shared[id] = true
			}
		}
	}
	sharedIDs := make([]int, 0, len(shared))
	for id := range shared {
		sharedIDs = append(sharedIDs, id)
	}
	if _, err := tx.Exec(ctx, `
		UPDATE police_stations ps SET org_unit_id = o.id, org_match_method = 'revenue_district'
		FROM police_org_units o
		WHERE o.kind = 'district' AND o.revenue_district_id = ps.district_id
		  AND ps.org_unit_id IS NULL
		  AND ps.station_type IN ('law_and_order','all_women','traffic','outpost')
		  AND NOT (ps.district_id = ANY($1::int[]))`, sharedIDs); err != nil {
		return res, err
	}

	// Each station belongs to the office that runs it, whose senior officers its
	// page shows. Where that is not known it has none: the district office used
	// to stand in, and pages named the officers of another force.
	if _, err := tx.Exec(ctx, `
		WITH office AS (
			SELECT DISTINCT ON (ps.id) ps.id, u.id AS unit_id
			FROM police_stations ps
			LEFT JOIN police_units u ON u.duplicate_of IS NULL AND u.org_unit_id = ps.org_unit_id
			ORDER BY ps.id, (u.unit_type IN ('City','District')) DESC, u.id)
		UPDATE police_stations ps SET unit_id = office.unit_id, updated_at = now()
		FROM office WHERE office.id = ps.id AND ps.unit_id IS DISTINCT FROM office.unit_id`); err != nil {
		return res, err
	}

	if err := tx.QueryRow(ctx, `SELECT count(*), count(org_unit_id) FROM police_units`).Scan(&res.OfficesTotal, &res.OfficesMapped); err != nil {
		return res, err
	}
	if err := tx.QueryRow(ctx, `SELECT count(*), count(org_unit_id), count(official_org_id) FROM police_stations`).Scan(&res.StationsTotal, &res.StationsMapped, &res.OfficialMatched); err != nil {
		return res, err
	}
	mrows, err := tx.Query(ctx, `SELECT org_match_method, count(*) FROM police_stations WHERE org_match_method <> '' GROUP BY 1`)
	if err != nil {
		return res, err
	}
	for mrows.Next() {
		var m string
		var n int
		if err := mrows.Scan(&m, &n); err != nil {
			mrows.Close()
			return res, err
		}
		res.ByMethod[m] = n
	}
	mrows.Close()
	if err := tx.Commit(ctx); err != nil {
		return res, err
	}
	// Two entries the mapping now names as one official station become one page.
	merged, err := s.MergeDuplicateStations(ctx)
	if err != nil {
		slog.Warn("merge duplicate police stations", "err", err) // the mapping itself is saved
	}
	res.StationsMerged = merged
	if err := s.HidePolicePlaces(ctx); err != nil {
		slog.Warn("hide places that are not police stations", "err", err)
	}
	return res, nil
}

// mapStationsByContactPage maps the still unmapped stations whose name is listed
// by exactly one territorial office's public block covering their revenue district.
func mapStationsByContactPage(ctx context.Context, tx pgx.Tx, st policedata.OrgStructure, districtIDs map[string]int) error {
	covers := map[string][]int{} // structure slug → revenue districts
	for _, u := range st.Units {
		if u.Kind != "district" && u.Kind != "commissionerate" {
			continue
		}
		for _, rd := range u.RevenueDistricts {
			if id, ok := districtIDs[NormalizeName(rd)]; ok {
				covers[u.Slug] = append(covers[u.Slug], id)
			}
		}
	}
	rows, err := tx.Query(ctx, `
		SELECT o.id, o.slug, p.place FROM police_unit_posts p
		JOIN police_units u ON u.id = p.unit_id AND u.duplicate_of IS NULL
		JOIN police_org_units o ON o.id = u.org_unit_id
		WHERE p.is_station`)
	if err != nil {
		return err
	}
	nodes := map[int]map[string]map[int]bool{} // revenue district → station key → nodes
	for rows.Next() {
		var node int
		var slug, place string
		if err := rows.Scan(&node, &slug, &place); err != nil {
			rows.Close()
			return err
		}
		k, _ := policedata.PostStationKeys(place)
		if k == "" {
			continue
		}
		for _, did := range covers[slug] {
			if nodes[did] == nil {
				nodes[did] = map[string]map[int]bool{}
			}
			if nodes[did][k] == nil {
				nodes[did][k] = map[int]bool{}
			}
			nodes[did][k][node] = true
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	rows, err = tx.Query(ctx, `SELECT id, name, district_id FROM police_stations
		WHERE org_unit_id IS NULL AND district_id IS NOT NULL AND station_type <> 'railway'`)
	if err != nil {
		return err
	}
	var ids, to []int
	for rows.Next() {
		var id, did int
		var name string
		if err := rows.Scan(&id, &name, &did); err != nil {
			rows.Close()
			return err
		}
		k, _ := policedata.PostStationKeys(name)
		if ns := nodes[did][k]; len(ns) == 1 {
			for n := range ns {
				ids, to = append(ids, id), append(to, n)
			}
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `
		UPDATE police_stations ps SET org_unit_id = m.node, org_match_method = 'contact_page'
		FROM unnest($1::int[], $2::int[]) AS m(id, node) WHERE ps.id = m.id`, ids, to)
	return err
}

// ---- Read model ----

// OrgHead is the officer who holds a node's head post: either the live
// officer who plausibly holds it in the portal's contact grid, or a curated
// holder taken from an official record (Curated; UnitID 0, no office link).
type OrgHead struct {
	Name        string    `json:"name"`
	Designation string    `json:"designation"`
	RankAbbr    string    `json:"rankAbbr,omitempty"`
	UnitID      int       `json:"unitId"` // 0 for a curated holder
	AsOf        time.Time `json:"asOf"`
	Source      string    `json:"source"`
	SourceLabel string    `json:"sourceLabel,omitempty"`
	Curated     bool      `json:"curated,omitempty"`
	Note        string    `json:"note,omitempty"`
	// DateNotPublished: the source names the holder but gives no date; AsOf
	// is then the date NammaTN read the source, not a record date.
	DateNotPublished bool `json:"dateNotPublished,omitempty"`
}

// curatedHead turns a dataset holder into an OrgHead (nil when absent/invalid).
func curatedHead(h *policedata.OrgHolder, headRank string) *OrgHead {
	if h == nil || policedata.ValidateHolder(*h) != nil {
		return nil
	}
	date := h.AsOf
	if h.DateNotPublished {
		date = h.Seen
	}
	asOf, _ := time.Parse("2006-01-02", date)
	abbr := policedata.RankAbbr(h.Title)
	if abbr == "" {
		abbr = policedata.RankAbbr(h.Title)
	}
	if abbr == "" {
		abbr = headRank
	}
	return &OrgHead{Name: h.Name, Designation: h.Title, RankAbbr: abbr, AsOf: asOf,
		Source: h.SourceURL, SourceLabel: h.SourceLabel, Curated: true, Note: h.Note,
		DateNotPublished: h.DateNotPublished}
}

// headPersonKey folds a name for comparing two records of the same person
// (honorifics, "IPS" and punctuation dropped).
func headPersonKey(name string) string {
	var parts []string
	for _, f := range strings.FieldsFunc(strings.ToUpper(name), func(r rune) bool {
		return !(r >= 'A' && r <= 'Z')
	}) {
		switch f {
		case "DR", "THIRU", "TMT", "SELVI", "SHRI", "SMT", "MR", "MRS", "MS", "IPS":
			continue
		}
		parts = append(parts, f)
	}
	return strings.Join(parts, " ")
}

// preferHead reconciles a portal-derived head with a curated one. The same
// person → the portal row (it links to the live office). Different people →
// the more recent official record wins (portal: its sync time; curated: the
// source's own date), so neither silently overrides a newer record. An
// undated curated listing loses to the portal.
func preferHead(portal, curated *OrgHead) *OrgHead {
	switch {
	case curated == nil:
		return portal
	case portal == nil:
		return curated
	case headPersonKey(portal.Name) == headPersonKey(curated.Name):
		return portal
	case curated.DateNotPublished:
		return portal // an undated listing never overrides a dated record
	case curated.AsOf.After(portal.AsOf):
		return curated
	default:
		return portal
	}
}

// OrgUnit is a structure node with its live counts (aggregated over descendants).
type OrgUnit struct {
	ID           int                  `json:"id"`
	Slug         string               `json:"slug"`
	Name         string               `json:"name"`
	NameTa       string               `json:"nameTa,omitempty"`
	Kind         string               `json:"kind"`
	Parent       string               `json:"parent,omitempty"`
	HeadRank     string               `json:"headRank,omitempty"`
	HeadTitle    string               `json:"headTitle,omitempty"`
	Abbr         string               `json:"abbr,omitempty"`
	Group        string               `json:"group,omitempty"`
	Summary      string               `json:"summary,omitempty"`
	Facts        []policedata.OrgFact `json:"facts"`
	SourcePage   string               `json:"sourcePage"`
	NoteYear     string               `json:"noteYear"`
	Sort         int                  `json:"sort"`
	DistrictID   *int                 `json:"districtId,omitempty"` // revenue district (police districts, host city)
	DistrictName string               `json:"districtName,omitempty"`
	ChildCount   int                  `json:"childCount"`
	StationCount int                  `json:"stationCount"`       // mapped stations, this node and below
	OfficeCount  int                  `json:"officeCount"`        // live DigiGov offices mapped here
	OfficerCount int                  `json:"officerCount"`       // officers on record in those offices
	OfficeID     *int                 `json:"officeId,omitempty"` // the main mapped office (most officers), for /police/offices/:id
	Head         *OrgHead             `json:"head,omitempty"`
	HeadVacant   bool                 `json:"headVacant,omitempty"` // the public page lists the head post as vacant
	// SubDivisions are a district's or city's sub-divisions (not its special wings).
	SubDivisions []OrgSubDivision `json:"subDivisions,omitempty"`
}

// OrgSubDivision is a sub-division in the statewide tree.
type OrgSubDivision struct {
	Name         string `json:"name"`
	RankAbbr     string `json:"rankAbbr,omitempty"` // DSP, ACP; "" when the page lists no officer for it
	Officer      string `json:"officer,omitempty"`
	Vacant       bool   `json:"vacant,omitempty"`
	StationCount int    `json:"stationCount"`
}

func subDivisions(h policedata.UnitHierarchy) []OrgSubDivision {
	var out []OrgSubDivision
	for _, d := range h.Divisions {
		if d.Special {
			continue
		}
		sd := OrgSubDivision{Name: d.Name, StationCount: len(d.Stations)}
		if len(d.Officers) > 0 {
			if d.Officers[0].RankAbbr == "DCP" {
				continue // a Deputy Commissioner's half of a city, not a sub-division
			}
			sd.RankAbbr, sd.Vacant = d.Officers[0].RankAbbr, true
			var names []string
			for _, o := range d.Officers {
				sd.Vacant = sd.Vacant && o.Vacant
				if o.Name != "" {
					names = append(names, o.Name)
				}
			}
			sd.Officer = strings.Join(names, ", ")
		}
		out = append(out, sd)
	}
	return out
}

// OrgPostRow is a sanctioned post in a node.
type OrgPostRow struct {
	Title      string `json:"title"`
	Rank       string `json:"rank,omitempty"`
	Sanctioned *int   `json:"sanctioned,omitempty"`
	SourcePage string `json:"sourcePage"`
}

// OrgOffice is a live DigiGov office mapped to a node.
type OrgOffice struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	UnitType     string `json:"unitType"`
	OfficerCount int    `json:"officerCount"`
}

// OrgUnitDetail is one node with its context.
type OrgUnitDetail struct {
	OrgUnit
	Chain    []OrgUnit    `json:"chain"`    // ancestors, State HQ first
	Children []OrgUnit    `json:"children"` // direct children, in order
	Posts    []OrgPostRow `json:"posts"`
	Offices  []OrgOffice  `json:"offices"`
	Officers []OrgOfficer `json:"officers"` // wings, HQ branches, zones and ranges: the posts the public pages list
	// Hierarchy is a police district's, city's or railway district's whole
	// chain of posts, down to its stations.
	Hierarchy *UnitHierarchy `json:"hierarchy,omitempty"`
}

// OrgOfficer is a post the public Contact Us pages list for a node, with its
// holder. Name is "" when the post is vacant or the page names nobody.
type OrgOfficer struct {
	Name        string    `json:"name"`
	Vacant      bool      `json:"vacant,omitempty"`
	Place       string    `json:"-"`
	Designation string    `json:"designation"`
	UnitID      int       `json:"unitId"`
	AsOf        time.Time `json:"asOf"`
}

// ListOrgUnits returns every node with counts and plausible live heads, in
// dataset order (parents before children).
func (s *PoliceStore) ListOrgUnits(ctx context.Context) ([]OrgUnit, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT o.id, o.slug, o.name, o.name_ta, o.kind, COALESCE(p.slug,''), o.head_rank, o.head_title, o.abbr,
		       o.chart_group, o.summary, o.facts, o.source_page, o.note_year, o.sort, o.revenue_district_id, COALESCE(d.name,''),
		       (SELECT count(*) FROM police_stations ps WHERE ps.org_unit_id = o.id),
		       (SELECT count(*) FROM police_units u WHERE u.org_unit_id = o.id AND u.duplicate_of IS NULL),
		       (SELECT count(*) FROM police_officers po JOIN police_units u ON u.id = po.unit_id WHERE u.org_unit_id = o.id AND u.duplicate_of IS NULL AND po.name <> ''),
		       (SELECT u.id FROM police_units u WHERE u.org_unit_id = o.id AND u.duplicate_of IS NULL
		         ORDER BY (SELECT count(*) FROM police_officers po WHERE po.unit_id = u.id) DESC, u.id LIMIT 1)
		FROM police_org_units o
		LEFT JOIN police_org_units p ON p.id = o.parent_id
		LEFT JOIN districts d ON d.id = o.revenue_district_id
		ORDER BY o.sort, o.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OrgUnit
	for rows.Next() {
		var u OrgUnit
		var facts []byte
		if err := rows.Scan(&u.ID, &u.Slug, &u.Name, &u.NameTa, &u.Kind, &u.Parent, &u.HeadRank, &u.HeadTitle, &u.Abbr,
			&u.Group, &u.Summary, &facts, &u.SourcePage, &u.NoteYear, &u.Sort, &u.DistrictID, &u.DistrictName,
			&u.StationCount, &u.OfficeCount, &u.OfficerCount, &u.OfficeID); err != nil {
			return nil, err
		}
		u.Facts = []policedata.OrgFact{}
		_ = json.Unmarshal(facts, &u.Facts)
		out = append(out, u)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()

	// Aggregate station counts up the tree (children come after parents in sort order).
	idx := map[string]int{}
	for i, u := range out {
		idx[u.Slug] = i
	}
	for i := len(out) - 1; i >= 0; i-- {
		if p, ok := idx[out[i].Parent]; ok {
			out[p].StationCount += out[i].StationCount
			out[p].ChildCount++
		}
	}
	heads, err := s.orgHeads(ctx, out)
	if err != nil {
		return nil, err
	}
	holders := map[string]*policedata.OrgHolder{}
	if st, err := policedata.Structure(); err == nil {
		for _, n := range st.Units {
			holders[n.Slug] = n.Holder
		}
	}
	public, err := s.publicOfficers(ctx)
	if err != nil {
		return nil, err
	}
	chains, err := s.territorialHierarchies(ctx)
	if err != nil {
		return nil, err
	}
	for i := range out {
		if pub, ok := public[out[i].Slug]; ok {
			if pub.head != nil {
				heads[out[i].ID] = pub.head
			}
			if out[i].OfficeID == nil && len(pub.officers) > 0 {
				id := pub.officers[0].UnitID
				out[i].OfficeID, out[i].OfficeCount = &id, 1
				for _, o := range pub.officers {
					if o.Name != "" {
						out[i].OfficerCount++
					}
				}
			}
			out[i].HeadVacant = pub.headVacant
		}
		out[i].Head = preferHead(heads[out[i].ID], curatedHead(holders[out[i].Slug], out[i].HeadRank))
		if out[i].OfficeID != nil && territorialKinds[out[i].Kind] {
			if h, ok := chains[*out[i].OfficeID]; ok {
				out[i].HeadVacant = h.HeadVacant()
				out[i].SubDivisions = subDivisions(h)
			}
		}
		out[i].HeadVacant = out[i].HeadVacant && out[i].Head == nil
	}
	return out, nil
}

// orgHeads picks, per node, the live officer who plausibly holds its head post:
// a real (non-placeholder) officer posted to an office mapped to the node whose
// rank is within the node's head rank — the canonical SP post for a police
// district, the Commissioner of Police for a commissionerate, and for a wing a
// single officer at the head rank (two or more at that rank → unknown). Zones,
// ranges and nodes with no mapped office have no live head.
func (s *PoliceStore) orgHeads(ctx context.Context, units []OrgUnit) (map[int]*OrgHead, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.org_unit_id, u.id, u.updated_at, po.name, po.designation, po.rank_order
		FROM police_officers po
		JOIN police_units u ON u.id = po.unit_id
		WHERE u.org_unit_id IS NOT NULL AND u.duplicate_of IS NULL AND po.name <> '' AND po.rank_order <= 7
		ORDER BY po.rank_order, po.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type cand struct {
		unitID      int
		asOf        time.Time
		name, desig string
		order       int
	}
	byNode := map[int][]cand{}
	for rows.Next() {
		var node int
		var c cand
		if err := rows.Scan(&node, &c.unitID, &c.asOf, &c.name, &c.desig, &c.order); err != nil {
			return nil, err
		}
		if isPlaceholderOfficer(c.name) {
			continue
		}
		byNode[node] = append(byNode[node], c)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := map[int]*OrgHead{}
	for _, u := range units {
		cs := byNode[u.ID]
		if len(cs) == 0 || u.HeadRank == "" {
			continue
		}
		pick := headCandidates(u.Kind, u.HeadRank, cs, func(c cand) (string, int) { return c.desig, c.order })
		names := map[string]bool{}
		for _, c := range pick {
			names[strings.ToUpper(strings.TrimSpace(c.name))] = true
		}
		if len(names) != 1 {
			continue // none, or ambiguous
		}
		c := pick[0]
		out[u.ID] = &OrgHead{Name: c.name, Designation: c.desig, RankAbbr: policedata.RankAbbr(c.desig),
			UnitID: c.unitID, AsOf: c.asOf, Source: "https://www.police.tn.gov.in"}
	}
	return out, nil
}

// nodeOfficers are the posts the public pages list for one node.
type nodeOfficers struct {
	head       *OrgHead
	headVacant bool
	officers   []OrgOfficer
}

// publicOfficers matches the public Contact Us blocks to structure nodes by
// exact block name and designation (policedata.StructurePublicPosts). A head
// needs exactly one real person in the head post.
func (s *PoliceStore) publicOfficers(ctx context.Context) (map[string]nodeOfficers, error) {
	// Every post of the block, vacant ones included; the roster alone until the
	// first sync has stored a block's posts.
	rows, err := s.pool.Query(ctx, `
		SELECT name, id, updated_at, holder, post, place, vacant FROM (
			SELECT u.name, u.id, p.updated_at, p.holder, p.post, p.place, p.vacant, 0 AS rank_order, p.sort
			FROM police_unit_posts p JOIN police_units u ON u.id = p.unit_id
			WHERE u.public_section_code IS NOT NULL AND u.duplicate_of IS NULL AND NOT p.is_station
			UNION ALL
			SELECT u.name, u.id, u.updated_at, po.name, po.designation, '', false, po.rank_order, po.sort_order
			FROM police_officers po JOIN police_units u ON u.id = po.unit_id
			WHERE u.public_section_code IS NOT NULL AND u.duplicate_of IS NULL AND u.unit_type = 'Special Unit'
			  AND NOT EXISTS (SELECT 1 FROM police_unit_posts p WHERE p.unit_id = u.id)
		) x ORDER BY id, rank_order, sort`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	blocks := map[string][]OrgOfficer{}
	for rows.Next() {
		var block string
		var o OrgOfficer
		if err := rows.Scan(&block, &o.UnitID, &o.AsOf, &o.Name, &o.Designation, &o.Place, &o.Vacant); err != nil {
			return nil, err
		}
		if o.Name != "" && isPlaceholderOfficer(o.Name) {
			continue
		}
		k := policedata.PublicPostKey(block)
		blocks[k] = append(blocks[k], o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out := map[string]nodeOfficers{}
	for slug, p := range policedata.StructurePublicPosts() {
		if n := matchPublicPosts(p, blocks[policedata.PublicPostKey(p.Section)]); len(n.officers) > 0 {
			out[slug] = n
		}
	}
	return out, nil
}

// matchPublicPosts picks a node's officers out of its block, head first.
func matchPublicPosts(p policedata.PublicPosts, block []OrgOfficer) nodeOfficers {
	others := map[string]bool{}
	for _, t := range p.Others {
		others[policedata.PublicPostKey(t)] = true
	}
	head := policedata.PublicPostKey(p.Head)
	var n nodeOfficers
	var heads, rest []OrgOfficer
	for _, o := range block {
		if p.Place != "" && !strings.EqualFold(o.Place, p.Place) {
			continue
		}
		switch k := policedata.PublicPostKey(o.Designation); {
		case head != "" && k == head:
			heads = append(heads, o)
		case p.Whole || others[k]:
			rest = append(rest, o)
		}
	}
	n.officers = append(heads, rest...)
	n.headVacant = len(heads) == 1 && heads[0].Vacant
	if len(heads) == 1 && heads[0].Name != "" {
		h := heads[0]
		n.head = &OrgHead{Name: h.Name, Designation: h.Designation, RankAbbr: policedata.RankAbbr(h.Designation),
			UnitID: h.UnitID, AsOf: h.AsOf, Source: "https://www.police.tn.gov.in"}
	}
	return n
}

// OrgUnitBySlug returns one node with its chain, children, posts and mapped
// offices. (nil, nil) when the slug is unknown.
func (s *PoliceStore) OrgUnitBySlug(ctx context.Context, slug string) (*OrgUnitDetail, error) {
	all, err := s.ListOrgUnits(ctx)
	if err != nil {
		return nil, err
	}
	return s.OrgUnitDetailFrom(ctx, all, slug)
}

func (s *PoliceStore) OrgUnitDetailFrom(ctx context.Context, all []OrgUnit, slug string) (*OrgUnitDetail, error) {
	idx := map[string]int{}
	for i, u := range all {
		idx[u.Slug] = i
	}
	i, ok := idx[slug]
	if !ok {
		return nil, nil
	}
	d := &OrgUnitDetail{OrgUnit: all[i], Chain: []OrgUnit{}, Children: []OrgUnit{}, Posts: []OrgPostRow{}, Offices: []OrgOffice{}, Officers: []OrgOfficer{}}
	for p := all[i].Parent; p != ""; {
		j, ok := idx[p]
		if !ok {
			break
		}
		d.Chain = append([]OrgUnit{all[j]}, d.Chain...)
		p = all[j].Parent
	}
	for _, u := range all {
		if u.Parent == slug {
			d.Children = append(d.Children, u)
		}
	}
	sort.SliceStable(d.Children, func(a, b int) bool { return d.Children[a].Sort < d.Children[b].Sort })

	rows, err := s.pool.Query(ctx, `SELECT title, rank, sanctioned, source_page FROM police_org_posts WHERE unit_id = $1 ORDER BY sort`, all[i].ID)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var p OrgPostRow
		if err := rows.Scan(&p.Title, &p.Rank, &p.Sanctioned, &p.SourcePage); err != nil {
			rows.Close()
			return nil, err
		}
		d.Posts = append(d.Posts, p)
	}
	rows.Close()
	rows, err = s.pool.Query(ctx, `
		SELECT u.id, u.name, u.unit_type, (SELECT count(*) FROM police_officers po WHERE po.unit_id = u.id AND po.name <> '')
		FROM police_units u WHERE u.org_unit_id = $1 AND u.duplicate_of IS NULL ORDER BY u.sort_order, u.name`, all[i].ID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var o OrgOffice
		if err := rows.Scan(&o.ID, &o.Name, &o.UnitType, &o.OfficerCount); err != nil {
			return nil, err
		}
		d.Offices = append(d.Offices, o)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	public, err := s.publicOfficers(ctx)
	if err != nil {
		return nil, err
	}
	if pub, ok := public[slug]; ok {
		d.Officers = pub.officers
	}
	if territorialKinds[d.Kind] && d.OfficeID != nil {
		if d.Hierarchy, err = s.unitHierarchy(ctx, *d.OfficeID); err != nil {
			return nil, err
		}
	}
	return d, nil
}

// orgSlugsByUnit returns police_units.id → structure slug for mapped offices.
func (s *PoliceStore) orgSlugsByUnit(ctx context.Context) (map[int]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT u.id, o.slug FROM police_units u JOIN police_org_units o ON o.id = u.org_unit_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	m := map[int]string{}
	for rows.Next() {
		var id int
		var slug string
		if err := rows.Scan(&id, &slug); err != nil {
			return nil, err
		}
		m[id] = slug
	}
	return m, rows.Err()
}

// stationOrg returns the structure slug, official station org ID and match
// method for a station ("" when unmapped).
func (s *PoliceStore) stationOrg(ctx context.Context, stationID int) (slug, official, method string, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT COALESCE(o.slug,''), COALESCE(ps.official_org_id,''), ps.org_match_method
		FROM police_stations ps LEFT JOIN police_org_units o ON o.id = ps.org_unit_id
		WHERE ps.id = $1`, stationID).Scan(&slug, &official, &method)
	if errors.Is(err, pgx.ErrNoRows) {
		err = nil
	}
	return
}

// headCandidates narrows a node's officers (rank-sorted) to those who could
// hold its head post: the canonical "SUPERINTENDENT OF POLICE" for a police /
// railway district; the canonical "COMMISSIONER OF POLICE" for a
// commissionerate, else (the portal lists city heads by rank) like a wing —
// the officers at the most senior rank present within the head-rank band
// (e.g. "IGP/DIG" → IGP or DIG). The caller treats more than one distinct
// name as unknown.
func headCandidates[T any](kind, headRank string, cs []T, rank func(T) (string, int)) []T {
	var pick []T
	switch kind {
	case "district", "railway_district":
		for _, c := range cs {
			if d, _ := rank(c); strings.ToUpper(strings.TrimSpace(d)) == "SUPERINTENDENT OF POLICE" {
				pick = append(pick, c)
			}
		}
		return pick
	case "commissionerate":
		for _, c := range cs {
			d, _ := rank(c)
			d = strings.ToUpper(d)
			if strings.Contains(d, "COMMISSIONER OF POLICE") && !strings.Contains(d, "ADDITIONAL") &&
				!strings.Contains(d, "DEPUTY") && !strings.Contains(d, "ASSISTANT") && !strings.Contains(d, "JOINT") {
				pick = append(pick, c)
			}
		}
		if len(pick) > 0 {
			return pick
		}
	}
	maxOrder := policedata.HeadRankOrder(headRank)
	minOrder := policedata.HeadRankOrder(strings.SplitN(headRank, "/", 2)[0])
	top := 0
	for _, c := range cs {
		_, o := rank(c)
		if o < minOrder || o > maxOrder || (top != 0 && o != top) {
			continue
		}
		top = o
		pick = append(pick, c)
	}
	return pick
}
