package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PoliceActionLog is one audit entry for a police officer's action on an issue.
type PoliceActionLog struct {
	ID           int       `json:"id"`
	IssueID      int       `json:"issueId"`
	UserID       string    `json:"userId"`
	AssignmentID *int      `json:"assignmentId,omitempty"`
	Action       string    `json:"action"` // acknowledged | in_progress | action_taken | resolved
	FirRef       string    `json:"firRef"`
	Note         string    `json:"note"`
	CreatedAt    time.Time `json:"createdAt"`
}

// PoliceActionLogStore manages the police_action_log audit table.
type PoliceActionLogStore struct {
	pool *pgxpool.Pool
}

func NewPoliceActionLogStore(pool *pgxpool.Pool) *PoliceActionLogStore {
	return &PoliceActionLogStore{pool: pool}
}

// EnsureSchema creates the police_action_log table and its indexes, and
// extends the issue_updates.update_type CHECK to include 'police_action'.
// The table is append-only — rows are never updated or deleted, only inserted.
func (s *PoliceActionLogStore) EnsureSchema(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS police_action_log (
			id            SERIAL PRIMARY KEY,
			issue_id      INTEGER NOT NULL REFERENCES issues (id) ON DELETE CASCADE,
			user_id       UUID NOT NULL,
			assignment_id INTEGER NULL REFERENCES police_assignments (id) ON DELETE SET NULL,
			action        TEXT NOT NULL,
			fir_ref       TEXT NOT NULL DEFAULT '',
			note          TEXT NOT NULL DEFAULT '',
			created_at    TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_pal_issue   ON police_action_log (issue_id, created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_pal_user    ON police_action_log (user_id, created_at DESC);`); err != nil {
		return err
	}
	// The issue_updates.update_type CHECK is owned centrally by the issue store
	// (store/issues.go), which lists 'police_action' — no longer rebuilt here.
	return nil
}

// ListForIssue returns all audit log entries for an issue, newest first.
func (s *PoliceActionLogStore) ListForIssue(ctx context.Context, issueID int) ([]PoliceActionLog, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, issue_id, user_id::text, assignment_id, action,
			COALESCE(fir_ref,''), COALESCE(note,''), created_at
		FROM police_action_log
		WHERE issue_id = $1
		ORDER BY created_at DESC`, issueID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []PoliceActionLog
	for rows.Next() {
		var l PoliceActionLog
		if err := rows.Scan(&l.ID, &l.IssueID, &l.UserID, &l.AssignmentID, &l.Action,
			&l.FirRef, &l.Note, &l.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, l)
	}
	return items, rows.Err()
}
