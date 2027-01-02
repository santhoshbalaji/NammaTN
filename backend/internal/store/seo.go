package store

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// SEOStore holds the slim, single-row lookups behind the server-rendered head
// fragment (handler.SEOHeadHandler): just the columns the page titles and
// descriptions are built from, each by primary key / unique slug. Every method
// returns (nil, nil) when the record does not exist.
type SEOStore struct {
	pool *pgxpool.Pool
}

func NewSEOStore(pool *pgxpool.Pool) *SEOStore { return &SEOStore{pool: pool} }

type SEOHospital struct {
	ID           int
	Name         string
	HospitalType string
	DistrictName string
	TalukName    string
	BedsTotal    int
	Is24h        bool
	IsEmergency  bool
	Specialties  []string

	NameLocal     string
	DistrictID    int
	BedsAvailable *int // nil when nobody has recorded it
	Accreditation []string
	Lat, Lng      *float64
	Issues        int // public reports about it
}

type SEOStation struct {
	ID           int
	Name         string
	StationType  string
	DistrictName string
	TalukName    string
	NameLocal    string
	UnitID       int // its police office; 0 when not confirmed
	UnitName     string
	DistrictID   int
	// Named as the station page names them (StationByID): the station's own
	// officers, and the command officers of its police office.
	Officers []SEOOfficer
	Contacts []SEOOfficer
}

// HasOfficers is true when the station page names an officer.
func (s SEOStation) HasOfficers() bool { return len(s.Officers)+len(s.Contacts) > 0 }

// SEOOfficer is a named post on a police page. Phone numbers are never part of
// it: the page reads them live from the official directory.
type SEOOfficer struct {
	Name        string `json:"name"`
	Designation string `json:"designation"`
	Station     string `json:"station"`
	RankOrder   int    `json:"rankOrder"`
	IsCommand   bool   `json:"isCommand"`
	IsIPS       bool   `json:"isIps"`
}

// seoOfficerJSON is one police_officers row (alias o) as an SEOOfficer.
const seoOfficerJSON = `jsonb_build_object('name', o.name, 'designation', o.designation, 'station', COALESCE(o.station,''),
	'rankOrder', o.rank_order, 'isCommand', o.is_command, 'isIps', o.is_ips)`

// SEOPoliceOffice is a police office (police_units row) with the facts its
// title/description use: the station and officer counts and the unit head,
// derived exactly as PoliceStore.UnitByID does (so the raw HTML matches the
// page's own meta).
type SEOPoliceOffice struct {
	ID              int
	Name            string
	UnitType        string
	DisplayName     string
	StationCount    int
	OfficerCount    int
	HeadName        string // "" when the unit has no suitable head
	HeadDesignation string
	Abbreviation    string
	Zone            string
	DistrictID      int
	DistrictName    string       // the revenue district it covers
	Officers        []SEOOfficer // the whole roster, in rank order
}

type SEODistrict struct {
	Slug      string
	Name      string
	NameLocal string
	Overview  string
}

type SEOHeritage struct {
	Slug         string
	Name         string
	NameLocal    string
	Summary      string
	SummaryLocal string
	Lat, Lng     float64
}

type SEODepartment struct {
	Slug        string
	Name        string
	Description string
}

type SEOIssue struct {
	ID           int
	Title        string
	Description  string
	CategoryName string
	ACName       string
	DistrictName string
	ReportStatus string
	FixStatus    string
	PhotoURL     string
	IsPublic     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Updates      int // rows in the page's public Updates thread
	HasPhoto     bool
	HasReply     bool // a public update or recorded official reply
}

// Indexable reports whether the report is public and not thin.
func (i SEOIssue) Indexable() bool {
	return i.IsPublic && IssueIndexable(i.Description, i.HasPhoto, i.HasReply)
}

// DisplayStatus is the derived badge state the issue page shows.
func (i SEOIssue) DisplayStatus() string { return displayStatus(i.ReportStatus, i.FixStatus) }

