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
	ErrPoliceAssignmentExists = errors.New("this user already has that police assignment")
)

// PoliceAssignment links a user to a specific police scope (station, unit, wing,
// or state-level). Officers can comment and be routed to issues in their scope.
type PoliceAssignment struct {
	ID           int        `json:"id"`
	UserID       string     `json:"userId"`
	UserName     string     `json:"userName,omitempty"`
	UserEmail    string     `json:"userEmail,omitempty"`
	Scope        string     `json:"scope"`
	StationID    *int       `json:"stationId,omitempty"`
	StationName  string     `json:"stationName,omitempty"`
	UnitID       *int       `json:"unitId,omitempty"`
	UnitName     string     `json:"unitName,omitempty"`
	WingSlug     string     `json:"wingSlug"`
	RankLabel    string     `json:"rankLabel"`
	DisplayLabel string     `json:"displayLabel"`
	Active       bool       `json:"active"`
	CreatedBy    *string    `json:"createdBy,omitempty"`
	CreatedAt    time.Time  `json:"createdAt"`
	RevokedAt    *time.Time `json:"revokedAt,omitempty"`
}

// AssignPoliceInput is the validated payload to promote + scope a police officer.
type AssignPoliceInput struct {
	UserID       string
	Scope        string
	StationID    *int
	UnitID       *int
	WingSlug     string
	RankLabel    string
	DisplayLabel string
	CreatedBy    string
}

// PoliceAssignmentStore manages police officer role assignments.
type PoliceAssignmentStore struct {
	pool *pgxpool.Pool
}

func NewPoliceAssignmentStore(pool *pgxpool.Pool) *PoliceAssignmentStore {
	return &PoliceAssignmentStore{pool: pool}
}

// EnsureSchema creates the police_assignments table and associated indexes.
func (s *PoliceAssignmentStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS police_assignments (
			id            SERIAL PRIMARY KEY,
			user_id       UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			scope         TEXT NOT NULL CHECK (scope IN ('station', 'unit', 'wing', 'state')),
			station_id    INTEGER REFERENCES police_stations (id) ON DELETE SET NULL,
			unit_id       INTEGER REFERENCES police_units (id) ON DELETE SET NULL,
			wing_slug     TEXT NOT NULL DEFAULT '',
			rank_label    TEXT NOT NULL DEFAULT '',
			display_label TEXT NOT NULL DEFAULT '',
			active        BOOLEAN NOT NULL DEFAULT TRUE,
			created_by    UUID REFERENCES users (id) ON DELETE SET NULL,
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
			revoked_at    TIMESTAMPTZ
		);
		CREATE UNIQUE INDEX IF NOT EXISTS idx_police_assign_unique
			ON police_assignments (
				user_id,
				scope,
				COALESCE(station_id, 0),
				COALESCE(unit_id, 0),
				COALESCE(NULLIF(wing_slug, ''), '')
			) WHERE active;
		CREATE INDEX IF NOT EXISTS idx_police_assign_user    ON police_assignments (user_id) WHERE active;
		CREATE INDEX IF NOT EXISTS idx_police_assign_station ON police_assignments (station_id) WHERE active;
		CREATE INDEX IF NOT EXISTS idx_police_assign_unit    ON police_assignments (unit_id) WHERE active;
		CREATE INDEX IF NOT EXISTS idx_police_assign_wing    ON police_assignments (wing_slug) WHERE active AND wing_slug <> '';`)
	return err
}

// Assign promotes a user to the police role scoped to a station / unit / wing /
// state and inserts the assignment. Idempotent role grant; rejects duplicate
// active assignments for the same scope target.
func (s *PoliceAssignmentStore) Assign(ctx context.Context, in AssignPoliceInput) (*PoliceAssignment, error) {
	// Validate scope.
	scope := strings.TrimSpace(in.Scope)
	switch scope {
	case "station", "unit", "wing", "state":
	default:
		return nil, errors.New("scope must be one of: station, unit, wing, state")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Validate station_id when scope is station.
	if scope == "station" && in.StationID != nil {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM police_stations WHERE id = $1)`, *in.StationID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrNotFound
		}
	}

	// Validate unit_id when scope is unit.
	if scope == "unit" && in.UnitID != nil {
		var exists bool
		if err := tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM police_units WHERE id = $1)`, *in.UnitID).Scan(&exists); err != nil {
			return nil, err
		}
		if !exists {
			return nil, ErrNotFound
		}
	}

	// Resolve display label from target names when not explicitly provided.
	label := strings.TrimSpace(in.DisplayLabel)
	if label == "" {
		switch scope {
		case "station":
			if in.StationID != nil {
				var name string
				_ = tx.QueryRow(ctx, `SELECT COALESCE(name,'') FROM police_stations WHERE id = $1`, *in.StationID).Scan(&name)
				label = name
			}
		case "unit":
			if in.UnitID != nil {
				var name string
				_ = tx.QueryRow(ctx, `SELECT COALESCE(name,'') FROM police_units WHERE id = $1`, *in.UnitID).Scan(&name)
				label = name
			}
		case "wing":
			label = strings.TrimSpace(in.WingSlug)
		case "state":
			label = "Tamil Nadu Police"
		}
		if rank := strings.TrimSpace(in.RankLabel); rank != "" && label != "" {
			label = rank + " — " + label
		}
	}

	var createdBy any
	if in.CreatedBy != "" {
		createdBy = in.CreatedBy
	}

	var id int
	err = tx.QueryRow(ctx, `
		INSERT INTO police_assignments (user_id, scope, station_id, unit_id, wing_slug, rank_label, display_label, created_by)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
		RETURNING id`,
		in.UserID, scope, in.StationID, in.UnitID,
		strings.TrimSpace(in.WingSlug), strings.TrimSpace(in.RankLabel),
		label, createdBy).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "idx_police_assign_unique") || strings.Contains(err.Error(), "duplicate") {
			return nil, ErrPoliceAssignmentExists
		}
		return nil, err
	}

	// Grant the 'police' role (idempotent).
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = 'police'
		ON CONFLICT DO NOTHING`, in.UserID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.getAssignment(ctx, id)
}

