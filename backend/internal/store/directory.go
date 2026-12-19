package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ---- API / DB types ----

type DistrictCollector struct {
	ID          int    `json:"id"`
	District    string `json:"district"`
	Name        string `json:"name"`
	Designation string `json:"designation"`
	Phone       string `json:"phone,omitempty"`
	SortOrder   int    `json:"sortOrder"`
	OfficerID   *int   `json:"officerId,omitempty"`  // FK to ais_officers.id
	DistrictID  *int   `json:"districtId,omitempty"` // FK to districts.id
}

type ConstitutionalHead struct {
	ID        int    `json:"id"`
	Office    string `json:"office"`
	Name      string `json:"name"`
	Title     string `json:"title,omitempty"`
	SortOrder int    `json:"sortOrder"`
}

// ---- sync input types ----

type CollectorInput struct {
	District string
	Name     string
}

type HeadInput struct {
	Office string
	Name   string
	Title  string
}

type HODInput struct {
	Organisation string
	Name         string
	Designation  string
}

type DirectoryStore struct {
	pool *pgxpool.Pool
}

func NewDirectoryStore(pool *pgxpool.Pool) *DirectoryStore {
	return &DirectoryStore{pool: pool}
}

// EnsureSchema creates the directory tables if absent (existing DB volumes bootstrap here).
func (s *DirectoryStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS district_collectors (
			id SERIAL PRIMARY KEY,
			district TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			designation TEXT NOT NULL DEFAULT 'District Collector',
			phone TEXT,
			sort_order INTEGER NOT NULL DEFAULT 0,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		ALTER TABLE district_collectors ADD COLUMN IF NOT EXISTS officer_id INTEGER REFERENCES ais_officers (id) ON DELETE SET NULL;
		ALTER TABLE district_collectors ADD COLUMN IF NOT EXISTS district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_dc_officer ON district_collectors (officer_id);
		CREATE INDEX IF NOT EXISTS idx_dc_district ON district_collectors (district_id);
		CREATE TABLE IF NOT EXISTS constitutional_heads (
			id SERIAL PRIMARY KEY,
			office TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			title TEXT NOT NULL DEFAULT '',
			sort_order INTEGER NOT NULL DEFAULT 0,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE TABLE IF NOT EXISTS department_hods (
			id SERIAL PRIMARY KEY,
			department_id INTEGER NOT NULL UNIQUE REFERENCES departments (id) ON DELETE CASCADE,
			organisation TEXT,
			name TEXT NOT NULL,
			designation TEXT NOT NULL DEFAULT '',
			phone TEXT,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE TABLE IF NOT EXISTS division_officers (
			id SERIAL PRIMARY KEY,
			division_id INTEGER NOT NULL UNIQUE REFERENCES revenue_divisions (id) ON DELETE CASCADE,
			name TEXT NOT NULL,
			designation TEXT NOT NULL DEFAULT '',
			phone TEXT,
			email TEXT,
			source TEXT,
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`)
	return err
}

// DivisionForSync describes a revenue division plus its district for the scraper.
type DivisionForSync struct {
	DistrictID   int
	DistrictName string
	DivisionID   int
	DivisionName string
}

// DivisionsForSync returns every revenue division with its district name.
func (s *DirectoryStore) DivisionsForSync(ctx context.Context) ([]DivisionForSync, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.name, rd.id, rd.name
		FROM revenue_divisions rd
		JOIN districts d ON d.id = rd.district_id
		ORDER BY d.name, rd.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DivisionForSync
	for rows.Next() {
		var v DivisionForSync
		if err := rows.Scan(&v.DistrictID, &v.DistrictName, &v.DivisionID, &v.DivisionName); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

type DivisionOfficer struct {
	DivisionID  int    `json:"divisionId"`
	Name        string `json:"name"`
	Designation string `json:"designation,omitempty"`
	Phone       string `json:"phone,omitempty"`
	Email       string `json:"email,omitempty"`
	// Source is the official district page the officer was read from — linked
	// for contact details, which are never stored.
	Source string `json:"source,omitempty"`
}

type DivisionOfficerInput struct {
	DivisionID  int
	Name        string
	Designation string
	Source      string
}

func (s *DirectoryStore) ListDivisionOfficers(ctx context.Context) ([]DivisionOfficer, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT division_id, name, COALESCE(designation,''), COALESCE(phone,''), COALESCE(email,''), COALESCE(source,'')
		FROM division_officers`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []DivisionOfficer
	for rows.Next() {
		var o DivisionOfficer
		if err := rows.Scan(&o.DivisionID, &o.Name, &o.Designation, &o.Phone, &o.Email, &o.Source); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// ReplaceDivisionOfficers fully replaces the division-officer set in one transaction.
func (s *DirectoryStore) ReplaceDivisionOfficers(ctx context.Context, in []DivisionOfficerInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM division_officers`); err != nil {
		return 0, err
	}
	for _, o := range in {
		if _, err := tx.Exec(ctx, `
			INSERT INTO division_officers (division_id, name, designation, source)
			VALUES ($1, $2, $3, NULLIF($4,''))
			ON CONFLICT (division_id) DO UPDATE SET
				name = EXCLUDED.name, designation = EXCLUDED.designation,
				phone = NULL, email = NULL, source = EXCLUDED.source, updated_at = now()`,
			o.DivisionID, o.Name, o.Designation, o.Source); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(in), nil
}

// ---- District collectors ----

func (s *DirectoryStore) ListCollectors(ctx context.Context) ([]DistrictCollector, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, district, name, designation, COALESCE(phone,''), sort_order, officer_id, district_id
		FROM district_collectors ORDER BY district`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []DistrictCollector
	for rows.Next() {
		var c DistrictCollector
		if err := rows.Scan(&c.ID, &c.District, &c.Name, &c.Designation, &c.Phone, &c.SortOrder, &c.OfficerID, &c.DistrictID); err != nil {
			return nil, err
		}
		items = append(items, c)
	}
	return items, rows.Err()
}

func (s *DirectoryStore) ReplaceCollectors(ctx context.Context, in []CollectorInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `DELETE FROM district_collectors`); err != nil {
		return 0, err
	}
	for i, c := range in {
		if _, err := tx.Exec(ctx, `
			INSERT INTO district_collectors (district, name, sort_order)
			VALUES ($1, $2, $3)
			ON CONFLICT (district) DO UPDATE SET name = EXCLUDED.name, phone = NULL`,
			c.District, c.Name, i); err != nil {
			return 0, err
		}
	}
	// Populate district_id by matching district text to districts.name.
	if _, err := tx.Exec(ctx, `
		UPDATE district_collectors dc
		SET district_id = d.id
		FROM districts d
		WHERE LOWER(TRIM(dc.district)) = LOWER(TRIM(d.name))
		  AND dc.district_id IS NULL`); err != nil {
		return 0, err
	}
	// Populate officer_id by matching collector name to ais_officers.name (IAS only).
	if _, err := tx.Exec(ctx, `
		UPDATE district_collectors dc
		SET officer_id = ao.id
		FROM ais_officers ao
		WHERE LOWER(TRIM(dc.name)) = LOWER(TRIM(ao.name))
		  AND ao.service = 'IAS'
		  AND dc.officer_id IS NULL`); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(in), nil
}

// ---- Constitutional heads ----

func (s *DirectoryStore) ListHeads(ctx context.Context) ([]ConstitutionalHead, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, office, name, title, sort_order
		FROM constitutional_heads ORDER BY sort_order, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []ConstitutionalHead
	for rows.Next() {
		var h ConstitutionalHead
		if err := rows.Scan(&h.ID, &h.Office, &h.Name, &h.Title, &h.SortOrder); err != nil {
			return nil, err
		}
		items = append(items, h)
	}
	return items, rows.Err()
}

func (s *DirectoryStore) ReplaceHeads(ctx context.Context, in []HeadInput) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	for i, h := range in {
		if _, err := tx.Exec(ctx, `
			INSERT INTO constitutional_heads (office, name, title, sort_order)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (office) DO UPDATE SET name = EXCLUDED.name, title = EXCLUDED.title, sort_order = EXCLUDED.sort_order`,
			h.Office, h.Name, h.Title, i); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(in), nil
}

// ---- Heads of Departments ----

// SyncHODs matches each scraped organisation to a department and upserts its head.
// Returns the number matched and the organisation names with no matching department.
func (s *DirectoryStore) SyncHODs(ctx context.Context, in []HODInput) (int, []string, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, slug, name FROM departments`)
	if err != nil {
		return 0, nil, err
	}
	type dm struct {
		id     int
		slug   string
		tokens map[string]bool
	}
	var depts []dm
	for rows.Next() {
		var d dm
		var name string
		if err := rows.Scan(&d.id, &d.slug, &name); err != nil {
			rows.Close()
			return 0, nil, err
		}
		d.tokens = deptTokens(name)
		depts = append(depts, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback(ctx)

	// Full replace so previously-synced heads that no longer resolve are cleared.
	if _, err := tx.Exec(ctx, `DELETE FROM department_hods`); err != nil {
		return 0, nil, err
	}

	matched := 0
	var unmatched []string
	usedDept := map[int]bool{}
	for _, h := range in {
		idx := matchDepartment(h.Organisation, len(depts), func(i int) (string, map[string]bool) {
			return depts[i].slug, depts[i].tokens
		})
		if idx < 0 || usedDept[depts[idx].id] {
			if idx < 0 {
				unmatched = append(unmatched, h.Organisation)
			}
			continue
		}
		usedDept[depts[idx].id] = true
		if _, err := tx.Exec(ctx, `
			INSERT INTO department_hods (department_id, organisation, name, designation)
			VALUES ($1, $2, $3, $4)
			ON CONFLICT (department_id) DO UPDATE SET
				organisation = EXCLUDED.organisation, name = EXCLUDED.name,
				designation = EXCLUDED.designation, phone = NULL, updated_at = now()`,
			depts[idx].id, h.Organisation, h.Name, h.Designation); err != nil {
			return 0, nil, err
		}
		matched++
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, nil, err
	}
	return matched, unmatched, nil
}

// MatchingOrgIndices returns the indices of org names that match one of our
// departments (at most one org per department). Used to bound the HOD crawl to
// the ~34 relevant detail pages instead of all ~240.
func (s *DirectoryStore) MatchingOrgIndices(ctx context.Context, orgs []string) ([]int, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, slug, name FROM departments`)
	if err != nil {
		return nil, err
	}
	type dm struct {
		id     int
		slug   string
		tokens map[string]bool
	}
	var depts []dm
	for rows.Next() {
		var d dm
		var name string
		if err := rows.Scan(&d.id, &d.slug, &name); err != nil {
			rows.Close()
			return nil, err
		}
		d.tokens = deptTokens(name)
		depts = append(depts, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	get := func(i int) (string, map[string]bool) { return depts[i].slug, depts[i].tokens }
	usedDept := map[int]bool{}
	var indices []int
	for i, org := range orgs {
		idx := matchDepartment(org, len(depts), get)
		if idx < 0 || usedDept[depts[idx].id] {
			continue
		}
		usedDept[depts[idx].id] = true
		indices = append(indices, i)
	}
	return indices, nil
}

// DepartmentOrgNames returns each department's id, slug and name for caller-side matching.
func (s *DirectoryStore) DepartmentOrgNames(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `SELECT name, id FROM departments`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]int{}
	for rows.Next() {
		var name string
		var id int
		if err := rows.Scan(&name, &id); err != nil {
			return nil, err
		}
		out[name] = id
	}
	return out, rows.Err()
}
