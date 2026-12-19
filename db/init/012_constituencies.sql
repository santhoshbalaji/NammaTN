-- Electoral constituencies layered on the revenue `districts` table.
--
-- The STRUCTURE (number, name, district, reservation) is stable, citable reference
-- data from the ECI 2008 delimitation. The CURRENT representative names
-- (mla_name / mp_name) are NOT seeded — they are populated by the admin-only
-- "Data & Sync" job (Wikipedia/ECI), and ~the ministers who are MLAs are prefilled
-- from government_officials. This avoids hardcoding unverifiable election results.

CREATE TABLE IF NOT EXISTS assembly_constituencies (
  id          SERIAL PRIMARY KEY,
  ac_number   INTEGER NOT NULL UNIQUE,
  name        TEXT NOT NULL,
  name_local  TEXT,
  district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL,
  reservation TEXT NOT NULL DEFAULT 'GEN',   -- GEN | SC | ST
  mla_name    TEXT,
  mla_party   TEXT,
  mla_source  TEXT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS parliamentary_constituencies (
  id          SERIAL PRIMARY KEY,
  pc_number   INTEGER NOT NULL UNIQUE,
  name        TEXT NOT NULL,
  reservation TEXT NOT NULL DEFAULT 'GEN',
  mp_name     TEXT,
  mp_party    TEXT,
  mp_source   TEXT,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- A Lok Sabha seat spans several districts; this join maps a PC to the districts
-- it covers (populated at seed time by matching curated district names).
CREATE TABLE IF NOT EXISTS pc_districts (
  pc_id       INTEGER NOT NULL REFERENCES parliamentary_constituencies (id) ON DELETE CASCADE,
  district_id INTEGER NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
  PRIMARY KEY (pc_id, district_id)
);

CREATE INDEX IF NOT EXISTS idx_assembly_constituencies_district ON assembly_constituencies (district_id);
CREATE INDEX IF NOT EXISTS idx_pc_districts_district ON pc_districts (district_id);

-- FK from government_officials to assembly_constituencies (table created here, column declared in 004_government.sql)
ALTER TABLE government_officials ADD COLUMN IF NOT EXISTS ac_id INTEGER REFERENCES assembly_constituencies(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_govt_officials_ac ON government_officials(ac_id);

-- FK from issues to assembly_constituencies (issues table created in 009_issues.sql)
ALTER TABLE issues ADD COLUMN IF NOT EXISTS ac_id INTEGER REFERENCES assembly_constituencies(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_issues_ac ON issues(ac_id);
