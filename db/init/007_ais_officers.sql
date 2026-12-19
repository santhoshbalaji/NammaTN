-- All India Services (IAS / IPS / IFS) officers of the Tamil Nadu cadre.
-- A manually-maintained master list, edited through the AIS Officers page.
-- Stable IDs let an officer be mapped onto department org-tree posts and
-- revenue jurisdiction posts (collectors / RDOs).
--
-- Schema only: the curated initial roster is seeded by the backend
-- (AISOfficerStore.Seed) so it also populates pre-existing DB volumes, where
-- this db/init script does not re-run.

CREATE TABLE IF NOT EXISTS ais_officers (
  id              SERIAL PRIMARY KEY,
  name            TEXT        NOT NULL,
  name_local      TEXT,
  service         TEXT        NOT NULL,            -- IAS | IPS | IFS
  batch_year      INTEGER,                         -- year of allotment / batch
  cadre           TEXT        NOT NULL DEFAULT 'Tamil Nadu',
  designation     TEXT        NOT NULL DEFAULT '', -- rank, e.g. Principal Secretary
  current_posting TEXT        NOT NULL DEFAULT '', -- charge / office held
  level           TEXT        NOT NULL DEFAULT '', -- pay grade, e.g. Apex Scale
  home_state      TEXT,
  phone           TEXT,
  email           TEXT,
  photo_url       TEXT,
  status          TEXT        NOT NULL DEFAULT 'Active', -- Active | On Deputation | Retired
  sort_order      INTEGER     NOT NULL DEFAULT 0,
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT uq_ais_officer UNIQUE (name, service)
);

CREATE INDEX IF NOT EXISTS idx_ais_officers_service ON ais_officers (service);
CREATE INDEX IF NOT EXISTS idx_ais_officers_sort    ON ais_officers (sort_order, id);

-- Maps an officer onto a post elsewhere in the app, keyed by the post's stable
-- entity id: org_members.id (departments), districts.id (District Collector),
-- revenue_divisions.id (Sub-Collector / RDO). Deleting an officer clears it.
CREATE TABLE IF NOT EXISTS officer_assignments (
  id          SERIAL PRIMARY KEY,
  officer_id  INTEGER NOT NULL REFERENCES ais_officers (id) ON DELETE CASCADE,
  target_type TEXT    NOT NULL, -- org_member | district_collector | division_officer
  target_id   INTEGER NOT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT uq_officer_assignment UNIQUE (target_type, target_id)
);

CREATE INDEX IF NOT EXISTS idx_officer_assignments_officer ON officer_assignments (officer_id);

-- FK from district_collectors to ais_officers (district_collectors created in 005_directory.sql)
ALTER TABLE district_collectors ADD COLUMN IF NOT EXISTS officer_id INTEGER REFERENCES ais_officers(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_dc_officer ON district_collectors(officer_id);
