-- Tamil Nadu Revenue Jurisdiction hierarchy
-- District -> Revenue Division -> Taluk -> Village

CREATE TABLE IF NOT EXISTS districts (
  id SERIAL PRIMARY KEY,
  lgd_code INTEGER NOT NULL UNIQUE,
  name TEXT NOT NULL,
  name_local TEXT,
  census_2011_code TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS revenue_divisions (
  id SERIAL PRIMARY KEY,
  district_id INTEGER NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (district_id, name)
);

CREATE TABLE IF NOT EXISTS taluks (
  id SERIAL PRIMARY KEY,
  district_id INTEGER NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
  revenue_division_id INTEGER REFERENCES revenue_divisions (id) ON DELETE SET NULL,
  lgd_code INTEGER NOT NULL UNIQUE,
  name TEXT NOT NULL,
  name_local TEXT,
  census_2011_code TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS villages (
  id SERIAL PRIMARY KEY,
  district_id INTEGER NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
  taluk_id INTEGER NOT NULL REFERENCES taluks (id) ON DELETE CASCADE,
  lgd_code TEXT,
  name TEXT NOT NULL,
  name_local TEXT,
  census_2011_code TEXT,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_revenue_divisions_district_id ON revenue_divisions (district_id);
CREATE INDEX IF NOT EXISTS idx_taluks_district_id ON taluks (district_id);
CREATE INDEX IF NOT EXISTS idx_taluks_revenue_division_id ON taluks (revenue_division_id);
CREATE INDEX IF NOT EXISTS idx_villages_district_id ON villages (district_id);
CREATE INDEX IF NOT EXISTS idx_villages_taluk_id ON villages (taluk_id);
CREATE INDEX IF NOT EXISTS idx_villages_name ON villages (name);
CREATE INDEX IF NOT EXISTS idx_taluks_name ON taluks (name);
CREATE INDEX IF NOT EXISTS idx_districts_name ON districts (name);
