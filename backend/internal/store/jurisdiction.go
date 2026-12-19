package store

import (
	"bytes"
	"context"
	"encoding/csv"
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/jurisdictiondata"
)

type JurisdictionSummary struct {
	Districts        int `json:"districts"`
	RevenueDivisions int `json:"revenueDivisions"`
	Taluks           int `json:"taluks"`
	Villages         int `json:"villages"`
}

type District struct {
	ID               int    `json:"id"`
	LGDCode          int    `json:"lgdCode"`
	Name             string `json:"name"`
	NameLocal        string `json:"nameLocal,omitempty"`
	RevenueDivisions int    `json:"revenueDivisions"`
	Taluks           int    `json:"taluks"`
	Villages         int    `json:"villages"`
}

type RevenueDivision struct {
	ID       int    `json:"id"`
	Name     string `json:"name"`
	Taluks   int    `json:"taluks"`
	Villages int    `json:"villages"`
}

type Taluk struct {
	ID                int    `json:"id"`
	LGDCode           int    `json:"lgdCode"`
	Name              string `json:"name"`
	NameLocal         string `json:"nameLocal,omitempty"`
	RevenueDivision   string `json:"revenueDivision,omitempty"`
	RevenueDivisionID int    `json:"revenueDivisionId,omitempty"`
	Villages          int    `json:"villages"`
}

type Village struct {
	ID             int    `json:"id"`
	LGDCode        string `json:"lgdCode,omitempty"`
	Name           string `json:"name"`
	NameLocal      string `json:"nameLocal,omitempty"`
	Census2011Code string `json:"census2011Code,omitempty"`
}

type JurisdictionStore struct {
	pool *pgxpool.Pool
}

func NewJurisdictionStore(pool *pgxpool.Pool) *JurisdictionStore {
	return &JurisdictionStore{pool: pool}
}

func (s *JurisdictionStore) Summary(ctx context.Context) (*JurisdictionSummary, error) {
	var out JurisdictionSummary
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM districts),
			(SELECT COUNT(*) FROM revenue_divisions),
			(SELECT COUNT(*) FROM taluks),
			(SELECT COUNT(*) FROM villages)`).Scan(
		&out.Districts, &out.RevenueDivisions, &out.Taluks, &out.Villages)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

func (s *JurisdictionStore) ListDistricts(ctx context.Context) ([]District, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.lgd_code, d.name, COALESCE(d.name_local, ''),
			(SELECT COUNT(*) FROM revenue_divisions rd WHERE rd.district_id = d.id),
			(SELECT COUNT(*) FROM taluks t WHERE t.district_id = d.id),
			(SELECT COUNT(*) FROM villages v WHERE v.district_id = d.id)
		FROM districts d
		ORDER BY d.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []District
	for rows.Next() {
		var d District
		if err := rows.Scan(&d.ID, &d.LGDCode, &d.Name, &d.NameLocal, &d.RevenueDivisions, &d.Taluks, &d.Villages); err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

func (s *JurisdictionStore) ListRevenueDivisions(ctx context.Context, districtID int) ([]RevenueDivision, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT rd.id, rd.name,
			COUNT(DISTINCT t.id) AS taluks,
			COUNT(v.id) AS villages
		FROM revenue_divisions rd
		LEFT JOIN taluks t ON t.revenue_division_id = rd.id
		LEFT JOIN villages v ON v.taluk_id = t.id
		WHERE rd.district_id = $1
		GROUP BY rd.id
		ORDER BY rd.name`, districtID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []RevenueDivision
	for rows.Next() {
		var rd RevenueDivision
		if err := rows.Scan(&rd.ID, &rd.Name, &rd.Taluks, &rd.Villages); err != nil {
			return nil, err
		}
		items = append(items, rd)
	}
	return items, rows.Err()
}

func (s *JurisdictionStore) ListTaluks(ctx context.Context, districtID int, divisionID *int) ([]Taluk, error) {
	query := `
		SELECT t.id, t.lgd_code, t.name, COALESCE(t.name_local, ''),
			COALESCE(rd.name, ''), COALESCE(rd.id, 0),
			COUNT(v.id) AS villages
		FROM taluks t
		LEFT JOIN revenue_divisions rd ON rd.id = t.revenue_division_id
		LEFT JOIN villages v ON v.taluk_id = t.id
		WHERE t.district_id = $1`
	args := []any{districtID}
	if divisionID != nil {
		query += ` AND t.revenue_division_id = $2`
		args = append(args, *divisionID)
	}
	query += ` GROUP BY t.id, rd.id ORDER BY t.name`

	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Taluk
	for rows.Next() {
		var t Taluk
		if err := rows.Scan(&t.ID, &t.LGDCode, &t.Name, &t.NameLocal, &t.RevenueDivision, &t.RevenueDivisionID, &t.Villages); err != nil {
			return nil, err
		}
		items = append(items, t)
	}
	return items, rows.Err()
}

func (s *JurisdictionStore) ListVillages(ctx context.Context, talukID int, limit, offset int) ([]Village, error) {
	if limit <= 0 {
		limit = 100
	}
	if limit > 500 {
		limit = 500
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, COALESCE(lgd_code, ''), name, COALESCE(name_local, ''), COALESCE(census_2011_code, '')
		FROM villages
		WHERE taluk_id = $1
		ORDER BY name
		LIMIT $2 OFFSET $3`, talukID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []Village
	for rows.Next() {
		var v Village
		if err := rows.Scan(&v.ID, &v.LGDCode, &v.Name, &v.NameLocal, &v.Census2011Code); err != nil {
			return nil, err
		}
		items = append(items, v)
	}
	return items, rows.Err()
}

func (s *JurisdictionStore) Search(ctx context.Context, q string, limit int) (map[string]any, error) {
	q = strings.TrimSpace(q)
	if q == "" {
		return map[string]any{"districts": []District{}, "taluks": []Taluk{}, "villages": []Village{}}, nil
	}
	if limit <= 0 {
		limit = 20
	}
	pattern := "%" + strings.ToLower(q) + "%"

	districtRows, err := s.pool.Query(ctx, `
		SELECT d.id, d.lgd_code, d.name, COALESCE(d.name_local, ''), 0, 0, 0
		FROM districts d
		WHERE LOWER(d.name) LIKE $1
		ORDER BY d.name LIMIT $2`, pattern, limit)
	if err != nil {
		return nil, err
	}
	districts, err := scanDistrictRows(districtRows)
	if err != nil {
		return nil, err
	}

	talukRows, err := s.pool.Query(ctx, `
		SELECT t.id, t.lgd_code, t.name, COALESCE(t.name_local, ''),
			COALESCE(rd.name, ''), COALESCE(rd.id, 0), 0
		FROM taluks t
		LEFT JOIN revenue_divisions rd ON rd.id = t.revenue_division_id
		WHERE LOWER(t.name) LIKE $1
		ORDER BY t.name LIMIT $2`, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer talukRows.Close()
	var taluks []Taluk
	for talukRows.Next() {
		var t Taluk
		if err := talukRows.Scan(&t.ID, &t.LGDCode, &t.Name, &t.NameLocal, &t.RevenueDivision, &t.RevenueDivisionID, &t.Villages); err != nil {
			return nil, err
		}
		taluks = append(taluks, t)
	}

	villageRows, err := s.pool.Query(ctx, `
		SELECT id, COALESCE(lgd_code, ''), name, COALESCE(name_local, ''), COALESCE(census_2011_code, '')
		FROM villages
		WHERE LOWER(name) LIKE $1
		ORDER BY name LIMIT $2`, pattern, limit)
	if err != nil {
		return nil, err
	}
	defer villageRows.Close()
	var villages []Village
	for villageRows.Next() {
		var v Village
		if err := villageRows.Scan(&v.ID, &v.LGDCode, &v.Name, &v.NameLocal, &v.Census2011Code); err != nil {
			return nil, err
		}
		villages = append(villages, v)
	}

	return map[string]any{
		"districts": districts,
		"taluks":    taluks,
		"villages":  villages,
	}, nil
}

func scanDistrictRows(rows pgxRows) ([]District, error) {
	defer rows.Close()
	var items []District
	for rows.Next() {
		var d District
		if err := rows.Scan(&d.ID, &d.LGDCode, &d.Name, &d.NameLocal, &d.RevenueDivisions, &d.Taluks, &d.Villages); err != nil {
			return nil, err
		}
		items = append(items, d)
	}
	return items, rows.Err()
}

type pgxRows interface {
	Next() bool
	Scan(dest ...any) error
	Close()
	Err() error
}

func NormalizeName(name string) string {
	name = strings.ToUpper(strings.TrimSpace(name))
	replacer := strings.NewReplacer(
		".", "", ",", "", "-", " ", "(", "", ")", "", "'", "", "\"", "",
		"  ", " ", "TIRUCHIRAPPALLI", "THIRUCHIRAPPALLI",
		"TIRUNELVELI", "TIRUNELVELI", "THOOTHUKUDI", "TUTICORIN",
		"KANCHEEPURAM", "KANCHIPURAM", "MAYILADUTHURAI", "MAYILADUTHURAI",
		"SIRKAZHI", "SIRKALI", "THE NILGIRIS", "NILGIRIS", "COIMBATORE", "COIMBATORE",
		"KANYAKUMARI", "KANNIYAKUMARI", "TIRUVALLUR", "THIRUVALLUR", "TIRUVARUR", "THIRUVARUR",
		"THOOTHUKKUDI", "TUTICORIN", "VILUPPURAM", "VILLUPURAM",
	)
	return replacer.Replace(name)
}

func (s *JurisdictionStore) IsSeeded(ctx context.Context) (bool, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM districts`).Scan(&count)
	return count > 0, err
}

