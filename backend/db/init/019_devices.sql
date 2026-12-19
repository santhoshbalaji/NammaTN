-- Push device registry: APNs/FCM tokens the apps register after the user grants
-- notification permission. Mirrored by DeviceStore.EnsureSchema for existing
-- volumes (this file only runs on a fresh volume).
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
