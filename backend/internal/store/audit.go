package store

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// AuditEntry is one privileged action recorded for accountability.
type AuditEntry struct {
	ID        int64     `json:"id"`
	ActorID   string    `json:"actorId"`
	ActorName string    `json:"actorName,omitempty"`
	Action    string    `json:"action"` // "METHOD /route" pattern
	Target    string    `json:"target,omitempty"`
	IPHash    string    `json:"ipHash,omitempty"`
	Status    int       `json:"status"`
	CreatedAt time.Time `json:"createdAt"`
}

// AuditStore records and reads the admin-access audit log: every privileged
// mutation (admin / official / representative) is appended here so misuse of
// elevated access is reviewable — a baseline requirement for official adoption.
// The client IP is stored only as a salted hash, never raw.
type AuditStore struct {
	pool *pgxpool.Pool
}

func NewAuditStore(pool *pgxpool.Pool) *AuditStore { return &AuditStore{pool: pool} }

func (s *AuditStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS audit_log (
			id         BIGSERIAL PRIMARY KEY,
			actor_id   UUID REFERENCES users (id) ON DELETE SET NULL,
			actor_name TEXT NOT NULL DEFAULT '',
			action     TEXT NOT NULL,
			target     TEXT NOT NULL DEFAULT '',
			ip_hash    TEXT NOT NULL DEFAULT '',
			status     INTEGER NOT NULL DEFAULT 0,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_audit_log_created ON audit_log (created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_audit_log_actor ON audit_log (actor_id);`)
	return err
}

// Record appends one entry. Best-effort: a logging failure must never block the
// underlying privileged action.
func (s *AuditStore) Record(ctx context.Context, e AuditEntry) error {
	var actorID any
	if e.ActorID != "" {
		actorID = e.ActorID
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO audit_log (actor_id, actor_name, action, target, ip_hash, status)
		VALUES ($1, $2, $3, $4, $5, $6)`,
		actorID, e.ActorName, e.Action, e.Target, e.IPHash, e.Status)
	return err
}

// List returns the most recent audit entries (admin review).
func (s *AuditStore) List(ctx context.Context, limit, offset int) ([]AuditEntry, error) {
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, COALESCE(actor_id::text,''), COALESCE(actor_name,''), action,
		       COALESCE(target,''), COALESCE(ip_hash,''), status, created_at
		FROM audit_log
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2`, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []AuditEntry
	for rows.Next() {
		var e AuditEntry
		if err := rows.Scan(&e.ID, &e.ActorID, &e.ActorName, &e.Action, &e.Target, &e.IPHash, &e.Status, &e.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, e)
	}
	return out, rows.Err()
}
