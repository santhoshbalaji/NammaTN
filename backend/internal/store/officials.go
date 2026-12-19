package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

var (
	ErrAssignmentTarget = errors.New("an official assignment needs a department or office")
	ErrAssignmentExists = errors.New("this user already has that assignment")
)

// OfficialAssignment links a user to a government department (and optionally an
// office / district) they are an official for. Officials comment only on issues
// routed to their scope.
type OfficialAssignment struct {
	ID             int    `json:"id"`
	UserID         string `json:"userId"`
	UserName       string `json:"userName,omitempty"`
	UserEmail      string `json:"userEmail,omitempty"`
	DepartmentSlug string `json:"departmentSlug,omitempty"`
	DepartmentName string `json:"departmentName,omitempty"`
	OfficeID       int    `json:"officeId,omitempty"`
	OfficeName     string `json:"officeName,omitempty"`
	DistrictID     int    `json:"districtId,omitempty"`
	DistrictName   string `json:"districtName,omitempty"`
	// Local-body scope: the ULB — or kind='ward' sub-unit — this assignment
	// covers, when it is ward/local-body-scoped (the responsible-person axis of
	// the ward jurisdiction layer). Zero/empty otherwise.
	LocalBodyID   int       `json:"localBodyId,omitempty"`
	LocalBodyName string    `json:"localBodyName,omitempty"`
	LocalBodyKind string    `json:"localBodyKind,omitempty"`
	DisplayLabel  string    `json:"displayLabel"`
	RoleLevel     string    `json:"roleLevel,omitempty"` // lead | staff
	CreatedAt     time.Time `json:"createdAt"`
	// Synthetic marks an assignment that was never actually granted — it is
	// fabricated on the fly for a pure-admin caller "acting as" a department lead
	// via GET /official/me?department=<slug> (see OfficialHandler.Me), so the
	// department-portal frontend has something to render. Never set on a real
	// (persisted) assignment.
	Synthetic bool `json:"synthetic,omitempty"`
}

// AssignOfficialInput is the validated payload to promote + scope an official.
type AssignOfficialInput struct {
	UserID         string
	DepartmentSlug string
	OfficeID       int
	DistrictID     int
	LocalBodyID    int // scope the assignment to a ULB or one of its wards
	DisplayLabel   string
	RoleLevel      string // lead | staff (defaults to staff)
	CreatedBy      string
}

type OfficialStore struct {
	pool *pgxpool.Pool
}

func NewOfficialStore(pool *pgxpool.Pool) *OfficialStore {
	return &OfficialStore{pool: pool}
}

