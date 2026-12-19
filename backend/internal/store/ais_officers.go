package store

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/hrmdata"
)

// AISOfficer is one All India Services (IAS / IPS / IFS) officer of the
// Tamil Nadu cadre. This is a manually-maintained master list: it seeds with a
// curated set of serving senior officers and is edited through the UI. Stable
// IDs let the officer be mapped onto department org-tree posts and revenue
// jurisdiction posts (collectors / RDOs).
type AISOfficer struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	NameLocal      string `json:"nameLocal,omitempty"`
	Service        string `json:"service"` // IAS | IPS | IFS
	BatchYear      int    `json:"batchYear,omitempty"`
	Cadre          string `json:"cadre"`
	Designation    string `json:"designation"`
	CurrentPosting string `json:"currentPosting"`
	Level          string `json:"level,omitempty"`
	HomeState      string `json:"homeState,omitempty"`
	Phone          string `json:"phone,omitempty"`
	Email          string `json:"email,omitempty"`
	PhotoURL       string `json:"photoUrl,omitempty"`
	Status         string `json:"status"`
	SortOrder      int    `json:"sortOrder"`
	// DepartmentSlug is the officer's resolved OWNING department — derived
	// from CurrentPosting (see hrmsync.ResolveDepartmentSlug) at seed/sync
	// time, "" when the posting could not be resolved to one of the 43
	// secretariat departments (PSU/GoI/deputation postings, etc.). This is
	// the source of truth DerivedAISCounts / ConsolidatedWorkforce reads
	// (department_cadre_strength.go) — a real, structured field, not a
	// free-text guess.
	DepartmentSlug      string    `json:"departmentSlug,omitempty"`
	PostingSourceURL    string    `json:"postingSourceUrl,omitempty"`
	PostingCheckedOn    string    `json:"postingCheckedOn,omitempty"`
	PostingAsOf         string    `json:"postingAsOf,omitempty"`
	PostingReviewStatus string    `json:"postingReviewStatus,omitempty"`
	PostingNote         string    `json:"postingNote,omitempty"`
	CreatedAt           time.Time `json:"createdAt"`
	UpdatedAt           time.Time `json:"updatedAt"`
}

// AISOfficerInput is the create / update payload from the UI.
type AISOfficerInput struct {
	Name           string `json:"name"`
	NameLocal      string `json:"nameLocal"`
	Service        string `json:"service"`
	BatchYear      int    `json:"batchYear"`
	Cadre          string `json:"cadre"`
	Designation    string `json:"designation"`
	CurrentPosting string `json:"currentPosting"`
	Level          string `json:"level"`
	HomeState      string `json:"homeState"`
	Phone          string `json:"phone"`
	Email          string `json:"email"`
	PhotoURL       string `json:"photoUrl"`
	Status         string `json:"status"`
	SortOrder      int    `json:"sortOrder"`
}

type AISOfficerStore struct {
	pool *pgxpool.Pool
}

func NewAISOfficerStore(pool *pgxpool.Pool) *AISOfficerStore {
	return &AISOfficerStore{pool: pool}
}