// Revoke deactivates a police assignment and, when the user has no remaining
// active assignments, drops their 'police' role so the badge stays truthful.
func (s *PoliceAssignmentStore) Revoke(ctx context.Context, assignmentID int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
		UPDATE police_assignments SET active = FALSE, revoked_at = now()
		WHERE id = $1 AND active RETURNING user_id`, assignmentID).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}

	var remaining int
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM police_assignments WHERE user_id = $1 AND active`, userID).Scan(&remaining); err != nil {
		return err
	}
	if remaining == 0 {
		if _, err := tx.Exec(ctx, `
			DELETE FROM user_roles WHERE user_id = $1
			AND role_id = (SELECT id FROM roles WHERE name = 'police')`, userID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

const policeAssignmentSelect = `
	SELECT pa.id, pa.user_id::text, COALESCE(u.display_name,''), COALESCE(u.email,''),
		pa.scope,
		pa.station_id, COALESCE(ps.name,''),
		pa.unit_id, COALESCE(pu.name,''),
		COALESCE(pa.wing_slug,''), COALESCE(pa.rank_label,''),
		COALESCE(pa.display_label,''), pa.active,
		pa.created_by::text, pa.created_at, pa.revoked_at
	FROM police_assignments pa
	LEFT JOIN users          u  ON u.id  = pa.user_id
	LEFT JOIN police_stations ps ON ps.id = pa.station_id
	LEFT JOIN police_units    pu ON pu.id = pa.unit_id`

func scanPoliceAssignment(row interface{ Scan(...any) error }) (PoliceAssignment, error) {
	var a PoliceAssignment
	var createdBy *string
	err := row.Scan(
		&a.ID, &a.UserID, &a.UserName, &a.UserEmail,
		&a.Scope,
		&a.StationID, &a.StationName,
		&a.UnitID, &a.UnitName,
		&a.WingSlug, &a.RankLabel,
		&a.DisplayLabel, &a.Active,
		&createdBy, &a.CreatedAt, &a.RevokedAt,
	)
	if err != nil {
		return a, err
	}
	a.CreatedBy = createdBy
	return a, nil
}

func (s *PoliceAssignmentStore) getAssignment(ctx context.Context, id int) (*PoliceAssignment, error) {
	a, err := scanPoliceAssignment(s.pool.QueryRow(ctx, policeAssignmentSelect+" WHERE pa.id = $1", id))
	if err != nil {
		return nil, err
	}
	return &a, nil
}

// ListAll returns every active police assignment (admin roster).
func (s *PoliceAssignmentStore) ListAll(ctx context.Context) ([]PoliceAssignment, error) {
	return s.queryAssignments(ctx, policeAssignmentSelect+" WHERE pa.active ORDER BY pa.created_at DESC")
}

// ListForUser returns a user's active police assignments.
func (s *PoliceAssignmentStore) ListForUser(ctx context.Context, userID string) ([]PoliceAssignment, error) {
	return s.queryAssignments(ctx, policeAssignmentSelect+" WHERE pa.active AND pa.user_id = $1 ORDER BY pa.created_at DESC", userID)
}

func (s *PoliceAssignmentStore) queryAssignments(ctx context.Context, query string, args ...any) ([]PoliceAssignment, error) {
	rows, err := s.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []PoliceAssignment
	for rows.Next() {
		a, err := scanPoliceAssignment(rows)
		if err != nil {
			return nil, err
		}
		items = append(items, a)
	}
	return items, rows.Err()
}
