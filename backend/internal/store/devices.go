package store

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/push"
)

// Device is one registered push target for a user.
type Device struct {
	Platform string `json:"platform"`
	Token    string `json:"token"`
}

// DeviceStore is the device-token registry that backs push fan-out: the clients
// register their APNs/FCM token here after the user grants notification
// permission, and we look the tokens up when fanning a notification out.
type DeviceStore struct {
	pool *pgxpool.Pool
}

func NewDeviceStore(pool *pgxpool.Pool) *DeviceStore {
	return &DeviceStore{pool: pool}
}

// EnsureSchema creates the device_tokens table on existing volumes (db/init only
// runs on a fresh volume). The token is globally unique: a single physical
// device has one push token, so a re-registration (possibly under a different
// user after a logout/login) reassigns the existing row rather than duplicating.
func (s *DeviceStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS device_tokens (
			id           BIGSERIAL PRIMARY KEY,
			user_id      UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			platform     TEXT NOT NULL,
			token        TEXT NOT NULL UNIQUE,
			app_version  TEXT NOT NULL DEFAULT '',
			created_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
			last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_device_tokens_user ON device_tokens (user_id);
		ALTER TABLE device_tokens ADD COLUMN IF NOT EXISTS locale TEXT NOT NULL DEFAULT '';`)
	return err
}

// Register upserts a device token for a user. Called whenever the app obtains or
// refreshes its push token. Idempotent: the same token re-registers in place,
// migrating ownership and refreshing last_seen. locale is the app's UI language
// ("ta" | "en" | ""), used to pick Tamil push copy when one exists.
func (s *DeviceStore) Register(ctx context.Context, userID, platform, token, appVersion, locale string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO device_tokens (user_id, platform, token, app_version, locale)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (token) DO UPDATE
		   SET user_id = EXCLUDED.user_id,
		       platform = EXCLUDED.platform,
		       app_version = EXCLUDED.app_version,
		       locale = EXCLUDED.locale,
		       last_seen_at = now()`,
		userID, platform, token, appVersion, locale)
	return err
}

// Delete removes a token, scoped to its owner so a user can only unregister their
// own device (called on logout / when permission is revoked).
func (s *DeviceStore) Delete(ctx context.Context, userID, token string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM device_tokens WHERE token = $1 AND user_id = $2`, token, userID)
	return err
}

// Prune removes a token the push provider has rejected as permanently dead
// (APNs 410 / FCM UNREGISTERED). Not user-scoped — the provider's verdict is
// authoritative regardless of which user currently owns the row.
func (s *DeviceStore) Prune(ctx context.Context, token string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM device_tokens WHERE token = $1`, token)
	return err
}

// TokensForUser returns every registered push target for a user, as push.Token
// values ready to hand to a Dispatcher.
func (s *DeviceStore) TokensForUser(ctx context.Context, userID string) ([]push.Token, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT platform, token, locale FROM device_tokens WHERE user_id = $1`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []push.Token
	for rows.Next() {
		var plat, tok, loc string
		if err := rows.Scan(&plat, &tok, &loc); err != nil {
			return nil, err
		}
		out = append(out, push.Token{Platform: push.Platform(plat), Token: tok, Locale: loc})
	}
	return out, rows.Err()
}