// EnsureSchema creates the ais_officers table if absent (existing DB volumes
// bootstrap here rather than from db/init, which only runs on a fresh volume).
func (s *AISOfficerStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS ais_officers (
			id              SERIAL PRIMARY KEY,
			name            TEXT        NOT NULL,
			name_local      TEXT,
			service         TEXT        NOT NULL,
			batch_year      INTEGER,
			cadre           TEXT        NOT NULL DEFAULT 'Tamil Nadu',
			designation     TEXT        NOT NULL DEFAULT '',
			current_posting TEXT        NOT NULL DEFAULT '',
			level           TEXT        NOT NULL DEFAULT '',
			home_state      TEXT,
			phone           TEXT,
			email           TEXT,
			photo_url       TEXT,
			status          TEXT        NOT NULL DEFAULT 'Active',
			sort_order      INTEGER     NOT NULL DEFAULT 0,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			CONSTRAINT uq_ais_officer UNIQUE (name, service)
		);
		CREATE INDEX IF NOT EXISTS idx_ais_officers_service ON ais_officers (service);
		CREATE INDEX IF NOT EXISTS idx_ais_officers_sort    ON ais_officers (sort_order, id);

		-- Resolved owning department (current_posting → department_slug), added
		-- for real AIS-count derivation (docs/nrd-hrm-departmental-portals.md
		-- §3.2). Existing DB volumes bootstrap the column here rather than from
		-- db/init, which only runs on a fresh volume.
		ALTER TABLE ais_officers ADD COLUMN IF NOT EXISTS department_slug TEXT NOT NULL DEFAULT '';
		ALTER TABLE ais_officers ADD COLUMN IF NOT EXISTS posting_source_url TEXT NOT NULL DEFAULT '';
		ALTER TABLE ais_officers ADD COLUMN IF NOT EXISTS posting_checked_on TEXT NOT NULL DEFAULT '';
		ALTER TABLE ais_officers ADD COLUMN IF NOT EXISTS posting_as_of TEXT NOT NULL DEFAULT '';
		ALTER TABLE ais_officers ADD COLUMN IF NOT EXISTS posting_review_status TEXT NOT NULL DEFAULT '';
		ALTER TABLE ais_officers ADD COLUMN IF NOT EXISTS posting_note TEXT NOT NULL DEFAULT '';
		CREATE INDEX IF NOT EXISTS idx_ais_officers_department ON ais_officers (department_slug);

		-- Maps an officer onto a post elsewhere in the app, keyed by the post's
		-- stable entity id: org_members.id (departments), districts.id (collector),
		-- revenue_divisions.id (sub-collector / RDO). Deleting an officer clears it.
		CREATE TABLE IF NOT EXISTS officer_assignments (
			id          SERIAL PRIMARY KEY,
			officer_id  INTEGER NOT NULL REFERENCES ais_officers (id) ON DELETE CASCADE,
			target_type TEXT    NOT NULL,
			target_id   INTEGER NOT NULL,
			created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
			CONSTRAINT uq_officer_assignment UNIQUE (target_type, target_id)
		);
		CREATE INDEX IF NOT EXISTS idx_officer_assignments_officer ON officer_assignments (officer_id);`)
	return err
}

// Assignment links an officer to a post elsewhere in the app, with the officer's
// display fields joined in for the read path.
type Assignment struct {
	TargetType         string `json:"targetType"`
	TargetID           int    `json:"targetId"`
	OfficerID          int    `json:"officerId"`
	OfficerName        string `json:"officerName"`
	OfficerService     string `json:"officerService"`
	OfficerDesignation string `json:"officerDesignation,omitempty"`
}

// ListAssignments returns every post→officer mapping with officer display fields.
func (s *AISOfficerStore) ListAssignments(ctx context.Context) ([]Assignment, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT oa.target_type, oa.target_id, oa.officer_id, o.name, o.service, o.designation
		FROM officer_assignments oa
		JOIN ais_officers o ON o.id = oa.officer_id
		ORDER BY oa.target_type, oa.target_id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Assignment
	for rows.Next() {
		var a Assignment
		if err := rows.Scan(&a.TargetType, &a.TargetID, &a.OfficerID, &a.OfficerName, &a.OfficerService, &a.OfficerDesignation); err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

// SetAssignment upserts the officer mapped to a post and returns the joined row.
func (s *AISOfficerStore) SetAssignment(ctx context.Context, targetType string, targetID, officerID int) (*Assignment, error) {
	a := Assignment{TargetType: targetType, TargetID: targetID, OfficerID: officerID}
	err := s.pool.QueryRow(ctx, `
		WITH upsert AS (
			INSERT INTO officer_assignments (officer_id, target_type, target_id)
			VALUES ($1, $2, $3)
			ON CONFLICT (target_type, target_id)
			DO UPDATE SET officer_id = EXCLUDED.officer_id, updated_at = now()
			RETURNING officer_id
		)
		SELECT o.name, o.service, o.designation
		FROM upsert u JOIN ais_officers o ON o.id = u.officer_id`,
		officerID, targetType, targetID).Scan(&a.OfficerName, &a.OfficerService, &a.OfficerDesignation)
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ClearAssignment removes any officer mapped to a post.
func (s *AISOfficerStore) ClearAssignment(ctx context.Context, targetType string, targetID int) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM officer_assignments WHERE target_type = $1 AND target_id = $2`, targetType, targetID)
	return err
}

