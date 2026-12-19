-- Government office locations for the revenue administration hierarchy:
--   collectorate -> department (HOD HQ) -> taluk (Tahsildar) -> vao (Village Admin Officer)
--
-- District Collectorates and department headquarters carry real, web-researched
-- street addresses + coordinates. Taluk (Tahsildar) offices are generated one per
-- taluk, located at the taluk headquarters town. VAO offices are not stored here:
-- a VAO's office is its revenue village, and every village is already in `villages`
-- (the UI surfaces one VAO office per revenue village from that table).

CREATE TABLE IF NOT EXISTS offices (
  id                  SERIAL PRIMARY KEY,
  level               TEXT NOT NULL,                  -- collectorate | department | taluk
  name                TEXT NOT NULL,
  designation         TEXT NOT NULL DEFAULT '',
  district_id         INTEGER REFERENCES districts (id) ON DELETE CASCADE,
  revenue_division_id INTEGER REFERENCES revenue_divisions (id) ON DELETE SET NULL,
  taluk_id            INTEGER REFERENCES taluks (id) ON DELETE CASCADE,
  department_slug     TEXT,                           -- optional link to departments.slug
  address             TEXT,
  city                TEXT,
  pincode             TEXT,
  phone               TEXT,
  email               TEXT,
  latitude            DOUBLE PRECISION,
  longitude           DOUBLE PRECISION,
  website             TEXT,
  source              TEXT,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_offices_district ON offices (district_id);
CREATE INDEX IF NOT EXISTS idx_offices_taluk ON offices (taluk_id);
CREATE INDEX IF NOT EXISTS idx_offices_level ON offices (level);
CREATE UNIQUE INDEX IF NOT EXISTS idx_offices_taluk_unique ON offices (taluk_id) WHERE taluk_id IS NOT NULL;

-- Item 8 — Link offices to the officer currently posted there
ALTER TABLE offices ADD COLUMN IF NOT EXISTS current_officer_id INTEGER REFERENCES ais_officers(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_offices_current_officer ON offices(current_officer_id);
