package ratelimit

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresBackend is a replica-safe fixed-window rate-limit store. All API
// replicas share one Postgres counter, so the configured limit holds for the
// whole cluster rather than per-process. An atomic upsert makes each hit
// race-free.
type PostgresBackend struct {
	pool *pgxpool.Pool
}

// UsePostgres ensures the schema, installs the Postgres backend for all limiters,
// and starts a background sweeper that prunes stale windows.
func UsePostgres(ctx context.Context, pool *pgxpool.Pool) error {
	b := &PostgresBackend{pool: pool}
	if err := b.ensureSchema(ctx); err != nil {
		return err
	}
	UseBackend(b)
	go b.sweep(ctx)
	return nil
}

func (b *PostgresBackend) ensureSchema(ctx context.Context) error {
	_, err := b.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS rate_limits (
			limiter_id   BIGINT NOT NULL,
			client_key   TEXT NOT NULL,
			window_start BIGINT NOT NULL,
			count        INTEGER NOT NULL DEFAULT 0,
			PRIMARY KEY (limiter_id, client_key, window_start)
		);
		CREATE INDEX IF NOT EXISTS idx_rate_limits_window ON rate_limits (window_start);`)
	return err
}

// Allow records a hit for the current fixed window and reports whether the
// caller is within limit. The window is aligned to multiples of `window` so all
// replicas agree on the boundary without coordination.
func (b *PostgresBackend) Allow(ctx context.Context, limiterID uint64, key string, limit int, window time.Duration) (bool, error) {
	winSecs := int64(window.Seconds())
	if winSecs <= 0 {
		winSecs = 60
	}
	windowStart := (time.Now().Unix() / winSecs) * winSecs
	var count int
	err := b.pool.QueryRow(ctx, `
		INSERT INTO rate_limits (limiter_id, client_key, window_start, count)
		VALUES ($1, $2, $3, 1)
		ON CONFLICT (limiter_id, client_key, window_start)
		DO UPDATE SET count = rate_limits.count + 1
		RETURNING count`, int64(limiterID), key, windowStart).Scan(&count)
	if err != nil {
		return false, err
	}
	return count <= limit, nil
}

// sweep periodically deletes windows older than an hour so the table stays small.
func (b *PostgresBackend) sweep(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Minute)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			cutoff := time.Now().Add(-time.Hour).Unix()
			if _, err := b.pool.Exec(ctx, `DELETE FROM rate_limits WHERE window_start < $1`, cutoff); err != nil {
				log.Printf("ratelimit: sweep: %v", err)
			}
		}
	}
}
