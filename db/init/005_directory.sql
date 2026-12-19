-- tn.gov.in contact-directory datasets: district collectors, constitutional heads,
-- and heads of department. Populated/refreshed via the "Sync from tn.gov.in" action.

CREATE TABLE IF NOT EXISTS district_collectors (
  id          SERIAL PRIMARY KEY,
  district    TEXT NOT NULL UNIQUE,
  name        TEXT NOT NULL,
  designation TEXT NOT NULL DEFAULT 'District Collector',
  phone       TEXT,
  sort_order  INTEGER NOT NULL DEFAULT 0,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS constitutional_heads (
  id          SERIAL PRIMARY KEY,
  office      TEXT NOT NULL UNIQUE,
  name        TEXT NOT NULL,
  title       TEXT NOT NULL DEFAULT '',
  sort_order  INTEGER NOT NULL DEFAULT 0,
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS department_hods (
  id            SERIAL PRIMARY KEY,
  department_id INTEGER NOT NULL UNIQUE REFERENCES departments (id) ON DELETE CASCADE,
  organisation  TEXT,
  name          TEXT NOT NULL,
  designation   TEXT NOT NULL DEFAULT '',
  phone         TEXT,
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Item 6 — Link district_collectors to the AIS officer roster + districts table.
-- These columns start nullable so existing rows are unaffected.
-- district_collectors.officer_id (FK → ais_officers, created later in 007) is added at boot
-- by Go directory.EnsureSchema; adding it here would abort a fresh db/init (007 hasn't run
-- yet). See backend/internal/store/directory.go.
ALTER TABLE district_collectors ADD COLUMN IF NOT EXISTS district_id INTEGER REFERENCES districts(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_dc_district ON district_collectors(district_id);
