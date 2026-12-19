package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/deptdata"
)

// OrgMember is the API shape for one node in a department's org tree.
type OrgMember struct {
	ID          int          `json:"id"`
	Name        string       `json:"name,omitempty"`
	Designation string       `json:"designation"`
	Level       string       `json:"level"`
	Email       string       `json:"email,omitempty"`
	Phone       string       `json:"phone,omitempty"`
	Office      string       `json:"office,omitempty"`
	Reports     []*OrgMember `json:"reports,omitempty"`
}

// DepartmentHead is the current Head of Department (from the tn.gov.in HOD directory).
type DepartmentHead struct {
	Name        string `json:"name"`
	Designation string `json:"designation,omitempty"`
	Phone       string `json:"phone,omitempty"`
}

// Department is the API shape for a department plus its org roots.
type Department struct {
	ID           string          `json:"id"` // slug
	Name         string          `json:"name"`
	NameLocal    string          `json:"nameLocal,omitempty"` // official Tamil name
	ShortName    string          `json:"shortName,omitempty"`
	Category     string          `json:"category"`
	Description  string          `json:"description,omitempty"`
	Headquarters string          `json:"headquarters,omitempty"`
	Website      string          `json:"website,omitempty"`
	SourceURL    string          `json:"sourceUrl,omitempty"`
	Head         *DepartmentHead `json:"head,omitempty"`
	Org          []*OrgMember    `json:"org,omitempty"`
}

// ErrOrgMemberCycle is returned by ReparentOrgMember when the requested move
// would make a post its own ancestor (moving it under itself or under one of
// its own sub-posts).
var ErrOrgMemberCycle = errors.New("a post cannot be moved under itself or one of its own sub-posts")

// ErrOrgMemberCrossDepartment is returned when a write would attach a post to
// a parent (or, on create, would insert under a parent) belonging to a
// different department than the post's own department_id column — that
// column is independent of parent_id, so a cross-department parent would
// silently desync the two.
var ErrOrgMemberCrossDepartment = errors.New("a post can only be attached to a parent within its own department")

type DepartmentStore struct {
	pool *pgxpool.Pool
}

func NewDepartmentStore(pool *pgxpool.Pool) *DepartmentStore {
	return &DepartmentStore{pool: pool}
}

// EnsureSchema creates the departments tables if they do not exist. Needed because
// db/init SQL only runs on a fresh volume; existing databases bootstrap here.
func (s *DepartmentStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS departments (
			id SERIAL PRIMARY KEY,
			slug TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL,
			short_name TEXT,
			category TEXT NOT NULL,
			description TEXT,
			headquarters TEXT,
			website TEXT,
			source_url TEXT,
			display_order INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		ALTER TABLE departments ADD COLUMN IF NOT EXISTS name_local TEXT NOT NULL DEFAULT '';
		CREATE TABLE IF NOT EXISTS org_members (
			id SERIAL PRIMARY KEY,
			department_id INTEGER NOT NULL REFERENCES departments (id) ON DELETE CASCADE,
			parent_id INTEGER REFERENCES org_members (id) ON DELETE CASCADE,
			name TEXT,
			designation TEXT NOT NULL,
			level TEXT NOT NULL,
			email TEXT,
			phone TEXT,
			office TEXT,
			position INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_org_members_department ON org_members (department_id);
		CREATE INDEX IF NOT EXISTS idx_org_members_parent ON org_members (parent_id);`)
	return err
}

func (s *DepartmentStore) IsSeeded(ctx context.Context) (bool, error) {
	var count int
	err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM departments`).Scan(&count)
	return count > 0, err
}

func (s *DepartmentStore) ClearAll(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `TRUNCATE org_members, departments RESTART IDENTITY CASCADE`)
	return err
}

