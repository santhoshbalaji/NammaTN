package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// PoliceStationRecord is a first-class police station: a named, mappable unit a
// citizen can browse, route an issue to, or report an issue about. Coordinates come
// from OpenStreetMap; district/taluk are resolved by PostGIS; the parent unit links
// to the officer directory for escalation contacts.
type PoliceStationRecord struct {
	ID           int       `json:"id"`
	Name         string    `json:"name"`
	NameLocal    string    `json:"nameLocal,omitempty"`
	StationType  string    `json:"stationType"`
	UnitID       *int      `json:"unitId,omitempty"`
	UnitName     string    `json:"unitName,omitempty"`
	DistrictID   *int      `json:"districtId,omitempty"`
	DistrictName string    `json:"districtName,omitempty"`
	TalukID      *int      `json:"talukId,omitempty"`
	TalukName    string    `json:"talukName,omitempty"`
	Address      string    `json:"address,omitempty"`
	Phone        string    `json:"phone,omitempty"`
	Email        string    `json:"email,omitempty"`
	Latitude     *float64  `json:"latitude,omitempty"`
	Longitude    *float64  `json:"longitude,omitempty"`
	DistanceKm   *float64  `json:"distanceKm,omitempty"` // set by NearestStations only
	OpenIssues   int       `json:"openIssues"`
	UpdatedAt    time.Time `json:"updatedAt"`
}

// PoliceStationDetail carries the officers reconciled to this station (Officers —
// often empty, since the portal rarely maps officers to a specific station) plus the
// parent unit's command officers as escalation contacts (Contacts — the district
// SP / Commissioner / DSPs a citizen can escalate to).
type PoliceStationDetail struct {
	PoliceStationRecord
	Officers []PoliceOfficer `json:"officers"`
	Contacts []PoliceOfficer `json:"contacts"`
	// The station's police district / commissionerate in the official structure
	// (police_org_units slug), how that link was made, and the station's ID in the
	// official police.tn.gov.in station list when matched by name.
	OrgUnitSlug    string `json:"orgUnitSlug,omitempty"`
	OrgMatchMethod string `json:"orgMatchMethod,omitempty"`
	OfficialOrgID  string `json:"officialOrgId,omitempty"`
	// SubDivision is the sub-division its public page lists it under.
	SubDivision *StationSubDivision `json:"subDivision,omitempty"`
}

// StationFilter narrows a station list query.
type StationFilter struct {
	DistrictID int
	OrgUnit    string // structure node slug (police district / commissionerate) the station is mapped to
	Type       string
	Query      string
	Limit      int
}

// StationsSeeded reports whether any police stations exist yet.
func (s *PoliceStore) StationsSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM police_stations`).Scan(&n)
	return n > 0, err
}

// PoliceStationInput is one station to upsert (from the OSM seed or a live sync).
type PoliceStationInput struct {
	SourceKey   string
	Name        string
	NameLocal   string
	StationType string
	Address     string
	Latitude    float64
	Longitude   float64
	Source      string
}

// SeedStations imports the embedded OpenStreetMap snapshot. Idempotent: re-running
// upserts by source_key, preserving any district/taluk/unit already resolved.
// Jurisdiction is left to ResolveStationJurisdiction (it needs TNGIS geometry).
func (s *PoliceStore) SeedStations(ctx context.Context) (int, error) {
	inputs := embeddedStationInputs()
	if len(inputs) == 0 {
		return 0, nil
	}
	return s.UpsertStations(ctx, inputs)
}

// UpsertStations writes a batch of stations in one transaction, keyed by source_key.
// District/taluk/unit columns are deliberately not touched on conflict so a resync
// never clobbers resolved jurisdiction.
func (s *PoliceStore) UpsertStations(ctx context.Context, inputs []PoliceStationInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	n := 0
	for _, in := range inputs {
		if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.SourceKey) == "" {
			continue
		}
		src := in.Source
		if src == "" {
			src = "osm"
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO police_stations
				(source_key, name, name_local, station_type, address,
				 latitude, longitude, geom, source, updated_at)
			SELECT $1,$2,$3,$4,$5,$6::float8,$7::float8, ST_SetSRID(ST_MakePoint($7::float8,$6::float8),4326), $8, now()
			WHERE NOT EXISTS (SELECT 1 FROM police_station_merges m WHERE m.old_row->>'source_key' = $1::text)
				AND NOT EXISTS (SELECT 1 FROM police_places_hidden h WHERE h.source_key = $1::text)
			ON CONFLICT (source_key) DO UPDATE SET
				name         = EXCLUDED.name,
				name_local   = EXCLUDED.name_local,
				station_type = EXCLUDED.station_type,
				address      = EXCLUDED.address,
				phone        = '',
				email        = '',
				latitude     = EXCLUDED.latitude,
				longitude    = EXCLUDED.longitude,
				geom         = EXCLUDED.geom,
				source       = EXCLUDED.source,
				updated_at   = now()
			WHERE police_stations.source <> 'tngis' OR EXCLUDED.source = 'tngis'`,
			in.SourceKey, in.Name, in.NameLocal, in.StationType, in.Address,
			in.Latitude, in.Longitude, src); err != nil {
			return 0, err
		}
		n++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// JurisdictionResult carries the counts from ResolveStationJurisdiction.
