package store

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/officedata"
)

// Office is the API shape for one government office location.
type Office struct {
	ID                        int     `json:"id"`
	Level                     string  `json:"level"` // collectorate | department | taluk
	Name                      string  `json:"name"`
	Designation               string  `json:"designation,omitempty"`
	DistrictID                int     `json:"districtId,omitempty"`
	RevenueDivisionID         int     `json:"revenueDivisionId,omitempty"`
	TalukID                   int     `json:"talukId,omitempty"`
	TalukName                 string  `json:"talukName,omitempty"`
	DepartmentSlug            string  `json:"departmentSlug,omitempty"`
	Address                   string  `json:"address,omitempty"`
	City                      string  `json:"city,omitempty"`
	Pincode                   string  `json:"pincode,omitempty"`
	Phone                     string  `json:"phone,omitempty"`
	Email                     string  `json:"email,omitempty"`
	Latitude                  float64 `json:"latitude,omitempty"`
	Longitude                 float64 `json:"longitude,omitempty"`
	Website                   string  `json:"website,omitempty"`
	Source                    string  `json:"source,omitempty"`
	CurrentOfficerID          *int    `json:"currentOfficerId,omitempty"`
	CurrentOfficerName        string  `json:"currentOfficerName,omitempty"`
	CurrentOfficerDesignation string  `json:"currentOfficerDesignation,omitempty"`
}

// DistrictOffices is everything the dashboard needs when a district is selected.
// VAO offices are not enumerated here (one per revenue village); vaoOffices is the
// count, and the per-taluk village list surfaces each VAO office individually.
type DistrictOffices struct {
	Collectorate *Office  `json:"collectorate,omitempty"`
	Departments  []Office `json:"departments"`
	RDOOffices   []Office `json:"rdoOffices"`
	TalukOffices []Office `json:"talukOffices"`
	VaoOffices   int      `json:"vaoOffices"`
}

// OfficeSummary is the state-wide count of offices by level.
type OfficeSummary struct {
	Collectorates int `json:"collectorates"`
	Departments   int `json:"departments"`
	TalukOffices  int `json:"talukOffices"`
	VaoOffices    int `json:"vaoOffices"`
}

type OfficeStore struct {
	pool *pgxpool.Pool
}

func NewOfficeStore(pool *pgxpool.Pool) *OfficeStore {
	return &OfficeStore{pool: pool}
}

// EnsureSchema creates the offices table if absent (existing DB volumes bootstrap
// here; db/init SQL only runs on a fresh volume).
func (s *OfficeStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS offices (
			id SERIAL PRIMARY KEY,
			level TEXT NOT NULL,
			name TEXT NOT NULL,
			designation TEXT NOT NULL DEFAULT '',
			district_id INTEGER REFERENCES districts (id) ON DELETE CASCADE,
			revenue_division_id INTEGER REFERENCES revenue_divisions (id) ON DELETE SET NULL,
			taluk_id INTEGER REFERENCES taluks (id) ON DELETE CASCADE,
			department_slug TEXT,
			address TEXT,
			city TEXT,
			pincode TEXT,
			phone TEXT,
			email TEXT,
			latitude DOUBLE PRECISION,
			longitude DOUBLE PRECISION,
			website TEXT,
			source TEXT,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_offices_district ON offices (district_id);
		CREATE INDEX IF NOT EXISTS idx_offices_taluk ON offices (taluk_id);
		CREATE INDEX IF NOT EXISTS idx_offices_level ON offices (level);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_offices_taluk_unique ON offices (taluk_id) WHERE taluk_id IS NOT NULL;`)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		ALTER TABLE offices ADD COLUMN IF NOT EXISTS current_officer_id INTEGER REFERENCES ais_officers (id) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_offices_current_officer ON offices (current_officer_id);`)
	return err
}

