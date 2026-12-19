-- Tamil Nadu Police jurisdiction & officers, mirroring the official citizen
-- portal (police.tn.gov.in, a DigiGov SPA backed by /digigov/contactUs/* JSON).
--
-- Model: office type (District / City / Special Units) → organisation (unit) →
-- officers. Populated/refreshed by the admin "Sync Police officers" action,
-- which calls the live contact-us API. tn.gov.in/police data is authoritative.

-- Earlier iterations of this feature used a guessed zone→range→district model;
-- drop those if a previous build created them on this volume.
DROP TABLE IF EXISTS police_unit_officers;
DROP TABLE IF EXISTS police_districts;
DROP TABLE IF EXISTS police_ranges;
DROP TABLE IF EXISTS police_zones;

-- One police organisation (a district, city commissionerate, or special unit).
CREATE TABLE IF NOT EXISTS police_units (
  id                  SERIAL PRIMARY KEY,
  org_id              TEXT NOT NULL UNIQUE,          -- ORGANIZATION_ID from the portal API
  name                TEXT NOT NULL,
  unit_type           TEXT NOT NULL DEFAULT 'District', -- District | City | Special Unit
  revenue_district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL,
  sort_order          INTEGER NOT NULL DEFAULT 0,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_police_units_type    ON police_units (unit_type);
CREATE INDEX IF NOT EXISTS idx_police_units_revenue ON police_units (revenue_district_id);

-- One officer within a unit. Refreshed wholesale per unit on each sync.
-- officer_id links command/IPS officers to the shared AIS roster.
CREATE TABLE IF NOT EXISTS police_officers (
  id             SERIAL PRIMARY KEY,
  unit_id        INTEGER NOT NULL REFERENCES police_units (id) ON DELETE CASCADE,
  name           TEXT NOT NULL,
  designation    TEXT NOT NULL DEFAULT '',
  rank_order     INTEGER NOT NULL DEFAULT 99,        -- 1 = most senior; for sorting
  is_command     BOOLEAN NOT NULL DEFAULT FALSE,     -- DSP/ACP and above (jurisdiction in-charge)
  is_ips         BOOLEAN NOT NULL DEFAULT FALSE,
  station        TEXT,                               -- sub-unit / police station the officer is posted at
  taluk_id       INTEGER REFERENCES taluks (id) ON DELETE SET NULL, -- resolved from the office address
  police_station TEXT,
  phone          TEXT,
  email          TEXT,
  address        TEXT,
  officer_id     INTEGER REFERENCES ais_officers (id) ON DELETE SET NULL,
  sort_order     INTEGER NOT NULL DEFAULT 0,
  updated_at     TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_police_officers_unit    ON police_officers (unit_id);
CREATE INDEX IF NOT EXISTS idx_police_officers_command ON police_officers (is_command);
CREATE INDEX IF NOT EXISTS idx_police_officers_officer ON police_officers (officer_id);
CREATE INDEX IF NOT EXISTS idx_police_officers_taluk   ON police_officers (taluk_id);
CREATE INDEX IF NOT EXISTS idx_police_officers_station ON police_officers (station);