type JurisdictionResult struct {
	// Updated is the number of station rows that changed in the spatial-join pass.
	Updated int `json:"updated"`
	// FallbackResolved is the number of stations whose district was filled by the
	// centroid-distance fallback after the PostGIS spatial join left them NULL.
	FallbackResolved int `json:"fallbackResolved"`
	// Unresolved is the number of stations that still have no district_id after
	// both passes. Typically stations in un-ingested boundary areas or with bad coords.
	Unresolved int `json:"unresolved"`
}

// erodeAmmapettai is the one station whose map point is in the wrong district.
const erodeAmmapettai = "tngis:police_stations:742"

// ResolveStationJurisdiction backfills each station's taluk and district from
// its coordinates using the TNGIS boundary geometry (ApplyStructureMapping finds
// the office that runs it). Re-runnable on every
// boot (and after a TNGIS sync) — it only writes rows whose mapping changes, so it
// is cheap and self-healing once boundaries are present.
//
// Two passes are run:
//  1. PostGIS ST_Contains — exact point-in-polygon via taluk boundaries.
//  2. Centroid-distance fallback — for stations still missing a district after pass 1,
//     the nearest district centroid is used. This handles stations on district borders
//     whose coordinates fall just outside the boundary polygon, or whose taluk
//     geometry is not yet ingested.
func (s *PoliceStore) ResolveStationJurisdiction(ctx context.Context) (JurisdictionResult, error) {
	var jr JurisdictionResult

	// 1) taluk + district by point-in-polygon (district derived from the matched
	//    taluk, which is the most reliable containment).
	ct, err := s.pool.Exec(ctx, `
		WITH resolved AS (
			SELECT ps.id,
			       (SELECT t.id FROM taluks t
			          WHERE t.geom IS NOT NULL AND ST_Contains(t.geom, ps.geom)
			          ORDER BY t.id LIMIT 1) AS taluk_id
			FROM police_stations ps
			WHERE ps.geom IS NOT NULL AND ps.source_key <> $1
		)
		UPDATE police_stations ps SET
			taluk_id    = COALESCE(r.taluk_id, ps.taluk_id),
			district_id = COALESCE((SELECT district_id FROM taluks WHERE id = r.taluk_id), ps.district_id),
			updated_at  = now()
		FROM resolved r
		WHERE ps.id = r.id
		  AND r.taluk_id IS NOT NULL
		  AND (ps.taluk_id IS DISTINCT FROM r.taluk_id OR ps.district_id IS NULL)`, erodeAmmapettai)
	if err != nil {
		return jr, err
	}
	jr.Updated = int(ct.RowsAffected())

	// 2) Centroid-distance fallback: for stations still missing a district_id after
	//    the spatial join, find the nearest district by its ST_Centroid. This resolves
	//    stations on border edges whose point falls just outside the taluk polygon, and
	//    stations in areas where taluk geometry has not been ingested. The spatial join
	//    result always wins — this fallback only fills NULL district_id.
	//
	//    districts.geom is the boundary polygon imported from TNGIS WFS. When geom is
	//    present we use its centroid; when it is NULL we skip that district.
	fb, err := s.pool.Exec(ctx, `
		WITH nearest AS (
			SELECT ps.id,
			       (SELECT d.id FROM districts d
			          WHERE d.geom IS NOT NULL
			          ORDER BY ps.geom <-> ST_Centroid(d.geom)
			          LIMIT 1) AS district_id
			FROM police_stations ps
			WHERE ps.geom IS NOT NULL AND ps.district_id IS NULL
		)
		UPDATE police_stations ps SET
			district_id = n.district_id,
			updated_at  = now()
		FROM nearest n
		WHERE ps.id = n.id
		  AND n.district_id IS NOT NULL
		  AND ps.district_id IS DISTINCT FROM n.district_id`)
	if err != nil {
		// Non-fatal: the fallback requires district geometry; if it fails (e.g. no
		// PostGIS extension or districts have no geom yet) continue without it.
		_ = err
	} else {
		jr.FallbackResolved = int(fb.RowsAffected())
	}

	// The Cauvery is the border here and the map point of Erode's Ammapettai lies
	// just across it, which made it a second Ammapet of Salem city.
	if _, err := s.pool.Exec(ctx, `
		UPDATE police_stations ps SET district_id = t.district_id, taluk_id = t.id, updated_at = now()
		FROM taluks t JOIN districts d ON d.id = t.district_id
		WHERE ps.source_key = $1 AND d.name = 'Erode' AND ps.district_id IS DISTINCT FROM t.district_id
		  AND t.id = (SELECT n.id FROM taluks n WHERE n.district_id = d.id AND n.geom IS NOT NULL ORDER BY n.geom <-> ps.geom LIMIT 1)`,
		erodeAmmapettai); err != nil {
		return jr, err
	}

	// 3) Count remaining unresolved stations (no district after both passes).
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM police_stations WHERE district_id IS NULL`).Scan(&jr.Unresolved); err != nil {
		return jr, err
	}

	return jr, nil
}

const stationSelect = `
	SELECT ps.id, ps.name, ps.name_local, ps.station_type,
	       ps.unit_id, COALESCE(u.name,''),
	       ps.district_id, COALESCE(d.name,''),
	       ps.taluk_id, COALESCE(t.name,''),
	       ps.address, ps.phone, ps.email, ps.latitude, ps.longitude, ps.updated_at,
	       (SELECT count(*) FROM issues i
	          WHERE i.police_station_id = ps.id
	            AND i.is_public
	            AND i.status NOT IN ('resolved','closed','rejected')) AS open_issues
	FROM police_stations ps
	LEFT JOIN police_units u ON u.id = ps.unit_id
	LEFT JOIN districts     d ON d.id = ps.district_id
	LEFT JOIN taluks        t ON t.id = ps.taluk_id`

func scanStation(rows interface {
	Scan(dest ...any) error
}) (PoliceStationRecord, error) {
	var r PoliceStationRecord
	err := rows.Scan(&r.ID, &r.Name, &r.NameLocal, &r.StationType,
		&r.UnitID, &r.UnitName, &r.DistrictID, &r.DistrictName, &r.TalukID, &r.TalukName,
		&r.Address, &r.Phone, &r.Email, &r.Latitude, &r.Longitude, &r.UpdatedAt, &r.OpenIssues)
	return r, err
}

// ListStations returns stations matching the filter, ordered by name.
func (s *PoliceStore) ListStations(ctx context.Context, f StationFilter) ([]PoliceStationRecord, error) {
	var conds []string
	var args []any
	if f.DistrictID > 0 {
		args = append(args, f.DistrictID)
		conds = append(conds, fmt.Sprintf("ps.district_id = $%d", len(args)))
	}
	if slug := strings.TrimSpace(f.OrgUnit); slug != "" {
		args = append(args, slug)
		conds = append(conds, fmt.Sprintf("ps.org_unit_id = (SELECT id FROM police_org_units WHERE slug = $%d)", len(args)))
	}
	if t := strings.TrimSpace(f.Type); t != "" {
		args = append(args, t)
		conds = append(conds, fmt.Sprintf("ps.station_type = $%d", len(args)))
	}
	if q := strings.TrimSpace(f.Query); q != "" {
		args = append(args, q)
		n := len(args)
		conds = append(conds, fmt.Sprintf("(ps.name ILIKE '%%' || $%d || '%%' OR ps.address ILIKE '%%' || $%d || '%%')", n, n))
	}
	query := stationSelect
	if len(conds) > 0 {
		query += "\n\tWHERE " + strings.Join(conds, " AND ")
	}
	query += "\n\tORDER BY ps.name"
	limit := f.Limit
	if limit <= 0 || limit > 2000 {
		limit = 500
	}
	args = append(args, limit)
	query += fmt.Sprintf("\n\tLIMIT $%d", len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PoliceStationRecord{}
	for rows.Next() {
		r, err := scanStation(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// PoliceStationPoint is a lean map marker for one geotagged police station —
// id/name/type/coordinates only, for the public facilities layer on the citizen map.
type PoliceStationPoint struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// ListStationPoints returns every geotagged police station as a lean map marker.
// Reads off geom (not the latitude/longitude scalar columns) so a marker is only
// returned once the station has a resolvable point geometry.
func (s *PoliceStore) ListStationPoints(ctx context.Context) ([]PoliceStationPoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, COALESCE(station_type,''), ST_Y(geom), ST_X(geom)
		FROM police_stations
		WHERE geom IS NOT NULL
		ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PoliceStationPoint{}
	for rows.Next() {
		var p PoliceStationPoint
		if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Latitude, &p.Longitude); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// StationByID returns one station with its parent unit's command officers as
// escalation contacts. Returns (nil, nil) when not found.
func (s *PoliceStore) StationByID(ctx context.Context, id int) (*PoliceStationDetail, error) {
	row := s.pool.QueryRow(ctx, stationSelect+"\n\tWHERE ps.id = $1", id)
	rec, err := scanStation(row)
	if err != nil {
		if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
		// An app that still holds the address of a merged entry gets the station.
		to, err := s.StationMergedInto(ctx, id)
		if err != nil || to == 0 {
			return nil, err
		}
		return s.StationByID(ctx, to)
	}
	detail := &PoliceStationDetail{PoliceStationRecord: rec, Officers: []PoliceOfficer{}, Contacts: []PoliceOfficer{}}
	if detail.OrgUnitSlug, detail.OfficialOrgID, detail.OrgMatchMethod, err = s.stationOrg(ctx, rec.ID); err != nil {
		return nil, err
	}
	if detail.SubDivision, err = s.stationSubDivision(ctx, rec.ID, rec.Name); err != nil {
		return nil, err
	}

	// Officers reconciled to this specific station (the SHO / posted staff), if any.
	porows, err := s.pool.Query(ctx, `
		SELECT id, name, designation, rank_order, is_command, is_ips,
		       COALESCE(station,''), COALESCE(police_station,''), COALESCE(phone,''),
		       COALESCE(email,''), COALESCE(address,''), officer_id
		FROM police_officers
		WHERE police_station_id = $1 AND name <> ''
		ORDER BY rank_order, name
		LIMIT 12`, rec.ID)
	if err != nil {
		return nil, err
	}
	for porows.Next() {
		var o PoliceOfficer
		if err := porows.Scan(&o.ID, &o.Name, &o.Designation, &o.RankOrder, &o.IsCommand,
			&o.IsIPS, &o.Station, &o.PoliceStation, &o.Phone, &o.Email, &o.Address, &o.OfficerID); err != nil {
			porows.Close()
			return nil, err
		}
		detail.Officers = append(detail.Officers, o)
	}
	porows.Close()
	if err := porows.Err(); err != nil {
		return nil, err
	}

	if rec.UnitID != nil {
		orows, err := s.pool.Query(ctx, `
			SELECT id, name, designation, rank_order, is_command, is_ips,
			       COALESCE(station,''), COALESCE(police_station,''), COALESCE(phone,''),
			       COALESCE(email,''), COALESCE(address,''), officer_id
			FROM police_officers
			WHERE unit_id = $1 AND is_command = TRUE AND name <> ''
			ORDER BY rank_order, name
			LIMIT 6`, *rec.UnitID)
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
			detail.Contacts = append(detail.Contacts, o)
		}
		if err := orows.Err(); err != nil {
			return nil, err
		}
	}
	for i := range detail.Officers {
		enrichOfficer(&detail.Officers[i])
	}
	for i := range detail.Contacts {
		enrichOfficer(&detail.Contacts[i])
	}
	return detail, nil
}

// NearestStations returns stations ordered by distance from a point. When
// preferredType is set (e.g. "all_women"), matching stations are biased to the top
// before falling back to the nearest of any type. Each record carries DistanceKm.
func (s *PoliceStore) NearestStations(ctx context.Context, lat, lng float64, preferredType string, limit int) ([]PoliceStationRecord, error) {
	if limit <= 0 || limit > 50 {
		limit = 10
	}
	// args: $1 lng, $2 lat (ST_MakePoint is x=lng, y=lat)
	args := []any{lng, lat}
	order := "distance_km"
	preferredType = strings.TrimSpace(preferredType)
	if preferredType != "" {
		args = append(args, preferredType)
		order = fmt.Sprintf("(CASE WHEN ps.station_type = $%d THEN 0 ELSE 1 END), distance_km", len(args))
	}
	args = append(args, limit)
	query := fmt.Sprintf(`
		SELECT ps.id, ps.name, ps.name_local, ps.station_type,
		       ps.unit_id, COALESCE(u.name,''),
		       ps.district_id, COALESCE(d.name,''),
		       ps.taluk_id, COALESCE(t.name,''),
		       ps.address, ps.phone, ps.email, ps.latitude, ps.longitude, ps.updated_at,
		       (SELECT count(*) FROM issues i
		          WHERE i.police_station_id = ps.id AND i.is_public
		            AND i.status NOT IN ('resolved','closed','rejected')) AS open_issues,
		       ST_Distance(ps.geom::geography, ST_SetSRID(ST_MakePoint($1,$2),4326)::geography)/1000.0 AS distance_km
		FROM police_stations ps
		LEFT JOIN police_units u ON u.id = ps.unit_id
		LEFT JOIN districts     d ON d.id = ps.district_id
		LEFT JOIN taluks        t ON t.id = ps.taluk_id
		WHERE ps.geom IS NOT NULL
		ORDER BY %s
		LIMIT $%d`, order, len(args))

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []PoliceStationRecord{}
	for rows.Next() {
		var r PoliceStationRecord
		var dist float64
		if err := rows.Scan(&r.ID, &r.Name, &r.NameLocal, &r.StationType,
			&r.UnitID, &r.UnitName, &r.DistrictID, &r.DistrictName, &r.TalukID, &r.TalukName,
			&r.Address, &r.Phone, &r.Email, &r.Latitude, &r.Longitude, &r.UpdatedAt, &r.OpenIssues, &dist); err != nil {
			return nil, err
		}
		d := dist
		r.DistanceKm = &d
		out = append(out, r)
	}
	return out, rows.Err()
}

// normStationName normalizes a station / officer-posting name for reconciliation
// so "Mylapore PS" and "Mylapore Police Station" collapse to the same key.
func normStationName(name string) string {
	u := NormalizeName(name) // upper + strip punctuation
	for _, sfx := range []string{" POLICE STATION", " PS", " P S", " THANA", " STATION", " OUT POST", " OUTPOST", " CHOWKI", " CIRCLE"} {
		for strings.HasSuffix(u, sfx) {
			u = strings.TrimSpace(strings.TrimSuffix(u, sfx))
		}
	}
	return strings.TrimSpace(u)
}

// OfficerStationReconcileResult carries the audit counts from ReconcileOfficerStations.
type OfficerStationReconcileResult struct {
	// Scanned is the total officers considered (those with a non-empty station field).
	Scanned int `json:"scanned"`
	// Linked is the total officers that received (or already had) a station link after
	// this run — i.e. the number with station_match_method != 'unmatched'.
	Linked int `json:"linked"`
	// ByMethod counts links by how they were resolved: 'exact', 'normalized', 'global'.
	ByMethod map[string]int `json:"byMethod"`
	// Unmatched is the number of officers whose station posting could not be linked.
	Unmatched int `json:"unmatched"`
}

// ReconcileOfficerStations best-effort links officers to a physical station by
// matching the officer's posting name to a station — within the officer's district
// when known, else by a globally-unique name in or next to the office's
// district (a name alone once put a Chennai officer on a Cuddalore station, and
// town stations under railway police). The portal carries no station id, so
// this recovers what it safely can; unmatched officers stay unlinked (the station
// page then shows district command as escalation). Officers whose posting is just
// the district name (e.g. the SP) are skipped to avoid false matches. Also backfills
// an officer's taluk from the matched station. Records the match method in
// station_match_method. Returns a structured audit result.
func (s *PoliceStore) ReconcileOfficerStations(ctx context.Context) (OfficerStationReconcileResult, error) {
	var res OfficerStationReconcileResult
	res.ByMethod = map[string]int{}
	type stRef struct {
		id       int
		taluk    *int
		district int
		railway  bool
	}
	// exactByDist[districtID][exactNormName] → station ref (for exact-match within district)
	exactByDist := map[int]map[string]stRef{}
	// normByDist[districtID][normalizedName] → station ref (for normalized-match within district)
	normByDist := map[int]map[string]stRef{}
	// global[normalizedName] → all stations with that name (for global unique fallback)
	global := map[string][]stRef{}
	// exactGlobal[exactNormName] → all stations
	exactGlobal := map[string][]stRef{}

	srows, err := s.pool.Query(ctx, `
		SELECT id, district_id, name, taluk_id, station_type = 'railway' FROM police_stations
		UNION ALL
		-- A merged entry's spelling still finds the station.
		SELECT ps.id, ps.district_id, m.old_row->>'name', ps.taluk_id, ps.station_type = 'railway'
		FROM police_station_merges m JOIN police_stations ps ON ps.id = m.station_id`)
	if err != nil {
		return res, err
	}
	for srows.Next() {
		var id int
		var district, taluk *int
		var name string
		var railway bool
		if err := srows.Scan(&id, &district, &name, &taluk, &railway); err != nil {
			srows.Close()
			return res, err
		}
		ref := stRef{id: id, taluk: taluk, railway: railway}
		if district != nil {
			ref.district = *district
		}

		// exact key: NormalizeName only (upper + strip punctuation, no suffix stripping)
		exactKey := NormalizeName(name)
		// normalized key: also strip "POLICE STATION" / "PS" suffixes
		normKey := normStationName(name)

		same := func(r stRef) bool { return r.id == id }
		if exactKey != "" && !slices.ContainsFunc(exactGlobal[exactKey], same) {
			exactGlobal[exactKey] = append(exactGlobal[exactKey], ref)
		}
		if normKey != "" && !slices.ContainsFunc(global[normKey], same) {
			global[normKey] = append(global[normKey], ref)
		}
		if district != nil {
			if exactKey != "" {
				em := exactByDist[*district]
				if em == nil {
					em = map[string]stRef{}
					exactByDist[*district] = em
				}
				if _, exists := em[exactKey]; !exists {
					em[exactKey] = ref
				}
			}
			if normKey != "" {
				nm := normByDist[*district]
				if nm == nil {
					nm = map[string]stRef{}
					normByDist[*district] = nm
				}
				if _, exists := nm[normKey]; !exists {
					nm[normKey] = ref
				}
			}
		}
	}
	srows.Close()
	if err := srows.Err(); err != nil {
		return res, err
	}

	// The spelling of an office's own public page finds its station, for the
	// officers of that office only.
	type listed struct{ unit, name string }
	onOwnPage := map[listed]stRef{}
	for _, r := range reviewedStations {
		if r.listed == "" {
			continue
		}
		var ref stRef
		err := s.pool.QueryRow(ctx, `SELECT id, taluk_id FROM police_stations WHERE source_key = $1`, r.key).Scan(&ref.id, &ref.taluk)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return res, err
		}
		onOwnPage[listed{r.unit, normStationName(r.listed)}] = ref
	}

	// District id → normalized district name, to skip an officer whose posting is
	// just the district name (the SP) matching a same-named station.
	distName := map[int]string{}
	drows, err := s.pool.Query(ctx, `SELECT id, name FROM districts`)
	if err != nil {
		return res, err
	}
	for drows.Next() {
		var id int
		var name string
		if err := drows.Scan(&id, &name); err != nil {
			drows.Close()
			return res, err
		}
		distName[id] = normStationName(name)
	}
	drows.Close()
	if err := drows.Err(); err != nil {
		return res, err
	}

	near, err := s.nearDistricts(ctx)
	if err != nil {
		return res, err
	}
	// Two city forces have no revenue district of their own.
	officeHomes := map[string]int{}
	for id, name := range distName {
		switch name {
		case "THIRUVALLUR":
			officeHomes["AVADI CITY"] = id
		case "CHENGALPATTU":
			officeHomes["TAMBARAM CITY"] = id
		}
	}

	type plan struct {
		officerID, stationID int
		taluk                *int
		method               string
	}
	var plans []plan
	unmatchedIDs := []int{}

	orows, err := s.pool.Query(ctx, `
		SELECT po.id, po.station, u.revenue_district_id, u.name, COALESCE(o.slug, '')
		FROM police_officers po
		JOIN police_units u ON u.id = po.unit_id
		LEFT JOIN police_org_units o ON o.id = u.org_unit_id
		WHERE po.station IS NOT NULL AND po.station <> ''`)
	if err != nil {
		return res, err
	}
	for orows.Next() {
		var officerID int
		var station, office, slug string
		var district *int
		if err := orows.Scan(&officerID, &station, &district, &office, &slug); err != nil {
			orows.Close()
			return res, err
		}
		exactKey := NormalizeName(station)
		normKey := normStationName(station)
		if normKey == "" {
			continue
		}
		res.Scanned++
		if district != nil && normKey == distName[*district] {
			// officer posting IS the district itself (e.g. the SP) — skip
			unmatchedIDs = append(unmatchedIDs, officerID)
			res.Unmatched++
			continue
		}

		var ref stRef
		method := ""

		// 0) as the office's own page spells it
		if r, ok := onOwnPage[listed{slug, normKey}]; ok {
			ref, method = r, "exact"
		}
		// 1) exact within district
		if method == "" && district != nil {
			if em := exactByDist[*district]; em != nil {
				if r, ok := em[exactKey]; ok {
					ref, method = r, "exact"
				}
			}
		}
		// 2) normalized within district
		if method == "" && district != nil {
			if nm := normByDist[*district]; nm != nil {
				if r, ok := nm[normKey]; ok {
					ref, method = r, "normalized"
				}
			}
		}
		// A unique name counts only where the office can reach: railway police
		// run railway stations, any other office its own and touching districts.
		home := officeHomes[office]
		if district != nil {
			home = *district
		}
		reach := func(r stRef) bool {
			if strings.HasSuffix(office, " Railways") {
				return r.railway
			}
			return home == 0 || near[home][r.district]
		}
		// 3) exact globally unique
		if method == "" {
			if list := exactGlobal[exactKey]; len(list) == 1 && reach(list[0]) {
				ref, method = list[0], "global"
			}
		}
		// 4) normalized globally unique
		if method == "" {
			if list := global[normKey]; len(list) == 1 && reach(list[0]) {
				ref, method = list[0], "global"
			}
		}

		if method != "" {
			plans = append(plans, plan{officerID, ref.id, ref.taluk, method})
		} else {
			unmatchedIDs = append(unmatchedIDs, officerID)
			res.Unmatched++
		}
	}
	orows.Close()
	if err := orows.Err(); err != nil {
		return res, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer tx.Rollback(ctx)

	for _, p := range plans {
		ct, err := tx.Exec(ctx, `
			UPDATE police_officers
			SET police_station_id    = $1,
			    taluk_id             = COALESCE(taluk_id, $2),
			    station_match_method = $3,
			    updated_at           = now()
			WHERE id = $4 AND (police_station_id IS DISTINCT FROM $1 OR station_match_method IS DISTINCT FROM $3)`,
			p.stationID, p.taluk, p.method, p.officerID)
		if err != nil {
			return res, err
		}
		if ct.RowsAffected() > 0 {
			res.Linked++
			res.ByMethod[p.method]++
		}
	}

	// Mark unmatched officers explicitly so auditors can filter them.
	if len(unmatchedIDs) > 0 {
		if _, err := tx.Exec(ctx, `
			UPDATE police_officers
			SET station_match_method = 'unmatched', police_station_id = NULL, updated_at = now()
			WHERE id = ANY($1) AND (station_match_method IS DISTINCT FROM 'unmatched' OR police_station_id IS NOT NULL)`,
			unmatchedIDs); err != nil {
			return res, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return res, err
	}
	return res, nil
}

// nearDistricts maps each district to itself and the districts that touch it.
// A district without a boundary yet is near every other.
func (s *PoliceStore) nearDistricts(ctx context.Context) (map[int]map[int]bool, error) {
	rows, err := s.pool.Query(ctx, `
		-- Rough outlines: on the detailed boundaries this takes minutes.
		WITH d AS MATERIALIZED (SELECT id, ST_Simplify(geom, 0.01) AS g FROM districts)
		SELECT a.id, b.id FROM d a JOIN d b
		  ON a.id = b.id OR a.g IS NULL OR b.g IS NULL OR ST_DWithin(a.g, b.g, 0.03)`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	near := map[int]map[int]bool{}
	for rows.Next() {
		var a, b int
		if err := rows.Scan(&a, &b); err != nil {
			return nil, err
		}
		if near[a] == nil {
			near[a] = map[int]bool{}
		}
		near[a][b] = true
	}
	return near, rows.Err()
}
