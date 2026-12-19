-- District profiles: encyclopedic, citable per-district content layered on top of
-- the revenue `districts` table (which holds only identifiers + counts).
--
-- Demographics are Census 2011 (population, density, literacy, sex ratio, area) and
-- are citable; ~10 districts created in 2019-2020 did not exist at the 2011 census,
-- so their figures are post-formation official numbers or parent-district-derived
-- estimates, flagged in `overview` / `source`. Economy and "top revenue department"
-- are documented attributions (no fabricated rupee figures) — see each row's source.

CREATE TABLE IF NOT EXISTS district_profiles (
  id                          SERIAL PRIMARY KEY,
  district_id                 INTEGER NOT NULL UNIQUE REFERENCES districts (id) ON DELETE CASCADE,
  headquarters                TEXT,
  formed_year                 INTEGER,
  region                      TEXT,                 -- e.g. Kongu Nadu, Cauvery Delta, Chettinad
  area_sq_km                  NUMERIC,
  population                  INTEGER,              -- Census 2011 unless noted (population_year)
  population_year             INTEGER,
  density                     INTEGER,              -- persons per km²
  literacy_rate               NUMERIC,              -- percent
  sex_ratio                   INTEGER,              -- females per 1000 males
  overview                    TEXT,                 -- 1-2 sentence insight summary
  known_for                   TEXT[] NOT NULL DEFAULT '{}',
  leading_sectors             TEXT[] NOT NULL DEFAULT '{}',
  key_industries              TEXT[] NOT NULL DEFAULT '{}',
  top_revenue_department      TEXT,                 -- display name of the dominant revenue-driving dept
  top_revenue_department_slug TEXT,                 -- optional link to departments.slug (only when a catalog dept exists)
  revenue_note                TEXT,                 -- 1-line rationale (no fabricated figures)
  source                      TEXT,                 -- citation: district *.nic.in / tn.gov.in / census
  rivers                      TEXT[] NOT NULL DEFAULT '{}',
  terrain                     TEXT,
  highways                    TEXT[] NOT NULL DEFAULT '{}',
  rail_hubs                   TEXT[] NOT NULL DEFAULT '{}',
  airports                    TEXT[] NOT NULL DEFAULT '{}',
  ports                       TEXT[] NOT NULL DEFAULT '{}',
  geography_note              TEXT,
  created_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at                  TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS district_landmarks (
  id          SERIAL PRIMARY KEY,
  district_id INTEGER NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
  name        TEXT NOT NULL,
  category    TEXT,            -- Temple | Fort | Beach | Hill station | Museum | Heritage | Wildlife | Pilgrimage
  location    TEXT,            -- town / taluk
  description TEXT,
  sort_order  INTEGER NOT NULL DEFAULT 0,
  source      TEXT
);

CREATE INDEX IF NOT EXISTS idx_district_landmarks_district_id ON district_landmarks (district_id);
