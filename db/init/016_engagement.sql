-- Citizen engagement: follow/watch, me-too, in-app notifications, reputation badges.
--
-- NOTE: db/init SQL only runs on a fresh volume. Existing volumes bootstrap the
-- same objects via the Go EnsureSchema mirror in internal/store (issues.go's
-- EnsureEngagementSchema + notifications.go + reputation.go). Keep both in sync.

-- ── FOLLOW / WATCH ──────────────────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS issue_follows (
  issue_id   INTEGER NOT NULL REFERENCES issues (id) ON DELETE CASCADE,
  user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (issue_id, user_id)
);
CREATE INDEX IF NOT EXISTS idx_issue_follows_user  ON issue_follows (user_id);
CREATE INDEX IF NOT EXISTS idx_issue_follows_issue ON issue_follows (issue_id);

-- ── NOTIFICATIONS (in-app only) ─────────────────────────────────────────────
CREATE TABLE IF NOT EXISTS notifications (
  id         BIGSERIAL PRIMARY KEY,
  user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE, -- recipient
  type       TEXT NOT NULL,
  issue_id   INTEGER REFERENCES issues (id) ON DELETE CASCADE,
  actor_id   UUID REFERENCES users (id) ON DELETE SET NULL,         -- who triggered it
  actor_name TEXT NOT NULL DEFAULT '',                              -- snapshot
  title      TEXT NOT NULL DEFAULT '',
  body       TEXT NOT NULL DEFAULT '',
  read_at    TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_notifications_user_created ON notifications (user_id, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_notifications_user_unread  ON notifications (user_id) WHERE read_at IS NULL;

-- ── REPUTATION / BADGES ─────────────────────────────────────────────────────
-- Eligibility is recomputed from activity; earned awards are persisted (stable,
-- timestamped) so a badge never disappears once granted.
CREATE TABLE IF NOT EXISTS user_badges (
  user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  badge_slug TEXT NOT NULL,
  awarded_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  PRIMARY KEY (user_id, badge_slug)
);
CREATE INDEX IF NOT EXISTS idx_user_badges_user ON user_badges (user_id);