// EnsureSchema mirrors db/init/015_officials.sql (existing volumes bootstrap here).
func (s *OfficialStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS official_assignments (
			id              SERIAL PRIMARY KEY,
			user_id         UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			department_slug TEXT REFERENCES departments (slug) ON DELETE CASCADE ON UPDATE CASCADE,
			office_id       INTEGER REFERENCES offices (id) ON DELETE SET NULL,
			district_id     INTEGER REFERENCES districts (id) ON DELETE SET NULL,
			display_label   TEXT NOT NULL DEFAULT '',
			active          BOOLEAN NOT NULL DEFAULT TRUE,
			created_by      UUID REFERENCES users (id) ON DELETE SET NULL,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			revoked_at      TIMESTAMPTZ,
			CONSTRAINT official_assignment_target CHECK (department_slug IS NOT NULL OR office_id IS NOT NULL)
		);
		CREATE INDEX IF NOT EXISTS idx_official_assign_user ON official_assignments (user_id) WHERE active;
		CREATE INDEX IF NOT EXISTS idx_official_assign_dept ON official_assignments (department_slug) WHERE active;

		-- Department hierarchy: a 'lead' manages the department (budget, escalations,
		-- staff) while 'staff' work the queue. Defaults to staff for existing rows.
		ALTER TABLE official_assignments ADD COLUMN IF NOT EXISTS role_level TEXT NOT NULL DEFAULT 'staff';

		-- Ward / local-body scoping: the assignment covers one local_bodies row (a
		-- ULB, or a kind='ward' sub-unit of one) — the responsible-person axis for
		-- the ward jurisdiction layer. Soft reference (no FK), mirroring
		-- issues.local_body_id. NULL = not local-body-scoped.
		ALTER TABLE official_assignments ADD COLUMN IF NOT EXISTS local_body_id BIGINT;
		CREATE INDEX IF NOT EXISTS idx_official_assign_local_body
			ON official_assignments (local_body_id) WHERE active AND local_body_id IS NOT NULL;

		-- v2 uniqueness includes the local-body scope so one user can hold e.g. two
		-- different ward assignments under the same department + district. Replaces
		-- the pre-ward index (dropped below; the name check in Assign matches both).
		DROP INDEX IF EXISTS idx_official_assign_unique;
		CREATE UNIQUE INDEX IF NOT EXISTS idx_official_assign_unique_v2
			ON official_assignments (user_id, COALESCE(department_slug, ''), COALESCE(district_id, 0), COALESCE(local_body_id, 0)) WHERE active;

		ALTER TABLE issue_updates ADD COLUMN IF NOT EXISTS is_official    BOOLEAN NOT NULL DEFAULT FALSE;
		ALTER TABLE issue_updates ADD COLUMN IF NOT EXISTS official_label TEXT NOT NULL DEFAULT '';
		ALTER TABLE issue_updates ADD COLUMN IF NOT EXISTS official_dept  TEXT NOT NULL DEFAULT '';
		ALTER TABLE issue_updates ADD COLUMN IF NOT EXISTS assignment_id  INTEGER REFERENCES official_assignments (id) ON DELETE SET NULL;`)
	if err != nil {
		return err
	}
	// The issue_updates.update_type CHECK is owned centrally by the issue store
	// (store/issues.go), which lists 'official_reply' — no longer rebuilt here.
	return nil
}

// Assign promotes a user to an official scoped to a department (optionally an
// office/district) and grants the 'official' role. When only an office is given,
// the department + district are derived from it so queue matching stays
// department-based. Idempotent role grant; rejects duplicate active scopes.
func (s *OfficialStore) Assign(ctx context.Context, in AssignOfficialInput) (*OfficialAssignment, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	deptSlug := strings.TrimSpace(in.DepartmentSlug)
	districtID := in.DistrictID

	// Derive department/district from the office when not explicitly supplied.
	if in.OfficeID > 0 {
		var officeDept *string
		var officeDistrict *int
		if err := tx.QueryRow(ctx, `SELECT department_slug, district_id FROM offices WHERE id = $1`, in.OfficeID).
			Scan(&officeDept, &officeDistrict); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		if deptSlug == "" && officeDept != nil {
			deptSlug = *officeDept
		}
		if districtID == 0 && officeDistrict != nil {
			districtID = *officeDistrict
		}
	}
	// A local-body scope pins the assignment to a ULB or one of its wards, and
	// derives the district (and a precise label) from that body when not given.
	var localBodyLabel string
	if in.LocalBodyID > 0 {
		var lbName, lbKind, parentName string
		var lbDistrict *int
		if err := tx.QueryRow(ctx, `
			SELECT lb.name, lb.kind, COALESCE(p.name, ''), lb.district_id
			FROM local_bodies lb LEFT JOIN local_bodies p ON p.id = lb.parent_id
			WHERE lb.id = $1`, in.LocalBodyID).Scan(&lbName, &lbKind, &parentName, &lbDistrict); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, ErrNotFound
			}
			return nil, err
		}
		localBodyLabel = lbName
		if lbKind == LocalBodyWard && parentName != "" {
			localBodyLabel = lbName + ", " + parentName // "Ward 52, Madurai Corporation"
		}
		if districtID == 0 && lbDistrict != nil {
			districtID = *lbDistrict
		}
	}
	if deptSlug == "" {
		return nil, ErrAssignmentTarget
	}

	// Resolve display names for the snapshot label.
	var deptName, districtName, officeName string
	_ = tx.QueryRow(ctx, `SELECT COALESCE(name,'') FROM departments WHERE slug = $1`, deptSlug).Scan(&deptName)
	if districtID > 0 {
		_ = tx.QueryRow(ctx, `SELECT COALESCE(name,'') FROM districts WHERE id = $1`, districtID).Scan(&districtName)
	}
	if in.OfficeID > 0 {
		_ = tx.QueryRow(ctx, `SELECT COALESCE(name,'') FROM offices WHERE id = $1`, in.OfficeID).Scan(&officeName)
	}
	label := strings.TrimSpace(in.DisplayLabel)
	if label == "" {
		label = deptName
		if localBodyLabel != "" {
			label = deptName + " — " + localBodyLabel
		} else if districtName != "" {
			label = deptName + " — " + districtName
		} else if officeName != "" {
			label = deptName + " — " + officeName
		}
	}

	var officeID, createdBy any
	if in.OfficeID > 0 {
		officeID = in.OfficeID
	}
	if in.CreatedBy != "" {
		createdBy = in.CreatedBy
	}
	var distArg any
	if districtID > 0 {
		distArg = districtID
	}
	var localBodyArg any
	if in.LocalBodyID > 0 {
		localBodyArg = in.LocalBodyID
	}

	level := "staff"
	if strings.EqualFold(strings.TrimSpace(in.RoleLevel), "lead") {
		level = "lead"
	}

	var id int
	err = tx.QueryRow(ctx, `
		INSERT INTO official_assignments (user_id, department_slug, office_id, district_id, local_body_id, display_label, role_level, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		in.UserID, deptSlug, officeID, distArg, localBodyArg, label, level, createdBy).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "idx_official_assign_unique") || strings.Contains(err.Error(), "duplicate") {
			return nil, ErrAssignmentExists
		}
		return nil, err
	}

	// Grant the 'official' role (idempotent).
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = 'official'
		ON CONFLICT DO NOTHING`, in.UserID); err != nil {
		return nil, err
	}

	// A health-department official is also a ministry-tier Health Portal user:
	// grant 'health_dept' so they get the Health Portal and can provision health
	// staff (district officers, hospital managers). Dropped on Revoke once they
	// hold no active 'health' assignment.
	if deptSlug == "health" {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE name = 'health_dept'
			ON CONFLICT DO NOTHING`, in.UserID); err != nil {
			return nil, err
		}
	}

	// A lead of a department that has a STANDALONE portal is also granted that
	// portal's role, so the post-login redirect / portal-landing guard route them
	// to the specialised portal (not the generic Department desk) and the route
	// guard admits them. They keep 'official' too, so the shared scoped /portal/*
	// and /official/* feeds and the department-scoped write endpoints
	// (CanManageDepartment / authorizeStructure / authorizeDept, which key off the
	// 'lead' assignment) all keep working.
	//   energy → 'energy', finance → 'finance', home (Police portal) → 'police'.
	// The 'energy' and 'finance' roles are owned solely by this grant (dropped on
	// Revoke below); 'police' is CO-OWNED with police_assignments, so it is NOT
	// dropped on Revoke.
	if portalRole := specializedPortalRole(deptSlug); portalRole != "" {
		if _, err := tx.Exec(ctx, `
			INSERT INTO user_roles (user_id, role_id)
			SELECT $1, id FROM roles WHERE name = $2
			ON CONFLICT DO NOTHING`, in.UserID, portalRole); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.getAssignment(ctx, id)
}