// ---- Reconciliation: dept/revenue post-holders → AIS roster ----

var (
	aisHonorificRe  = regexp.MustCompile(`(?i)^\s*(?:dr|thiru|thirumathi|tmt|selvi|kumari|mr|mrs|ms|er|prof|sri|smt)\.?\s+`)
	aisCadreTailRe  = regexp.MustCompile(`(?i)[\s,]+(?:I\.?\s?A\.?\s?S|I\.?\s?P\.?\s?S|I\.?\s?F\.?\s?S)\b.*$`)
	aisDegreeTailRe = regexp.MustCompile(`(?i)[\s,]+(?:B\.?\s?E|B\.?\s?A|B\.?\s?Sc|B\.?\s?Com|M\.?\s?A|M\.?\s?B\.?\s?A|M\.?\s?Sc|M\.?\s?Com|Ph\.?\s?D|B\.?\s?Tech|M\.?\s?Tech|LL\.?\s?B|LL\.?\s?M)\b.*$`)
	aisIASRe        = regexp.MustCompile(`(?i)\bI\.?\s?A\.?\s?S\b`)
	aisIPSRe        = regexp.MustCompile(`(?i)\bI\.?\s?P\.?\s?S\b`)
	aisIFSRe        = regexp.MustCompile(`(?i)\bI\.?\s?F\.?\s?S\b`)
)

// detectService reads the IAS/IPS/IFS cadre tag embedded in a scraped name.
func detectService(raw string) string {
	switch {
	case aisIASRe.MatchString(raw):
		return "IAS"
	case aisIPSRe.MatchString(raw):
		return "IPS"
	case aisIFSRe.MatchString(raw):
		return "IFS"
	}
	return ""
}

// cleanPostName strips honorifics, the cadre tail and trailing degree lists from a
// scraped officer name (e.g. "Dr K.S Palanisamy IAS.," -> "K.S Palanisamy").
func cleanPostName(raw string) string {
	name := strings.TrimSpace(raw)
	for {
		stripped := aisHonorificRe.ReplaceAllString(name, "")
		if stripped == name {
			break
		}
		name = stripped
	}
	name = aisCadreTailRe.ReplaceAllString(name, "")
	name = aisDegreeTailRe.ReplaceAllString(name, "")
	name = strings.Trim(name, " ,.")
	if len(name) < 2 {
		return ""
	}
	hasLetter := false
	for _, r := range name {
		if (r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z') {
			hasLetter = true
			break
		}
	}
	low := strings.ToLower(name)
	if !hasLetter || low == "nil" || low == "vacant" || low == "-" {
		return ""
	}
	return name
}

// ReconcileResult summarises a reconcile pass.
type ReconcileResult struct {
	Scanned       int `json:"scanned"`
	OfficersAdded int `json:"officersAdded"`
	Linked        int `json:"linked"`
	// Collisions is the number of distinct source officers that resolved to the same
	// (name, service) AIS row — an indicator that the portal has duplicate records or
	// that two officers share a name. Populated by ReconcilePoliceOfficers only.
	Collisions int `json:"collisions,omitempty"`
}