// Seed inserts the full dataset in a single transaction.
func (s *DepartmentStore) Seed(ctx context.Context, depts []deptdata.Department) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for i, dept := range depts {
		var deptID int
		err := tx.QueryRow(ctx, `
			INSERT INTO departments (slug, name, short_name, category, description, headquarters, website, source_url, display_order, name_local)
			VALUES ($1, $2, NULLIF($3,''), $4, NULLIF($5,''), NULLIF($6,''), NULLIF($7,''), NULLIF($8,''), $9, $10)
			RETURNING id`,
			dept.Slug, dept.Name, dept.ShortName, dept.Category, dept.Description,
			dept.Headquarters, dept.Website, dept.SourceURL, i, dept.NameLocal).Scan(&deptID)
		if err != nil {
			return err
		}
		for pos, root := range dept.Org {
			if err := insertMember(ctx, tx, deptID, nil, pos, root); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

func insertMember(ctx context.Context, tx pgx.Tx, deptID int, parentID *int, position int, m deptdata.Member) error {
	var id int
	err := tx.QueryRow(ctx, `
		INSERT INTO org_members (department_id, parent_id, name, designation, level, office, position)
		VALUES ($1, $2, NULLIF($3,''), $4, $5, NULLIF($6,''), $7)
		RETURNING id`,
		deptID, parentID, m.Name, m.Designation, m.Level, m.Office, position).Scan(&id)
	if err != nil {
		return err
	}
	for pos, child := range m.Reports {
		if err := insertMember(ctx, tx, deptID, &id, pos, child); err != nil {
			return err
		}
	}
	return nil
}

// EnsureDepartments inserts any departments from the seed set not already present
// (by slug), so departments added after the DB was first seeded still appear.
// Existing rows and their org trees are left untouched. Returns the number added.
func (s *DepartmentStore) EnsureDepartments(ctx context.Context, depts []deptdata.Department) (int, error) {
	added := 0
	for i, d := range depts {
		var exists bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM departments WHERE slug = $1)`, d.Slug).Scan(&exists); err != nil {
			return added, err
		}
		if exists {
			continue
		}
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO departments (slug, name, short_name, category, description, headquarters, website, source_url, display_order, name_local)
			VALUES ($1, $2, NULLIF($3,''), $4, NULLIF($5,''), NULLIF($6,''), NULLIF($7,''), NULLIF($8,''), $9, $10)`,
			d.Slug, d.Name, d.ShortName, d.Category, d.Description, d.Headquarters, d.Website, d.SourceURL, i, d.NameLocal); err != nil {
			return added, err
		}
		added++
	}
	return added, nil
}

// EnsureDepartmentNames writes the seed's official Tamil names onto rows that
// already exist, on every boot. A department with no official Tamil name is left
// as it is. Returns the number of rows changed.
func (s *DepartmentStore) EnsureDepartmentNames(ctx context.Context, depts []deptdata.Department) (int, error) {
	var slugs, names []string
	for _, d := range depts {
		if d.NameLocal != "" {
			slugs, names = append(slugs, d.Slug), append(names, d.NameLocal)
		}
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE departments d SET name_local = seed.name_local
		FROM unnest($1::text[], $2::text[]) AS seed(slug, name_local)
		WHERE d.slug = seed.slug AND d.name_local <> seed.name_local`, slugs, names)
	if err != nil {
		return 0, err
	}
	return int(tag.RowsAffected()), nil
}

// EnsureDepartmentOrg seeds the org tree (Minister + officer posts) for any
// department that currently has zero org_members — e.g. departments added to an
// already-seeded database by EnsureDepartments, which inserts the row but not the
// hierarchy. Departments that already have members are left untouched, so synced
// officer names are never clobbered. Returns the number of org trees backfilled.
func (s *DepartmentStore) EnsureDepartmentOrg(ctx context.Context, depts []deptdata.Department) (int, error) {
	filled := 0
	for _, d := range depts {
		if len(d.Org) == 0 {
			continue
		}
		var deptID int
		err := s.pool.QueryRow(ctx, `SELECT id FROM departments WHERE slug = $1`, d.Slug).Scan(&deptID)
		if errors.Is(err, pgx.ErrNoRows) {
			continue
		}
		if err != nil {
			return filled, err
		}
		var count int
		if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FROM org_members WHERE department_id = $1`, deptID).Scan(&count); err != nil {
			return filled, err
		}
		if count > 0 {
			continue
		}
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return filled, err
		}
		for pos, root := range d.Org {
			if err := insertMember(ctx, tx, deptID, nil, pos, root); err != nil {
				_ = tx.Rollback(ctx)
				return filled, err
			}
		}
		if err := tx.Commit(ctx); err != nil {
			return filled, err
		}
		filled++
	}
	return filled, nil
}

