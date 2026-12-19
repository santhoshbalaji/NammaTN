package store

// The information page under a petition (GET /petitions/{id}/context): who
// decides, official records about the petition's topic in its place, related
// petitions and public reports, so a citizen can judge whether to sign.
//
// Everything is computed from official data already in the database, apart
// from the admin-approved links (petition_links.go).
// Three rules hold throughout:
//   - no money: no budget, allocation or amount table is ever read, and a
//     related petition or report whose title mentions money is left out
//     (never edited);
//   - no contacts: no phone number, email or address column is ever read;
//   - official sources only: TNGIS-linked facilities and stations, the
//     government directory for ministers and collectors, each panel with the
//     date it was checked and the official URL it came from.

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/deptdata"
)

// PetitionContext is the computed information page of one petition.
type PetitionContext struct {
	Decides []PetitionDecider `json:"decides"`
	// Panels are official records about the petition's topic in its place;
	// empty for a topic with no official dataset.
	Panels []PetitionContextPanel `json:"panels"`
	// Petitions are up to three published petitions on the same topic or
	// department, the same place first.
	Petitions []SimilarPetition `json:"petitions"`
	// Reports are up to three public reports in the same place and department.
	Reports []PetitionContextReport `json:"reports"`
	// Links are the admin-approved official links (petition_links.go); only
	// for a published petition, never one held, hidden or merged.
	Links []PetitionContextLink `json:"links"`
}

// Decider roles.
const (
	DeciderDepartment = "department"
	DeciderMinister   = "minister"
	DeciderCollector  = "collector"
	DeciderMLAs       = "mlas"
)

// PetitionDecider is one office that decides what a petition asks. An "mlas"
// entry is a district's constituency list (Count seats), never one MLA: a
// petition has no constituency.
type PetitionDecider struct {
	Role      string `json:"role"`
	Name      string `json:"name"`
	NameLocal string `json:"nameLocal,omitempty"`
	// Office is the official title as the source writes it, e.g. "Minister
	// for Health, Medical Education and Family Welfare".
	Office string `json:"office,omitempty"`
	// Place is the district a collector or an MLA list belongs to.
	Place      string `json:"place,omitempty"`
	PlaceLocal string `json:"placeLocal,omitempty"`
	// Count is the number of constituencies (role "mlas").
	Count int `json:"count,omitempty"`
	// Link is the in-app directory page (a path, may carry a query).
	Link      string `json:"link"`
	SourceURL string `json:"sourceUrl"`
	// AsOf is the date (YYYY-MM-DD) the record was checked, when known.
	AsOf string `json:"asOf,omitempty"`
}

// PetitionContextPanel is one table of official records.
type PetitionContextPanel struct {
	Topic      string `json:"topic"`
	Title      string `json:"title"`
	TitleLocal string `json:"titleLocal,omitempty"`
	// AsOf is the date (YYYY-MM-DD) of the official data.
	AsOf       string `json:"asOf"`
	SourceURL  string `json:"sourceUrl"`
	SourceName string `json:"sourceName"`
	// Link is the in-app directory with the full records.
	Link    string                  `json:"link,omitempty"`
	Columns []PetitionContextColumn `json:"columns"`
	// Rows are the cells in English; RowsLocal the same cells in Tamil where
	// the source has a Tamil name (else the English cell).
	Rows      [][]string `json:"rows"`
	RowsLocal [][]string `json:"rowsLocal"`
	// Truncated is true when rows were cut at the row limit.
	Truncated bool `json:"truncated,omitempty"`
}

// PetitionContextColumn is one column of a panel.
type PetitionContextColumn struct {
	Label      string `json:"label"`
	LabelLocal string `json:"labelLocal"`
	Numeric    bool   `json:"numeric,omitempty"`
}

// PetitionContextReport is a public report: its id, title and public status.
type PetitionContextReport struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

