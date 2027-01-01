package store

import (
	"context"
	"encoding/json"
	"errors"
	"sync"
	"time"

	"github.com/jackc/pgx/v5"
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
		);
		-- What a notice says about each post: degree, age, pay. Every reading is
		-- kept; the last one counts, while the notice is the one that was read.
		CREATE TABLE IF NOT EXISTS job_readings (
			id         BIGSERIAL PRIMARY KEY,
			notice_id  TEXT NOT NULL REFERENCES job_notices (id),
			notice_key TEXT NOT NULL,
			kind       TEXT NOT NULL CHECK (kind IN ('posts', 'not-job', 'unreadable')),
			body       JSONB NOT NULL,
			read_by    TEXT NOT NULL,
			read_at    TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_job_readings_notice ON job_readings (notice_id, id DESC);`)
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
	// Reading is what the notice says; nil when it was not read, or has changed since.
	Reading *jobdata.Reading
}

// use applies a reading: the last day printed in the notice wins over the web page's.
func (r *JobRow) use(reading *jobdata.Reading) {
	r.Reading = reading
	if reading.LastDate != "" {
		r.LastDate, r.LastTime = reading.LastDate, reading.LastTime
	}
	if names := reading.Named(); len(names) > 0 {
		r.Posts = names
	}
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
	listed, err := s.listed(ctx)
	if err != nil {
		return nil, err
	}
	for _, l := range listed {
		if l.reading != nil && l.readKey == l.Notice.Key() {
			if l.reading.Kind == jobdata.ReadNotJob {
				continue
			}
			l.use(l.reading)
		}
		out.Notices = append(out.Notices, l.JobRow)
	}
	s.board, s.until = out, time.Now().Add(5*time.Minute)
	return out, nil
}

type listedJob struct {
	JobRow
	reading *jobdata.Reading // the last one, even of an older text
	readKey string
}

// listed are all notices on the offices' pages with their last reading.
func (s *JobStore) listed(ctx context.Context) ([]listedJob, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT n.body, n.first_seen, r.body, coalesce(r.notice_key, '')
		FROM job_notices n
		LEFT JOIN LATERAL (SELECT body, notice_key FROM job_readings WHERE notice_id = n.id ORDER BY id DESC LIMIT 1) r ON true
		WHERE n.gone_at IS NULL ORDER BY n.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []listedJob
	for rows.Next() {
		var body, reading []byte
		var l listedJob
		if err := rows.Scan(&body, &l.FirstSeen, &reading, &l.readKey); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(body, &l.Notice); err != nil {
			return nil, err
		}
		if reading != nil {
			if err := json.Unmarshal(reading, &l.reading); err != nil {
				return nil, err
			}
		}
		out = append(out, l)
	}
	return out, rows.Err()
}

// JobToRead is a notice that one can apply for, or will be able to, and whose
// present text nobody has read.
type JobToRead struct {
	Key     string           `json:"key"` // send it back with the reading
	Notice  jobdata.Notice   `json:"notice"`
	Reading *jobdata.Reading `json:"reading,omitempty"` // of an older text, or any with all
}

// ToRead lists the open notices without a reading; all adds those that have one.
func (s *JobStore) ToRead(ctx context.Context, now string, all bool) ([]JobToRead, error) {
	listed, err := s.listed(ctx)
	out := []JobToRead{}
	for _, l := range listed {
		if key := l.Notice.Key(); l.Open(now) && (all || l.reading == nil || l.readKey != key) {
			out = append(out, JobToRead{Key: key, Notice: l.Notice, Reading: l.reading})
		}
	}
	return out, err
}

var (
	ErrJobNotFound = errors.New("no such notice on the office's page")
	ErrJobChanged  = errors.New("the office has changed the notice since; read it again")
)

// SaveReading keeps what a notice says. key is that of the text that was read.
func (s *JobStore) SaveReading(ctx context.Context, id, key string, r *jobdata.Reading, by string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	var body []byte
	err = tx.QueryRow(ctx, `SELECT body FROM job_notices WHERE id = $1 AND gone_at IS NULL FOR SHARE`, id).Scan(&body)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrJobNotFound
	}
	if err != nil {
		return err
	}
	var n jobdata.Notice
	if err := json.Unmarshal(body, &n); err != nil {
		return err
	}
	if n.Key() != key {
		return ErrJobChanged
	}
	if err := r.Check(&n); err != nil {
		return &JobReadingError{err}
	}
	if body, err = json.Marshal(r); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO job_readings (notice_id, notice_key, kind, body, read_by) VALUES ($1, $2, $3, $4, $5)`, id, key, r.Kind, body, by); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.forget()
	return nil
}

// JobReadingError says what is wrong with a reading.
type JobReadingError struct{ error }
