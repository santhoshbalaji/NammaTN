package store

import (
	"context"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/damdata"
)

// DamStore keeps the daily storage report of the Water Resources Department,
// one row per dam and day.
type DamStore struct {
	pool *pgxpool.Pool

	mu     sync.Mutex
	latest *DamDay
	until  time.Time
}

func NewDamStore(pool *pgxpool.Pool) *DamStore { return &DamStore{pool: pool} }

func (s *DamStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS dam_levels (
			dam           TEXT NOT NULL,
			day           DATE NOT NULL,
			level_ft      DOUBLE PRECISION NOT NULL,
			full_ft       DOUBLE PRECISION NOT NULL,
			storage_mcft  DOUBLE PRECISION NOT NULL,
			capacity_mcft DOUBLE PRECISION NOT NULL,
			PRIMARY KEY (dam, day)
		);
		CREATE INDEX IF NOT EXISTS idx_dam_levels_day ON dam_levels (day);
		-- Every day we asked for; dams = 0 when no report was published.
		CREATE TABLE IF NOT EXISTS dam_reports (
			day     DATE PRIMARY KEY,
			dams    INTEGER NOT NULL,
			read_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);`)
	return err
}

// Save keeps one day's report; readings may be empty when none was published.
func (s *DamStore) Save(ctx context.Context, day time.Time, rs []damdata.Reading) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	d := day.Format(time.DateOnly)
	for _, r := range rs {
		if _, err := tx.Exec(ctx, `
			INSERT INTO dam_levels (dam, day, level_ft, full_ft, storage_mcft, capacity_mcft)
			VALUES ($1, $2::date, $3, $4, $5, $6)
			ON CONFLICT (dam, day) DO UPDATE SET level_ft = EXCLUDED.level_ft, full_ft = EXCLUDED.full_ft,
				storage_mcft = EXCLUDED.storage_mcft, capacity_mcft = EXCLUDED.capacity_mcft`,
			r.Dam, d, r.LevelFt, r.FullFt, r.StorageMcft, r.CapacityMcft); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO dam_reports (day, dams) VALUES ($1::date, $2)
		ON CONFLICT (day) DO UPDATE SET dams = EXCLUDED.dams, read_at = now()`, d, len(rs)); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.mu.Lock()
	s.latest = nil
	s.mu.Unlock()
	return nil
}

// MissingDays lists the days from..to (YYYY-MM-DD) never asked for, newest first.
func (s *DamStore) MissingDays(ctx context.Context, from, to string) ([]time.Time, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT g::date FROM generate_series($1::date, $2::date, interval '1 day') g
		WHERE NOT EXISTS (SELECT 1 FROM dam_reports r WHERE r.day = g::date)
		ORDER BY g DESC`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []time.Time
	for rows.Next() {
		var d time.Time
		if err := rows.Scan(&d); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

// DamLevel is a dam's newest reading, with an earlier day to compare with.
type DamLevel struct {
	Dam          string   `json:"slug"`
	Day          string   `json:"day"`
	LevelFt      float64  `json:"levelFt"`
	FullFt       float64  `json:"fullFt,omitempty"`
	StorageMcft  float64  `json:"storageMcft"`
	CapacityMcft float64  `json:"capacityMcft"`
	Pct          float64  `json:"pct"`                 // of the capacity
	ChangeFt     *float64 `json:"changeFt,omitempty"`  // since the report before
	LastYear     *float64 `json:"lastYear,omitempty"`  // percent on the same day a year ago
	BeforePct    *float64 `json:"beforePct,omitempty"` // percent in the report before
	Peak14       *float64 `json:"-"`                   // highest percent in the 14 days before
}

// DamDay is the newest report: every dam it or the week before it holds.
type DamDay struct {
	Day  string
	Dams map[string]*DamLevel
}

// Latest returns the newest report, held in memory for ten minutes. nil when
// nothing has been read yet. A dam the newest report leaves out keeps its last
// reading for up to a week, with its own date.
func (s *DamStore) Latest(ctx context.Context) (*DamDay, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.latest != nil && time.Now().Before(s.until) {
		return s.latest, nil
	}
	rows, err := s.pool.Query(ctx, `
		WITH top AS (SELECT max(day) AS day FROM dam_levels),
		cur AS (
			SELECT DISTINCT ON (l.dam) l.* FROM dam_levels l, top
			WHERE l.day > top.day - 7 ORDER BY l.dam, l.day DESC
		)
		SELECT c.dam, c.day::text, c.level_ft, c.full_ft, c.storage_mcft, c.capacity_mcft,
		       c.level_ft - p.level_ft, 100 * p.storage_mcft / p.capacity_mcft,
		       (SELECT 100 * y.storage_mcft / y.capacity_mcft FROM dam_levels y
		         WHERE y.dam = c.dam AND y.day BETWEEN c.day - interval '1 year' - interval '3 days' AND c.day - interval '1 year' + interval '3 days'
		         ORDER BY abs(y.day - (c.day - interval '1 year')::date), y.day DESC LIMIT 1),
		       (SELECT max(100 * w.storage_mcft / w.capacity_mcft) FROM dam_levels w
		         WHERE w.dam = c.dam AND w.day < c.day AND w.day >= c.day - 14),
		       (SELECT day::text FROM top)
		FROM cur c
		LEFT JOIN LATERAL (
			SELECT * FROM dam_levels b WHERE b.dam = c.dam AND b.day < c.day AND b.day >= c.day - 3
			ORDER BY b.day DESC LIMIT 1
		) p ON TRUE`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := &DamDay{Dams: map[string]*DamLevel{}}
	for rows.Next() {
		var l DamLevel
		if err := rows.Scan(&l.Dam, &l.Day, &l.LevelFt, &l.FullFt, &l.StorageMcft, &l.CapacityMcft,
			&l.ChangeFt, &l.BeforePct, &l.LastYear, &l.Peak14, &out.Day); err != nil {
			return nil, err
		}
		l.Pct = 100 * l.StorageMcft / l.CapacityMcft
		out.Dams[l.Dam] = &l
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(out.Dams) == 0 {
		return nil, nil
	}
	s.latest, s.until = out, time.Now().Add(10*time.Minute)
	return out, nil
}

// DamPoint is one day of a dam's history.
type DamPoint struct {
	Day         string  `json:"day"`
	LevelFt     float64 `json:"levelFt"`
	StorageMcft float64 `json:"storageMcft"`
}

// History returns a dam's readings since a day, oldest first.
func (s *DamStore) History(ctx context.Context, dam, since string) ([]DamPoint, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT day::text, level_ft, storage_mcft FROM dam_levels
		WHERE dam = $1 AND day >= $2::date ORDER BY day`, dam, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DamPoint{}
	for rows.Next() {
		var p DamPoint
		if err := rows.Scan(&p.Day, &p.LevelFt, &p.StorageMcft); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
