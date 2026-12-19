-- Government progress tracking — promises (commitments) vs achievements, per department.
-- Powers the platform's secondary objective: letting citizens track what the government
-- promised and what it has actually delivered, across sectors.
--
-- Editorial/curated data: every row carries a source_url citing an official source
-- (per the tn.gov.in data-sources principle). Seeded with well-known TN initiatives from
-- Go (ProgressStore.Seed); this file only defines the schema (db/init runs on fresh volumes).

CREATE TABLE IF NOT EXISTS commitments (
  id              SERIAL PRIMARY KEY,
  department_slug TEXT NOT NULL,                 -- matches departments.slug
  title           TEXT NOT NULL,
  description     TEXT NOT NULL DEFAULT '',
  kind            TEXT NOT NULL DEFAULT 'other', -- manifesto | budget | scheme | other
  status          TEXT NOT NULL DEFAULT 'promised'
                    CHECK (status IN ('promised','in_progress','achieved','stalled','dropped')),
  target          TEXT NOT NULL DEFAULT '',      -- free-form target, e.g. "By 2026", "FY 2025-26"
  source_url      TEXT NOT NULL DEFAULT '',
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS achievements (
  id              SERIAL PRIMARY KEY,
  department_slug TEXT NOT NULL,
  title           TEXT NOT NULL,
  description     TEXT NOT NULL DEFAULT '',
  achieved_on     TEXT NOT NULL DEFAULT '',      -- free-form date, e.g. "March 2025"
  commitment_id   INTEGER REFERENCES commitments (id) ON DELETE SET NULL,
  source_url      TEXT NOT NULL DEFAULT '',
  created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_commitments_department ON commitments (department_slug);
CREATE INDEX IF NOT EXISTS idx_commitments_status ON commitments (status);
CREATE INDEX IF NOT EXISTS idx_achievements_department ON achievements (department_slug);
CREATE INDEX IF NOT EXISTS idx_achievements_commitment ON achievements (commitment_id);

-- Item 2 — Commitments ↔ Issues bridge
ALTER TABLE commitments ADD COLUMN IF NOT EXISTS related_category_slugs TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE commitments ADD COLUMN IF NOT EXISTS district_id INTEGER REFERENCES districts(id) ON DELETE SET NULL;
CREATE INDEX IF NOT EXISTS idx_commitments_district ON commitments(district_id);

-- Item 9 — Achievement date for timeline/trend queries
ALTER TABLE achievements ADD COLUMN IF NOT EXISTS achieved_date DATE;
CREATE INDEX IF NOT EXISTS idx_achievements_date ON achievements(achieved_date DESC NULLS LAST);

-- Item 3 — FK constraints for department_slug on progress tables
DO $$ BEGIN
  ALTER TABLE commitments ADD CONSTRAINT fk_commitments_dept
    FOREIGN KEY (department_slug) REFERENCES departments(slug) ON DELETE RESTRICT ON UPDATE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL; END $$;
DO $$ BEGIN
  ALTER TABLE achievements ADD CONSTRAINT fk_achievements_dept
    FOREIGN KEY (department_slug) REFERENCES departments(slug) ON DELETE RESTRICT ON UPDATE CASCADE;
EXCEPTION WHEN duplicate_object THEN NULL; END $$;