// baseDistrict holds the minimal LGD-authoritative record for one TN district.
type baseDistrict struct {
	lgdCode   int
	name      string
	nameLocal string
}

// baseDistricts are the 38 Tamil Nadu districts: LGD code, the English name the
// app has always used (district URLs are derived from it, so it is not renamed),
// and the official Tamil name from TNGIS (layer
// admin_master:administrative_boundary_district, field district_tamil_name,
// https://tngis.tn.gov.in/tngismaps/wfs, retrieved 2026-11-15). Earlier versions
// held the English name in capitals for 31 districts.
var baseDistricts = []baseDistrict{
	{610, "Ariyalur", "அரியலூர்"},
	{730, "Chengalpattu", "செங்கல்பட்டு"},
	{568, "Chennai", "சென்னை"},
	{569, "Coimbatore", "கோயம்புத்தூர்"},
	{570, "Cuddalore", "கடலூர்"},
	{571, "Dharmapuri", "தர்மபுரி"},
	{572, "Dindigul", "திண்டுக்கல்"},
	{573, "Erode", "ஈரோடு"},
	{729, "Kallakurichi", "கள்ளக்குறிச்சி"},
	{574, "Kanchipuram", "காஞ்சிபுரம்"},
	{575, "Kanniyakumari", "கன்னியாகுமரி"},
	{576, "Karur", "கரூர்"},
	{577, "Krishnagiri", "கிருஷ்ணகிரி"},
	{578, "Madurai", "மதுரை"},
	{735, "Mayiladuthurai", "மயிலாடுதுறை"},
	{579, "Nagapattinam", "நாகப்பட்டினம்"},
	{580, "Namakkal", "நாமக்கல்"},
	{581, "Perambalur", "பெரம்பலூர்"},
	{582, "Pudukkottai", "புதுக்கோட்டை"},
	{583, "Ramanathapuram", "ராமநாதபுரம்"},
	{731, "Ranipet", "இராணிப்பேட்டை"},
	{584, "Salem", "சேலம்"},
	{585, "Sivaganga", "சிவகங்கை"},
	{733, "Tenkasi", "தென்காசி"},
	{586, "Thanjavur", "தஞ்சாவூர்"},
	{588, "Theni", "தேனி"},
	{587, "The Nilgiris", "நீலகிரி"},
	{589, "Thiruvallur", "திருவள்ளூர்"},
	{590, "Thiruvarur", "திருவாரூர்"},
	{591, "Tiruchirappalli", "திருச்சிராப்பள்ளி"},
	{592, "Tirunelveli", "திருநெல்வேலி"},
	{732, "Tirupathur", "திருப்பத்தூர்"},
	{634, "Tiruppur", "திருப்பூர்"},
	{593, "Tiruvannamalai", "திருவண்ணாமலை"},
	{594, "Tuticorin", "தூத்துக்குடி"},
	{595, "Vellore", "வேலூர்"},
	{596, "Villupuram", "விழுப்புரம்"},
	{597, "Virudhunagar", "விருதுநகர்"},
}

// SeedDistricts inserts the 38 authoritative Tamil Nadu district rows (LGD codes
// + names) if the districts table is empty. Idempotent via ON CONFLICT DO NOTHING.
// This runs at server startup so a fresh DB volume gets the base data without
// needing the CSV seed job; the district_profiles table then seeds on top of it.
func (s *JurisdictionStore) SeedDistricts(ctx context.Context) error {
	base := baseDistricts

	batch := &pgx.Batch{}
	for _, d := range base {
		batch.Queue(`
			INSERT INTO districts (lgd_code, name, name_local)
			VALUES ($1, $2, NULLIF($3, ''))
			ON CONFLICT (lgd_code) DO NOTHING`, d.lgdCode, d.name, d.nameLocal)
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range base {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("seed district: %w", err)
		}
	}
	return nil
}

// talukTamilFixes are official TNGIS Tamil names (layer generic_viewer:taluk_boundary,
// retrieved 2026-11-15) for taluks whose stored name_local is not Tamil script.
var talukTamilFixes = map[int]string{
	5994: "ஆத்தூர்", // Athoor, Dindigul
}

// ReconcileDistrictNames runs every boot: it makes districts.name_local match the
// official Tamil names in baseDistricts (the seed only inserts into an empty
// table, so corrections never reached existing databases) and fills the taluk
// Tamil names TNGIS could not supply. Returns the number of rows changed.
func (s *JurisdictionStore) ReconcileDistrictNames(ctx context.Context) (int64, error) {
	var changed int64
	for _, d := range baseDistricts {
		tag, err := s.pool.Exec(ctx, `
			UPDATE districts SET name_local = $2
			WHERE lgd_code = $1 AND name_local IS DISTINCT FROM $2`, d.lgdCode, d.nameLocal)
		if err != nil {
			return changed, fmt.Errorf("reconcile district %d: %w", d.lgdCode, err)
		}
		changed += tag.RowsAffected()
	}
	for lgd, ta := range talukTamilFixes {
		tag, err := s.pool.Exec(ctx, `
			UPDATE taluks SET name_local = $2
			WHERE lgd_code = $1 AND (name_local IS NULL OR name_local !~ '[\u0B80-\u0BFF]')`, lgd, ta)
		if err != nil {
			return changed, fmt.Errorf("reconcile taluk %d: %w", lgd, err)
		}
		changed += tag.RowsAffected()
	}
	return changed, nil
}

// IsRevenueDivisionSeeded returns true if the revenue_divisions table has any rows.
func (s *JurisdictionStore) IsRevenueDivisionSeeded(ctx context.Context) (bool, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM revenue_divisions`).Scan(&count)
	return count > 0, err
}

// IsTalukSeeded returns true if the taluks table has any rows.
func (s *JurisdictionStore) IsTalukSeeded(ctx context.Context) (bool, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM taluks`).Scan(&count)
	return count > 0, err
}

