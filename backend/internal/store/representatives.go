package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// RepAssignment links a user account to the constituency they represent.
type RepAssignment struct {
	ID           int       `json:"id"`
	UserID       string    `json:"userId"`
	UserName     string    `json:"userName,omitempty"`
	UserEmail    string    `json:"userEmail,omitempty"`
	Kind         string    `json:"kind"` // mla | mp
	ACID         int       `json:"acId,omitempty"`
	ACName       string    `json:"acName,omitempty"`
	PCID         int       `json:"pcId,omitempty"`
	PCName       string    `json:"pcName,omitempty"`
	DisplayLabel string    `json:"displayLabel"`
	CreatedAt    time.Time `json:"createdAt"`
}

// AssignRepInput is the validated payload to make a user an MLA/MP.
type AssignRepInput struct {
	UserID       string
	Kind         string // mla | mp
	ACID         int
	PCID         int
	DisplayLabel string
	CreatedBy    string
}

type RepresentativeStore struct {
	pool *pgxpool.Pool
}

func NewRepresentativeStore(pool *pgxpool.Pool) *RepresentativeStore {
	return &RepresentativeStore{pool: pool}
}

// EnsureSchema mirrors db/init/018_representatives.sql.
func (s *RepresentativeStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS representative_assignments (
			id            SERIAL PRIMARY KEY,
			user_id       UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			kind          TEXT NOT NULL CHECK (kind IN ('mla','mp')),
			ac_id         INTEGER REFERENCES assembly_constituencies (id) ON DELETE CASCADE,
			pc_id         INTEGER REFERENCES parliamentary_constituencies (id) ON DELETE CASCADE,
			display_label TEXT NOT NULL DEFAULT '',
			active        BOOLEAN NOT NULL DEFAULT TRUE,
			created_by    UUID REFERENCES users (id) ON DELETE SET NULL,
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			revoked_at    TIMESTAMPTZ,
			CONSTRAINT rep_target CHECK ((kind = 'mla' AND ac_id IS NOT NULL) OR (kind = 'mp' AND pc_id IS NOT NULL))
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_rep_assign_unique
			ON representative_assignments (user_id, kind, COALESCE(ac_id, 0), COALESCE(pc_id, 0)) WHERE active;
		CREATE INDEX IF NOT EXISTS idx_rep_assign_user ON representative_assignments (user_id) WHERE active;
		CREATE INDEX IF NOT EXISTS idx_rep_assign_ac   ON representative_assignments (ac_id) WHERE active;
		CREATE INDEX IF NOT EXISTS idx_rep_assign_pc   ON representative_assignments (pc_id) WHERE active;
		ALTER TABLE issue_updates ADD COLUMN IF NOT EXISTS official_kind TEXT NOT NULL DEFAULT 'official';
		-- Command-centre delegation: the seat's principal (the MLA) vs office
		-- staff seats. Existing rows default to principal; uniqueness of the
		-- principal per seat is enforced at assignment time, not by index, so
		-- boot never fails on legacy data.
		ALTER TABLE representative_assignments ADD COLUMN IF NOT EXISTS capacity TEXT NOT NULL DEFAULT 'principal';`)
	return err
}

// Assign makes a user an MLA (of an AC) or MP (of a PC) and grants the
// 'representative' role. The display label is computed from the constituency.
func (s *RepresentativeStore) Assign(ctx context.Context, in AssignRepInput) (*RepAssignment, error) {
	kind := strings.TrimSpace(in.Kind)
	if kind != "mla" && kind != "mp" {
		return nil, errors.New("kind must be 'mla' or 'mp'")
	}
	if kind == "mla" && in.ACID == 0 {
		return nil, errors.New("an assembly constituency is required for an MLA")
	}
	if kind == "mp" && in.PCID == 0 {
		return nil, errors.New("a parliamentary constituency is required for an MP")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var acName, pcName string
	if kind == "mla" {
		_ = tx.QueryRow(ctx, `SELECT COALESCE(name,'') FROM assembly_constituencies WHERE id = $1`, in.ACID).Scan(&acName)
	} else {
		_ = tx.QueryRow(ctx, `SELECT COALESCE(name,'') FROM parliamentary_constituencies WHERE id = $1`, in.PCID).Scan(&pcName)
	}
	var userName string
	_ = tx.QueryRow(ctx, `SELECT COALESCE(display_name,'') FROM users WHERE id = $1`, in.UserID).Scan(&userName)

	label := strings.TrimSpace(in.DisplayLabel)
	if label == "" {
		if kind == "mla" {
			label = userName + " — MLA, " + acName
		} else {
			label = userName + " — MP, " + pcName
		}
	}

	var acArg, pcArg, createdBy any
	if in.ACID > 0 {
		acArg = in.ACID
	}
	if in.PCID > 0 {
		pcArg = in.PCID
	}
	if in.CreatedBy != "" {
		createdBy = in.CreatedBy
	}

	var id int
	err = tx.QueryRow(ctx, `
		INSERT INTO representative_assignments (user_id, kind, ac_id, pc_id, display_label, created_by)
		VALUES ($1, $2, $3, $4, $5, $6) RETURNING id`,
		in.UserID, kind, acArg, pcArg, label, createdBy).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "idx_rep_assign_unique") || strings.Contains(err.Error(), "duplicate") {
			return nil, ErrAssignmentExists
		}
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = 'representative' ON CONFLICT DO NOTHING`, in.UserID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.getAssignment(ctx, id)
}

// Revoke deactivates an assignment and drops the 'representative' role when the
// user has no remaining active assignments.
func (s *RepresentativeStore) Revoke(ctx context.Context, assignmentID int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
		UPDATE representative_assignments SET active = FALSE, revoked_at = now()
		WHERE id = $1 AND active RETURNING user_id`, assignmentID).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	var remaining int
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM representative_assignments WHERE user_id = $1 AND active`, userID).Scan(&remaining); err != nil {
		return err
	}
	if remaining == 0 {
		if _, err := tx.Exec(ctx, `
			DELETE FROM user_roles WHERE user_id = $1
			AND role_id = (SELECT id FROM roles WHERE name = 'representative')`, userID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

const repAssignmentSelect = `
	SELECT ra.id, ra.user_id::text, COALESCE(u.display_name,''), COALESCE(u.email,''), ra.kind,
		COALESCE(ra.ac_id,0), COALESCE(ac.name,''), COALESCE(ra.pc_id,0), COALESCE(pc.name,''),
		COALESCE(ra.display_label,''), ra.created_at
	FROM representative_assignments ra
	LEFT JOIN users u ON u.id = ra.user_id
	LEFT JOIN assembly_constituencies ac ON ac.id = ra.ac_id
	LEFT JOIN parliamentary_constituencies pc ON pc.id = ra.pc_id`

func scanRepAssignment(row interface{ Scan(...any) error }) (RepAssignment, error) {
	var a RepAssignment
	err := row.Scan(&a.ID, &a.UserID, &a.UserName, &a.UserEmail, &a.Kind,
		&a.ACID, &a.ACName, &a.PCID, &a.PCName, &a.DisplayLabel, &a.CreatedAt)
	return a, err
}

func (s *RepresentativeStore) getAssignment(ctx context.Context, id int) (*RepAssignment, error) {
	a, err := scanRepAssignment(s.pool.QueryRow(ctx, repAssignmentSelect+" WHERE ra.id = $1", id))
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *RepresentativeStore) ListAll(ctx context.Context) ([]RepAssignment, error) {
	return s.query(ctx, repAssignmentSelect+" WHERE ra.active ORDER BY ra.created_at DESC")
}

func (s *RepresentativeStore) ListForUser(ctx context.Context, userID string) ([]RepAssignment, error) {
	return s.query(ctx, repAssignmentSelect+" WHERE ra.active AND ra.user_id = $1 ORDER BY ra.created_at DESC", userID)
}

func (s *RepresentativeStore) query(ctx context.Context, q string, args ...any) ([]RepAssignment, error) {
	rows, err := s.pool.Query(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []RepAssignment
	for rows.Next() {
		a, err := scanRepAssignment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}

// CanActOnIssue reports whether the user represents the issue's constituency
// (MLA → same AC; MP → the issue's district belongs to the MP's PC).
func (s *RepresentativeStore) CanActOnIssue(ctx context.Context, userID string, issueID int) (*RepAssignment, bool, error) {
	a, err := scanRepAssignment(s.pool.QueryRow(ctx, repAssignmentSelect+`
		JOIN issues i ON i.id = $2
		WHERE ra.active AND ra.user_id = $1
			AND (
				(ra.kind = 'mla' AND ra.ac_id = i.ac_id)
				OR (ra.kind = 'mp' AND EXISTS (SELECT 1 FROM pc_districts pd WHERE pd.pc_id = ra.pc_id AND pd.district_id = i.district_id))
			)
		LIMIT 1`, userID, issueID))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, false, nil
		}
		return nil, false, err
	}
	return &a, true, nil
}