func (s *OfficeStore) IsSeeded(ctx context.Context) (bool, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM offices`).Scan(&count)
	return count > 0, err
}

func (s *OfficeStore) ClearAll(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `TRUNCATE offices RESTART IDENTITY`)
	return err
}

// Seed inserts the curated Collectorate + department-HQ offices and generates one
// Tahsildar office per taluk (located at the taluk headquarters). Idempotent per
// office via upserts; runs in one transaction.
func (s *OfficeStore) Seed(ctx context.Context) (*OfficeSummary, error) {
	// Match curated offices to districts by normalized name.
	districtByName := map[string]int{}
	rows, err := s.pool.Query(ctx, `SELECT id, name FROM districts`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			rows.Close()
			return nil, err
		}
		districtByName[NormalizeName(name)] = id
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `DELETE FROM offices`); err != nil {
		return nil, err
	}

	var summary OfficeSummary

	// Curated collectorate + department offices.
	for _, o := range officedata.All() {
		var districtID any
		if id, ok := districtByName[NormalizeName(o.District)]; ok {
			districtID = id
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO offices
				(level, name, designation, district_id, department_slug, address, city, pincode, latitude, longitude, website, source)
			VALUES ($1, $2, $3, $4, NULLIF($5,''), NULLIF($6,''), NULLIF($7,''), NULLIF($8,''), NULLIF($9::float8,0), NULLIF($10::float8,0), NULLIF($11,''), NULLIF($12,''))`,
			o.Level, o.Name, o.Designation, districtID, o.DepartmentSlug, o.Address, o.City, o.Pincode,
			o.Latitude, o.Longitude, o.Website, o.Source); err != nil {
			return nil, err
		}
		switch o.Level {
		case officedata.LevelCollectorate:
			summary.Collectorates++
		case officedata.LevelDepartment:
			summary.Departments++
		}
	}

	// One Tahsildar office per taluk, located at the taluk HQ town.
	talukRows, err := tx.Query(ctx, `
		SELECT t.id, t.name, t.district_id, t.revenue_division_id, d.name
		FROM taluks t JOIN districts d ON d.id = t.district_id
		ORDER BY t.district_id, t.name`)
	if err != nil {
		return nil, err
	}
	type talukRow struct {
		id, districtID int
		divisionID     *int
		name, district string
	}
	var taluks []talukRow
	for talukRows.Next() {
		var tr talukRow
		if err := talukRows.Scan(&tr.id, &tr.name, &tr.districtID, &tr.divisionID, &tr.district); err != nil {
			talukRows.Close()
			return nil, err
		}
		taluks = append(taluks, tr)
	}
	talukRows.Close()
	if err := talukRows.Err(); err != nil {
		return nil, err
	}

	for _, tr := range taluks {
		address := "Taluk Office, " + tr.name + ", " + tr.district + " District, Tamil Nadu"
		if _, err := tx.Exec(ctx, `
			INSERT INTO offices (level, name, designation, district_id, revenue_division_id, taluk_id, address, city)
			VALUES ('taluk', $1, 'Tahsildar', $2, $3, $4, $5, $6)`,
			tr.name+" Taluk Office", tr.districtID, tr.divisionID, tr.id, address, tr.name); err != nil {
			return nil, err
		}
		summary.TalukOffices++
	}

	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}

	// VAO offices: one per revenue village (location = the village itself).
	_ = s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM villages`).Scan(&summary.VaoOffices)
	return &summary, nil
}

// BackfillCollectorateDistricts links any level='collectorate' office whose
// district_id is NULL to its district. It reuses the curated officedata as the
// office->district mapping (the same source Seed uses) and resolves the district
// id via NormalizeName(o.District), matching the DB row by its unique office name.
//
// This repairs offices seeded before NormalizeName reconciled the Tiruvallur/
// Tiruvarur/Kanyakumari spellings, without truncating and reseeding (which would
// regenerate Tahsildar offices and wipe TNGIS-synced RDO/taluk coordinates).
//
// Idempotent: only rows with a NULL district_id are touched, so it is safe to run
// on every startup and a no-op once every collectorate is linked. Returns the
// number of offices linked.
func (s *OfficeStore) BackfillCollectorateDistricts(ctx context.Context) (int, error) {
	// Same district name -> id map the seed uses.
	districtByName := map[string]int{}
	rows, err := s.pool.Query(ctx, `SELECT id, name FROM districts`)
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
		districtByName[NormalizeName(name)] = id
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	n := 0
	for _, o := range officedata.All() {
		if o.Level != officedata.LevelCollectorate {
			continue
		}
		districtID, ok := districtByName[NormalizeName(o.District)]
		if !ok {
			continue
		}
		tag, err := s.pool.Exec(ctx, `
			UPDATE offices SET district_id = $1, updated_at = now()
			WHERE level = 'collectorate' AND name = $2 AND district_id IS NULL`,
			districtID, o.Name)
		if err != nil {
			return n, err
		}
		n += int(tag.RowsAffected())
	}
	return n, nil
}

// ListPoints returns every office that has coordinates (Collectorates + department
// HQs), for plotting markers on the map.
func (s *OfficeStore) ListPoints(ctx context.Context) ([]Office, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT o.id, o.level, o.name, COALESCE(o.designation,''), COALESCE(o.district_id,0),
			COALESCE(o.address,''), COALESCE(o.city,''), COALESCE(o.pincode,''),
			COALESCE(o.phone,''), o.latitude, o.longitude,
			COALESCE(o.current_officer_id, 0), COALESCE(ao.name, ''), COALESCE(ao.designation, '')
		FROM offices o
		LEFT JOIN ais_officers ao ON ao.id = o.current_officer_id
		WHERE o.latitude IS NOT NULL AND o.longitude IS NOT NULL
		ORDER BY o.level, o.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Office
	for rows.Next() {
		var o Office
		var officerID int
		if err := rows.Scan(&o.ID, &o.Level, &o.Name, &o.Designation, &o.DistrictID,
			&o.Address, &o.City, &o.Pincode, &o.Phone, &o.Latitude, &o.Longitude,
			&officerID, &o.CurrentOfficerName, &o.CurrentOfficerDesignation); err != nil {
			return nil, err
		}
		if officerID != 0 {
			o.CurrentOfficerID = &officerID
		}
		items = append(items, o)
	}
	return items, rows.Err()
}

// Summary returns state-wide office counts by level.
func (s *OfficeStore) Summary(ctx context.Context) (*OfficeSummary, error) {
	var out OfficeSummary
	err := s.pool.QueryRow(ctx, `
		SELECT
			(SELECT COUNT(*) FROM offices WHERE level = 'collectorate'),
			(SELECT COUNT(*) FROM offices WHERE level = 'department'),
			(SELECT COUNT(*) FROM offices WHERE level = 'taluk'),
			(SELECT COUNT(*) FROM villages)`).Scan(
		&out.Collectorates, &out.Departments, &out.TalukOffices, &out.VaoOffices)
	if err != nil {
		return nil, err
	}
	return &out, nil
}

// ListByDistrict returns the Collectorate, department HQs and Tahsildar offices in a
// district, plus the VAO office count (= revenue villages in the district).
func (s *OfficeStore) ListByDistrict(ctx context.Context, districtID int) (*DistrictOffices, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT o.id, o.level, o.name, COALESCE(o.designation,''), COALESCE(o.district_id,0),
			COALESCE(o.revenue_division_id,0), COALESCE(o.taluk_id,0), COALESCE(t.name,''),
			COALESCE(o.department_slug,''), COALESCE(o.address,''), COALESCE(o.city,''),
			COALESCE(o.pincode,''), COALESCE(o.phone,''), COALESCE(o.email,''),
			COALESCE(o.latitude,0), COALESCE(o.longitude,0), COALESCE(o.website,''), COALESCE(o.source,''),
			COALESCE(o.current_officer_id, 0), COALESCE(ao.name, ''), COALESCE(ao.designation, '')
		FROM offices o
		LEFT JOIN taluks t ON t.id = o.taluk_id
		LEFT JOIN ais_officers ao ON ao.id = o.current_officer_id
		WHERE o.district_id = $1 AND o.level IN ('collectorate','department','rdo','taluk')
		ORDER BY CASE o.level WHEN 'collectorate' THEN 0 WHEN 'department' THEN 1 WHEN 'rdo' THEN 2 ELSE 3 END, o.name`,
		districtID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := &DistrictOffices{Departments: []Office{}, RDOOffices: []Office{}, TalukOffices: []Office{}}
	for rows.Next() {
		var o Office
		var officerID int
		if err := rows.Scan(&o.ID, &o.Level, &o.Name, &o.Designation, &o.DistrictID,
			&o.RevenueDivisionID, &o.TalukID, &o.TalukName, &o.DepartmentSlug, &o.Address, &o.City,
			&o.Pincode, &o.Phone, &o.Email, &o.Latitude, &o.Longitude, &o.Website, &o.Source,
			&officerID, &o.CurrentOfficerName, &o.CurrentOfficerDesignation); err != nil {
			return nil, err
		}
		if officerID != 0 {
			o.CurrentOfficerID = &officerID
		}
		switch o.Level {
		case "collectorate":
			cp := o
			out.Collectorate = &cp
		case "department":
			out.Departments = append(out.Departments, o)
		case "rdo":
			out.RDOOffices = append(out.RDOOffices, o)
		case "taluk":
			out.TalukOffices = append(out.TalukOffices, o)
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := s.pool.QueryRow(ctx,
		`SELECT COUNT(*) FROM villages WHERE district_id = $1`, districtID).Scan(&out.VaoOffices); err != nil {
		return nil, err
	}
	return out, nil
}

// ---- TNGIS sync helpers ----

// DistrictLookup maps NormalizeName(district name) -> district id.
func (s *OfficeStore) DistrictLookup(ctx context.Context) (map[string]int, error) {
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

// TalukLookup maps "NormalizeName(district)|NormalizeName(taluk)" -> taluk id.
func (s *OfficeStore) TalukLookup(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT t.id, t.name, d.name FROM taluks t JOIN districts d ON d.id = t.district_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var id int
		var taluk, district string
		if err := rows.Scan(&id, &taluk, &district); err != nil {
			return nil, err
		}
		out[NormalizeName(district)+"|"+NormalizeName(taluk)] = id
	}
	return out, rows.Err()
}

// TalukOfficeCoord is a real Tahsildar-office coordinate to apply to a taluk office.
type TalukOfficeCoord struct {
	TalukID   int
	Latitude  float64
	Longitude float64
}

// SetTalukOfficeCoords applies real coordinates to existing taluk (Tahsildar)
// offices, matched by taluk id. Returns the number of offices updated.
func (s *OfficeStore) SetTalukOfficeCoords(ctx context.Context, coords []TalukOfficeCoord) (int, error) {
	if len(coords) == 0 {
		return 0, nil
	}
	batch := &pgx.Batch{}
	for _, c := range coords {
		batch.Queue(`
			UPDATE offices SET latitude = $2, longitude = $3, source = 'TNGIS taluk_office', updated_at = now()
			WHERE taluk_id = $1 AND level = 'taluk'`, c.TalukID, c.Latitude, c.Longitude)
	}
	br := s.pool.SendBatch(ctx, batch)
	defer br.Close()
	n := 0
	for range coords {
		tag, err := br.Exec()
		if err != nil {
			return n, err
		}
		n += int(tag.RowsAffected())
	}
	return n, nil
}

// RDOInput is a Revenue Divisional Office point from TNGIS.
type RDOInput struct {
	Name        string
	Designation string
	City        string
	DistrictID  int
	Latitude    float64
	Longitude   float64
	Source      string
}

// ReplaceRDOOffices fully replaces the level='rdo' offices in one transaction.
func (s *OfficeStore) ReplaceRDOOffices(ctx context.Context, in []RDOInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM offices WHERE level = 'rdo'`); err != nil {
		return 0, err
	}
	for _, r := range in {
		var districtID any
		if r.DistrictID > 0 {
			districtID = r.DistrictID
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO offices (level, name, designation, district_id, city, latitude, longitude, source)
			VALUES ('rdo', $1, $2, $3, NULLIF($4,''), NULLIF($5::float8,0), NULLIF($6::float8,0), $7)`,
			r.Name, r.Designation, districtID, r.City, r.Latitude, r.Longitude, r.Source); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(in), nil
}