func noRow[T any](v *T, err error) (*T, error) {
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (s *SEOStore) Hospital(ctx context.Context, id int) (*SEOHospital, error) {
	var h SEOHospital
	err := s.pool.QueryRow(ctx, `
		SELECT id, name, COALESCE(hospital_type,''), COALESCE(district_name,''), COALESCE(taluk_name,''),
		       COALESCE(beds_total,0), COALESCE(is_24h,false), COALESCE(is_emergency,false),
		       COALESCE(specialties,'{}'), COALESCE(name_local,''), COALESCE(district_id,0), beds_available,
		       COALESCE(accreditation,'{}'), latitude, longitude,
		       (SELECT count(*) FROM issues i WHERE i.hospital_id = hospitals.id AND i.is_public)
		FROM hospitals WHERE id = $1`, id).Scan(
		&h.ID, &h.Name, &h.HospitalType, &h.DistrictName, &h.TalukName,
		&h.BedsTotal, &h.Is24h, &h.IsEmergency, &h.Specialties,
		&h.NameLocal, &h.DistrictID, &h.BedsAvailable, &h.Accreditation, &h.Lat, &h.Lng, &h.Issues)
	return noRow(&h, err)
}

// HospitalTotals are the counts at the top of the hospital list.
func (s *SEOStore) HospitalTotals(ctx context.Context) (*HospitalStats, error) {
	return (&HospitalStore{pool: s.pool}).Stats(ctx)
}

func (s *SEOStore) Station(ctx context.Context, id int) (*SEOStation, error) {
	var st SEOStation
	err := s.pool.QueryRow(ctx, `
		SELECT ps.id, ps.name, COALESCE(ps.name_local,''), COALESCE(ps.station_type,''), COALESCE(d.name,''), COALESCE(t.name,''),
		       COALESCE(ps.unit_id,0), COALESCE(u.name,''), COALESCE(ps.district_id,0),
		       COALESCE((SELECT jsonb_agg(x.j ORDER BY x.rank_order, x.name) FROM (
		           SELECT `+seoOfficerJSON+` AS j, o.rank_order, o.name FROM police_officers o
		           WHERE o.police_station_id = ps.id AND o.name <> '' ORDER BY o.rank_order, o.name LIMIT 12) x), '[]'),
		       COALESCE((SELECT jsonb_agg(x.j ORDER BY x.rank_order, x.name) FROM (
		           SELECT `+seoOfficerJSON+` AS j, o.rank_order, o.name FROM police_officers o
		           WHERE o.unit_id = ps.unit_id AND o.is_command AND o.name <> '' ORDER BY o.rank_order, o.name LIMIT 6) x), '[]')
		FROM police_stations ps
		LEFT JOIN police_units u ON u.id = ps.unit_id
		LEFT JOIN districts d ON d.id = ps.district_id
		LEFT JOIN taluks    t ON t.id = ps.taluk_id
		WHERE ps.id = $1`, id).Scan(&st.ID, &st.Name, &st.NameLocal, &st.StationType, &st.DistrictName, &st.TalukName,
		&st.UnitID, &st.UnitName, &st.DistrictID, &st.Officers, &st.Contacts)
	return noRow(&st, err)
}

// PoliceOffice is one primary-key lookup: the officer roster is aggregated in
// the same statement (idx_police_officers_unit) so the head is picked with the
// very rule the office page uses (pickHead), without a second round-trip.
func (s *SEOStore) PoliceOffice(ctx context.Context, id int) (*SEOPoliceOffice, error) {
	var u SEOPoliceOffice
	err := s.pool.QueryRow(ctx, `
		SELECT u.id, u.name, u.unit_type, u.display_name, u.abbreviation, u.zone,
		       COALESCE(u.revenue_district_id,0), COALESCE(d.name,''),
		       `+unitStationCountSQL+`,
		       COALESCE((SELECT jsonb_agg(`+seoOfficerJSON+` ORDER BY o.rank_order, o.name)
		                 FROM police_officers o WHERE o.unit_id = u.id AND o.name <> ''), '[]')
		FROM police_units u
		LEFT JOIN districts d ON d.id = u.revenue_district_id
		WHERE u.id = $1`, id).Scan(&u.ID, &u.Name, &u.UnitType, &u.DisplayName, &u.Abbreviation, &u.Zone,
		&u.DistrictID, &u.DistrictName, &u.StationCount, &u.Officers)
	if err != nil {
		return noRow(&u, err)
	}
	officers := make([]PoliceOfficer, len(u.Officers))
	for i, o := range u.Officers {
		officers[i] = PoliceOfficer{Name: o.Name, Designation: o.Designation, RankOrder: o.RankOrder}
	}
	u.OfficerCount = len(officers)
	if h := pickHead(u.UnitType, officers); h != nil {
		u.HeadName, u.HeadDesignation = h.Name, h.Designation
	}
	return &u, nil
}

// District resolves the derived slug the /districts/:slug route uses (38 rows;
// the expression is not indexable, which is fine at that size).
func (s *SEOStore) District(ctx context.Context, slug string) (*SEODistrict, error) {
	var d SEODistrict
	err := s.pool.QueryRow(ctx, `
		SELECT `+slugExpr+`, d.name, COALESCE(d.name_local,''), COALESCE(pr.overview,'')
		FROM districts d
		LEFT JOIN district_profiles pr ON pr.district_id = d.id
		WHERE `+slugExpr+` = $1
		LIMIT 1`, slug).Scan(&d.Slug, &d.Name, &d.NameLocal, &d.Overview)
	return noRow(&d, err)
}

func (s *SEOStore) Heritage(ctx context.Context, slug string) (*SEOHeritage, error) {
	var h SEOHeritage
	err := s.pool.QueryRow(ctx, `
		SELECT slug, name, COALESCE(name_local,''), COALESCE(summary,''), COALESCE(summary_local,''), latitude, longitude
		FROM heritage_sites WHERE slug = $1`, slug).Scan(&h.Slug, &h.Name, &h.NameLocal, &h.Summary, &h.SummaryLocal, &h.Lat, &h.Lng)
	return noRow(&h, err)
}

func (s *SEOStore) Department(ctx context.Context, slug string) (*SEODepartment, error) {
	var d SEODepartment
	err := s.pool.QueryRow(ctx, `
		SELECT slug, name, COALESCE(description,'') FROM departments WHERE slug = $1`, slug).Scan(&d.Slug, &d.Name, &d.Description)
	return noRow(&d, err)
}

func (s *SEOStore) Issue(ctx context.Context, id int) (*SEOIssue, error) {
	var i SEOIssue
	err := s.pool.QueryRow(ctx, `
		SELECT i.id, i.title, COALESCE(i.description,''), COALESCE(c.name,''), COALESCE(ac.name,''),
		       COALESCE(dist.name,''), COALESCE(i.report_status,''), COALESCE(i.fix_status,''),
		       COALESCE(i.photo_url,''), COALESCE(i.is_public, TRUE), i.created_at, i.updated_at,
		       (SELECT count(*) FROM issue_updates u WHERE u.issue_id = i.id),
		       `+issueHasPhotoSQL+`, `+issueHasReplySQL+`
		FROM issues i
		LEFT JOIN issue_categories c ON c.id = i.category_id
		LEFT JOIN districts dist ON dist.id = i.district_id
		LEFT JOIN assembly_constituencies ac ON ac.id = i.ac_id
		WHERE i.id = $1`, id).Scan(
		&i.ID, &i.Title, &i.Description, &i.CategoryName, &i.ACName,
		&i.DistrictName, &i.ReportStatus, &i.FixStatus, &i.PhotoURL, &i.IsPublic,
		&i.CreatedAt, &i.UpdatedAt, &i.Updates, &i.HasPhoto, &i.HasReply)
	return noRow(&i, err)
}

// SEOWaterAsset is an active water_assets row (reservoir / tank). Inactive
// rows answer 404 on the page, so they read as missing here too.
// HasPublicIssues is false for a page with no citizen report of its own,
// which is too thin to index.
type SEOWaterAsset struct {
	ID           int
	Name         string
	NameLocal    string
	AssetType    string
	BasinName    string
	CapacityMcft float64
	AreaHa       float64
	DistrictName string
	TalukName    string

	HasPublicIssues bool
}

// SEOMineralAsset is an active mineral_assets row (quarry / lease / DMF work).
// Lessee, status and validity dates are deliberately not selected.
type SEOMineralAsset struct {
	ID           int
	Name         string
	NameLocal    string
	Kind         string
	Mineral      string
	DistrictName string
	TalukName    string
}

// SEOSubstation is an active power_substations row: nameplate facts only.
type SEOSubstation struct {
	ID           int
	Name         string
	NameLocal    string
	VoltageKV    int
	Utility      string
	CapacityMVA  float64
	DistrictName string
	TalukName    string
}

func (s *SEOStore) WaterAsset(ctx context.Context, id int) (*SEOWaterAsset, error) {
	var w SEOWaterAsset
	err := s.pool.QueryRow(ctx, `
		SELECT wa.id, wa.name, COALESCE(wa.name_local,''), wa.asset_type, COALESCE(wa.basin_name,''),
		       COALESCE(wa.capacity_mcft,0), COALESCE(wa.area_ha,0), COALESCE(d.name,''), COALESCE(t.name,''),
		       EXISTS (SELECT 1 FROM issues i WHERE i.water_asset_id = wa.id AND i.is_public)
		FROM water_assets wa
		LEFT JOIN districts d ON d.id = wa.district_id
		LEFT JOIN taluks    t ON t.id = wa.taluk_id
		WHERE wa.id = $1 AND wa.active`, id).Scan(
		&w.ID, &w.Name, &w.NameLocal, &w.AssetType, &w.BasinName, &w.CapacityMcft, &w.AreaHa, &w.DistrictName, &w.TalukName, &w.HasPublicIssues)
	return noRow(&w, err)
}

func (s *SEOStore) MineralAsset(ctx context.Context, id int) (*SEOMineralAsset, error) {
	var m SEOMineralAsset
	err := s.pool.QueryRow(ctx, `
		SELECT ma.id, ma.name, COALESCE(ma.name_local,''), ma.kind, COALESCE(ma.mineral,''), COALESCE(d.name,''), COALESCE(t.name,'')
		FROM mineral_assets ma
		LEFT JOIN districts d ON d.id = ma.district_id
		LEFT JOIN taluks    t ON t.id = ma.taluk_id
		WHERE ma.id = $1 AND ma.active`, id).Scan(
		&m.ID, &m.Name, &m.NameLocal, &m.Kind, &m.Mineral, &m.DistrictName, &m.TalukName)
	return noRow(&m, err)
}

func (s *SEOStore) Substation(ctx context.Context, id int) (*SEOSubstation, error) {
	var ss SEOSubstation
	err := s.pool.QueryRow(ctx, `
		SELECT ps.id, ps.name, COALESCE(ps.name_local,''), COALESCE(ps.voltage_kv,0), COALESCE(ps.utility,''),
		       COALESCE(ps.capacity_mva,0), COALESCE(d.name,''), COALESCE(t.name,'')
		FROM power_substations ps
		LEFT JOIN districts d ON d.id = ps.district_id
		LEFT JOIN taluks    t ON t.id = ps.taluk_id
		WHERE ps.id = $1 AND ps.active`, id).Scan(
		&ss.ID, &ss.Name, &ss.NameLocal, &ss.VoltageKV, &ss.Utility, &ss.CapacityMVA, &ss.DistrictName, &ss.TalukName)
	return noRow(&ss, err)
}

// SEOPetition is a petition exactly as an anonymous API caller sees it: the
// same contact masking, public author label and derived status.
type SEOPetition = Petition

// Petition returns one petition for its head and body fragments. Hidden, merged
// and missing petitions are all (nil, nil).
func (s *SEOStore) Petition(ctx context.Context, id int) (*SEOPetition, error) {
	p, err := (&ParticipationStore{pool: s.pool}).GetPetition(ctx, id, "", false)
	if errors.Is(err, ErrNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if p.DisplayStatus == PetitionMerged {
		return nil, nil
	}
	return p, nil
}

// TopPetitions is the hub's list as the public sees it by default: the 24
// published petitions with the most signatures.
func (s *SEOStore) TopPetitions(ctx context.Context) ([]SEOPetition, error) {
	page, err := (&ParticipationStore{pool: s.pool}).ListPetitions(ctx, PetitionFilter{PageSize: 24})
	if err != nil {
		return nil, err
	}
	return page.Items, nil
}

// SitemapPetition is one indexable petition and when it last changed.
type SitemapPetition struct {
	ID        int
	UpdatedAt time.Time
}

// IndexablePetitions lists the petitions offered to search engines, by the same
// rule as the petition's own head fragment. A signature does not move
// updated_at (only a reply, visibility, an admin edit or a milestone does), so
// it is a real change date.
func IndexablePetitions(ctx context.Context, pool *pgxpool.Pool) ([]SitemapPetition, error) {
	rows, err := pool.Query(ctx, `SELECT id, title, body, updated_at FROM proposals WHERE visibility = 'published' ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []SitemapPetition
	for rows.Next() {
		var (
			p           SitemapPetition
			title, body string
		)
		if err := rows.Scan(&p.ID, &title, &body, &p.UpdatedAt); err != nil {
			return nil, err
		}
		if petitionIndexable("published", title, body) {
			out = append(out, p)
		}
	}
	return out, rows.Err()
}