// PetitionContextLink is an admin-approved official link, read through a
// projection with no money and no contacts: a facility or local body by name
// and district, a scheme by name and status, a commitment by title, status and
// target, a Policy Note table by title and page.
type PetitionContextLink struct {
	ID int64 `json:"id"`
	// Kind is the target type: hospital, police_station, local_body, scheme,
	// commitment, policy_table or source.
	Kind string `json:"kind"`
	// Relation: serves_area, related_programme or official_statement.
	Relation   string `json:"relation"`
	Title      string `json:"title"`
	TitleLocal string `json:"titleLocal,omitempty"`
	// Place is the district of a facility or local body.
	Place      string `json:"place,omitempty"`
	PlaceLocal string `json:"placeLocal,omitempty"`
	// Status is a scheme's or commitment's status as recorded, or a local
	// body's kind.
	Status string `json:"status,omitempty"`
	// Target is a commitment's stated target.
	Target string `json:"target,omitempty"`
	// Page is the page of the source (or of the Policy Note table).
	Page string `json:"page,omitempty"`
	// URL is the in-app page (a path, may carry a query) or, for a Policy Note
	// table or a bare source, the official document.
	URL         string `json:"url"`
	SourceURL   string `json:"sourceUrl"`
	SourceTitle string `json:"sourceTitle,omitempty"`
	// AsOf is the source's date (YYYY-MM-DD), when known.
	AsOf string `json:"asOf,omitempty"`
}

const (
	// petitionContextRows bounds every panel; the in-app directory has the rest.
	petitionContextRows = 60
	// petitionContextMaxDistricts mirrors maxPetitionDistricts.
	petitionContextMaxDistricts = 10

	// spatialSnapshotCheckedOn is when the reviewed TNGIS snapshot of police
	// stations and health facilities was read (reference_spatial_refresh.go).
	spatialSnapshotCheckedOn = "2026-10-13"
	// wardSnapshotCapturedOn is when the embedded TNGIS urban-local-body
	// snapshot was captured (local_bodies.go, scripts/ward-boundaries).
	wardSnapshotCapturedOn = "2026-07-22"

	tngisSourceName              = "TNGIS, Government of Tamil Nadu"
	tngisPoliceStationsSourceURL = "https://tngis.tn.gov.in/tngismaps/wfs?service=WFS&version=1.0.0&request=GetFeature&typeName=generic_viewer%3Apolice_stations"
	tngisLocalBodiesSourceURL    = "https://tngis.tn.gov.in/tngismaps/wfs?service=WFS&version=1.0.0&request=GetFeature&typeName=tnrd%3Aurban_local_bodies"
	collectorsSourceURL          = "https://www.tn.gov.in/district_collector.php"
	tnGovSourceURL               = "https://www.tn.gov.in/"
)

// moneyMention matches a title that talks about money; such a related
// petition or report is left out of the page rather than shown or edited.
var moneyMention = regexp.MustCompile(`(?i)₹|\brs\.?\s*[0-9]|\binr\b|\bcrores?\b|\blakhs?\b|\brupees?\b|கோடி|லட்சம்|ரூபா|ரூ\.`)

// sensitiveCategorySlugs are the built-in confidential report categories
// (women safety, crime, corruption, mining): never listed on a petition.
func sensitiveCategorySlugs() []string {
	out := make([]string, 0, len(votingDisabledCategories))
	for slug := range votingDisabledCategories {
		out = append(out, slug)
	}
	return out
}

// petitionPlace is where a petition applies: one district, several, or the
// whole state.
type petitionPlace struct {
	statewide bool  // the whole state (no district list)
	districts []int // one, or 2 to 10
}

func (p petitionPlace) single() bool { return !p.statewide && len(p.districts) == 1 }