// DedupeOrgTrees heals databases that accumulated a duplicate org tree per
// department. A historical double-seed left two parallel root Ministers for the
// same post (same department, designation, level, parent NULL) — the duplicate
// set is typically vacant while the officer_assignments and published incumbent
// names sit on the original tree. (EnsureDepartmentOrg is now guarded, so this
// cannot recur on a clean DB; this reconcile repairs DBs that already drifted.)
//
// For each duplicate root group it keeps the tree carrying the most officer
// assignments, then the most published incumbents, then the lowest id; re-points
// any assignments on the removed subtree onto the matching (designation, level)
// post in the kept tree; then deletes the duplicate root, whose subtree goes with
// it (ON DELETE CASCADE) along with its now-dangling officer_assignments (that
// table has no FK to org_members). Idempotent — a no-op once deduped, safe every
// boot. Returns the number of org_members removed.
func (s *DepartmentStore) DedupeOrgTrees(ctx context.Context) (int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT array_agg(id ORDER BY id) AS ids
		FROM org_members
		WHERE parent_id IS NULL
		GROUP BY department_id, designation, level
		HAVING COUNT(*) > 1`)
	if err != nil {
		return 0, err
	}
	var groups [][]int
	for rows.Next() {
		var ids []int
		if err := rows.Scan(&ids); err != nil {
			rows.Close()
			return 0, err
		}
		groups = append(groups, ids)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}

	removed := 0
	for _, ids := range groups {
		keeper, err := s.pickOrgKeeper(ctx, ids)
		if err != nil {
			return removed, err
		}
		for _, dup := range ids {
			if dup == keeper {
				continue
			}
			n, err := s.removeDuplicateOrgRoot(ctx, dup, keeper)
			if err != nil {
				return removed, err
			}
			removed += n
		}
	}
	return removed, nil
}

// pickOrgKeeper chooses which duplicate root to keep: most officer assignments in
// its subtree, then most published incumbents, then lowest id (the original seed).
func (s *DepartmentStore) pickOrgKeeper(ctx context.Context, ids []int) (int, error) {
	best, bestAsg, bestNamed := ids[0], -1, -1
	for _, id := range ids {
		var asg, named int
		if err := s.pool.QueryRow(ctx, `
			WITH RECURSIVE sub AS (
				SELECT id FROM org_members WHERE id = $1
				UNION ALL
				SELECT om.id FROM org_members om JOIN sub ON om.parent_id = sub.id)
			SELECT
				(SELECT COUNT(*) FROM officer_assignments oa WHERE oa.target_type='org_member' AND oa.target_id IN (SELECT id FROM sub)),
				(SELECT COUNT(*) FROM org_members m WHERE m.id IN (SELECT id FROM sub) AND COALESCE(m.name,'') <> '')`,
			id).Scan(&asg, &named); err != nil {
			return 0, err
		}
		// ids is ascending, so a strict '>' keeps the lowest id on ties.
		if asg > bestAsg || (asg == bestAsg && named > bestNamed) {
			best, bestAsg, bestNamed = id, asg, named
		}
	}
	return best, nil
}

// removeDuplicateOrgRoot re-points assignments from the duplicate root's subtree
// onto the matching (designation, level) post in the keeper's subtree, then
// deletes the duplicate root subtree. Returns org_members removed.
func (s *DepartmentStore) removeDuplicateOrgRoot(ctx context.Context, dupRoot, keeperRoot int) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	// Move assignments to the matching keeper post, but only where the keeper
	// post has no assignment yet (officer_assignments is UNIQUE on target).
	if _, err := tx.Exec(ctx, `
		WITH RECURSIVE dupsub AS (
			SELECT id, designation, level FROM org_members WHERE id = $1
			UNION ALL SELECT om.id, om.designation, om.level FROM org_members om JOIN dupsub ON om.parent_id = dupsub.id),
		keepsub AS (
			SELECT id, designation, level FROM org_members WHERE id = $2
			UNION ALL SELECT om.id, om.designation, om.level FROM org_members om JOIN keepsub ON om.parent_id = keepsub.id)
		UPDATE officer_assignments oa SET target_id = k.id
		FROM dupsub d JOIN keepsub k ON k.designation = d.designation AND k.level = d.level
		WHERE oa.target_type = 'org_member' AND oa.target_id = d.id
		  AND NOT EXISTS (SELECT 1 FROM officer_assignments x WHERE x.target_type='org_member' AND x.target_id = k.id)`,
		dupRoot, keeperRoot); err != nil {
		return 0, err
	}
	// Drop any assignments still pointing at the doomed subtree (keeper already
	// had one) — officer_assignments has no FK to org_members, so clean explicitly.
	if _, err := tx.Exec(ctx, `
		WITH RECURSIVE dupsub AS (
			SELECT id FROM org_members WHERE id = $1
			UNION ALL SELECT om.id FROM org_members om JOIN dupsub ON om.parent_id = dupsub.id)
		DELETE FROM officer_assignments WHERE target_type='org_member' AND target_id IN (SELECT id FROM dupsub)`,
		dupRoot); err != nil {
		return 0, err
	}
	var n int
	if err := tx.QueryRow(ctx, `
		WITH RECURSIVE dupsub AS (
			SELECT id FROM org_members WHERE id = $1
			UNION ALL SELECT om.id FROM org_members om JOIN dupsub ON om.parent_id = dupsub.id)
		SELECT COUNT(*) FROM dupsub`, dupRoot).Scan(&n); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM org_members WHERE id = $1`, dupRoot); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}

