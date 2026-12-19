package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// VisitStats is the public, aggregate visitor count. It contains only numbers —
// never any personal data.
type VisitStats struct {
	TotalVisitors int64 `json:"totalVisitors"` // cumulative daily-unique visitors
	TodayVisitors int64 `json:"todayVisitors"` // unique visitors so far today
	TotalVisits   int64 `json:"totalVisits"`   // cumulative sessions (hits)
}

// VisitStore counts unique visitors WITHOUT storing any personal data.
//
// Privacy model — the cookieless "salted hash" approach used by privacy-first
// analytics (e.g. Plausible/Fathom): for each visit we compute
//
//	SHA-256(daily_salt || ip || user_agent)
//
// and store only that one-way digest, purely to de-duplicate visitors within a
// single day. The salt is random per day; the per-visitor digests are pruned
// once the day rolls over. So the digests are never reversible to an IP and
// cannot be correlated across days. We never persist the IP, the user agent, or
// a cookie/identifier on the device. "Unique" therefore means unique-per-day:
// the same person returning on another day is, by design, not re-identified.
type VisitStore struct {
	pool *pgxpool.Pool

	mu      sync.Mutex
	saltDay string
	salt    []byte
}

func NewVisitStore(pool *pgxpool.Pool) *VisitStore {
	return &VisitStore{pool: pool}
}

// EnsureSchema creates the visit tables if absent (existing DB volumes bootstrap
// here; db/init SQL only runs on a fresh volume).
func (s *VisitStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS visit_daily (
			day     DATE PRIMARY KEY,
			uniques BIGINT NOT NULL DEFAULT 0,
			hits    BIGINT NOT NULL DEFAULT 0
		);
		-- Random per-day salt; rows older than the current day are pruned, making
		-- the stored visitor digests permanently un-correlatable.
		CREATE TABLE IF NOT EXISTS visit_salts (
			day  DATE PRIMARY KEY,
			salt BYTEA NOT NULL
		);
		-- One one-way digest per unique visitor per day, used only for de-dup.
		-- Contains no personal data and is pruned the moment the day rolls over.
		CREATE TABLE IF NOT EXISTS visit_seen (
			day          DATE NOT NULL,
			visitor_hash BYTEA NOT NULL,
			PRIMARY KEY (day, visitor_hash)
		);`)
	return err
}

// daySalt returns today's random salt, generating + persisting it on first use
// of the day and pruning the previous day's digests and salts. Cached in memory
// so the common path makes no extra query.
func (s *VisitStore) daySalt(ctx context.Context, day string) ([]byte, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.saltDay == day && len(s.salt) > 0 {
		return s.salt, nil
	}

	fresh := make([]byte, 32)
	if _, err := rand.Read(fresh); err != nil {
		return nil, err
	}
	// Only the first writer of the day wins; everyone then reads the same salt.
	if _, err := s.pool.Exec(ctx,
		`INSERT INTO visit_salts (day, salt) VALUES ($1, $2) ON CONFLICT (day) DO NOTHING`,
		day, fresh); err != nil {
		return nil, err
	}
	var salt []byte
	if err := s.pool.QueryRow(ctx, `SELECT salt FROM visit_salts WHERE day = $1`, day).Scan(&salt); err != nil {
		return nil, err
	}
	s.saltDay, s.salt = day, salt

	// Day rolled over: drop stale per-visitor digests/salts (only today is needed
	// for de-dup). Best-effort — a failed prune must not break counting.
	_, _ = s.pool.Exec(ctx, `DELETE FROM visit_seen WHERE day < $1`, day)
	_, _ = s.pool.Exec(ctx, `DELETE FROM visit_salts WHERE day < $1`, day)
	return salt, nil
}

// Record registers one visit and reports whether it was a new unique visitor for
// the day. ip and userAgent are used ONLY to compute the salted one-way digest
// and are never stored.
func (s *VisitStore) Record(ctx context.Context, ip, userAgent string) (bool, error) {
	day := time.Now().UTC().Format("2006-01-02")
	salt, err := s.daySalt(ctx, day)
	if err != nil {
		return false, err
	}

	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(ip))
	h.Write([]byte{0}) // separator so ip+ua boundaries are unambiguous
	h.Write([]byte(userAgent))
	digest := h.Sum(nil)

	tag, err := s.pool.Exec(ctx,
		`INSERT INTO visit_seen (day, visitor_hash) VALUES ($1, $2) ON CONFLICT DO NOTHING`,
		day, digest)
	if err != nil {
		return false, err
	}
	isUnique := tag.RowsAffected() == 1

	uniqInc := 0
	if isUnique {
		uniqInc = 1
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO visit_daily (day, uniques, hits) VALUES ($1, $2, 1)
		ON CONFLICT (day) DO UPDATE
			SET uniques = visit_daily.uniques + EXCLUDED.uniques,
			    hits    = visit_daily.hits + 1`,
		day, uniqInc)
	return isUnique, err
}

// Stats returns the aggregate visitor counts (numbers only, no personal data).
func (s *VisitStore) Stats(ctx context.Context) (VisitStats, error) {
	day := time.Now().UTC().Format("2006-01-02")
	var st VisitStats
	err := s.pool.QueryRow(ctx, `
		SELECT COALESCE(SUM(uniques), 0)::bigint,
		       COALESCE(SUM(hits), 0)::bigint,
		       COALESCE((SELECT uniques FROM visit_daily WHERE day = $1::date), 0)::bigint
		FROM visit_daily`, day).Scan(&st.TotalVisitors, &st.TotalVisits, &st.TodayVisitors)
	return st, err
}
