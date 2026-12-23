package store

import (
	"context"
	"encoding/json"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/jobdata"
)

// JobStore keeps the government job notices read from the recruiting offices.
type JobStore struct {
	pool *pgxpool.Pool

	mu    sync.Mutex
	board *JobBoard
	until time.Time
}

func NewJobStore(pool *pgxpool.Pool) *JobStore { return &JobStore{pool: pool} }

func (s *JobStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS job_notices (
			id         TEXT PRIMARY KEY,
			source     TEXT NOT NULL,
			body       JSONB NOT NULL,
			first_seen TIMESTAMPTZ NOT NULL DEFAULT now(),
			gone_at    TIMESTAMPTZ
		);
		CREATE INDEX IF NOT EXISTS idx_job_notices_source ON job_notices (source) WHERE gone_at IS NULL;
		-- When each page was last asked for, and last read.
		CREATE TABLE IF NOT EXISTS job_sources (
			source   TEXT PRIMARY KEY,
			tried_at TIMESTAMPTZ NOT NULL,
			read_at  TIMESTAMPTZ,
			error    TEXT NOT NULL DEFAULT ''
		);`)
	return err
}

// Save replaces what a source lists now. A notice that has left the page is
// kept as gone, so that one put back is not taken for a new one.
func (s *JobStore) Save(ctx context.Context, source string, ns []jobdata.Notice) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	ids := make([]string, len(ns))
	for i, n := range ns {
		body, err := json.Marshal(n)
		if err != nil {
			return err
		}
		ids[i] = n.ID
		if _, err := tx.Exec(ctx, `
			INSERT INTO job_notices (id, source, body) VALUES ($1, $2, $3)
			ON CONFLICT (id) DO UPDATE SET body = EXCLUDED.body, gone_at = NULL`, n.ID, source, body); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `
		UPDATE job_notices SET gone_at = now() WHERE source = $1 AND gone_at IS NULL AND NOT id = ANY($2)`, source, ids); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO job_sources (source, tried_at, read_at) VALUES ($1, now(), now())
		ON CONFLICT (source) DO UPDATE SET tried_at = now(), read_at = now(), error = ''`, source); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.forget()
	return nil
}

func (s *JobStore) forget() {
	s.mu.Lock()
	s.board = nil
	s.mu.Unlock()
}

// Failed notes that a source could not be read; its last notices stay.
func (s *JobStore) Failed(ctx context.Context, source, why string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO job_sources (source, tried_at, error) VALUES ($1, now(), left($2, 300))
		ON CONFLICT (source) DO UPDATE SET tried_at = now(), error = EXCLUDED.error`, source, why)
	s.forget()
	return err
}

// TriedAt says when each source was last asked, read or not.
func (s *JobStore) TriedAt(ctx context.Context) (map[string]time.Time, error) {
	rows, err := s.pool.Query(ctx, `SELECT source, tried_at FROM job_sources`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]time.Time{}
	for rows.Next() {
		var k string
		var t time.Time
		if err := rows.Scan(&k, &t); err != nil {
			return nil, err
		}
		out[k] = t
	}
	return out, rows.Err()
}

// JobRow is a notice and when it was first seen here.
type JobRow struct {
	jobdata.Notice
	FirstSeen time.Time
}

// JobBoard is every notice still listed by its office, and the last reading of
// each source. A source never read has no entry.
type JobBoard struct {
	Notices []JobRow
	ReadAt  map[string]time.Time
}

// Board returns the notices, held in memory for five minutes. nil when nothing
// has been read yet.
func (s *JobStore) Board(ctx context.Context) (*JobBoard, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.board != nil && time.Now().Before(s.until) {
		return s.board, nil
	}
	out := &JobBoard{ReadAt: map[string]time.Time{}}
	rows, err := s.pool.Query(ctx, `SELECT source, read_at FROM job_sources WHERE read_at IS NOT NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var k string
		var t time.Time
		if err := rows.Scan(&k, &t); err != nil {
			return nil, err
		}
		out.ReadAt[k] = t
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out.ReadAt) == 0 {
		return nil, nil
	}
	rows, err = s.pool.Query(ctx, `SELECT body, first_seen FROM job_notices WHERE gone_at IS NULL ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var body []byte
		var r JobRow
		if err := rows.Scan(&body, &r.FirstSeen); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(body, &r.Notice); err != nil {
			return nil, err
		}
		out.Notices = append(out.Notices, r)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	s.board, s.until = out, time.Now().Add(5*time.Minute)
	return out, nil
}