// PetitionContext computes the information page. Visibility is GetPetition's:
// a hidden petition (held for review, or taken down) exists only for its
// author and admins. A merged one has no text for anyone, so no page either.
func (s *ParticipationStore) PetitionContext(ctx context.Context, id int, viewerID string, admin bool) (*PetitionContext, error) {
	var (
		visibility, dept, topic string
		authorID                string
		statewide               bool
		districtID              *int
		districts               []int
	)
	err := s.pool.QueryRow(ctx, `SELECT p.visibility, COALESCE(p.department_slug,''), p.topic,
		COALESCE(p.author_user_id::text,''), p.statewide, p.district_id,
		ARRAY(SELECT x.district_id FROM proposal_districts x WHERE x.proposal_id = p.id ORDER BY x.district_id)
		FROM proposals p WHERE p.id = $1`, id).Scan(&visibility, &dept, &topic, &authorID, &statewide, &districtID, &districts)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	mine := viewerID != "" && authorID == viewerID
	if visibility == "merged" || (visibility == "hidden" && !mine && !admin) {
		return nil, ErrNotFound
	}

	place := petitionPlace{}
	switch {
	case len(districts) > 0:
		place.districts = districts[:min(len(districts), petitionContextMaxDistricts)]
	case districtID != nil && !statewide:
		place.districts = []int{*districtID}
	case statewide:
		place.statewide = true
	}

	out := &PetitionContext{
		Decides: []PetitionDecider{}, Panels: []PetitionContextPanel{},
		Petitions: []SimilarPetition{}, Reports: []PetitionContextReport{}, Links: []PetitionContextLink{},
	}
	if out.Decides, err = s.contextDeciders(ctx, dept, place); err != nil {
		return nil, err
	}
	if out.Panels, err = s.contextPanels(ctx, topic, place); err != nil {
		return nil, err
	}
	if out.Petitions, err = s.contextPetitions(ctx, id, topic, dept, place); err != nil {
		return nil, err
	}
	if out.Reports, err = s.contextReports(ctx, dept, place); err != nil {
		return nil, err
	}
	// Approved links are public only while the petition is: its author or an
	// admin looking at a held or hidden one sees none.
	if visibility == "published" {
		if out.Links, err = s.contextLinks(ctx, id); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// ---- Who decides ----

func (s *ParticipationStore) contextDeciders(ctx context.Context, dept string, place petitionPlace) ([]PetitionDecider, error) {
	out := []PetitionDecider{}
	if dept != "" {
		var d PetitionDecider
		err := s.pool.QueryRow(ctx, `SELECT name, COALESCE(name_local,''),
			COALESCE(NULLIF(source_url,''), NULLIF(website,''), '')
			FROM departments WHERE slug = $1`, dept).Scan(&d.Name, &d.NameLocal, &d.SourceURL)
		switch {
		case errors.Is(err, pgx.ErrNoRows):
		case err != nil:
			return nil, err
		default:
			d.Role, d.Link = DeciderDepartment, "/departments/"+dept
			if !isHTTPS(d.SourceURL) {
				d.SourceURL = tnGovSourceURL
			}
			out = append(out, d)
		}
		positions := map[string]string{}
		for _, m := range deptdata.Ministers() {
			positions[m.Name] = m.Position
		}
		for i, name := range ministersForDepartment(dept) {
			if i == 3 {
				break
			}
			out = append(out, PetitionDecider{
				Role: DeciderMinister, Name: name, Office: positions[name],
				Link:      "/government/ministers/" + publicMinisterSlug(name),
				SourceURL: deptdata.MinisterSource, AsOf: deptdata.MinistersCheckedOn,
			})
		}
	}
	if place.statewide || len(place.districts) == 0 {
		// A statewide petition has no collector; its MLAs are all 234 seats.
		if place.statewide {
			var seats int
			if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM assembly_constituencies`).Scan(&seats); err != nil {
				return nil, err
			}
			if seats > 0 {
				out = append(out, PetitionDecider{
					Role: DeciderMLAs, Name: "Tamil Nadu", NameLocal: "தமிழ்நாடு", Count: seats,
					Link: "/assemblies", SourceURL: "https://www.assembly.tn.gov.in/",
				})
			}
		}
		return out, nil
	}

	// One collector and one constituency list per district, in name order.
	rows, err := s.pool.Query(ctx, `SELECT d.id, d.name, COALESCE(d.name_local,''), `+slugExpr+`,
			COALESCE(c.name,''), COALESCE(to_char(c.updated_at,'YYYY-MM-DD'),''),
			(SELECT count(*)::int FROM assembly_constituencies ac WHERE ac.district_id = d.id)
		FROM districts d
		LEFT JOIN LATERAL (SELECT dc.name, dc.updated_at FROM district_collectors dc
			LEFT JOIN (VALUES `+collectorDistrictAliases+`) al(spelling, canon) ON al.spelling = lower(trim(dc.district))
			WHERE dc.district_id = d.id OR (dc.district_id IS NULL
				AND COALESCE(al.canon, lower(trim(dc.district))) = lower(trim(d.name)))
			ORDER BY (dc.district_id = d.id) DESC NULLS LAST LIMIT 1) c ON TRUE
		WHERE d.id = ANY($1::int[]) ORDER BY d.name, d.id`, place.districts)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var collectors, mlas []PetitionDecider
	for rows.Next() {
		var (
			did                                       int
			name, local, slug, collector, collectorOn string
			seats                                     int
		)
		if err := rows.Scan(&did, &name, &local, &slug, &collector, &collectorOn, &seats); err != nil {
			return nil, err
		}
		if collector != "" {
			collectors = append(collectors, PetitionDecider{
				Role: DeciderCollector, Name: collector, Office: "District Collector",
				Place: name, PlaceLocal: local, Link: "/districts/" + slug,
				SourceURL: collectorsSourceURL, AsOf: collectorOn,
			})
		}
		if seats > 0 {
			mlas = append(mlas, PetitionDecider{
				Role: DeciderMLAs, Name: name, NameLocal: local, Place: name, PlaceLocal: local, Count: seats,
				Link: "/assemblies?district=" + url.QueryEscape(name), SourceURL: "https://www.assembly.tn.gov.in/",
			})
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	out = append(out, collectors...)
	return append(out, mlas...), nil
}

// ---- Official information ----

// labelPair is an English label and its Tamil.
type labelPair struct{ en, ta string }

var (
	hospitalTypeLabels = map[string]labelPair{
		"PHC":                 {"Primary health centre", "ஆரம்ப சுகாதார நிலையம்"},
		"CHC":                 {"Community health centre", "சமுதாய சுகாதார நிலையம்"},
		"Government Hospital": {"Government hospital", "அரசு மருத்துவமனை"},
		"Medical College":     {"Medical college hospital", "மருத்துவக் கல்லூரி மருத்துவமனை"},
		"District":            {"District headquarters hospital", "மாவட்டத் தலைமை மருத்துவமனை"},
		"Taluk":               {"Taluk hospital", "வட்ட மருத்துவமனை"},
	}
	stationTypeLabels = map[string]labelPair{
		"law_and_order": {"Law and order", "சட்டம் ஒழுங்கு"},
		"all_women":     {"All-Women", "அனைத்து மகளிர்"},
		"traffic":       {"Traffic", "போக்குவரத்து"},
		"railway":       {"Railway", "இருப்புப்பாதை"},
		"armed":         {"Armed police", "ஆயுதப்படை"},
		"outpost":       {"Outpost", "புறக்காவல் நிலையம்"},
		"coastal":       {"Coastal security", "கடலோரப் பாதுகாப்பு"},
		"cyber":         {"Cyber crime", "இணையக் குற்றம்"},
	}
	localBodyKindLabels = map[string]labelPair{
		LocalBodyCorporation:      {"Corporation", "மாநகராட்சி"},
		LocalBodyMunicipality:     {"Municipality", "நகராட்சி"},
		LocalBodyTownPanch:        {"Town panchayat", "பேரூராட்சி"},
		LocalBodyPanchayatUnion:   {"Panchayat union", "ஊராட்சி ஒன்றியம்"},
		LocalBodyVillagePanchayat: {"Village panchayat", "கிராம ஊராட்சி"},
	}

	colType      = PetitionContextColumn{Label: "Type", LabelLocal: "வகை"}
	colDistrict  = PetitionContextColumn{Label: "District", LabelLocal: "மாவட்டம்"}
	colTaluk     = PetitionContextColumn{Label: "Taluk", LabelLocal: "வட்டம்"}
	colStation   = PetitionContextColumn{Label: "Police station", LabelLocal: "காவல் நிலையம்"}
	colFacility  = PetitionContextColumn{Label: "Facilities", LabelLocal: "நிலையங்கள்", Numeric: true}
	colStations  = PetitionContextColumn{Label: "Stations", LabelLocal: "நிலையங்கள்", Numeric: true}
	colBodies    = PetitionContextColumn{Label: "Local bodies", LabelLocal: "உள்ளாட்சி அமைப்புகள்", Numeric: true}
	unknownTaluk = labelPair{"Taluk not recorded", "வட்டம் பதிவாகவில்லை"}
)

func labelOf(m map[string]labelPair, key string) labelPair {
	if l, ok := m[key]; ok {
		return l
	}
	return labelPair{key, key}
}

// placeArgs are the two parameters of placeSQL: all districts, or the list.
func (p petitionPlace) args() (bool, []int) {
	if p.districts == nil {
		return true, []int{}
	}
	return false, p.districts
}

// placeSQL is the place condition on a district column, over $1 (all) and
// $2 (the district list).
func placeSQL(col string) string {
	return `($1::boolean OR ` + col + ` = ANY($2::int[]))`
}

// contextPanels are the official tables for the petition's topic.
func (s *ParticipationStore) contextPanels(ctx context.Context, topic string, place petitionPlace) ([]PetitionContextPanel, error) {
	out := []PetitionContextPanel{}
	if !place.statewide && len(place.districts) == 0 {
		return out, nil // no place yet: nothing official to show
	}
	var build []func(context.Context, petitionPlace) ([]PetitionContextPanel, error)
	switch topic {
	case "health":
		build = append(build, s.healthPanels)
	case "safety":
		build = append(build, s.safetyPanels)
	case "local-amenities":
		build = append(build, s.localBodyPanels)
	}
	for _, b := range build {
		panels, err := b(ctx, place)
		if err != nil {
			return nil, err
		}
		out = append(out, panels...)
	}
	return out, nil
}

// countRows reads (label, labelLocal, count) rows into a panel, cut at the limit.
func countRows(rows pgx.Rows, labels map[string]labelPair, p *PetitionContextPanel) error {
	defer rows.Close()
	for rows.Next() {
		var key, local string
		var n int
		if err := rows.Scan(&key, &local, &n); err != nil {
			return err
		}
		if len(p.Rows) == petitionContextRows {
			p.Truncated = true
			continue
		}
		en, ta := key, local
		if labels != nil {
			l := labelOf(labels, key)
			en, ta = l.en, l.ta
		}
		if ta == "" {
			ta = en
		}
		p.Rows = append(p.Rows, []string{en, strconv.Itoa(n)})
		p.RowsLocal = append(p.RowsLocal, []string{ta, strconv.Itoa(n)})
	}
	return rows.Err()
}

func newPanel(topic, title, titleLocal, asOf, sourceURL, link string, cols ...PetitionContextColumn) PetitionContextPanel {
	return PetitionContextPanel{
		Topic: topic, Title: title, TitleLocal: titleLocal, AsOf: asOf,
		SourceURL: sourceURL, SourceName: tngisSourceName, Link: link,
		Columns: cols, Rows: [][]string{}, RowsLocal: [][]string{},
	}
}

// directoryLink is the in-app directory for one district, or the whole list.
func directoryLink(base, param string, place petitionPlace) string {
	if place.single() {
		return base + "?" + param + "=" + strconv.Itoa(place.districts[0])
	}
	return base
}

// healthPanels count the government health facilities of the TNGIS
// all_health_facilities layer: by type, then by taluk (one district) or by
// district. A facility no TNGIS record links to is not counted.
func (s *ParticipationStore) healthPanels(ctx context.Context, place petitionPlace) ([]PetitionContextPanel, error) {
	all, ids := place.args()
	const official = `EXISTS (SELECT 1 FROM hospital_source_links l WHERE l.hospital_id = h.id AND l.source_key LIKE 'tngis:%')`
	link := directoryLink("/hospitals", "district", place)

	byType := newPanel("health", "Government health facilities by type", "வகை வாரியாக அரசு மருத்துவ நிலையங்கள்",
		spatialSnapshotCheckedOn, officialHospitalSourceURL, link, colType, colFacility)
	rows, err := s.pool.Query(ctx, `SELECT h.hospital_type, '', count(*)::int FROM hospitals h
		WHERE `+official+` AND `+placeSQL("h.district_id")+`
		GROUP BY h.hospital_type ORDER BY count(*) DESC, h.hospital_type`, all, ids)
	if err != nil {
		return nil, err
	}
	if err := countRows(rows, hospitalTypeLabels, &byType); err != nil {
		return nil, err
	}
	out := []PetitionContextPanel{byType}

	if place.single() {
		// TNGIS records carry no taluk; it is found from the taluk boundary.
		byTaluk := newPanel("health", "Government health facilities by taluk", "வட்ட வாரியாக அரசு மருத்துவ நிலையங்கள்",
			spatialSnapshotCheckedOn, officialHospitalSourceURL, link, colTaluk, colFacility)
		rows, err := s.pool.Query(ctx, `SELECT COALESCE(NULLIF(h.taluk_name,''), t.name, ''),
				COALESCE(CASE WHEN NULLIF(h.taluk_name,'') IS NULL THEN NULLIF(t.name_local,'') END, ''), count(*)::int
			FROM hospitals h
			LEFT JOIN LATERAL (SELECT tk.name, tk.name_local FROM taluks tk
				WHERE NULLIF(h.taluk_name,'') IS NULL AND tk.district_id = h.district_id AND tk.geom IS NOT NULL
				  AND h.latitude IS NOT NULL AND h.longitude IS NOT NULL
				  AND ST_Contains(tk.geom, ST_SetSRID(ST_MakePoint(h.longitude, h.latitude), 4326))
				LIMIT 1) t ON TRUE
			WHERE `+official+` AND `+placeSQL("h.district_id")+`
			GROUP BY 1, 2 ORDER BY (COALESCE(NULLIF(h.taluk_name,''), t.name, '') = ''), 1`, all, ids)
		if err != nil {
			return nil, err
		}
		if err := countRows(rows, nil, &byTaluk); err != nil {
			return nil, err
		}
		known := false
		for i, r := range byTaluk.Rows {
			if r[0] == "" {
				byTaluk.Rows[i][0], byTaluk.RowsLocal[i][0] = unknownTaluk.en, unknownTaluk.ta
			} else {
				known = true
			}
		}
		if known { // a table of nothing but "not recorded" says nothing
			out = append(out, byTaluk)
		}
		return out, nil
	}

	byDistrict := newPanel("health", "Government health facilities by district", "மாவட்ட வாரியாக அரசு மருத்துவ நிலையங்கள்",
		spatialSnapshotCheckedOn, officialHospitalSourceURL, link, colDistrict, colFacility)
	rows, err = s.pool.Query(ctx, `SELECT d.name, COALESCE(d.name_local,''), count(*)::int
		FROM hospitals h JOIN districts d ON d.id = h.district_id
		WHERE `+official+` AND `+placeSQL("h.district_id")+`
		GROUP BY d.id, d.name, d.name_local ORDER BY count(*) DESC, d.name`, all, ids)
	if err != nil {
		return nil, err
	}
	if err := countRows(rows, nil, &byDistrict); err != nil {
		return nil, err
	}
	return append(out, byDistrict), nil
}

// policeDistrictSQL is a station's district: as stored, else the district
// boundary it lies in.
const policeDistrictSQL = `COALESCE(ps.district_id, (SELECT d.id FROM districts d
	WHERE d.geom IS NOT NULL AND ps.geom IS NOT NULL AND ST_Contains(d.geom, ps.geom) ORDER BY d.id LIMIT 1))`

// safetyPanels count the police stations of the TNGIS police_stations layer:
// by type, then the stations by name (one district) or by district. Names and
// types only; never a phone number, email or officer.
func (s *ParticipationStore) safetyPanels(ctx context.Context, place petitionPlace) ([]PetitionContextPanel, error) {
	all, ids := place.args()
	const stations = `WITH st AS (SELECT ps.id, ps.name, ps.name_local, ps.station_type, ` + policeDistrictSQL + ` AS district_id
		FROM police_stations ps
		WHERE EXISTS (SELECT 1 FROM police_station_source_links l WHERE l.station_id = ps.id))`
	link := directoryLink("/police/stations", "districtId", place)

	byType := newPanel("safety", "Police stations by type", "வகை வாரியாகக் காவல் நிலையங்கள்",
		spatialSnapshotCheckedOn, tngisPoliceStationsSourceURL, link, colType, colStations)
	rows, err := s.pool.Query(ctx, stations+` SELECT st.station_type, '', count(*)::int FROM st
		WHERE `+placeSQL("st.district_id")+`
		GROUP BY st.station_type ORDER BY count(*) DESC, st.station_type`, all, ids)
	if err != nil {
		return nil, err
	}
	if err := countRows(rows, stationTypeLabels, &byType); err != nil {
		return nil, err
	}
	out := []PetitionContextPanel{byType}

	if place.single() {
		list := newPanel("safety", "Police stations", "காவல் நிலையங்கள்",
			spatialSnapshotCheckedOn, tngisPoliceStationsSourceURL, link, colStation, colType)
		rows, err := s.pool.Query(ctx, stations+` SELECT st.name, COALESCE(st.name_local,''), st.station_type FROM st
			WHERE `+placeSQL("st.district_id")+` ORDER BY st.name, st.id LIMIT $3`, all, ids, petitionContextRows+1)
		if err != nil {
			return nil, err
		}
		defer rows.Close()
		for rows.Next() {
			var name, local, kind string
			if err := rows.Scan(&name, &local, &kind); err != nil {
				return nil, err
			}
			if len(list.Rows) == petitionContextRows {
				list.Truncated = true
				break
			}
			if local == "" {
				local = name
			}
			l := labelOf(stationTypeLabels, kind)
			list.Rows = append(list.Rows, []string{name, l.en})
			list.RowsLocal = append(list.RowsLocal, []string{local, l.ta})
		}
		if err := rows.Err(); err != nil {
			return nil, err
		}
		return append(out, list), nil
	}

	byDistrict := newPanel("safety", "Police stations by district", "மாவட்ட வாரியாகக் காவல் நிலையங்கள்",
		spatialSnapshotCheckedOn, tngisPoliceStationsSourceURL, link, colDistrict, colStations)
	rows, err = s.pool.Query(ctx, stations+` SELECT d.name, COALESCE(d.name_local,''), count(*)::int
		FROM st JOIN districts d ON d.id = st.district_id
		WHERE `+placeSQL("st.district_id")+`
		GROUP BY d.id, d.name, d.name_local ORDER BY count(*) DESC, d.name`, all, ids)
	if err != nil {
		return nil, err
	}
	if err := countRows(rows, nil, &byDistrict); err != nil {
		return nil, err
	}
	return append(out, byDistrict), nil
}

// officialLocalBodySQL: an urban local body from the TNGIS layer — synced
// live (tngis), from the embedded TNGIS snapshot (wardsnap), or a seeded
// corporation that a TNGIS outline was matched onto. Wards are not counted.
const officialLocalBodySQL = `lb.active AND lb.kind <> 'ward'
	AND (lb.source IN ('tngis','wardsnap') OR (lb.source = 'seed' AND lb.geom IS NOT NULL))`

// localBodyPanels count urban local bodies by type, then by district when the
// petition covers more than one.
func (s *ParticipationStore) localBodyPanels(ctx context.Context, place petitionPlace) ([]PetitionContextPanel, error) {
	all, ids := place.args()
	var synced *string
	if err := s.pool.QueryRow(ctx, `SELECT to_char(max(lb.updated_at) FILTER (WHERE lb.source = 'tngis'),'YYYY-MM-DD')
		FROM local_bodies lb WHERE `+officialLocalBodySQL+` AND `+placeSQL("lb.district_id"), all, ids).Scan(&synced); err != nil {
		return nil, err
	}
	asOf := wardSnapshotCapturedOn
	if synced != nil && *synced > asOf {
		asOf = *synced
	}
	link := "/tamil-nadu/map"
	if place.single() {
		var slug string
		if err := s.pool.QueryRow(ctx, `SELECT `+slugExpr+` FROM districts d WHERE d.id = $1`, place.districts[0]).Scan(&slug); err == nil {
			link = "/districts/" + slug
		} else if !errors.Is(err, pgx.ErrNoRows) {
			return nil, err
		}
	}

	byKind := newPanel("local-amenities", "Urban local bodies by type", "வகை வாரியாக நகர்ப்புற உள்ளாட்சி அமைப்புகள்",
		asOf, tngisLocalBodiesSourceURL, link, colType, colBodies)
	rows, err := s.pool.Query(ctx, `SELECT lb.kind, '', count(*)::int FROM local_bodies lb
		WHERE `+officialLocalBodySQL+` AND `+placeSQL("lb.district_id")+`
		GROUP BY lb.kind ORDER BY count(*) DESC, lb.kind`, all, ids)
	if err != nil {
		return nil, err
	}
	if err := countRows(rows, localBodyKindLabels, &byKind); err != nil {
		return nil, err
	}
	out := []PetitionContextPanel{byKind}
	if place.single() {
		return out, nil
	}
	byDistrict := newPanel("local-amenities", "Urban local bodies by district", "மாவட்ட வாரியாக நகர்ப்புற உள்ளாட்சி அமைப்புகள்",
		asOf, tngisLocalBodiesSourceURL, link, colDistrict, colBodies)
	rows, err = s.pool.Query(ctx, `SELECT d.name, COALESCE(d.name_local,''), count(*)::int
		FROM local_bodies lb JOIN districts d ON d.id = lb.district_id
		WHERE `+officialLocalBodySQL+` AND `+placeSQL("lb.district_id")+`
		GROUP BY d.id, d.name, d.name_local ORDER BY count(*) DESC, d.name`, all, ids)
	if err != nil {
		return nil, err
	}
	if err := countRows(rows, nil, &byDistrict); err != nil {
		return nil, err
	}
	return append(out, byDistrict), nil
}

// ---- Related petitions and public reports ----

// contextPetitions: published petitions on the same topic or department,
// those in the same place first, then by signatures. Never the petition
// itself, never one whose title carries contact details or money.
func (s *ParticipationStore) contextPetitions(ctx context.Context, id int, topic, dept string, place petitionPlace) ([]SimilarPetition, error) {
	out := []SimilarPetition{}
	if topic == "" && dept == "" {
		return out, nil
	}
	_, ids := place.args()
	rows, err := s.pool.Query(ctx, similarPetitionSelect+` WHERE p.visibility = 'published' AND p.id <> $1
		AND ((p.topic <> '' AND p.topic = $2) OR (COALESCE(p.department_slug,'') <> '' AND p.department_slug = $3))
		AND `+petitionTitleCleanSQL+`
		ORDER BY (CASE
			WHEN p.district_id = ANY($4::int[]) THEN 0
			WHEN EXISTS (SELECT 1 FROM proposal_districts x WHERE x.proposal_id = p.id AND x.district_id = ANY($4::int[])) THEN 0
			WHEN $5::boolean AND p.statewide AND NOT EXISTS (SELECT 1 FROM proposal_districts x WHERE x.proposal_id = p.id) THEN 0
			ELSE 1 END), p.upvotes DESC, p.id DESC
		LIMIT 20`, id, topic, dept, ids, place.statewide)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p SimilarPetition
		if err := rows.Scan(&p.ID, &p.Title, &p.SignatureCount, &p.DistrictName, &p.DistrictNameLocal, &p.Statewide, &p.DistrictCount); err != nil {
			return nil, err
		}
		if len(out) == 3 || moneyMention.MatchString(p.Title) {
			continue
		}
		p.Title = MaskContactDetails(p.Title)
		out = append(out, p)
	}
	return out, rows.Err()
}

// contextReports: the newest public reports in the petition's department and
// place. Only what the public issue list shows (is_public), and never a
// confidential category (women safety, crime, corruption, mining).
func (s *ParticipationStore) contextReports(ctx context.Context, dept string, place petitionPlace) ([]PetitionContextReport, error) {
	out := []PetitionContextReport{}
	if dept == "" || (!place.statewide && len(place.districts) == 0) {
		return out, nil
	}
	all, ids := place.args()
	rows, err := s.pool.Query(ctx, `SELECT i.id, i.title, `+displayStatusExpr+`
		FROM issues i LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.is_public AND i.department_slug = $3 AND `+placeSQL("i.district_id")+`
		  AND NOT COALESCE(c.confidential, FALSE) AND COALESCE(c.slug,'') <> ALL($4::text[])
		ORDER BY i.created_at DESC, i.id DESC LIMIT 20`, all, ids, dept, sensitiveCategorySlugs())
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var r PetitionContextReport
		if err := rows.Scan(&r.ID, &r.Title, &r.Status); err != nil {
			return nil, err
		}
		if len(out) == 3 || moneyMention.MatchString(r.Title) {
			continue
		}
		r.Title = MaskContactDetails(r.Title)
		out = append(out, r)
	}
	return out, rows.Err()
}

// ---- helpers ----

func isHTTPS(u string) bool { return strings.HasPrefix(u, "https://") }

// collectorDistrictAliases maps the collector directory's district spellings
// (lower case) to the districts table's names (lower case) where they differ.
// On prod (2026-12-19) these five were the only collectors with no match.
const collectorDistrictAliases = `('kancheepuram','kanchipuram'), ('thoothukudi','tuticorin'),
	('tiruvallur','thiruvallur'), ('tiruvarur','thiruvarur'), ('viluppuram','villupuram')`