// ListDepartments returns all departments with their org trees assembled.
// ListCatalog returns department metadata only (no org tree / no personnel), safe
// for public/unauthenticated consumption — names, categories and HQ are public info.
func (s *DepartmentStore) ListCatalog(ctx context.Context) ([]*Department, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT slug, name, name_local, COALESCE(short_name,''), category, COALESCE(description,''),
			COALESCE(headquarters,''), COALESCE(website,''), COALESCE(source_url,'')
		FROM departments
		ORDER BY display_order, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	departments := make([]*Department, 0)
	for rows.Next() {
		var d Department
		if err := rows.Scan(&d.ID, &d.Name, &d.NameLocal, &d.ShortName, &d.Category, &d.Description,
			&d.Headquarters, &d.Website, &d.SourceURL); err != nil {
			return nil, err
		}
		dept := d
		departments = append(departments, &dept)
	}
	return departments, rows.Err()
}

// GetCatalog returns one department's public metadata by slug (no org tree).
func (s *DepartmentStore) GetCatalog(ctx context.Context, slug string) (*Department, error) {
	var d Department
	err := s.pool.QueryRow(ctx, `
		SELECT slug, name, name_local, COALESCE(short_name,''), category, COALESCE(description,''),
			COALESCE(headquarters,''), COALESCE(website,''), COALESCE(source_url,'')
		FROM departments WHERE slug = $1`, slug).Scan(
		&d.ID, &d.Name, &d.NameLocal, &d.ShortName, &d.Category, &d.Description,
		&d.Headquarters, &d.Website, &d.SourceURL)
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *DepartmentStore) ListDepartments(ctx context.Context) ([]*Department, error) {
	deptRows, err := s.pool.Query(ctx, `
		SELECT id, slug, name, name_local, COALESCE(short_name,''), category, COALESCE(description,''),
			COALESCE(headquarters,''), COALESCE(website,''), COALESCE(source_url,'')
		FROM departments
		ORDER BY display_order, name`)
	if err != nil {
		return nil, err
	}
	defer deptRows.Close()

	departments := make([]*Department, 0)
	idToDept := map[int]*Department{}
	for deptRows.Next() {
		var dbID int
		var d Department
		if err := deptRows.Scan(&dbID, &d.ID, &d.Name, &d.NameLocal, &d.ShortName, &d.Category,
			&d.Description, &d.Headquarters, &d.Website, &d.SourceURL); err != nil {
			return nil, err
		}
		dept := d
		departments = append(departments, &dept)
		idToDept[dbID] = &dept
	}
	if err := deptRows.Err(); err != nil {
		return nil, err
	}

	memberRows, err := s.pool.Query(ctx, `
		SELECT id, department_id, parent_id, COALESCE(name,''), designation, level,
			COALESCE(email,''), COALESCE(phone,''), COALESCE(office,'')
		FROM org_members
		ORDER BY department_id, position, id`)
	if err != nil {
		return nil, err
	}
	defer memberRows.Close()

	type memberRow struct {
		deptID   int
		parentID *int
		member   *OrgMember
	}
	byID := map[int]*OrgMember{}
	var ordered []memberRow
	for memberRows.Next() {
		var id, deptID int
		var parentID *int
		var m OrgMember
		if err := memberRows.Scan(&id, &deptID, &parentID, &m.Name, &m.Designation,
			&m.Level, &m.Email, &m.Phone, &m.Office); err != nil {
			return nil, err
		}
		m.ID = id
		byID[id] = &m
		ordered = append(ordered, memberRow{deptID: deptID, parentID: parentID, member: &m})
	}
	if err := memberRows.Err(); err != nil {
		return nil, err
	}

	// Wire children to parents / roots to departments (rows are pre-ordered by position).
	for _, row := range ordered {
		if row.parentID == nil {
			if dept := idToDept[row.deptID]; dept != nil {
				dept.Org = append(dept.Org, row.member)
			}
			continue
		}
		if parent := byID[*row.parentID]; parent != nil {
			parent.Reports = append(parent.Reports, row.member)
		}
	}

	// Attach Heads of Department (best-effort; the table may be empty before a sync).
	headRows, err := s.pool.Query(ctx, `
		SELECT department_id, name, COALESCE(designation,''), COALESCE(phone,'') FROM department_hods`)
	if err == nil {
		defer headRows.Close()
		for headRows.Next() {
			var deptID int
			var h DepartmentHead
			if err := headRows.Scan(&deptID, &h.Name, &h.Designation, &h.Phone); err != nil {
				break
			}
			if dept := idToDept[deptID]; dept != nil {
				head := h
				dept.Head = &head
			}
		}
	}

	return departments, nil
}