// ReconcileFromPosts ensures every IAS/IPS/IFS officer currently shown on the
// Departments and Revenue Jurisdiction pages exists in the AIS roster and is
// linked to its post. Ministers and untagged (non-AIS) staff are skipped.
//
// tn.gov.in / department-site data is treated as authoritative and current, so a
// post is (re)linked to its freshly-scraped office-holder even if a different
// officer was mapped before, and the officer's designation / current posting are
// refreshed from the scrape. Manual mappings only survive on posts the scrape
// does not cover (no published incumbent).
func (s *AISOfficerStore) ReconcileFromPosts(ctx context.Context) (ReconcileResult, error) {
	var res ReconcileResult
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return res, err
	}
	defer tx.Rollback(ctx)

	// Upsert an officer by (name, service). tn.gov.in is authoritative, so the
	// scraped designation/current posting refresh the record whenever the scrape
	// supplies a (non-empty) value; other fields (batch, level, contact) are left
	// intact. departmentSlug is set only by the org-tree post call site below
	// (an exact org_members.department_id → departments.slug relation, stronger
	// than the free-text-resolved slug hrmsync/SeedOfficers uses) — collectors
	// and division officers pass "" so an existing, real department_slug
	// (e.g. from the hrmdata seed or a prior org-tree link) is never clobbered
	// by a post type that has no single owning secretariat department.
	upsert := func(name, service, designation, posting, departmentSlug string) (int, error) {
		var id int
		var inserted bool
		err := tx.QueryRow(ctx, `
			INSERT INTO ais_officers (name, service, designation, current_posting, department_slug, status, sort_order)
			VALUES ($1, $2, $3, $4, $5, 'Active', 900)
			ON CONFLICT (name, service) DO UPDATE SET
				designation = CASE WHEN EXCLUDED.designation <> '' THEN EXCLUDED.designation ELSE ais_officers.designation END,
				current_posting = CASE WHEN EXCLUDED.current_posting <> '' THEN EXCLUDED.current_posting ELSE ais_officers.current_posting END,
				department_slug = CASE WHEN EXCLUDED.department_slug <> '' THEN EXCLUDED.department_slug ELSE ais_officers.department_slug END,
				posting_source_url = '', posting_checked_on = '', posting_as_of = '', posting_review_status = '', posting_note = '',
				updated_at = now()
			RETURNING id, (xmax::text = '0')`,
			name, service, designation, posting, departmentSlug).Scan(&id, &inserted)
		if err != nil {
			return 0, err
		}
		if inserted {
			res.OfficersAdded++
		}
		return id, nil
	}

	// Link a post to its current officer. tn.gov.in is authoritative, so an
	// existing mapping is overwritten to match the freshly-scraped post-holder;
	// the WHERE guard keeps the operation a no-op (and Linked count clean) when
	// the post already points at the same officer.
	link := func(officerID int, targetType string, targetID int) error {
		ct, err := tx.Exec(ctx, `
			INSERT INTO officer_assignments (officer_id, target_type, target_id)
			VALUES ($1, $2, $3)
			ON CONFLICT (target_type, target_id) DO UPDATE SET
				officer_id = EXCLUDED.officer_id, updated_at = now()
			WHERE officer_assignments.officer_id <> EXCLUDED.officer_id`, officerID, targetType, targetID)
		if err != nil {
			return err
		}
		if ct.RowsAffected() > 0 {
			res.Linked++
		}
		return nil
	}

	// 1) Department org-tree posts (non-Minister, with a named incumbent).
	rows, err := tx.Query(ctx, `
		SELECT om.id, om.designation, COALESCE(om.name, ''), d.name, d.slug
		FROM org_members om
		JOIN departments d ON d.id = om.department_id
		WHERE om.level <> 'Minister' AND om.name IS NOT NULL AND om.name <> ''`)
	if err != nil {
		return res, err
	}
	type post struct {
		id             int
		designation    string
		name           string
		department     string
		departmentSlug string
	}
	var orgPosts []post
	for rows.Next() {
		var p post
		if err := rows.Scan(&p.id, &p.designation, &p.name, &p.department, &p.departmentSlug); err != nil {
			rows.Close()
			return res, err
		}
		orgPosts = append(orgPosts, p)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return res, err
	}
	for _, p := range orgPosts {
		service := detectService(p.name)
		if service == "" {
			continue // not an AIS officer (state-service director, PSU MD, etc.)
		}
		name := cleanPostName(p.name)
		if name == "" {
			continue
		}
		res.Scanned++
		// Exact department relation (org_members.department_id → departments.slug)
		// — this is the real, structured source DerivedAISCounts reads.
		oid, err := upsert(name, service, p.designation, p.department, p.departmentSlug)
		if err != nil {
			return res, err
		}
		if err := link(oid, "org_member", p.id); err != nil {
			return res, err
		}
	}

	// 2) District Collectors (always IAS) → keyed by districts.id (matched by name).
	districtByKey := map[string]int{}
	drows, err := tx.Query(ctx, `SELECT id, name FROM districts`)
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
		districtByKey[NormalizeName(name)] = id
	}
	drows.Close()
	if err := drows.Err(); err != nil {
		return res, err
	}

	crows, err := tx.Query(ctx, `SELECT district, name FROM district_collectors WHERE name <> ''`)
	if err != nil {
		return res, err
	}
	type collector struct {
		district string
		name     string
	}
	var collectors []collector
	for crows.Next() {
		var c collector
		if err := crows.Scan(&c.district, &c.name); err != nil {
			crows.Close()
			return res, err
		}
		collectors = append(collectors, c)
	}
	crows.Close()
	if err := crows.Err(); err != nil {
		return res, err
	}
	for _, c := range collectors {
		districtID, ok := districtByKey[NormalizeName(c.district)]
		if !ok {
			continue
		}
		service := detectService(c.name)
		if service == "" {
			service = "IAS" // District Collectors are IAS officers
		}
		name := cleanPostName(c.name)
		if name == "" {
			continue
		}
		res.Scanned++
		// "" departmentSlug: a District Collector is not owned by one single
		// secretariat department in the org tree (see upsert's doc comment) —
		// never overwrite a real department_slug this officer might already have.
		oid, err := upsert(name, service, "District Collector", c.district, "")
		if err != nil {
			return res, err
		}
		if err := link(oid, "district_collector", districtID); err != nil {
			return res, err
		}
	}

	// 3) Sub-Collectors / RDOs → keyed by revenue_divisions.id. Only cadre-tagged
	// (IAS) ones join the roster; RDOs drawn from the state service are skipped.
	orows, err := tx.Query(ctx, `
		SELECT dof.division_id, rd.name, dof.name, COALESCE(dof.designation, '')
		FROM division_officers dof
		JOIN revenue_divisions rd ON rd.id = dof.division_id
		WHERE dof.name <> ''`)
	if err != nil {
		return res, err
	}
	type divOfficer struct {
		divisionID  int
		division    string
		name        string
		designation string
	}
	var divOfficers []divOfficer
	for orows.Next() {
		var d divOfficer
		if err := orows.Scan(&d.divisionID, &d.division, &d.name, &d.designation); err != nil {
			orows.Close()
			return res, err
		}
		divOfficers = append(divOfficers, d)
	}
	orows.Close()
	if err := orows.Err(); err != nil {
		return res, err
	}
	for _, d := range divOfficers {
		service := detectService(d.name)
		if service == "" {
			continue
		}
		name := cleanPostName(d.name)
		if name == "" {
			continue
		}
		designation := d.designation
		if designation == "" {
			designation = "Sub-Collector / Revenue Divisional Officer"
		}
		res.Scanned++
		// "" departmentSlug: same reasoning as the District Collector call site above.
		oid, err := upsert(name, service, designation, d.division, "")
		if err != nil {
			return res, err
		}
		if err := link(oid, "division_officer", d.divisionID); err != nil {
			return res, err
		}
	}

	if err := tx.Commit(ctx); err != nil {
		return res, err
	}
	return res, nil
}

