-- Citizen grievance / issue tracking — the platform's primary objective.
--
-- Citizens report civic issues (potholes, water, power, garbage, bribery, ...).
-- Each issue is auto-routed to the responsible Government of Tamil Nadu department
-- (issue_categories.department_slug, snapshotted onto issues.department_slug at
-- creation) and tagged to a district/taluk + coordinates so it can be plotted on
-- the map and aggregated per area. Read access is public (civic transparency);
-- creating an issue requires a signed-in account.
--
-- The category taxonomy is seeded from Go (IssueStore.SeedCategories) so it stays a
-- single source of truth and also bootstraps on pre-existing DB volumes; this file
-- only defines the schema (db/init SQL runs only on a fresh volume).

CREATE TABLE IF NOT EXISTS issue_categories (
  id               SERIAL PRIMARY KEY,
  slug             TEXT NOT NULL UNIQUE,
  name             TEXT NOT NULL,
  name_local       TEXT NOT NULL DEFAULT '',          -- Tamil label
  description      TEXT NOT NULL DEFAULT '',
  department_slug  TEXT,                               -- responsible dept (matches departments.slug)
  icon             TEXT NOT NULL DEFAULT '',           -- PrimeIcons class for the UI
  default_severity TEXT NOT NULL DEFAULT 'medium',
  display_order    INTEGER NOT NULL DEFAULT 0,
  active           BOOLEAN NOT NULL DEFAULT TRUE,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS issues (
  id               SERIAL PRIMARY KEY,
  title            TEXT NOT NULL,
  description      TEXT NOT NULL DEFAULT '',
  category_id      INTEGER REFERENCES issue_categories (id) ON DELETE SET NULL,
  department_slug  TEXT,                               -- routed dept, snapshot from category at creation
  district_id      INTEGER REFERENCES districts (id) ON DELETE SET NULL,
  taluk_id         INTEGER REFERENCES taluks (id) ON DELETE SET NULL,
  location_text    TEXT NOT NULL DEFAULT '',           -- free-text address / landmark
  latitude         DOUBLE PRECISION,
  longitude        DOUBLE PRECISION,
  photo_url        TEXT NOT NULL DEFAULT '',
  reporter_user_id UUID REFERENCES users (id) ON DELETE SET NULL,
  reporter_name    TEXT NOT NULL DEFAULT '',           -- display-name snapshot
  status           TEXT NOT NULL DEFAULT 'submitted'
                     CHECK (status IN ('submitted','acknowledged','in_progress','resolved','rejected','closed')),
  severity         TEXT NOT NULL DEFAULT 'medium'
                     CHECK (severity IN ('low','medium','high','critical')),
  upvotes          INTEGER NOT NULL DEFAULT 0,
  created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at       TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_issues_category ON issues (category_id);
CREATE INDEX IF NOT EXISTS idx_issues_district ON issues (district_id);
CREATE INDEX IF NOT EXISTS idx_issues_status ON issues (status);
CREATE INDEX IF NOT EXISTS idx_issues_department ON issues (department_slug);
CREATE INDEX IF NOT EXISTS idx_issues_created ON issues (created_at DESC);

-- Item 4 — PostGIS geometry + composite indexes (for spatial queries & scale)
ALTER TABLE issues ADD COLUMN IF NOT EXISTS geom GEOMETRY(POINT, 4326)
  GENERATED ALWAYS AS (
    CASE WHEN latitude IS NOT NULL AND longitude IS NOT NULL
    THEN ST_SetSRID(ST_MakePoint(longitude, latitude), 4326)
    END
  ) STORED;
CREATE INDEX IF NOT EXISTS idx_issues_geom ON issues USING GIST(geom);
-- idx_issues_district_status spans report_status/fix_status — the dual-gate columns added at
-- boot by Go issues.EnsureSchema (not part of this base table). Go creates this index after
-- adding those columns, so it is intentionally omitted here. See backend/internal/store/issues.go.
CREATE INDEX IF NOT EXISTS idx_issues_dept_created ON issues(department_slug, created_at DESC);
CREATE INDEX IF NOT EXISTS idx_issues_taluk_created ON issues(taluk_id, created_at DESC);

-- Item 5 — Assembly constituency link (electoral accountability).
-- issues.ac_id (FK → assembly_constituencies, created later in 012) is added at boot by Go
-- issues.EnsureSchema, once every base table exists; adding it here would abort a fresh
-- db/init (012 hasn't run yet). See backend/internal/store/issues.go.

-- Item 7 — Village-level precision
ALTER TABLE issues ADD COLUMN IF NOT EXISTS village_id INTEGER REFERENCES villages(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_issues_village ON issues(village_id);

-- Item 10 — Issue updates/comments thread
CREATE TABLE IF NOT EXISTS issue_updates (
  id          SERIAL PRIMARY KEY,
  issue_id    INTEGER NOT NULL REFERENCES issues(id) ON DELETE CASCADE,
  user_id     UUID REFERENCES users(id) ON DELETE SET NULL,
  body        TEXT NOT NULL DEFAULT '',
  photo_url   TEXT NOT NULL DEFAULT '',
  update_type TEXT NOT NULL DEFAULT 'note' CHECK (update_type IN ('note','fix_evidence')),
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_issue_updates_issue ON issue_updates(issue_id, created_at DESC);

-- Item 3 — FK constraints on department_slug (departments.slug already UNIQUE)
-- Use DO..EXCEPTION blocks so this is idempotent on existing volumes.
DO $$ BEGIN
  ALTER TABLE issue_categories ADD CONSTRAINT fk_ic_dept
    FOREIGN KEY (department_slug) REFERENCES departments(slug) ON DELETE SET NULL ON UPDATE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL; END $$;

DO $$ BEGIN
  ALTER TABLE issues ADD CONSTRAINT fk_issues_dept
    FOREIGN KEY (department_slug) REFERENCES departments(slug) ON DELETE SET NULL ON UPDATE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL; END $$;