// ── Org-structure editing (add / edit / delete / reparent one post) ─────────
//
// Greenfield CRUD over org_members, layered onto the same table Seed/
// EnsureDepartmentOrg populate. Authorization (admin, department-lead, or
// hr-management) is enforced by the handler (docs/nrd-hrm-departmental-
// portals.md §6.2); these methods assume the caller has already been cleared.

// AddOrgMember inserts a new post into a department's org tree and returns
// the created node. parentID nil creates an additional top-level root for the
// department (most posts should instead specify a parent within the same
// department). Returns ErrNotFound if deptSlug or the parent post does not
// exist, and ErrOrgMemberCrossDepartment if the parent belongs to a different
// department than deptSlug.
// Phone and email are accepted for API compatibility but never stored:
// official contact details are fetched live from the government source.
func (s *DepartmentStore) AddOrgMember(ctx context.Context, deptSlug string, parentID *int, designation, level, name, _, _, office string, position int) (OrgMember, error) {
	var deptID int
	if err := s.pool.QueryRow(ctx, `SELECT id FROM departments WHERE slug = $1`, deptSlug).Scan(&deptID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return OrgMember{}, ErrNotFound
		}
		return OrgMember{}, err
	}
	if parentID != nil {
		var parentDeptID int
		if err := s.pool.QueryRow(ctx, `SELECT department_id FROM org_members WHERE id = $1`, *parentID).Scan(&parentDeptID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return OrgMember{}, ErrNotFound
			}
			return OrgMember{}, err
		}
		if parentDeptID != deptID {
			return OrgMember{}, ErrOrgMemberCrossDepartment
		}
	}
	var m OrgMember
	err := s.pool.QueryRow(ctx, `
		INSERT INTO org_members (department_id, parent_id, name, designation, level, office, position)
		VALUES ($1, $2, NULLIF($3,''), $4, $5, NULLIF($6,''), $7)
		RETURNING id, COALESCE(name,''), designation, level, COALESCE(email,''), COALESCE(phone,''), COALESCE(office,'')`,
		deptID, parentID, name, designation, level, office, position).
		Scan(&m.ID, &m.Name, &m.Designation, &m.Level, &m.Email, &m.Phone, &m.Office)
	if err != nil {
		return OrgMember{}, err
	}
	return m, nil
}

// UpdateOrgMember edits a post's fields in place (its parent is untouched —
// use ReparentOrgMember to move it). Returns ok=false when the post does not exist.
// Phone and email are accepted for API compatibility but never stored (see AddOrgMember).
func (s *DepartmentStore) UpdateOrgMember(ctx context.Context, id int, designation, level, name, _, _, office string, position int) (OrgMember, bool, error) {
	var m OrgMember
	err := s.pool.QueryRow(ctx, `
		UPDATE org_members
		SET designation = $2, level = $3, name = NULLIF($4,''), email = NULL, phone = NULL, office = NULLIF($5,''), position = $6
		WHERE id = $1
		RETURNING id, COALESCE(name,''), designation, level, COALESCE(email,''), COALESCE(phone,''), COALESCE(office,'')`,
		id, designation, level, name, office, position).
		Scan(&m.ID, &m.Name, &m.Designation, &m.Level, &m.Email, &m.Phone, &m.Office)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return OrgMember{}, false, nil
		}
		return OrgMember{}, false, err
	}
	return m, true, nil
}