func (s *AISOfficerStore) IsSeeded(ctx context.Context) (bool, error) {
	var n int
	if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM ais_officers`).Scan(&n); err != nil {
		return false, err
	}
	return n > 0, nil
}

// SeedBaselineOfficers only fills missing identities. A bundled historical
// roster must never overwrite newer directory syncs or administrator changes.
func (s *AISOfficerStore) SeedBaselineOfficers(ctx context.Context, officers []hrmdata.SeedOfficer) (int, error) {
	return s.seedOfficers(ctx, officers, false)
}

// SeedOfficers applies a freshly fetched official roster during an explicit
// live sync. Contact, photo and UI-maintained fields remain untouched.
func (s *AISOfficerStore) SeedOfficers(ctx context.Context, officers []hrmdata.SeedOfficer) (int, error) {
	return s.seedOfficers(ctx, officers, true)
}

func (s *AISOfficerStore) seedOfficers(ctx context.Context, officers []hrmdata.SeedOfficer, overwrite bool) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)

	n := 0
	for _, o := range officers {
		name := strings.TrimSpace(o.Name)
		service := strings.TrimSpace(o.Service)
		if name == "" || service == "" {
			continue
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO ais_officers
				(name, service, batch_year, home_state, designation, current_posting,
				 department_slug, cadre, status, sort_order)
			VALUES ($1, $2, NULLIF($3,0), NULLIF($4,''), $5, $6, $7, 'Tamil Nadu', 'Active', 0)
			ON CONFLICT (name, service) DO UPDATE SET
				batch_year      = EXCLUDED.batch_year,
				home_state      = EXCLUDED.home_state,
				designation     = EXCLUDED.designation,
				current_posting = EXCLUDED.current_posting,
				department_slug = EXCLUDED.department_slug,
				cadre           = EXCLUDED.cadre,
				status          = 'Active',
				posting_source_url = '', posting_checked_on = '', posting_as_of = '', posting_review_status = '', posting_note = '',
				updated_at      = now() WHERE $8`,
			name, service, o.BatchYear, o.HomeState, o.Designation, o.CurrentPosting, o.DepartmentSlug, overwrite); err != nil {
			return n, err
		}
		n++
	}
	return n, tx.Commit(ctx)
}

