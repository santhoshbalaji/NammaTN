-- Government personnel ("officials").
--
-- An admin promotes an existing citizen to a government "official" scoped to a
-- specific department and/or office, optionally narrowed to a district. The
-- official's triage queue is the set of issues routed to that department (and,
-- when set, that district). Officials COMMENT ONLY — they post official replies
-- on the issue thread (issue_updates.is_official) and never change issue status;
-- community peer-verification remains the source of truth.
--
-- NOTE: db/init SQL only runs on a fresh volume. Existing volumes bootstrap the
-- same objects via the Go EnsureSchema mirror in internal/store/officials.go and
-- UserStore.EnsureRoles. Keep both in sync.

-- The 'official' role (additive — officials keep their 'user' role).
INSERT INTO roles (name) VALUES ('official') ON CONFLICT (name) DO NOTHING;

CREATE TABLE IF NOT EXISTS official_assignments (
  id              SERIAL PRIMARY KEY,
  user_id         UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
  department_slug TEXT REFERENCES departments (slug) ON DELETE CASCADE ON UPDATE CASCADE,
  office_id       INTEGER REFERENCES offices (id) ON DELETE SET NULL,
  district_id     INTEGER REFERENCES districts (id) ON DELETE SET NULL, -- NULL = all districts
  display_label   TEXT NOT NULL DEFAULT '',   -- snapshotted onto official replies
  active          BOOLEAN NOT NULL DEFAULT TRUE,
  created_by      UUID REFERENCES users (id) ON DELETE SET NULL,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  revoked_at      TIMESTAMPTZ,
  CONSTRAINT official_assignment_target CHECK (department_slug IS NOT NULL OR office_id IS NOT NULL)
);

-- One active assignment per (user, department, district) tuple; revoked rows are
-- excluded so the same scope can be re-granted later.
CREATE UNIQUE INDEX IF NOT EXISTS idx_official_assign_unique
  ON official_assignments (user_id, COALESCE(department_slug, ''), COALESCE(district_id, 0))
  WHERE active;
CREATE INDEX IF NOT EXISTS idx_official_assign_user ON official_assignments (user_id) WHERE active;
CREATE INDEX IF NOT EXISTS idx_official_assign_dept ON official_assignments (department_slug) WHERE active;

-- Official-reply extension to the existing issue_updates thread.
ALTER TABLE issue_updates ADD COLUMN IF NOT EXISTS is_official    BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE issue_updates ADD COLUMN IF NOT EXISTS official_label TEXT NOT NULL DEFAULT '';
ALTER TABLE issue_updates ADD COLUMN IF NOT EXISTS official_dept  TEXT NOT NULL DEFAULT '';
ALTER TABLE issue_updates ADD COLUMN IF NOT EXISTS assignment_id  INTEGER REFERENCES official_assignments (id) ON DELETE SET NULL;

-- Allow the new 'official_reply' update_type alongside the existing values.
DO $$ BEGIN
  ALTER TABLE issue_updates DROP CONSTRAINT issue_updates_update_type_check;
EXCEPTION WHEN undefined_object THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE issue_updates ADD CONSTRAINT issue_updates_update_type_check
    CHECK (update_type IN ('note','fix_evidence','official_reply'));
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

CREATE INDEX IF NOT EXISTS idx_issue_updates_official ON issue_updates (issue_id) WHERE is_official;