// DeleteOrgMember removes a post AND its whole subtree — org_members.parent_id
// is ON DELETE CASCADE, so every descendant post is removed too. The caller-
// facing UI MUST warn about this before confirming. Any officer↔post mappings
// (officer_assignments, keyed by a bare target_id — no FK, since the table is
// polymorphic across org_member/district_collector/division_officer targets)
// pointing at the deleted post or any of its descendants are cleaned up in the
// same transaction so they don't dangle. Returns the number of posts removed
// (0 means the id did not exist).
func (s *DepartmentStore) DeleteOrgMember(ctx context.Context, id int) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	rows, err := tx.Query(ctx, `
		WITH RECURSIVE subtree AS (
			SELECT id FROM org_members WHERE id = $1
			UNION ALL
			SELECT m.id FROM org_members m JOIN subtree s ON m.parent_id = s.id
		)
		SELECT id FROM subtree`, id)
	if err != nil {
		return 0, err
	}
	var ids []int
	for rows.Next() {
		var mid int
		if err := rows.Scan(&mid); err != nil {
			rows.Close()
			return 0, err
		}
		ids = append(ids, mid)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, err
	}
	if len(ids) == 0 {
		return 0, nil
	}
	if _, err := tx.Exec(ctx, `DELETE FROM officer_assignments WHERE target_type = 'org_member' AND target_id = ANY($1)`, ids); err != nil {
		return 0, err
	}
	if _, err := tx.Exec(ctx, `DELETE FROM org_members WHERE id = $1`, id); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(ids), nil
}

// ReparentOrgMember moves a post (and its whole subtree, carried along by
// parent_id references) under a new parent post, or to the top level of its
// own department when newParentID is nil. Guards against creating a cycle (a
// node cannot become its own ancestor) and against moving into a different
// department (see ErrOrgMemberCrossDepartment). Returns ok=false when id does
// not exist.
func (s *DepartmentStore) ReparentOrgMember(ctx context.Context, id int, newParentID *int) (bool, error) {
	var deptID int
	if err := s.pool.QueryRow(ctx, `SELECT department_id FROM org_members WHERE id = $1`, id).Scan(&deptID); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return false, nil
		}
		return false, err
	}
	if newParentID != nil {
		if *newParentID == id {
			return false, ErrOrgMemberCycle
		}
		var parentDeptID int
		if err := s.pool.QueryRow(ctx, `SELECT department_id FROM org_members WHERE id = $1`, *newParentID).Scan(&parentDeptID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return false, ErrNotFound
			}
			return false, err
		}
		if parentDeptID != deptID {
			return false, ErrOrgMemberCrossDepartment
		}
		var inSubtree bool
		if err := s.pool.QueryRow(ctx, `
			WITH RECURSIVE subtree AS (
				SELECT id FROM org_members WHERE id = $1
				UNION ALL
				SELECT m.id FROM org_members m JOIN subtree s ON m.parent_id = s.id
			)
			SELECT EXISTS(SELECT 1 FROM subtree WHERE id = $2)`, id, *newParentID).Scan(&inSubtree); err != nil {
			return false, err
		}
		if inSubtree {
			return false, ErrOrgMemberCycle
		}
	}
	tag, err := s.pool.Exec(ctx, `UPDATE org_members SET parent_id = $2 WHERE id = $1`, id, newParentID)
	if err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}

// OrgMemberDepartmentSlug resolves which department a post belongs to, for
// per-post authorization (docs/nrd-hrm-departmental-portals.md §6.2). Returns
// ErrNotFound when the post does not exist.
func (s *DepartmentStore) OrgMemberDepartmentSlug(ctx context.Context, id int) (string, error) {
	var slug string
	err := s.pool.QueryRow(ctx, `
		SELECT d.slug FROM org_members m JOIN departments d ON d.id = m.department_id WHERE m.id = $1`, id).Scan(&slug)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return "", ErrNotFound
		}
		return "", err
	}
	return slug, nil
}