// Revoke deactivates an assignment and, when the user has no remaining active
// assignments, drops their 'official' role so the badge stays truthful.
func (s *OfficialStore) Revoke(ctx context.Context, assignmentID int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
		UPDATE official_assignments SET active = FALSE, revoked_at = now()
		WHERE id = $1 AND active RETURNING user_id`, assignmentID).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	var remaining int
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM official_assignments WHERE user_id = $1 AND active`, userID).Scan(&remaining); err != nil {
		return err
	}
	if remaining == 0 {
		if _, err := tx.Exec(ctx, `
			DELETE FROM user_roles WHERE user_id = $1
			AND role_id = (SELECT id FROM roles WHERE name = 'official')`, userID); err != nil {
			return err
		}
	}
	// Drop the auto-granted 'health_dept' role (see Assign) once the user has no
	// remaining active 'health' department assignment.
	var healthRemaining int
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM official_assignments WHERE user_id = $1 AND active AND department_slug = 'health'`, userID).Scan(&healthRemaining); err != nil {
		return err
	}
	if healthRemaining == 0 {
		if _, err := tx.Exec(ctx, `
			DELETE FROM user_roles WHERE user_id = $1
			AND role_id = (SELECT id FROM roles WHERE name = 'health_dept')`, userID); err != nil {
			return err
		}
	}
	// Drop the auto-granted standalone-portal role (see Assign) once the user has
	// no remaining active assignment for that department — but only for roles this
	// grant SOLELY owns (energy, finance). 'police' (granted for a 'home' lead) is
	// CO-OWNED with police_assignments, so it is deliberately never dropped here —
	// stripping it could revoke a genuine police officer's operational access.
	for dept, role := range map[string]string{"energy": "energy", "finance": "finance"} {
		var deptRemaining int
		if err := tx.QueryRow(ctx,
			`SELECT COUNT(*) FROM official_assignments WHERE user_id = $1 AND active AND department_slug = $2`, userID, dept).Scan(&deptRemaining); err != nil {
			return err
		}
		if deptRemaining == 0 {
			if _, err := tx.Exec(ctx, `
				DELETE FROM user_roles WHERE user_id = $1
				AND role_id = (SELECT id FROM roles WHERE name = $2)`, userID, role); err != nil {
				return err
			}
		}
	}
	return tx.Commit(ctx)
}

// specializedPortalRole maps a department slug to the role that routes its leads
// to a STANDALONE portal (mirrors the frontend SPECIALIZED_PORTAL_ROUTE +
// defaultLanding). Health is handled separately (its role is 'health_dept', not
// 'health'). "" means the department uses the generic Department Portal.
func specializedPortalRole(deptSlug string) string {
	switch deptSlug {
	case "energy":
		return "energy"
	case "finance":
		return "finance"
	case "home": // Home, Prohibition & Excise — the Police Operations Portal.
		return "police"
	default:
		return ""
	}
}

const assignmentSelect = `
	SELECT oa.id, oa.user_id::text, COALESCE(u.display_name,''), COALESCE(u.email,''),
		COALESCE(oa.department_slug,''), COALESCE(d.name,''),
		COALESCE(oa.office_id,0), COALESCE(o.name,''),
		COALESCE(oa.district_id,0), COALESCE(dist.name,''),
		COALESCE(oa.local_body_id,0), COALESCE(lb.name,''), COALESCE(lb.kind,''),
		COALESCE(oa.display_label,''), COALESCE(oa.role_level,'staff'), oa.created_at
	FROM official_assignments oa
	LEFT JOIN users u ON u.id = oa.user_id
	LEFT JOIN departments d ON d.slug = oa.department_slug
	LEFT JOIN offices o ON o.id = oa.office_id
	LEFT JOIN districts dist ON dist.id = oa.district_id
	LEFT JOIN local_bodies lb ON lb.id = oa.local_body_id`

func scanAssignment(row interface{ Scan(...any) error }) (OfficialAssignment, error) {
	var a OfficialAssignment
	err := row.Scan(&a.ID, &a.UserID, &a.UserName, &a.UserEmail,
		&a.DepartmentSlug, &a.DepartmentName, &a.OfficeID, &a.OfficeName,
		&a.DistrictID, &a.DistrictName,
		&a.LocalBodyID, &a.LocalBodyName, &a.LocalBodyKind,
		&a.DisplayLabel, &a.RoleLevel, &a.CreatedAt)
	return a, err
}

func (s *OfficialStore) getAssignment(ctx context.Context, id int) (*OfficialAssignment, error) {
	a, err := scanAssignment(s.pool.QueryRow(ctx, assignmentSelect+" WHERE oa.id = $1", id))
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ListAll returns every active assignment (admin roster).
func (s *OfficialStore) ListAll(ctx context.Context) ([]OfficialAssignment, error) {
	return s.queryAssignments(ctx, assignmentSelect+" WHERE oa.active ORDER BY oa.created_at DESC")
}

// ListForUser returns a user's active assignments (admin detail + the official's
// own scope).
func (s *OfficialStore) ListForUser(ctx context.Context, userID string) ([]OfficialAssignment, error) {
	return s.queryAssignments(ctx, assignmentSelect+" WHERE oa.active AND oa.user_id = $1 ORDER BY oa.created_at DESC", userID)
}

func (s *OfficialStore) queryAssignments(ctx context.Context, query string, args ...any) ([]OfficialAssignment, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []OfficialAssignment
	for rows.Next() {
		a, err := scanAssignment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

// CanActOnIssue reports whether the user has an active assignment matching an
// issue's department (and district, when the assignment is district-scoped),
// returning the matched assignment so its label can be snapshotted onto a reply.
func (s *OfficialStore) CanActOnIssue(ctx context.Context, userID string, issueID int) (*OfficialAssignment, bool, error) {
	a, err := scanAssignment(s.pool.QueryRow(ctx, assignmentSelect+`
		JOIN issues i ON i.id = $2
		WHERE oa.active AND oa.user_id = $1
			AND oa.department_slug = i.department_slug
			AND (oa.district_id IS NULL OR oa.district_id = i.district_id)
			-- A ward/local-body-scoped assignment acts only on issues in that
			-- body: the issue's ward, its executing local body, or the ward's
			-- parent ULB (a ULB-scoped official covers all its wards).
			AND (oa.local_body_id IS NULL
				OR oa.local_body_id = i.ward_id
				OR oa.local_body_id = i.local_body_id
				OR oa.local_body_id = (SELECT w.parent_id FROM local_bodies w WHERE w.id = i.ward_id))
		LIMIT 1`, userID, issueID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &a, true, nil
}

// CanManageDepartment reports whether the user has an active official assignment
// for the given department (statewide or any district) — i.e. may maintain that
// department's data such as its live budget actuals. Mirrors HospitalStore.CanManage
// and is the department-scoped analogue of CanActOnIssue (no issue join).
func (s *OfficialStore) CanManageDepartment(ctx context.Context, userID, deptSlug string) (bool, error) {
	if userID == "" || deptSlug == "" {
		return false, nil
	}
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM official_assignments
			WHERE active AND user_id = $1 AND department_slug = $2
		)`, userID, deptSlug).Scan(&ok)
	return ok, err
}

// DepartmentLeadUserIDs returns the user IDs of active 'lead' officials for a
// department — the escalation targets when a service SLA is breached. Falls back
// to all active officials for the department when no lead is designated.
func (s *OfficialStore) DepartmentLeadUserIDs(ctx context.Context, deptSlug string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT user_id::text FROM official_assignments
		WHERE active AND department_slug = $1
		  AND role_level = 'lead'`, deptSlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