// IsVillageSeeded returns true if the villages table has any rows.
func (s *JurisdictionStore) IsVillageSeeded(ctx context.Context) (bool, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM villages`).Scan(&count)
	return count > 0, err
}

// baseRevenueDivision holds the minimal record for one TN revenue division.
type baseRevenueDivision struct {
	name        string
	districtLGD int
}

// baseRevenueDivisionRows returns the authoritative TN revenue division list.
// Shared by SeedRevenueDivisions (fresh DBs) and ReconcileJurisdiction
// (already-seeded DBs).
func baseRevenueDivisionRows() []baseRevenueDivision {
	return []baseRevenueDivision{
		{"Chennai Central", 568},
		{"Chennai North", 568},
		{"Chennai South", 568},
		{"Coimbatore North", 569},
		{"Coimbatore South", 569},
		{"Pollachi", 569},
		{"Chidambaram", 570},
		{"Cuddalore", 570},
		{"Vridhachalam", 570},
		{"Dharmapuri", 571},
		{"Harur", 571},
		{"Dindigul", 572},
		{"Kodaikanal", 572},
		{"Palani", 572},
		{"Erode", 573},
		{"Gobichettipalayam", 573},
		{"Kancheepuram", 574},
		{"Sriperumbudur", 574},
		{"Nagercoil", 575},
		{"Padmanabhapuram", 575},
		{"Karur", 576},
		{"Kulithalai", 576},
		{"Hosur", 577},
		{"Krishnagiri", 577},
		{"Madurai", 578},
		{"Melur", 578},
		{"Thirumangalam", 578},
		{"Usilampatti", 578},
		{"Nagapattinam", 579},
		{"Vedaranyam", 579},
		{"Namakkal", 580},
		{"Tiruchengodu", 580},
		{"Perambalur", 581},
		{"Aranthangi", 582},
		{"Illupur", 582},
		{"Pudukkottai", 582},
		{"Paramakudi", 583},
		{"Ramanathapuram", 583},
		{"Attur", 584},
		{"Mettur", 584},
		{"Salem", 584},
		{"Sankari", 584},
		{"Kumbakonam", 586},
		{"Pattukkottai", 586},
		{"Thanjavur", 586},
		{"Coonoor", 587},
		{"Gudalur", 587},
		{"Udhagai", 587},
		{"Periyakulam", 588},
		{"Uthamapalayam", 588},
		{"Lalgudi", 591},
		{"Musiri", 591},
		{"Srirangam", 591},
		{"Tiruchirappalli", 591},
		{"Cheranmahadevi", 592},
		{"Tirunelveli", 592},
		{"Arni", 593},
		{"Cheyyar", 593},
		{"Tiruvannamalai", 593},
		{"Kovilpatty", 594},
		{"Thoothukudi", 594},
		{"Tiruchendur", 594},
		{"Gudiyatham", 595},
		{"Vellore", 595},
		{"Arupukottai", 597},
		{"Sivakasi", 597},
		{"Ariyalur", 610},
		{"Udayarpalayam", 610},
		{"Dharapuram", 634},
		{"Tiruppur", 634},
		{"Udumalpet", 634},
		{"Kallakurichi", 729},
		{"Tirukkoilur", 729},
		{"Chengalpattu", 730},
		{"Madurantakam", 730},
		{"Tambaram", 730},
		{"Arakkonam", 731},
		{"Ranipet", 731},
		{"Sankarankovil", 733},
		{"Tenkasi", 733},
		{"Mayiladuthurai", 735},
		{"Sirkazhi", 735},
		// Divisions for five districts whose names in the original mapping JSON
		// did not match the districts table, so they were seeded with zero
		// revenue divisions. Added here so their taluks can be linked.
		{"Sivaganga", 585},
		{"Devakottai", 585},
		{"Thiruvallur", 589},
		{"Ponneri", 589},
		{"Tiruttani", 589},
		{"Thiruvarur", 590},
		{"Mannargudi", 590},
		{"Villupuram", 596},
		{"Tindivanam", 596},
		{"Tirupathur", 732},
		{"Vaniyambadi", 732},
	}
}

// SeedRevenueDivisions inserts the base TN revenue division rows if the table is
// empty. Idempotent via ON CONFLICT (district_id, name) DO NOTHING.
func (s *JurisdictionStore) SeedRevenueDivisions(ctx context.Context) error {
	base := baseRevenueDivisionRows()

	batch := &pgx.Batch{}
	for _, d := range base {
		batch.Queue(`
			INSERT INTO revenue_divisions (district_id, name)
			SELECT id, $2 FROM districts WHERE lgd_code = $1
			ON CONFLICT (district_id, name) DO NOTHING`,
			d.districtLGD, d.name)
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range base {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("seed revenue_division: %w", err)
		}
	}
	return nil
}

// baseTaluk holds the minimal record for one TN taluk.
type baseTaluk struct {
	lgdCode      int
	name         string
	nameLocal    string
	districtLGD  int
	divisionName string // empty string means no revenue division
}

// talukLGDReassignments repoints taluks that were seeded with a synthetic
// 900000+ LGD code onto their official sub-district code.
//
// The 2011 LGD directory snapshot had no code for these post-2011 taluks, so we
// invented one. TNGIS does carry them (generic_viewer:taluk_boundary), and the
// synthetic codes matched nothing: their boundary never synced, and on the map
// they were unclickable, because a taluk is only selectable when its lgd_code
// matches a polygon. Verified name-by-name against TNGIS, and corroborated by
// the codes already present in the taluk boundary GeoJSON.
//
// Keyed by district LGD + name because the synthetic code is what we are fixing.
var talukLGDReassignments = []struct {
	districtLGD int
	name        string
	synthetic   int
	official    int
}{
	{568, "Tondiarpet", 900001, 7168},
	{568, "Perambur", 900002, 7166},
	{568, "Purasawalkam", 900003, 7167}, // TNGIS spells it Purasaivakkam
	{568, "Ayanavaram", 900004, 7163},
	{568, "Egmore", 900005, 7164},
	{568, "Aminjikarai", 900006, 7161},
	{568, "Mambalam", 900007, 7165},
	{568, "Guindy", 900008, 7169},
	{568, "Mylapore", 900009, 7170},
	{568, "Velachery", 900010, 7171}, // TNGIS spells it Velacheri
	{584, "Thalaivasal", 900011, 7120},
}

// baseTalukRows returns the authoritative TN taluk list. Shared by SeedTaluks
// (fresh DBs) and ReconcileJurisdiction (already-seeded DBs).
//
// Every code here is an official LGD sub-district code. The ten newer Chennai
// taluks and Salem's Thalaivasal previously carried synthetic 900000+ codes —
// see talukLGDReassignments, which migrates already-seeded databases.
func baseTalukRows() []baseTaluk {
	return []baseTaluk{
		{5704, "Alandur", "ஆலந்தூர்", 568, "Chennai South"},
		{5700, "Ambattur", "அம்பத்தூர்", 568, "Chennai Central"},
		{5981, "Maduravoyal", "மதுரவாயல்", 568, "Chennai Central"},
		{5701, "Mathavaram", "மாதவரம்", 568, "Chennai North"},
		{5705, "Sholinganallur", "சோழிங்கநல்லூர்", 568, "Chennai South"},
		{5982, "Tiruvottiyur", "திருவொற்றியூர்", 568, "Chennai North"},
		{7168, "Tondiarpet", "தொண்டியார்பேட்டை", 568, "Chennai North"},
		{7166, "Perambur", "பெரம்பூர்", 568, "Chennai North"},
		{7167, "Purasawalkam", "புரசைவாக்கம்", 568, "Chennai North"},
		{7163, "Ayanavaram", "அயனாவரம்", 568, "Chennai Central"},
		{7164, "Egmore", "எழும்பூர்", 568, "Chennai Central"},
		{7161, "Aminjikarai", "அமைஞ்சிக்கரை", 568, "Chennai Central"},
		{7165, "Mambalam", "மாம்பலம்", 568, "Chennai Central"},
		{7169, "Guindy", "கிண்டி", 568, "Chennai South"},
		{7170, "Mylapore", "மயிலாப்பூர்", 568, "Chennai South"},
		{7171, "Velachery", "வேளச்சேரி", 568, "Chennai South"},
		{6643, "Anaimalai", "ஆனைமலை", 569, "Pollachi"},
		{5955, "Annur", "அன்னூர்", 569, "Coimbatore North"},
		{5897, "Coimbatore North", "கோயம்புத்தூர் வடக்கு", 569, "Coimbatore North"},
		{5898, "Coimbatore South", "கோவை தெற்கு", 569, "Coimbatore South"},
		{5956, "Kinathukadavu", "கிணத்துக்கடவு", 569, "Pollachi"},
		{5986, "Madukkari", "மதுக்கரை", 569, "Coimbatore South"},
		{5895, "Mettupalayam", "மேட்டுப்பாளையம்", 569, "Coimbatore North"},
		{5957, "Perur", "பேரூர்", 569, "Coimbatore South"},
		{5899, "Pollachi", "பொள்ளாச்சி", 569, "Pollachi"},
		{5896, "Sulur", "சூலூர்", 569, "Coimbatore South"},
		{5900, "Valparai", "வால்பாறை", 569, "Pollachi"},
		{6645, "Bhuvanagiri", "புவனகிரி", 570, "Chidambaram"},
		{5791, "Chidambaram", "சிதம்பரம்", 570, "Chidambaram"},
		{5789, "Cuddalore", "கடலூர்", 570, "Cuddalore"},
		{5792, "Kattumannarkoil", "காட்டுமன்னாரகோயில்", 570, "Chidambaram"},
		{5790, "Kurinjipadi", "குறிஞ்சிப்பாடி", 570, "Cuddalore"},
		{5788, "Panruti", "பண்ருட்டி", 570, "Cuddalore"},
		{6646, "Srimushnam", "ஸ்ரீமுஷ்ணம்", 570, "Chidambaram"},
		{5794, "Tittakudi", "திட்டக்குடி", 570, "Vridhachalam"},
		{5953, "Veppur", "வேப்பூர்", 570, "Vridhachalam"},
		{5793, "Virudhachalam", "விருத்தாசலம்", 570, "Vridhachalam"},
		{5888, "Dharmapuri", "தருமபுரி", 571, "Dharmapuri"},
		{5886, "Harur", "அரூர்", 571, "Harur"},
		{6622, "Karimangalam", "காரிமங்கலம்", 571, "Dharmapuri"},
		{6623, "Nallampalli", "நல்லம்பள்ளி", 571, "Dharmapuri"},
		{5885, "Palakkodu", "பாலக்கோடு", 571, "Dharmapuri"},
		{5887, "Pappireddipatti", "பாப்பிரெட்டிப்பட்டி", 571, "Harur"},
		{5889, "Pennagaram", "பென்னாகரம்", 571, "Dharmapuri"},
		{5994, "Athoor", "Athoor", 572, "Dindigul"},
		{5980, "Dindiguleast", "திண்டுக்கல் கிழக்கு", 572, "Dindigul"},
		{5979, "Dindigulwest", "திண்டுக்கல் (மேற்கு)", 572, "Dindigul"},
		{6700, "Gujiliamparai", "குஜிலியம்பாறை", 572, "Palani"},
		{5766, "Kodaikanal", "கொடைக்கானல்", 572, "Kodaikanal"},
		{5763, "Natham", "நத்தம்", 572, "Dindigul"},
		{5767, "Nilakkottai", "நிலக்கோட்டை", 572, "Dindigul"},
		{5761, "Oddanchatram", "ஒட்டன்சத்திரம்", 572, "Palani"},
		{5760, "Palani", "பழனி", 572, "Palani"},
		{5762, "Vedasandur", "வேடசந்தூர்", 572, "Palani"},
		{5969, "Anthiyur", "அந்தியூர்", 573, "Gobichettipalayam"},
		{5750, "Bhavani", "பவானி", 573, "Gobichettipalayam"},
		{5753, "Erode", "ஈரோடு", 573, "Erode"},
		{5751, "Gobichettipalayam", "கோபிசெட்டிபாளையம்", 573, "Gobichettipalayam"},
		{6637, "Kodumudi", "கொடுமுடி", 573, "Erode"},
		{6636, "Modakkurichi", "மொடக்குறிச்சி", 573, "Erode"},
		{6638, "Nambiyur", "நம்பியூர்", 573, "Gobichettipalayam"},
		{5752, "Perundurai", "பெருந்துறை", 573, "Erode"},
		{5749, "Sathyamangalam", "சத்தியமங்கலம்", 573, "Gobichettipalayam"},
		{6539, "Thalavadi", "தாளவாடி", 573, "Gobichettipalayam"},
		{5707, "Kancheepuram", "காஞ்சிபுரம்", 574, "Kancheepuram"},
		{7057, "Kundrathur", "குன்றத்தூர்", 574, "Sriperumbudur"},
		{5702, "Sriperumbudur", "திருப்பெரும்புதூர்", 574, "Sriperumbudur"},
		{5708, "Uthiramerur", "உத்திரமேரூர்", 574, "Kancheepuram"},
		{6626, "Walajabad", "வாலாஜாபாத்", 574, "Kancheepuram"},
		{5884, "Agastheeswaram", "அகஸ்தீஸ்வரம்", 575, "Nagercoil"},
		{5882, "Kalkulam", "கல்குளம்", 575, "Padmanabhapuram"},
		{6673, "Killiyoor", "கிள்ளியூர்", 575, "Padmanabhapuram"},
		{6672, "Thiruvattar", "திருவட்டார்", 575, "Padmanabhapuram"},
		{5883, "Thovala", "தோவாளை", 575, "Nagercoil"},
		{5881, "Vilavancode", "விளவங்கோடு", 575, "Padmanabhapuram"},
		{5768, "Aravakurichi", "அரவக்குறிச்சி", 576, "Karur"},
		{5772, "Kadavur", "கடவூர்", 576, "Kulithalai"},
		{5769, "Karur", "கரூர்", 576, "Karur"},
		{5770, "Krishnarayapuram", "கிருஷ்ணராயபுரம்", 576, "Kulithalai"},
		{5771, "Kulithalai", "குளித்தலை", 576, "Kulithalai"},
		{5985, "Manmangalam", "மண்மங்கலம்", 576, "Karur"},
		{6676, "Pugalur", "புகளூர்", 576, "Karur"},
		{6662, "Anchetty", "அஞ்செட்டி", 577, "Hosur"},
		{6613, "Bargur", "பர்கூர்", 577, "Krishnagiri"},
		{5892, "Denkanikottai", "தேன்கனிக்கோட்டை", 577, "Hosur"},
		{5890, "Hosur", "ஓசூர்", 577, "Hosur"},
		{5891, "Krishnagiri", "கிருஷ்ணகிரி", 577, "Krishnagiri"},
		{5893, "Pochampalli", "போச்சம்பள்ளி", 577, "Krishnagiri"},
		{6641, "Shoolagiri", "சூளகிரி", 577, "Hosur"},
		{5894, "Uthangarai", "ஊத்தங்கரை", 577, "Krishnagiri"},
		{6615, "Kalligudi", "கள்ளிக்குடி", 578, "Thirumangalam"},
		{5960, "Madurai East", "மதுரை கிழக்கு", 578, "Melur"},
		{5836, "Madurai North", "மதுரை வடக்கு", 578, "Madurai"},
		{5841, "Madurai South", "மதுரை தெற்கு", 578, "Melur"},
		{5961, "Madurai West", "மதுரை மேற்கு", 578, "Madurai"},
		{5835, "Melur", "மேலூர்", 578, "Melur"},
		{5839, "Peraiyur", "பேரையூர்", 578, "Usilampatti"},
		{5840, "Thirumangalam", "திருமங்கலம்", 578, "Thirumangalam"},
		{5962, "Thirupparankundram", "திருப்பரங்குன்றம்", 578, "Thirumangalam"},
		{5838, "Usilampatti", "உசிலம்பட்டி", 578, "Usilampatti"},
		{5837, "Vadipatti", "வாடிப்பட்டி", 578, "Madurai"},
		{5800, "Kilvelur", "கீழ்வேளூர்", 579, "Nagapattinam"},
		{5799, "Nagapattinam", "நாகப்பட்டினம்", 579, "Nagapattinam"},
		{5801, "Thirukkuvalai", "திருக்குவளை", 579, "Vedaranyam"},
		{5802, "Vedaranyam", "வேதாரண்யம்", 579, "Vedaranyam"},
		{6625, "Kolli Hills", "கொல்லிமலை", 580, "Namakkal"},
		{6634, "Kumarapalayam", "குமாரபாளையம்", 580, "Tiruchengodu"},
		{6635, "Mohanur", "மோகனூா்", 580, "Namakkal"},
		{5747, "Namakkal", "நாமக்கல்", 580, "Namakkal"},
		{5748, "Paramathi-velur", "பரமத்தி வேலுார்", 580, "Tiruchengodu"},
		{5746, "Rasipuram", "இராசிபுரம்", 580, "Namakkal"},
		{6632, "Sendamangalam", "சேந்தமங்கலம்", 580, "Namakkal"},
		{5745, "Tiruchengode", "திருச்செங்கோடு", 580, "Tiruchengodu"},
		{5951, "Alathur", "ஆலத்தூர்", 581, "Perambalur"},
		{5976, "Kunnam", "குன்னம்", 581, "Perambalur"},
		{5973, "Perambalur", "பெரம்பலூர்", 581, "Perambalur"},
		{5974, "Veppanthattai", "வேப்பந்தட்டை", 581, "Perambalur"},
		{5824, "Alangudi", "ஆலங்குடி", 582, "Pudukkottai"},
		{5826, "Aranthangi", "அறந்தாங்கி", 582, "Aranthangi"},
		{5828, "Avudayarkoil", "ஆவுடையார்கோவில்", 582, "Aranthangi"},
		{5820, "Gandarvakkottai", "கந்தரவகோட்டை", 582, "Pudukkottai"},
		{5818, "Iluppur", "இலுப்பூர்", 582, "Illupur"},
		{5825, "Karambakudi", "கறம்பக்குடி", 582, "Pudukkottai"},
		{5819, "Kulathur", "குளத்தூர்", 582, "Illupur"},
		{5827, "Manamelkudi", "மணமேல்குடி", 582, "Aranthangi"},
		{5823, "Ponnamaravathi", "பொன்னமராவதி", 582, "Illupur"},
		{5821, "Pudukkottai", "புதுக்கோட்டை", 582, "Pudukkottai"},
		{5822, "Thirumayam", "திருமயம்", 582, "Pudukkottai"},
		{6614, "Viralimalai", "விராலிமலை", 582, "Illupur"},
		{5859, "Kadaladi", "கடலாடி", 583, "Paramakudi"},
		{5858, "Kamuthi", "கமுதி", 583, "Paramakudi"},
		{6654, "Kilakarai", "கீழக்கரை", 583, "Ramanathapuram"},
		{5857, "Mudukulathur", "முதுகுளத்தூர்", 583, "Paramakudi"},
		{5856, "Paramakudi", "பரமக்குடி", 583, "Paramakudi"},
		{6653, "Rajasingamangalam", "இராஜசிங்கமங்கலம்", 583, "Ramanathapuram"},
		{5860, "Ramanathapuram", "இராமநாதபுரம்", 583, "Ramanathapuram"},
		{5861, "Rameswaram", "இராமேஸ்வரம்", 583, "Ramanathapuram"},
		{5855, "Tiruvadanai", "திருவாடனை", 583, "Ramanathapuram"},
		{5743, "Attur", "ஆத்தூர்", 584, "Attur"},
		{5738, "Edappadi", "எடப்பாடி", 584, "Sankari"},
		{5744, "Gangavalli", "கெங்கவல்லி", 584, "Attur"},
		{6619, "Kadayampatti", "காடயாம்பட்டி", 584, "Mettur"},
		{5736, "Mettur", "மேட்டூர்", 584, "Mettur"},
		{5737, "Omalur", "ஓமலூர்", 584, "Mettur"},
		{6618, "Pethanaickanpalayam", "பெத்தநாய்க்கன்பாளையம்", 584, "Attur"},
		{5740, "Salem", "சேலம்", 584, "Salem"},
		{5970, "Salem South", "சேலம் தெற்கு", 584, "Salem"},
		{5971, "Salem West", "சேலம் மேற்கு", 584, "Salem"},
		{5739, "Sankari", "சங்ககிரி", 584, "Sankari"},
		{5742, "Vazhapadi", "வாழப்பாடி", 584, "Salem"},
		{5741, "Yercaud", "ஏற்காடு", 584, "Salem"},
		{7120, "Thalaivasal", "தலைவாசல்", 584, "Attur"},
		{5831, "Devakottai", "தேவகோட்டை", 585, "Devakottai"},
		{5834, "Ilayangudi", "இளையான்குடி", 585, "Sivaganga"},
		{6644, "Kalaiyarkoil", "காளையார்கோவில்", 585, "Sivaganga"},
		{5830, "Karaikkudi", "காரைக்குடி", 585, "Devakottai"},
		{5833, "Manamadurai", "மானாமதுரை", 585, "Sivaganga"},
		{5995, "Singampunari", "சிங்கம்புணரி", 585, "Devakottai"},
		{5832, "Sivaganga", "சிவகங்கை", 585, "Sivaganga"},
		{5829, "Thiruppathur", "திருப்பத்தூர்", 585, "Devakottai"},
		{5965, "Thiruppuvanam", "திருப்புவனம்", 585, "Sivaganga"},
		{5966, "Budalur", "புதலூர்", 586, "Thanjavur"},
		{5811, "Kumbakonam", "கும்பகோணம்", 586, "Kumbakonam"},
		{5815, "Orathanadu", "ஒரத்தநாடு", 586, "Thanjavur"},
		{5812, "Papanasam", "பாபநாசம்", 586, "Kumbakonam"},
		{5816, "Pattukkottai", "பட்டுக்கோட்டை", 586, "Pattukkottai"},
		{5817, "Peravurani", "பேராவுரணி", 586, "Pattukkottai"},
		{5814, "Thanjavur", "தஞ்சாவூர்", 586, "Thanjavur"},
		{5813, "Thiruvaiyaru", "திருவையாறு", 586, "Thanjavur"},
		{5810, "Thiruvidaimarudur", "திருவிடைமருதூர்", 586, "Kumbakonam"},
		{5758, "Coonoor", "குன்னூர்", 587, "Coonoor"},
		{5755, "Gudalur", "கூடலூர்", 587, "Gudalur"},
		{5757, "Kotagiri", "கோத்தகிர", 587, "Coonoor"},
		{5759, "Kundah", "குந்தா", 587, "Udhagai"},
		{5754, "Panthalur", "பந்தலுார்", 587, "Gudalur"},
		{5756, "Udhagamandalam", "உதகை", 587, "Udhagai"},
		{5846, "Andipatti", "ஆண்டிபட்டி", 588, "Periyakulam"},
		{5842, "Bodinayakanur", "போடிநாயக்கனூர்", 588, "Uthamapalayam"},
		{5843, "Periyakulam", "பெரியகுளம்", 588, "Periyakulam"},
		{5844, "Theni", "தேனி", 588, "Periyakulam"},
		{5845, "Uthamapalayam", "உத்தமபாளையம்", 588, "Uthamapalayam"},
		{6621, "Avadi", "ஆவடி", 589, "Thiruvallur"},
		{5693, "Gummidipoondi", "கும்மிடிப்பூண்டி", 589, "Ponneri"},
		{5697, "Pallipattu", "பள்ளிப்பட்டு", 589, "Tiruttani"},
		{5694, "Ponneri", "பொன்னேரி", 589, "Ponneri"},
		{5699, "Poonamallee", "புந்தமல்லி", 589, "Thiruvallur"},
		{6674, "R K Pet", "ஆர் கே பேட்டை", 589, "Tiruttani"},
		{5698, "Thiruvallur", "திருவள்ளுர", 589, "Thiruvallur"},
		{5696, "Tiruttani", "திருத்தணி", 589, "Tiruttani"},
		{5695, "Uthukkottai", "ஊத்துக்கோட்டை", 589, "Thiruvallur"},
		{6627, "Koothanallur", "கூத்தாநல்லூர்", 590, "Mannargudi"},
		{5804, "Kudavasal", "குடவாசல்", 590, "Thiruvarur"},
		{5808, "Mannargudi", "மன்னார்குடி", 590, "Mannargudi"},
		{5805, "Nannilam", "நன்னிலம்", 590, "Thiruvarur"},
		{5807, "Needamangalam", "நீடாமங்கலம்", 590, "Mannargudi"},
		{5809, "Thiruthuraipoondi", "திருத்துறைப்பூண்டி", 590, "Mannargudi"},
		{5806, "Thiruvarur", "திருவாரூர்", 590, "Thiruvarur"},
		{5803, "Valangaiman", "வலங்கைமான்", 590, "Thiruvarur"},
		{5777, "Lalgudi", "இலால்குடி", 591, "Lalgudi"},
		{5776, "Manachanallur", "மண்ணச்சநல்லூர்", 591, "Lalgudi"},
		{5781, "Manapparai", "மணப்பாறை", 591, "Srirangam"},
		{5954, "Marungapuri", "மருங்காபுரி", 591, "Srirangam"},
		{5774, "Musiri", "முசிறி", 591, "Musiri"},
		{5778, "Srirangam", "ஸ்ரீரங்கம்", 591, "Srirangam"},
		{5780, "Thiruverumbur", "திருவெறும்பூர்", 591, "Tiruchirappalli"},
		{5773, "Thottiyam", "தொட்டியம்", 591, "Musiri"},
		{5775, "Thuraiyur", "துறையூர்", 591, "Musiri"},
		{6620, "Tiruchirappalli East", "திருச்சிராப்பள்ளி  கிழக்கு", 591, "Tiruchirappalli"},
		{5779, "Tiruchirappalli West", "திருச்சிராப்பள்ளி மேற்கு", 591, "Tiruchirappalli"},
		{5878, "Ambasamudram", "அம்பாசமுத்திரம்", 592, "Cheranmahadevi"},
		{6648, "Cheranmahadevi", "சேரன்மகாதேவி", 592, "Cheranmahadevi"},
		{6647, "Manur", "மானூா்", 592, "Tirunelveli"},
		{5879, "Nanguneri", "நாங்குநேரி", 592, "Cheranmahadevi"},
		{5877, "Palayamkottai", "பாளையங்கோட்டை", 592, "Tirunelveli"},
		{5880, "Radhapuram", "இராதாபுரம்", 592, "Cheranmahadevi"},
		{5876, "Tirunelveli", "திருநெல்வேலி", 592, "Tirunelveli"},
		{6649, "Tisayanvilai", "திசையன்விளை", 592, "Cheranmahadevi"},
		{5721, "Arani", "ஆரணி", 593, "Arni"},
		{5725, "Chengam", "செங்கம்", 593, "Tiruvannamalai"},
		{6617, "Chetpet", "சேத்துபட்டு", 593, "Cheyyar"},
		{5722, "Cheyyar", "செய்யார்", 593, "Cheyyar"},
		{6631, "Jamunamarathoor", "ஜமுனாமரத்தூர்", 593, "Arni"},
		{5959, "Kalasapakkam", "கலசபாக்கம்", 593, "Arni"},
		{6630, "Kilpennathur", "கீழ்பென்னாத்தூர்", 593, "Tiruvannamalai"},
		{5724, "Polur", "போளுர்", 593, "Arni"},
		{5726, "Thandrampet", "தண்டராம்பட்டு", 593, "Tiruvannamalai"},
		{5727, "Tiruvannamalai", "திருவண்ணாமலை", 593, "Tiruvannamalai"},
		{5723, "Vandavasi", "வந்தவாசி", 593, "Cheyyar"},
		{6624, "Vembakkam", "வெம்பாக்கம்", 593, "Cheyyar"},
		{6633, "Eral", "ஏரல்", 594, "Tiruchendur"},
		{5863, "Ettayapuram", "எட்டயபுரம்", 594, "Kovilpatty"},
		{6628, "Kayathar", "கயத்தார்", 594, "Kovilpatty"},
		{5862, "Kovilpatti", "கோவில்பட்டி", 594, "Kovilpatty"},
		{5865, "Ottapidaram", "ஓட்டப்பிடாரம்", 594, "Kovilpatty"},
		{5869, "Sathankulam", "சாத்தான்குளம்", 594, "Tiruchendur"},
		{5867, "Srivaikuntam", "ஸ்ரீவைகுண்டம்", 594, "Thoothukudi"},
		{5866, "Thoothukkudi", "தூத்துக்குடி", 594, "Thoothukudi"},
		{5868, "Tiruchendur", "திருச்செந்தூர்", 594, "Tiruchendur"},
		{5864, "Vilathikulam", "விளாத்திகுளம்", 594, "Kovilpatty"},
		{5964, "Anaicut", "அணைக்கட்டு", 595, "Vellore"},
		{5712, "Gudiyatham", "குடியாத்தம்", 595, "Gudiyatham"},
		{5713, "Katpadi", "காட்பாடி", 595, "Vellore"},
		{7052, "K V Kuppam", "கே வி குப்பம்", 595, "Gudiyatham"},
		{6663, "Pernambut", "பேர்ணாம்பட்டு", 595, "Gudiyatham"},
		{5717, "Vellore", "வேலூர்", 595, "Vellore"},
		{5728, "Gingee", "செஞ்சி", 596, "Tindivanam"},
		{6651, "Kandachipuram", "கண்டாச்சிபுரம்", 596, "Villupuram"},
		{6650, "Marakanam", "மரக்காணம்", 596, "Tindivanam"},
		{6652, "Melmalaiyanur", "மேல்மலையனூர்", 596, "Tindivanam"},
		{7053, "Thiruvennainallur", "திருவெண்ணைநல்லூர்", 596, "Villupuram"},
		{5729, "Tindivanam", "திண்டிவனம்", 596, "Tindivanam"},
		{5730, "Vanur", "வானூா்", 596, "Villupuram"},
		{5978, "Vikravandi", "விக்கிரவாண்டி", 596, "Villupuram"},
		{5731, "Viluppuram", "விழுப்புரம்", 596, "Villupuram"},
		{5853, "Aruppukkottai", "அருப்புக்கோட்டை", 597, "Arupukottai"},
		{5851, "Kariapatti", "காரியாபட்டி", 597, "Sivakasi"},
		{5847, "Rajapalayam", "இராஜபாளையம்", 597, "Sivakasi"},
		{5854, "Sattur", "சாத்தூர்", 597, "Sivakasi"},
		{5849, "Sivakasi", "சிவகாசி", 597, "Sivakasi"},
		{5848, "Srivilliputhur", "திருவில்லிபுத்துார", 597, "Sivakasi"},
		{5852, "Tiruchuli", "திருச்சுழி", 597, "Arupukottai"},
		{6640, "Vembakottai", "வெம்பக்கோட்டை", 597, "Sivakasi"},
		{5850, "Virudhunagar", "விருதுநகர்", 597, "Arupukottai"},
		{6675, "Watrap", "வத்திராயிருப்பு", 597, "Sivakasi"},
		{5983, "Andimadam", "ஆண்டிமடம்", 610, "Udayarpalayam"},
		{5787, "Ariyalur", "அரியலூர்", 610, "Ariyalur"},
		{5785, "Sendurai", "செந்துறை", 610, "Udayarpalayam"},
		{5786, "Udayarpalayam", "உடையார்பாளையம்", 610, "Udayarpalayam"},
		{5903, "Avanashi", "அவிநாசி", 634, "Tiruppur"},
		{5902, "Dharapuram", "தாராபுரம்", 634, "Dharapuram"},
		{5901, "Kangeyam", "காங்கயம்", 634, "Dharapuram"},
		{5907, "Madathukulam", "மடத்துக்குளம்", 634, "Udumalpet"},
		{5905, "Palladam", "பல்லடம்", 634, "Tiruppur"},
		{5967, "Tiruppurnorth", "திருப்பூர் வடக்கு", 634, "Tiruppur"},
		{5968, "Tiruppursouth", "திருப்பூர் தெற்கு", 634, "Tiruppur"},
		{5906, "Udumalaipettai", "உடுமலைப்பேட்டை", 634, "Udumalpet"},
		{6616, "Uthukuli", "ஊத்துக்குளி", 634, "Tiruppur"},
		{5977, "Chinnasalem", "சின்னசேலம்", 729, "Kallakurichi"},
		{5734, "Kallakkurichi", "கள்ளக்குறிச்சி", 729, "Kallakurichi"},
		{7055, "Kalvarayan Hills", "கல்வராயன் மலை", 729, "Kallakurichi"},
		{5733, "Sankarapuram", "வாணாபுரம்", 729, "Kallakurichi"},
		{5732, "Tirukkoyilur", "திருக்கோயிலூர்", 729, "Tirukkoilur"},
		{5735, "Ulundurpettai", "உளுந்தூர்பேட்டை", 729, "Tirukkoilur"},
		{5706, "Chengalpattu", "செங்கல்பட்டு", 730, "Chengalpattu"},
		{5711, "Cheyyur", "செய்யூர்", 730, "Madurantakam"},
		{5710, "Maduranthakam", "மதுராந்தகம்", 730, "Madurantakam"},
		{6629, "Pallavaram", "பல்லாவரம்", 730, "Tambaram"},
		{5703, "Tambaram", "தாம்பரம்", 730, "Tambaram"},
		{5709, "Tirukalukundram", "திருக்கழுக்குன்றம்", 730, "Chengalpattu"},
		{5958, "Tiruporur", "திருப்போரூர்", 730, "Chengalpattu"},
		{7058, "Vandalur", "வண்டலூர்", 730, "Tambaram"},
		{5715, "Arakonam", "அரக்கோணம்", 731, "Arakkonam"},
		{5716, "Arcot", "ஆற்காடு", 731, "Ranipet"},
		{7059, "Kalavai", "கலவை", 731, "Ranipet"},
		{6664, "Nemili", "நெமிலி", 731, "Arakkonam"},
		{7060, "Sholinghur", "சோளிங்கர்", 731, "Ranipet"},
		{5714, "Wallajah", "வாலாசா", 731, "Ranipet"},
		{5719, "Ambur", "ஆம்பூர்", 732, "Vaniyambadi"},
		{5963, "Natrampalli", "நாட்றம்பள்ளி", 732, "Tirupathur"},
		{5720, "Tirupathur", "திருப்பத்தூர்", 732, "Tirupathur"},
		{5718, "Vaniyambadi", "வாணியம்பாடி", 732, "Vaniyambadi"},
		{5875, "Alangulam", "ஆலங்குளம்", 733, "Tenkasi"},
		{6639, "Kadayanallur", "கடையநல்லூா்", 733, "Tenkasi"},
		{5871, "Sankarankoil", "சங்கரன்கோவில்", 733, "Sankarankovil"},
		{5874, "Shenkottai", "செங்கோட்டை", 733, "Tenkasi"},
		{5870, "Sivagiri", "சிவகிரி", 733, "Sankarankovil"},
		{5873, "Tenkasi", "தென்காசி", 733, "Tenkasi"},
		{6642, "Tiruvengadam", "திருவேங்கடம்", 733, "Sankarankovil"},
		{5872, "Veerakeralamputhur", "வீரகேரளம்புதூர்", 733, "Sankarankovil"},
		{5797, "Kuthalam", "குத்தாலம", 735, "Mayiladuthurai"},
		{5796, "Mayiladuthurai", "மயிலாடுதுறை", 735, "Mayiladuthurai"},
		{5795, "Sirkali", "சீர்காழி", 735, "Sirkazhi"},
		{5798, "Tharangambadi", "தரங்கம்பாடி", 735, "Sirkazhi"},
	}
}

// SeedTaluks inserts the base TN taluk rows if the table is empty.
// Idempotent via ON CONFLICT (lgd_code) DO NOTHING.
func (s *JurisdictionStore) SeedTaluks(ctx context.Context) error {
	base := baseTalukRows()

	batch := &pgx.Batch{}
	for _, t := range base {
		if t.divisionName == "" {
			batch.Queue(`
				INSERT INTO taluks (district_id, revenue_division_id, lgd_code, name, name_local)
				SELECT d.id, NULL, $2, $3, $4
				FROM districts d
				WHERE d.lgd_code = $1
				ON CONFLICT (lgd_code) DO NOTHING`,
				t.districtLGD, t.lgdCode, t.name, t.nameLocal)
		} else {
			batch.Queue(`
				INSERT INTO taluks (district_id, revenue_division_id, lgd_code, name, name_local)
				SELECT d.id, rd.id, $2, $3, $4
				FROM districts d
				JOIN revenue_divisions rd ON rd.district_id = d.id AND rd.name = $5
				WHERE d.lgd_code = $1
				ON CONFLICT (lgd_code) DO NOTHING`,
				t.districtLGD, t.lgdCode, t.name, t.nameLocal, t.divisionName)
		}
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range base {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("seed taluk: %w", err)
		}
	}
	return nil
}

// ReconcileJurisdiction brings an already-seeded database up to date with the
// current base data. The Seed* functions only run when their table is empty, so
// taluks/divisions added or corrected after the first boot would otherwise never
// reach existing volumes. This runs on every boot and is fully idempotent:
//
//   - missing revenue divisions are inserted (ON CONFLICT DO NOTHING);
//   - missing taluks are inserted (ON CONFLICT (lgd_code) DO NOTHING);
//   - taluks whose revenue_division_id is NULL but whose base record names a
//     division are linked (guarded by IS NULL, so manual edits are preserved).
//
// It replaces the old db/init/015 migration, which could never work because
// db/init SQL runs before the Go app seeds districts/taluks.
func (s *JurisdictionStore) ReconcileJurisdiction(ctx context.Context) error {
	// 1. Ensure all base revenue divisions exist.
	rdBase := baseRevenueDivisionRows()
	batch := &pgx.Batch{}
	for _, d := range rdBase {
		batch.Queue(`
			INSERT INTO revenue_divisions (district_id, name)
			SELECT id, $2 FROM districts WHERE lgd_code = $1
			ON CONFLICT (district_id, name) DO NOTHING`,
			d.districtLGD, d.name)
	}
	br := s.pool.SendBatch(ctx, batch)
	for range rdBase {
		if _, err := br.Exec(); err != nil {
			br.Close()
			return fmt.Errorf("reconcile revenue_division: %w", err)
		}
	}
	br.Close()

	// 1b. Repoint synthetic taluk LGD codes onto their official ones. MUST run
	// before the insert below: baseTalukRows now carries the official codes, so
	// without this an already-seeded DB would insert a SECOND row for each of
	// these taluks (ON CONFLICT (lgd_code) does not see the synthetic row) and
	// Chennai would sprout 10 duplicates. The NOT EXISTS guard keeps it
	// idempotent and safe against the unique index on lgd_code.
	batch = &pgx.Batch{}
	for _, r := range talukLGDReassignments {
		batch.Queue(`
			UPDATE taluks t SET lgd_code = $1
			FROM districts d
			WHERE t.district_id = d.id AND d.lgd_code = $2
			  AND t.name = $3 AND t.lgd_code = $4
			  AND NOT EXISTS (SELECT 1 FROM taluks x WHERE x.lgd_code = $1)`,
			r.official, r.districtLGD, r.name, r.synthetic)
	}
	br = s.pool.SendBatch(ctx, batch)
	for range talukLGDReassignments {
		if _, err := br.Exec(); err != nil {
			br.Close()
			return fmt.Errorf("reconcile taluk lgd_code: %w", err)
		}
	}
	br.Close()

	// 2. Ensure all base taluks exist and are linked to their division.
	tBase := baseTalukRows()
	batch = &pgx.Batch{}
	queued := 0
	for _, t := range tBase {
		// Insert the taluk if it is missing (covers taluks added to the base
		// list after the initial seed).
		if t.divisionName == "" {
			batch.Queue(`
				INSERT INTO taluks (district_id, revenue_division_id, lgd_code, name, name_local)
				SELECT d.id, NULL, $2, $3, $4
				FROM districts d
				WHERE d.lgd_code = $1
				ON CONFLICT (lgd_code) DO NOTHING`,
				t.districtLGD, t.lgdCode, t.name, t.nameLocal)
			queued++
			continue
		}
		batch.Queue(`
			INSERT INTO taluks (district_id, revenue_division_id, lgd_code, name, name_local)
			SELECT d.id, rd.id, $2, $3, $4
			FROM districts d
			JOIN revenue_divisions rd ON rd.district_id = d.id AND rd.name = $5
			WHERE d.lgd_code = $1
			ON CONFLICT (lgd_code) DO NOTHING`,
			t.districtLGD, t.lgdCode, t.name, t.nameLocal, t.divisionName)
		queued++
		// Backfill the division for a taluk that already exists with no division.
		batch.Queue(`
			UPDATE taluks t
			SET revenue_division_id = rd.id
			FROM districts d
			JOIN revenue_divisions rd ON rd.district_id = d.id AND rd.name = $3
			WHERE d.lgd_code = $1
			  AND t.lgd_code = $2
			  AND t.district_id = d.id
			  AND t.revenue_division_id IS NULL`,
			t.districtLGD, t.lgdCode, t.divisionName)
		queued++
	}
	br = s.pool.SendBatch(ctx, batch)
	for i := 0; i < queued; i++ {
		if _, err := br.Exec(); err != nil {
			br.Close()
			return fmt.Errorf("reconcile taluk: %w", err)
		}
	}
	br.Close()

	// 3. Merge legacy variant-spelled divisions into their canonical name.
	// Some already-seeded volumes carry an un-aspirated spelling (e.g.
	// "Tiruvallur") that does not match districts.name ("Thiruvallur"), which
	// produced a duplicate division once the canonical one was inserted above.
	// Move any taluks onto the canonical division and drop the empty duplicate.
	variants := []struct {
		districtLGD       int
		legacy, canonical string
	}{
		{589, "Tiruvallur", "Thiruvallur"},
		{590, "Tiruvarur", "Thiruvarur"},
		{596, "Viluppuram", "Villupuram"},
	}
	for _, v := range variants {
		if _, err := s.pool.Exec(ctx, `
			UPDATE taluks t
			SET revenue_division_id = canon.id
			FROM revenue_divisions legacy
			JOIN districts d ON d.id = legacy.district_id
			JOIN revenue_divisions canon ON canon.district_id = d.id AND canon.name = $3
			WHERE d.lgd_code = $1
			  AND legacy.name = $2
			  AND t.revenue_division_id = legacy.id`,
			v.districtLGD, v.legacy, v.canonical); err != nil {
			return fmt.Errorf("merge legacy division %s: %w", v.legacy, err)
		}
		if _, err := s.pool.Exec(ctx, `
			DELETE FROM revenue_divisions legacy
			USING districts d
			WHERE legacy.district_id = d.id
			  AND d.lgd_code = $1
			  AND legacy.name = $2
			  AND NOT EXISTS (SELECT 1 FROM taluks t WHERE t.revenue_division_id = legacy.id)`,
			v.districtLGD, v.legacy); err != nil {
			return fmt.Errorf("drop legacy division %s: %w", v.legacy, err)
		}
	}
	return nil
}

// SeedVillages reads the embedded villages CSV and inserts all 16,155 rows
// in batches of 500. Idempotent: skips rows that already exist for the same
// taluk+name pair.
func (s *JurisdictionStore) SeedVillages(ctx context.Context) error {
	r := csv.NewReader(bytes.NewReader(jurisdictiondata.VillagesCSV))

	const chunkSize = 500
	type villageRow struct {
		talukLGD   string
		lgdCode    string
		name       string
		censusCode string
	}

	var rows []villageRow
	for {
		rec, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return fmt.Errorf("parse villages csv: %w", err)
		}
		if len(rec) < 4 {
			continue
		}
		name := strings.TrimSpace(rec[2])
		if name == "" {
			continue
		}
		rows = append(rows, villageRow{
			talukLGD:   strings.TrimSpace(rec[0]),
			lgdCode:    strings.TrimSpace(rec[1]),
			name:       name,
			censusCode: strings.TrimSpace(rec[3]),
		})
	}

	for i := 0; i < len(rows); i += chunkSize {
		end := i + chunkSize
		if end > len(rows) {
			end = len(rows)
		}
		chunk := rows[i:end]

		batch := &pgx.Batch{}
		for _, row := range chunk {
			talukLGD, err := strconv.Atoi(row.talukLGD)
			if err != nil {
				continue
			}
			batch.Queue(`
				INSERT INTO villages (district_id, taluk_id, lgd_code, name, census_2011_code)
				SELECT t.district_id, t.id, NULLIF($2,''), $3, NULLIF($4,'')
				FROM taluks t
				WHERE t.lgd_code = $1
				AND NOT EXISTS (
					SELECT 1 FROM villages WHERE taluk_id = t.id AND name = $3
				)`,
				talukLGD, row.lgdCode, row.name, row.censusCode)
		}
		br := s.pool.SendBatch(ctx, batch)
		for range chunk {
			if _, err := br.Exec(); err != nil {
				br.Close()
				return fmt.Errorf("seed village batch: %w", err)
			}
		}
		br.Close()
	}
	return nil
}

func (s *JurisdictionStore) ClearAll(ctx context.Context) error {
	// NULL out FK columns in non-jurisdiction tables first so we can truncate
	// the jurisdiction hierarchy without CASCADE wiping application data (users,
	// assembly_constituencies, offices, etc. all reference districts ON DELETE SET NULL,
	// but TRUNCATE CASCADE ignores ON DELETE actions and truncates ALL referencing tables).
	_, err := s.pool.Exec(ctx, `
		UPDATE users
			SET district_id = NULL, taluk_id = NULL, village_id = NULL, assembly_constituency_id = NULL
			WHERE district_id IS NOT NULL OR taluk_id IS NOT NULL OR village_id IS NOT NULL OR assembly_constituency_id IS NOT NULL;
		UPDATE assembly_constituencies SET district_id = NULL WHERE district_id IS NOT NULL;
		UPDATE offices SET district_id = NULL WHERE district_id IS NOT NULL;
		TRUNCATE villages, taluks, revenue_divisions, districts RESTART IDENTITY CASCADE`)
	return err
}

func (s *JurisdictionStore) InsertDistrict(ctx context.Context, lgdCode int, name, nameLocal, census string) (int, error) {
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO districts (lgd_code, name, name_local, census_2011_code)
		VALUES ($1, $2, NULLIF($3, ''), NULLIF($4, ''))
		ON CONFLICT (lgd_code) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`, lgdCode, name, nameLocal, census).Scan(&id)
	return id, err
}