const aisColumns = `id, name, COALESCE(name_local,''), service, COALESCE(batch_year,0),
	cadre, designation, current_posting, level, COALESCE(home_state,''),
	COALESCE(phone,''), COALESCE(email,''), COALESCE(photo_url,''), status,
	sort_order, department_slug, created_at, updated_at,
	posting_source_url, posting_checked_on, posting_as_of, posting_review_status, posting_note`

func scanOfficer(row interface {
	Scan(dest ...any) error
}) (AISOfficer, error) {
	var o AISOfficer
	err := row.Scan(
		&o.ID, &o.Name, &o.NameLocal, &o.Service, &o.BatchYear,
		&o.Cadre, &o.Designation, &o.CurrentPosting, &o.Level, &o.HomeState,
		&o.Phone, &o.Email, &o.PhotoURL, &o.Status,
		&o.SortOrder, &o.DepartmentSlug, &o.CreatedAt, &o.UpdatedAt,
		&o.PostingSourceURL, &o.PostingCheckedOn, &o.PostingAsOf, &o.PostingReviewStatus, &o.PostingNote,
	)
	return o, err
}

func (s *AISOfficerStore) ListAll(ctx context.Context) ([]AISOfficer, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+aisColumns+`
		FROM ais_officers
		ORDER BY sort_order, service, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []AISOfficer
	for rows.Next() {
		o, err := scanOfficer(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, o)
	}
	return items, rows.Err()
}

func (s *AISOfficerStore) GetByID(ctx context.Context, id int) (*AISOfficer, error) {
	o, err := scanOfficer(s.pool.QueryRow(ctx, `SELECT `+aisColumns+` FROM ais_officers WHERE id = $1`, id))
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (s *AISOfficerStore) Create(ctx context.Context, in AISOfficerInput) (*AISOfficer, error) {
	o, err := scanOfficer(s.pool.QueryRow(ctx, `
		INSERT INTO ais_officers
			(name, name_local, service, batch_year, cadre, designation, current_posting,
			 level, home_state, phone, email, photo_url, status, sort_order)
		VALUES ($1, NULLIF($2,''), $3, NULLIF($4,0), COALESCE(NULLIF($5,''),'Tamil Nadu'),
			$6, $7, $8, NULLIF($9,''), NULLIF($10,''), NULLIF($11,''), NULLIF($12,''),
			COALESCE(NULLIF($13,''),'Active'), $14)
		RETURNING `+aisColumns,
		in.Name, in.NameLocal, in.Service, in.BatchYear, in.Cadre, in.Designation, in.CurrentPosting,
		in.Level, in.HomeState, in.Phone, in.Email, in.PhotoURL, in.Status, in.SortOrder))
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (s *AISOfficerStore) Update(ctx context.Context, id int, in AISOfficerInput) (*AISOfficer, error) {
	o, err := scanOfficer(s.pool.QueryRow(ctx, `
		UPDATE ais_officers SET
			name = $2, name_local = NULLIF($3,''), service = $4, batch_year = NULLIF($5,0),
			cadre = COALESCE(NULLIF($6,''),'Tamil Nadu'), designation = $7, current_posting = $8,
			level = $9, home_state = NULLIF($10,''), phone = NULLIF($11,''), email = NULLIF($12,''),
			photo_url = NULLIF($13,''), status = COALESCE(NULLIF($14,''),'Active'), sort_order = $15,
			posting_source_url = '', posting_checked_on = '', posting_as_of = '', posting_review_status = '', posting_note = '',
			updated_at = now()
		WHERE id = $1
		RETURNING `+aisColumns,
		id, in.Name, in.NameLocal, in.Service, in.BatchYear, in.Cadre, in.Designation, in.CurrentPosting,
		in.Level, in.HomeState, in.Phone, in.Email, in.PhotoURL, in.Status, in.SortOrder))
	if err != nil {
		return nil, err
	}
	return &o, nil
}

func (s *AISOfficerStore) Delete(ctx context.Context, id int) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM ais_officers WHERE id = $1`, id)
	return err
}

