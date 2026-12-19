package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// HospitalStore manages the Tamil Nadu government hospitals directory.
type HospitalStore struct {
	pool *pgxpool.Pool
}

func NewHospitalStore(pool *pgxpool.Pool) *HospitalStore {
	return &HospitalStore{pool: pool}
}

// EnsureSchema idempotently creates the hospitals table and indexes.
func (s *HospitalStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS hospitals (
			id               SERIAL PRIMARY KEY,
			name             TEXT NOT NULL,
			name_local       TEXT NOT NULL DEFAULT '',
			hospital_type    TEXT NOT NULL DEFAULT 'District',
			district_id      INTEGER REFERENCES districts(id) ON DELETE SET NULL,
			district_name    TEXT NOT NULL DEFAULT '',
			taluk_name       TEXT NOT NULL DEFAULT '',
			address          TEXT NOT NULL DEFAULT '',
			phone            TEXT NOT NULL DEFAULT '',
			website          TEXT NOT NULL DEFAULT '',
			beds_total       INTEGER NOT NULL DEFAULT 0,
			is_24h           BOOLEAN NOT NULL DEFAULT FALSE,
			is_emergency     BOOLEAN NOT NULL DEFAULT FALSE,
			accreditation    TEXT[] NOT NULL DEFAULT '{}',
			specialties      TEXT[] NOT NULL DEFAULT '{}',
			facilities       JSONB NOT NULL DEFAULT '[]'::jsonb,
			staff            JSONB NOT NULL DEFAULT '[]'::jsonb,
			latitude         DOUBLE PRECISION,
			longitude        DOUBLE PRECISION,
			created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_hospitals_district_id   ON hospitals (district_id);
		CREATE INDEX IF NOT EXISTS idx_hospitals_hospital_type ON hospitals (hospital_type);

		-- Real-time bed availability + last-editor, maintained by the hospital's manager.
		ALTER TABLE hospitals ADD COLUMN IF NOT EXISTS beds_available  INTEGER;
		ALTER TABLE hospitals ADD COLUMN IF NOT EXISTS updated_by_name TEXT NOT NULL DEFAULT '';
		-- When bed availability was last REPORTED (distinct from updated_at, which
		-- changes on any edit). NULL = never reported. Powers the freshness badge
		-- and the "availability not reported" state on the operations cockpit.
		ALTER TABLE hospitals ADD COLUMN IF NOT EXISTS beds_updated_at TIMESTAMPTZ;

		-- Provenance for records pulled from official government sources by the
		-- importer. source is a human label (e.g. "TN DME"); external_ref is a
		-- stable key (e.g. "dme:<normalized-name>:<district>") that makes re-imports
		-- idempotent — a repeat run UPDATEs the same row instead of duplicating it.
		-- Both are NULL for demo-seed and human-created rows.
		ALTER TABLE hospitals ADD COLUMN IF NOT EXISTS source       TEXT;
		ALTER TABLE hospitals ADD COLUMN IF NOT EXISTS external_ref TEXT;
		CREATE UNIQUE INDEX IF NOT EXISTS idx_hospitals_external_ref ON hospitals (external_ref) WHERE external_ref IS NOT NULL;

		-- The apex / headquarters government hospital for each district (one per
		-- district), so the directory can surface "the district's main hospital".
		ALTER TABLE hospitals ADD COLUMN IF NOT EXISTS is_district_head BOOLEAN NOT NULL DEFAULT FALSE;

		-- Richer profile for (especially) district-HQ hospitals: ward-level bed
		-- availability, treatments offered, and OPD/visiting timings. Doctors with
		-- presence live in the existing staff JSONB (extended fields).
		ALTER TABLE hospitals ADD COLUMN IF NOT EXISTS bed_wards     JSONB NOT NULL DEFAULT '[]'::jsonb;
		ALTER TABLE hospitals ADD COLUMN IF NOT EXISTS treatments    TEXT[] NOT NULL DEFAULT '{}';
		ALTER TABLE hospitals ADD COLUMN IF NOT EXISTS opd_hours     TEXT NOT NULL DEFAULT '';
		ALTER TABLE hospitals ADD COLUMN IF NOT EXISTS visiting_hours TEXT NOT NULL DEFAULT '';

		-- District-scoped health officers: a user assigned (by an admin) to maintain
		-- every hospital in one district. Sits between the statewide health_dept role
		-- and the per-hospital manager. Mirrors hospital_manager_assignments.
		CREATE TABLE IF NOT EXISTS hospital_district_assignments (
			id            SERIAL PRIMARY KEY,
			district_id   INTEGER NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
			user_id       UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			display_label TEXT NOT NULL DEFAULT '',
			active        BOOLEAN NOT NULL DEFAULT TRUE,
			created_by    UUID REFERENCES users (id) ON DELETE SET NULL,
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			revoked_at    TIMESTAMPTZ
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_hosp_dist_unique ON hospital_district_assignments (user_id, district_id) WHERE active;
		CREATE INDEX IF NOT EXISTS        idx_hosp_dist_user   ON hospital_district_assignments (user_id) WHERE active;

		-- Per-hospital stewardship: a user assigned (by an admin) to maintain one
		-- hospital's details, beds, facilities and staff. Mirrors official_assignments.
		CREATE TABLE IF NOT EXISTS hospital_manager_assignments (
			id            SERIAL PRIMARY KEY,
			hospital_id   INTEGER NOT NULL REFERENCES hospitals (id) ON DELETE CASCADE,
			user_id       UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			display_label TEXT NOT NULL DEFAULT '',
			active        BOOLEAN NOT NULL DEFAULT TRUE,
			created_by    UUID REFERENCES users (id) ON DELETE SET NULL,
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			revoked_at    TIMESTAMPTZ
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_hosp_mgr_unique   ON hospital_manager_assignments (user_id, hospital_id) WHERE active;
		CREATE INDEX IF NOT EXISTS        idx_hosp_mgr_user     ON hospital_manager_assignments (user_id) WHERE active;
		CREATE INDEX IF NOT EXISTS        idx_hosp_mgr_hospital ON hospital_manager_assignments (hospital_id) WHERE active;`)
	return err
}

// IsSeeded reports whether any hospitals exist.
func (s *HospitalStore) IsSeeded(ctx context.Context) (bool, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM hospitals`).Scan(&n)
	return n > 0, err
}

// ---- Types ----

type HospitalFacilityGroup struct {
	Category string   `json:"category"`
	Items    []string `json:"items"`
}

type HospitalStaff struct {
	Name            string `json:"name"`
	Designation     string `json:"designation"`
	Department      string `json:"department"`
	Specialty       string `json:"specialty,omitempty"`
	ConsultingHours string `json:"consultingHours,omitempty"`
	OnDuty          bool   `json:"onDuty,omitempty"`       // rostered / on duty
	PresentToday    bool   `json:"presentToday,omitempty"` // currently present at the hospital
}

// HospitalBedWard is a ward-level bed count (e.g. General / ICU / Maternity).
type HospitalBedWard struct {
	Ward      string `json:"ward"`
	Total     int    `json:"total"`
	Available int    `json:"available"`
}

type Hospital struct {
	ID             int       `json:"id"`
	Name           string    `json:"name"`
	NameLocal      string    `json:"nameLocal"`
	HospitalType   string    `json:"hospitalType"`
	DistrictID     *int      `json:"districtId"`
	DistrictName   string    `json:"districtName"`
	TalukName      string    `json:"talukName"`
	Address        string    `json:"address"`
	Phone          string    `json:"phone"`
	Website        string    `json:"website"`
	BedsTotal      int       `json:"bedsTotal"`
	BedsAvailable  *int      `json:"bedsAvailable"` // null = not reported by the hospital
	Is24h          bool      `json:"is24h"`
	IsEmergency    bool      `json:"isEmergency"`
	Accreditation  []string  `json:"accreditation"`
	Specialties    []string  `json:"specialties"`
	Latitude       *float64  `json:"latitude"`
	Longitude      *float64  `json:"longitude"`
	IsDistrictHead bool      `json:"isDistrictHead"` // the district's apex / headquarters government hospital
	UpdatedAt      time.Time `json:"updatedAt"`
	UpdatedByName  string    `json:"updatedByName"` // who last maintained this record
	// BedsUpdatedAt is when bed availability was last reported (null = never).
	BedsUpdatedAt *time.Time `json:"bedsUpdatedAt,omitempty"`
	// DoctorsTotal / DoctorsPresent are the staff-roster counts, derived from the
	// staff JSONB by List (nil elsewhere → omitted). Present = marked presentToday.
	DoctorsTotal   *int `json:"doctorsTotal,omitempty"`
	DoctorsPresent *int `json:"doctorsPresent,omitempty"`
}

type HospitalDetail struct {
	Hospital
	Facilities    []HospitalFacilityGroup `json:"facilities"`
	Staff         []HospitalStaff         `json:"staff"` // doctors / key staff (with presence)
	BedWards      []HospitalBedWard       `json:"bedWards"`
	Treatments    []string                `json:"treatments"`
	OpdHours      string                  `json:"opdHours"`
	VisitingHours string                  `json:"visitingHours"`
}

type HospitalFilter struct {
	DistrictID int
	Type       string
	Q          string
}

type HospitalStats struct {
	Total           int            `json:"total"`
	Districts       int            `json:"districts"`
	MedicalColleges int            `json:"medicalColleges"`
	PHCs            int            `json:"phcs"`
	ByType          map[string]int `json:"byType"`
}

// ---- Read model ----

const hospitalCols = `id, name, COALESCE(name_local,''), hospital_type,
	district_id, COALESCE(district_name,''), COALESCE(taluk_name,''),
	COALESCE(address,''), COALESCE(phone,''), COALESCE(website,''),
	beds_total, beds_available, is_24h, is_emergency,
	COALESCE(accreditation, '{}'), COALESCE(specialties, '{}'),
	latitude, longitude, COALESCE(is_district_head,false), updated_at, COALESCE(updated_by_name,''),
	beds_updated_at`

func scanHospital(row interface{ Scan(...any) error }) (Hospital, error) {
	var h Hospital
	err := row.Scan(
		&h.ID, &h.Name, &h.NameLocal, &h.HospitalType,
		&h.DistrictID, &h.DistrictName, &h.TalukName,
		&h.Address, &h.Phone, &h.Website,
		&h.BedsTotal, &h.BedsAvailable, &h.Is24h, &h.IsEmergency,
		&h.Accreditation, &h.Specialties,
		&h.Latitude, &h.Longitude, &h.IsDistrictHead, &h.UpdatedAt, &h.UpdatedByName,
		&h.BedsUpdatedAt,
	)
	if h.Accreditation == nil {
		h.Accreditation = []string{}
	}
	if h.Specialties == nil {
		h.Specialties = []string{}
	}
	return h, err
}

// listRosterCols appends the staff-roster counts (from the staff JSONB) to the
// base hospital columns so card lists can show a real "doctors present" figure
// without shipping the whole staff array.
const listRosterCols = `,
	(SELECT COUNT(s) FROM jsonb_array_elements(COALESCE(staff,'[]'::jsonb)) s) AS doctors_total,
	(SELECT COUNT(s) FROM jsonb_array_elements(COALESCE(staff,'[]'::jsonb)) s
	 WHERE COALESCE((s->>'presentToday')::boolean, false))                    AS doctors_present`

// List returns hospitals matching the filter, without facilities/staff (for cards).
func (s *HospitalStore) List(ctx context.Context, f HospitalFilter) ([]Hospital, error) {
	query := `SELECT ` + hospitalCols + listRosterCols + ` FROM hospitals WHERE TRUE`
	args := []any{}
	n := 1

	if f.DistrictID > 0 {
		query += fmt.Sprintf(` AND district_id = $%d`, n)
		args = append(args, f.DistrictID)
		n++
	}
	if f.Type != "" {
		query += fmt.Sprintf(` AND hospital_type = $%d`, n)
		args = append(args, f.Type)
		n++
	}
	if f.Q != "" {
		like := "%" + f.Q + "%"
		query += fmt.Sprintf(` AND (name ILIKE $%d OR district_name ILIKE $%d OR array_to_string(specialties,' ') ILIKE $%d)`, n, n+1, n+2)
		args = append(args, like, like, like)
		n += 3 //nolint:ineffassign
	}
	query += ` ORDER BY beds_total DESC, name`

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := []Hospital{}
	for rows.Next() {
		h, dt, dp, err := scanHospitalWithRoster(rows)
		if err != nil {
			return nil, err
		}
		h.DoctorsTotal = &dt
		h.DoctorsPresent = &dp
		out = append(out, h)
	}
	return out, rows.Err()
}

// scanHospitalWithRoster scans the base hospital columns plus the two roster
// counts appended by listRosterCols.
func scanHospitalWithRoster(row interface{ Scan(...any) error }) (Hospital, int, int, error) {
	var h Hospital
	var doctorsTotal, doctorsPresent int
	err := row.Scan(
		&h.ID, &h.Name, &h.NameLocal, &h.HospitalType,
		&h.DistrictID, &h.DistrictName, &h.TalukName,
		&h.Address, &h.Phone, &h.Website,
		&h.BedsTotal, &h.BedsAvailable, &h.Is24h, &h.IsEmergency,
		&h.Accreditation, &h.Specialties,
		&h.Latitude, &h.Longitude, &h.IsDistrictHead, &h.UpdatedAt, &h.UpdatedByName,
		&h.BedsUpdatedAt,
		&doctorsTotal, &doctorsPresent,
	)
	if h.Accreditation == nil {
		h.Accreditation = []string{}
	}
	if h.Specialties == nil {
		h.Specialties = []string{}
	}
	return h, doctorsTotal, doctorsPresent, err
}

// HospitalPoint is a lean map marker for one geotagged hospital — id/name/type/
// coordinates only, for the public facilities layer on the citizen map.
type HospitalPoint struct {
	ID        int     `json:"id"`
	Name      string  `json:"name"`
	Type      string  `json:"type"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

// ListPoints returns every geotagged hospital as a lean map marker.
func (s *HospitalStore) ListPoints(ctx context.Context) ([]HospitalPoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, COALESCE(hospital_type,''), latitude, longitude
		FROM hospitals
		WHERE latitude IS NOT NULL AND longitude IS NOT NULL
		ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HospitalPoint{}
	for rows.Next() {
		var p HospitalPoint
		if err := rows.Scan(&p.ID, &p.Name, &p.Type, &p.Latitude, &p.Longitude); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

// Get returns a hospital with its facilities and staff, or nil,nil if not found.
func (s *HospitalStore) Get(ctx context.Context, id int) (*HospitalDetail, error) {
	row := s.pool.QueryRow(ctx, `SELECT `+hospitalCols+`, facilities, staff,
		bed_wards, COALESCE(treatments,'{}'), COALESCE(opd_hours,''), COALESCE(visiting_hours,'')
		FROM hospitals WHERE id = $1`, id)

	var d HospitalDetail
	var facilitiesJSON, staffJSON, bedWardsJSON []byte
	err := row.Scan(
		&d.ID, &d.Name, &d.NameLocal, &d.HospitalType,
		&d.DistrictID, &d.DistrictName, &d.TalukName,
		&d.Address, &d.Phone, &d.Website,
		&d.BedsTotal, &d.BedsAvailable, &d.Is24h, &d.IsEmergency,
		&d.Accreditation, &d.Specialties,
		&d.Latitude, &d.Longitude, &d.IsDistrictHead, &d.UpdatedAt, &d.UpdatedByName,
		&d.BedsUpdatedAt,
		&facilitiesJSON, &staffJSON,
		&bedWardsJSON, &d.Treatments, &d.OpdHours, &d.VisitingHours,
	)
	if err != nil {
		// pgx returns pgx.ErrNoRows for not found
		if err.Error() == "no rows in result set" {
			return nil, nil
		}
		return nil, err
	}
	if d.Accreditation == nil {
		d.Accreditation = []string{}
	}
	if d.Specialties == nil {
		d.Specialties = []string{}
	}

	if len(facilitiesJSON) > 0 {
		if err := json.Unmarshal(facilitiesJSON, &d.Facilities); err != nil {
			return nil, err
		}
	}
	if d.Facilities == nil {
		d.Facilities = []HospitalFacilityGroup{}
	}

	if len(staffJSON) > 0 {
		if err := json.Unmarshal(staffJSON, &d.Staff); err != nil {
			return nil, err
		}
	}
	if d.Staff == nil {
		d.Staff = []HospitalStaff{}
	}

	if len(bedWardsJSON) > 0 {
		if err := json.Unmarshal(bedWardsJSON, &d.BedWards); err != nil {
			return nil, err
		}
	}
	if d.BedWards == nil {
		d.BedWards = []HospitalBedWard{}
	}
	if d.Treatments == nil {
		d.Treatments = []string{}
	}

	return &d, nil
}

// Stats returns aggregate statistics for the hospitals directory.
func (s *HospitalStore) Stats(ctx context.Context) (*HospitalStats, error) {
	var st HospitalStats

	err := s.pool.QueryRow(ctx, `
		SELECT
			COUNT(*) AS total,
			COUNT(DISTINCT district_id) AS districts,
			COUNT(*) FILTER (WHERE hospital_type = 'Medical College') AS medical_colleges,
			COUNT(*) FILTER (WHERE hospital_type = 'PHC') AS phcs
		FROM hospitals`).Scan(&st.Total, &st.Districts, &st.MedicalColleges, &st.PHCs)
	if err != nil {
		return nil, err
	}

	rows, err := s.pool.Query(ctx, `SELECT hospital_type, COUNT(*) FROM hospitals GROUP BY hospital_type ORDER BY hospital_type`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	st.ByType = map[string]int{}
	for rows.Next() {
		var typ string
		var cnt int
		if err := rows.Scan(&typ, &cnt); err != nil {
			return nil, err
		}
		st.ByType[typ] = cnt
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return &st, nil
}

// demoHospitals are the 30 illustrative rows the old opt-in demo seed inserted
// (name, type, district). docker-compose defaulted SEED_DEMO_HOSPITALS to true, so
// 28 of them reached production on 2026-06-29 with invented beds, accreditations and
// phone numbers. The seed is gone; RemoveDemoHospitals deletes the rows.
var demoHospitals = [][3]string{
	{"Rajiv Gandhi Government General Hospital", "Medical College", "Chennai"},
	{"Government Stanley Medical College Hospital", "Medical College", "Chennai"},
	{"Madurai Government Rajaji Hospital", "Medical College", "Madurai"},
	{"Coimbatore Medical College Hospital", "Medical College", "Coimbatore"},
	{"Government Mohan Kumaramangalam Medical College Hospital", "Medical College", "Salem"},
	{"Tirunelveli Medical College Hospital", "Medical College", "Tirunelveli"},
	{"Thanjavur Medical College Hospital", "Medical College", "Thanjavur"},
	{"Government Vellore Medical College Hospital", "Medical College", "Vellore"},
	{"Government District Headquarters Hospital", "District", "Erode"},
	{"Government District Headquarters Hospital", "District", "Tiruchirappalli"},
	{"Government District Headquarters Hospital", "District", "Dharmapuri"},
	{"Government District Headquarters Hospital", "District", "Virudhunagar"},
	{"Government District Headquarters Hospital", "District", "Kanyakumari"},
	{"Government Taluk Hospital Pollachi", "Taluk", "Coimbatore"},
	{"Government Taluk Hospital Mettur", "Taluk", "Salem"},
	{"Government Taluk Hospital Kumbakonam", "Taluk", "Thanjavur"},
	{"Government Taluk Hospital Tiruvallur", "Taluk", "Tiruvallur"},
	{"Government Taluk Hospital Karur", "Taluk", "Karur"},
	{"Government Community Health Centre Alandur", "CHC", "Chennai"},
	{"Government Community Health Centre Ambattur", "CHC", "Chennai"},
	{"Government Community Health Centre Palladam", "CHC", "Coimbatore"},
	{"Government Community Health Centre Papanasam", "CHC", "Thanjavur"},
	{"Government Primary Health Centre Thiruverkadu", "PHC", "Chennai"},
	{"Government Primary Health Centre Ullagaram", "PHC", "Chennai"},
	{"Government Primary Health Centre Omalur", "PHC", "Salem"},
	{"Government Primary Health Centre Vedasandur", "PHC", "Dindigul"},
	{"ESI Hospital Ayanavaram", "ESI", "Chennai"},
	{"ESI Hospital Coimbatore", "ESI", "Coimbatore"},
	{"Government Ayurveda Hospital Chennai", "AYUSH", "Chennai"},
	{"Government Siddha Medical College Hospital", "AYUSH", "Chennai"},
}

// ScrubAdoptedDemoHospitals clears the invented details from demo rows that the
// 2026-10-13 reviewed TNGIS refresh matched to a real facility (it set their name
// and source but kept the demo beds, accreditation, specialties, staff, phone and
// address). Matched by the demo seed's insert date with no external reference
// and demo-style detail still present. The facility itself stays. Idempotent;
// returns the number of rows scrubbed.
func (s *HospitalStore) ScrubAdoptedDemoHospitals(ctx context.Context) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE hospitals SET
			address = '', phone = '', website = '', beds_total = 0, beds_available = NULL,
			is_24h = FALSE, is_emergency = FALSE, accreditation = '{}', specialties = '{}',
			facilities = '[]', staff = '[]', bed_wards = '[]', treatments = '{}',
			opd_hours = '', visiting_hours = '', updated_at = now()
		WHERE created_at >= '2026-06-29T00:00:00Z' AND created_at < '2026-06-30T12:00:00Z'
		  AND source IS NOT NULL AND external_ref IS NULL
		  AND (beds_total > 0 OR staff <> '[]'::jsonb OR accreditation <> '{}' OR specialties <> '{}' OR phone <> '')
		  AND NOT EXISTS (SELECT 1 FROM hospital_manager_assignments m WHERE m.hospital_id = hospitals.id)`)
	if err != nil {
		return 0, fmt.Errorf("scrub adopted demo hospitals: %w", err)
	}
	return tag.RowsAffected(), nil
}

// RemoveDemoHospitals deletes the old demo rows: source IS NULL (every real row
// carries its TNGIS / Google source), exact name + type + district match, and
// nothing pointing at them (issues, manager assignments). Idempotent; returns the
// number deleted.
func (s *HospitalStore) RemoveDemoHospitals(ctx context.Context) (int64, error) {
	var deleted int64
	for _, h := range demoHospitals {
		tag, err := s.pool.Exec(ctx, `
			DELETE FROM hospitals h
			WHERE h.source IS NULL AND h.name = $1 AND h.hospital_type = $2
			  AND h.district_name = $3
			  AND NOT EXISTS (SELECT 1 FROM issues i WHERE i.hospital_id = h.id)
			  AND NOT EXISTS (SELECT 1 FROM hospital_manager_assignments m WHERE m.hospital_id = h.id)`,
			h[0], h[1], h[2])
		if err != nil {
			return deleted, fmt.Errorf("remove demo hospital %q: %w", h[0], err)
		}
		deleted += tag.RowsAffected()
	}
	return deleted, nil
}
