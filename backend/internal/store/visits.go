package store

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// SeenBefore is what a browser says about its own previous visit. It is sent on
// the first visit of a day only, so the counts are devices per day.
type SeenBefore string

const (
	SeenNever SeenBefore = "never" // no earlier visit remembered
	SeenWeek  SeenBefore = "week"  // last here 1–7 days ago
	SeenMonth SeenBefore = "month" // last here 8–30 days ago
	SeenOlder SeenBefore = "older" // last here more than 30 days ago
)

// visitSeenColumn maps an answer to its counter column; anything else (the
// apps, blocked storage, a second visit the same day) counts nowhere.
var visitSeenColumn = map[SeenBefore]string{
	SeenNever: "seen_never", SeenWeek: "seen_week", SeenMonth: "seen_month", SeenOlder: "seen_older",
}

// VisitWeek is one Monday-to-Sunday week of the visit counters, for staff.
type VisitWeek struct {
	WeekStart string `json:"weekStart"`
	Visitors  int64  `json:"visitors"` // sum of daily uniques
	Visits    int64  `json:"visits"`
	New       int64  `json:"new"`
	Week      int64  `json:"returnedWithinWeek"`
	Month     int64  `json:"returnedWithinMonth"`
	Older     int64  `json:"returnedLater"`
}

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
// an identifier on the device. "Unique" therefore means unique-per-day: the same
// person returning on another day is, by design, not re-identified.
//
// Whether people come back is counted separately (see SeenBefore): the browser
// keeps only the date of its own last visit and sends a coarse answer, never the
// date and nothing that tells two devices apart.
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
		);
		-- Returning visitors: plain per-day totals, no per-visitor row.
		ALTER TABLE visit_daily ADD COLUMN IF NOT EXISTS seen_never BIGINT NOT NULL DEFAULT 0;
		ALTER TABLE visit_daily ADD COLUMN IF NOT EXISTS seen_week  BIGINT NOT NULL DEFAULT 0;
		ALTER TABLE visit_daily ADD COLUMN IF NOT EXISTS seen_month BIGINT NOT NULL DEFAULT 0;
		ALTER TABLE visit_daily ADD COLUMN IF NOT EXISTS seen_older BIGINT NOT NULL DEFAULT 0;`)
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

// Digest returns today's date and the one-way digest of a visitor, to count one
// person once a day. purpose keeps the digests of different counters apart.
func (s *VisitStore) Digest(ctx context.Context, ip, userAgent string, purpose ...string) (string, []byte, error) {
	day := time.Now().UTC().Format("2006-01-02")
	salt, err := s.daySalt(ctx, day)
	if err != nil {
		return "", nil, err
	}
	h := sha256.New()
	h.Write(salt)
	h.Write([]byte(ip))
	h.Write([]byte{0}) // separator so ip+ua boundaries are unambiguous
	h.Write([]byte(userAgent))
	for _, p := range purpose {
		h.Write([]byte{0})
		h.Write([]byte(p))
	}
	return day, h.Sum(nil), nil
}

// Record registers one visit and reports whether it was a new unique visitor for
// the day. ip and userAgent are used ONLY to compute the salted one-way digest
// and are never stored. seen is the browser's own answer; unknown values are
// ignored.
func (s *VisitStore) Record(ctx context.Context, ip, userAgent string, seen SeenBefore) (bool, error) {
	day, digest, err := s.Digest(ctx, ip, userAgent)
	if err != nil {
		return false, err
	}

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
	if err != nil {
		return isUnique, err
	}
	if col, ok := visitSeenColumn[seen]; ok {
		_, err = s.pool.Exec(ctx, `UPDATE visit_daily SET `+col+` = `+col+` + 1 WHERE day = $1`, day)
	}
	return isUnique, err
}

// Weeks returns the last n weeks of counters, newest first.
func (s *VisitStore) Weeks(ctx context.Context, n int) ([]VisitWeek, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT to_char(date_trunc('week', day), 'YYYY-MM-DD'),
		       SUM(uniques)::bigint, SUM(hits)::bigint, SUM(seen_never)::bigint,
		       SUM(seen_week)::bigint, SUM(seen_month)::bigint, SUM(seen_older)::bigint
		FROM visit_daily GROUP BY 1 ORDER BY 1 DESC LIMIT $1`, n)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []VisitWeek{}
	for rows.Next() {
		var w VisitWeek
		if err := rows.Scan(&w.WeekStart, &w.Visitors, &w.Visits, &w.New, &w.Week, &w.Month, &w.Older); err != nil {
			return nil, err
		}
		out = append(out, w)
	}
	return out, rows.Err()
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