// Seed inserts the curated initial roster of serving senior Tamil Nadu-cadre
// officers. Postings are point-in-time and maintained through the UI thereafter.
// Only runs when the table is empty (see IsSeeded).
func (s *AISOfficerStore) Seed(ctx context.Context) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	for _, o := range aisSeed {
		if o.Service == "IAS" {
			continue
		} // IAS identities come from the sourced roster below.
		if _, err := tx.Exec(ctx, `
			INSERT INTO ais_officers
				(name, service, batch_year, designation, current_posting, level, home_state, status, sort_order)
			VALUES ($1, $2, NULLIF($3,0), $4, $5, $6, NULLIF($7,''), 'Active', $8)
			ON CONFLICT (name, service) DO NOTHING`,
			o.Name, o.Service, o.BatchYear, o.Designation, o.CurrentPosting, o.Level, o.HomeState, o.SortOrder); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

type aisSeedRow struct {
	Name           string
	Service        string
	BatchYear      int
	Designation    string
	CurrentPosting string
	Level          string
	HomeState      string
	SortOrder      int
}

// Curated roster of serving senior Tamil Nadu-cadre All India Services officers.
// This is an initial reference set, not the full cadre — extend / correct via the UI.
var aisSeed = []aisSeedRow{
	// ---- IAS (Indian Administrative Service) ----
	{"N. Muruganandam", "IAS", 1991, "Chief Secretary", "Chief Secretary to Government", "Apex Scale", "", 101},
	{"T. Udhayachandran", "IAS", 1995, "Additional Chief Secretary", "Finance Department", "Apex Scale", "", 102},
	{"Supriya Sahu", "IAS", 1991, "Additional Chief Secretary", "Environment, Climate Change & Forests", "Apex Scale", "", 103},
	{"J. Radhakrishnan", "IAS", 1992, "Additional Chief Secretary", "Health & Family Welfare", "Apex Scale", "", 104},
	{"K. Phanindra Reddy", "IAS", 1995, "Additional Chief Secretary", "Industries, Investment Promotion & Commerce", "Above Super Time Scale", "", 105},
	{"Gagandeep Singh Bedi", "IAS", 1992, "Additional Chief Secretary", "Agriculture & Farmers' Welfare", "Apex Scale", "", 106},
	{"P. Amudha", "IAS", 1993, "Principal Secretary", "Social Welfare & Women Empowerment", "Above Super Time Scale", "", 107},
	{"Beela Rajesh", "IAS", 1995, "Principal Secretary", "Tourism, Culture & Religious Endowments", "Above Super Time Scale", "", 108},
	{"Kakarla Usha", "IAS", 1997, "Principal Secretary", "Municipal Administration & Water Supply", "Above Super Time Scale", "", 109},
	{"Dheeraj Kumar", "IAS", 1998, "Principal Secretary", "School Education", "Super Time Scale", "", 110},
	{"Anshul Mishra", "IAS", 2001, "Member Secretary", "Chennai Metropolitan Development Authority (CMDA)", "Super Time Scale", "", 111},
	{"Rajendra Ratnoo", "IAS", 1995, "Principal Secretary", "Revenue & Disaster Management", "Above Super Time Scale", "", 112},
	{"C. Samayamoorthy", "IAS", 2005, "Secretary", "Rural Development & Panchayat Raj", "Selection Grade", "", 113},
	{"Sandeep Nanduri", "IAS", 2009, "Secretary", "Information Technology & Digital Services", "Selection Grade", "", 114},

	// ---- IPS (Indian Police Service) ----
	{"Shankar Jiwal", "IPS", 1991, "Director General of Police", "Head of Police Force, Tamil Nadu", "Apex Scale", "", 201},
	{"Sanjay Arora", "IPS", 1988, "Director General of Police", "On Central deputation", "Apex Scale", "", 202},
	{"Mahesh Kumar Aggarwal", "IPS", 1989, "Additional Director General of Police", "Tamil Nadu Police", "Above Super Time Scale", "", 203},
	{"Davidson Devasirvatham", "IPS", 1994, "Additional Director General of Police", "Law & Order, Tamil Nadu", "Above Super Time Scale", "", 204},
	{"Sandeep Rai Rathore", "IPS", 1996, "Additional Director General of Police", "Crime Branch CID", "Super Time Scale", "", 205},
	{"Asra Garg", "IPS", 2008, "Inspector General of Police", "Tamil Nadu Police", "Selection Grade", "", 206},

	// ---- IFS (Indian Forest Service) ----
	{"Srinivas R. Reddy", "IFS", 1991, "Principal Chief Conservator of Forests", "Chief Wildlife Warden, Tamil Nadu", "Apex Scale", "", 301},
	{"Shekhar Kumar Niraj", "IFS", 1991, "Principal Chief Conservator of Forests", "Head of Forest Force (HoFF)", "Apex Scale", "", 302},
	{"Subharanjan Sen", "IFS", 1994, "Additional Principal Chief Conservator of Forests", "Tamil Nadu Forest Department", "Above Super Time Scale", "", 303},
	{"I. Anwardeen", "IFS", 1995, "Chief Conservator of Forests", "Tamil Nadu Forest Department", "Super Time Scale", "", 304},
	{"Rakesh Kumar Dogra", "IFS", 1997, "Chief Conservator of Forests", "Tamil Nadu Forest Department", "Super Time Scale", "", 305},
}
