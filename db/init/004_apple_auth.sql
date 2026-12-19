-- Sign in with Apple identity column. Apple's stable per-team user id ("sub").
-- Mirrors 003_google_auth.sql. For existing volumes the same column + index are
-- applied idempotently by UserStore.EnsureSchema at boot.
ALTER TABLE users ADD COLUMN IF NOT EXISTS apple_id TEXT;

-- Partial unique index: only non-null apple_id values must be unique.
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_apple_id
  ON users (apple_id)
  WHERE apple_id IS NOT NULL;