func (s *JurisdictionStore) InsertRevenueDivision(ctx context.Context, districtID int, name string) (int, error) {
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO revenue_divisions (district_id, name)
		VALUES ($1, $2)
		ON CONFLICT (district_id, name) DO UPDATE SET name = EXCLUDED.name
		RETURNING id`, districtID, name).Scan(&id)
	return id, err
}

func (s *JurisdictionStore) UpdateTalukJurisdiction(ctx context.Context, lgdCode, districtID, divisionID int) error {
	var div any
	if divisionID > 0 {
		div = divisionID
	}
	_, err := s.pool.Exec(ctx, `
		UPDATE taluks
		SET district_id = $2, revenue_division_id = $3
		WHERE lgd_code = $1`, lgdCode, districtID, div)
	return err
}

func (s *JurisdictionStore) InsertTaluk(ctx context.Context, districtID, divisionID, lgdCode int, name, nameLocal, census string) (int, error) {
	var div any
	if divisionID > 0 {
		div = divisionID
	}
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO taluks (district_id, revenue_division_id, lgd_code, name, name_local, census_2011_code)
		VALUES ($1, $2, $3, $4, NULLIF($5, ''), NULLIF($6, ''))
		ON CONFLICT (lgd_code) DO UPDATE SET
			name = EXCLUDED.name,
			revenue_division_id = EXCLUDED.revenue_division_id
		RETURNING id`, districtID, div, lgdCode, name, nameLocal, census).Scan(&id)
	return id, err
}

func (s *JurisdictionStore) InsertVillageBatch(ctx context.Context, rows [][5]any) error {
	if len(rows) == 0 {
		return nil
	}
	batch := &pgx.Batch{}
	for _, row := range rows {
		batch.Queue(`
			INSERT INTO villages (district_id, taluk_id, lgd_code, name, census_2011_code)
			VALUES ($1, $2, $3, $4, $5)`, row[0], row[1], row[2], row[3], row[4])
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	for range rows {
		if _, err := br.Exec(); err != nil {
			return fmt.Errorf("insert village: %w", err)
		}
	}
	return nil
}
