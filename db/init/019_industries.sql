-- Industries & Investment Observatory
--
-- This is deliberately separate from the generic commitments register. An MoU
-- has an agreement state, an implementation stage, and an evidence-review state;
-- collapsing those into one status would overstate delivery.

CREATE TABLE IF NOT EXISTS industry_sources (
  id                BIGSERIAL PRIMARY KEY,
  source_key        TEXT NOT NULL UNIQUE,
  name              TEXT NOT NULL,
  publisher         TEXT NOT NULL DEFAULT '',
  source_url        TEXT NOT NULL DEFAULT '',
  resource_id       TEXT NOT NULL DEFAULT '',
  source_kind       TEXT NOT NULL DEFAULT 'official'
                      CHECK (source_kind IN ('official','operator','derived')),
  cadence           TEXT NOT NULL DEFAULT '',
  methodology_note  TEXT NOT NULL DEFAULT '',
  licence_note      TEXT NOT NULL DEFAULT '',
  data_as_of        DATE,
  last_success_at   TIMESTAMPTZ,
  created_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at        TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS industry_sync_runs (
  id                BIGSERIAL PRIMARY KEY,
  source_id         BIGINT NOT NULL REFERENCES industry_sources (id) ON DELETE CASCADE,
  trigger_kind      TEXT NOT NULL DEFAULT 'manual'
                      CHECK (trigger_kind IN ('seed','manual','scheduled','webhook')),
  status            TEXT NOT NULL DEFAULT 'running'
                      CHECK (status IN ('running','succeeded','failed','needs_review')),
  records_received  INTEGER NOT NULL DEFAULT 0,
  records_written   INTEGER NOT NULL DEFAULT 0,
  checksum          TEXT NOT NULL DEFAULT '',
  error_text        TEXT NOT NULL DEFAULT '',
  started_at        TIMESTAMPTZ NOT NULL DEFAULT now(),
  finished_at       TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS industry_district_metrics (
  id                 BIGSERIAL PRIMARY KEY,
  district_id        INTEGER NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
  source_id          BIGINT NOT NULL REFERENCES industry_sources (id) ON DELETE RESTRICT,
  metric_key         TEXT NOT NULL,
  period_label       TEXT NOT NULL,
  value              NUMERIC NOT NULL,
  unit               TEXT NOT NULL,
  provisional        BOOLEAN NOT NULL DEFAULT FALSE,
  source_record_name TEXT NOT NULL DEFAULT '',
  observed_on        DATE,
  created_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at         TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (district_id, source_id, metric_key, period_label)
);

CREATE INDEX IF NOT EXISTS idx_industry_metrics_district
  ON industry_district_metrics (district_id, metric_key);
CREATE INDEX IF NOT EXISTS idx_industry_metrics_key
  ON industry_district_metrics (metric_key, period_label);

CREATE TABLE IF NOT EXISTS industry_state_metrics (
  id            BIGSERIAL PRIMARY KEY,
  source_id     BIGINT NOT NULL REFERENCES industry_sources (id) ON DELETE RESTRICT,
  metric_key    TEXT NOT NULL,
  period_label  TEXT NOT NULL,
  value         NUMERIC NOT NULL,
  unit          TEXT NOT NULL,
  provisional   BOOLEAN NOT NULL DEFAULT FALSE,
  observed_on   DATE,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (source_id, metric_key, period_label)
);

CREATE TABLE IF NOT EXISTS industrial_sites (
  id                              BIGSERIAL PRIMARY KEY,
  source_id                       BIGINT NOT NULL REFERENCES industry_sources (id) ON DELETE RESTRICT,
  source_ref                      TEXT NOT NULL,
  name                            TEXT NOT NULL,
  district_id                     INTEGER REFERENCES districts (id) ON DELETE SET NULL,
  source_district                 TEXT NOT NULL DEFAULT '',
  district_category               TEXT NOT NULL DEFAULT '',
  site_type                       TEXT NOT NULL DEFAULT 'industrial_park',
  industrial_available_acres      NUMERIC,
  industrial_cost_lakh_per_acre   NUMERIC,
  commercial_available_acres      NUMERIC,
  commercial_cost_lakh_per_acre   NUMERIC,
  geom                            geometry(Point, 4326),
  active                          BOOLEAN NOT NULL DEFAULT TRUE,
  last_seen_at                    TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_at                      TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at                      TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (source_id, source_ref)
);

CREATE INDEX IF NOT EXISTS idx_industrial_sites_district ON industrial_sites (district_id);
CREATE INDEX IF NOT EXISTS idx_industrial_sites_geom ON industrial_sites USING GIST (geom);

CREATE TABLE IF NOT EXISTS investment_events (
  id                  BIGSERIAL PRIMARY KEY,
  slug                TEXT NOT NULL UNIQUE,
  name                TEXT NOT NULL,
  occurred_on         DATE,
  venue               TEXT NOT NULL DEFAULT '',
  description         TEXT NOT NULL DEFAULT '',
  capture_status      TEXT NOT NULL DEFAULT 'planned'
                        CHECK (capture_status IN ('planned','capture_open','concluded','cancelled')),
  verification_state  TEXT NOT NULL DEFAULT 'candidate'
                        CHECK (verification_state IN ('candidate','verified','rejected')),
  source_id           BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url          TEXT NOT NULL DEFAULT '',
  public              BOOLEAN NOT NULL DEFAULT TRUE,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Event-level figures are kept apart from accepted agreement rows. Conclave
-- releases often publish an aggregate before an agreement-level register is
-- available; treating that aggregate as 97 verified MoUs would overstate the
-- coverage of the public register.
CREATE TABLE IF NOT EXISTS investment_event_reported_summaries (
  event_id                         BIGINT PRIMARY KEY REFERENCES investment_events (id) ON DELETE CASCADE,
  company_mou_count                INTEGER NOT NULL DEFAULT 0,
  institutional_pact_count         INTEGER NOT NULL DEFAULT 0,
  project_count                    INTEGER NOT NULL DEFAULT 0,
  committed_investment_crore       NUMERIC NOT NULL DEFAULT 0,
  projected_jobs                   INTEGER NOT NULL DEFAULT 0,
  first_100_days_investment_crore  NUMERIC,
  first_100_days_projected_jobs     INTEGER,
  sector_count                     INTEGER NOT NULL DEFAULT 0,
  district_count                   INTEGER NOT NULL DEFAULT 0,
  individual_register_status       TEXT NOT NULL DEFAULT 'not_published'
                                     CHECK (individual_register_status IN ('not_published','partial','complete')),
  evidence_note                    TEXT NOT NULL DEFAULT '',
  status_as_of                     DATE,
  source_id                        BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url                       TEXT NOT NULL DEFAULT '',
  created_at                       TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at                       TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (company_mou_count >= 0 AND institutional_pact_count >= 0 AND project_count >= 0),
  CHECK (committed_investment_crore >= 0 AND projected_jobs >= 0)
);

CREATE TABLE IF NOT EXISTS investment_event_breakdowns (
  id                          BIGSERIAL PRIMARY KEY,
  event_id                    BIGINT NOT NULL REFERENCES investment_events (id) ON DELETE CASCADE,
  scope                       TEXT NOT NULL DEFAULT 'event'
                                CHECK (scope IN ('event','first_100_days','implementation')),
  dimension                   TEXT NOT NULL
                                CHECK (dimension IN ('sector','district','geography','investor_profile','project_status')),
  category                    TEXT NOT NULL,
  district_id                 INTEGER REFERENCES districts (id) ON DELETE SET NULL,
  project_count               INTEGER,
  committed_investment_crore  NUMERIC,
  projected_jobs              INTEGER,
  evidence_note               TEXT NOT NULL DEFAULT '',
  source_id                   BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url                  TEXT NOT NULL DEFAULT '',
  created_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (event_id, scope, dimension, category),
  CHECK (project_count IS NULL OR project_count >= 0),
  CHECK (committed_investment_crore IS NULL OR committed_investment_crore >= 0),
  CHECK (projected_jobs IS NULL OR projected_jobs >= 0)
);

CREATE INDEX IF NOT EXISTS idx_event_breakdowns_event
  ON investment_event_breakdowns (event_id, scope, dimension);

CREATE TABLE IF NOT EXISTS investment_mous (
  id                          BIGSERIAL PRIMARY KEY,
  external_ref                TEXT UNIQUE,
  event_id                    BIGINT REFERENCES investment_events (id) ON DELETE SET NULL,
  title                       TEXT NOT NULL,
  sector                      TEXT NOT NULL DEFAULT '',
  signed_on                   DATE,
  agreement_status            TEXT NOT NULL DEFAULT 'announced'
                                CHECK (agreement_status IN ('announced','signed','amended','expired','withdrawn')),
  project_stage               TEXT NOT NULL DEFAULT 'status_not_published'
                                CHECK (project_stage IN ('status_not_published','awaiting_details','site_identification','approvals','land_allotted','construction','operations','stalled','withdrawn')),
  verification_state          TEXT NOT NULL DEFAULT 'candidate'
                                CHECK (verification_state IN ('candidate','verified','rejected')),
  committed_investment_crore  NUMERIC,
  committed_jobs              INTEGER,
  source_id                   BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url                  TEXT NOT NULL DEFAULT '',
  evidence_note               TEXT NOT NULL DEFAULT '',
  status_as_of                DATE,
  public                      BOOLEAN NOT NULL DEFAULT FALSE,
  created_by                  UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_by                 UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_at                 TIMESTAMPTZ,
  created_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at                  TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (committed_investment_crore IS NULL OR committed_investment_crore >= 0),
  CHECK (committed_jobs IS NULL OR committed_jobs >= 0)
);

CREATE INDEX IF NOT EXISTS idx_investment_mous_stage ON investment_mous (project_stage);
CREATE INDEX IF NOT EXISTS idx_investment_mous_public ON investment_mous (public, verification_state);
CREATE INDEX IF NOT EXISTS idx_investment_mous_event ON investment_mous (event_id);

CREATE TABLE IF NOT EXISTS investment_mou_parties (
  id          BIGSERIAL PRIMARY KEY,
  mou_id      BIGINT NOT NULL REFERENCES investment_mous (id) ON DELETE CASCADE,
  name        TEXT NOT NULL,
  party_role  TEXT NOT NULL DEFAULT 'company'
                CHECK (party_role IN ('company','government','knowledge_partner','other')),
  is_primary  BOOLEAN NOT NULL DEFAULT FALSE,
  UNIQUE (mou_id, name, party_role)
);

CREATE TABLE IF NOT EXISTS investment_mou_districts (
  mou_id                      BIGINT NOT NULL REFERENCES investment_mous (id) ON DELETE CASCADE,
  district_id                 INTEGER NOT NULL REFERENCES districts (id) ON DELETE RESTRICT,
  committed_investment_crore  NUMERIC,
  committed_jobs              INTEGER,
  PRIMARY KEY (mou_id, district_id)
);

CREATE INDEX IF NOT EXISTS idx_mou_districts_district ON investment_mou_districts (district_id);

CREATE TABLE IF NOT EXISTS investment_milestones (
  id                  BIGSERIAL PRIMARY KEY,
  mou_id              BIGINT NOT NULL REFERENCES investment_mous (id) ON DELETE CASCADE,
  stage               TEXT NOT NULL,
  milestone_status    TEXT NOT NULL DEFAULT 'completed'
                        CHECK (milestone_status IN ('planned','completed','delayed','blocked')),
  milestone_on        DATE,
  note                TEXT NOT NULL DEFAULT '',
  source_id           BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url          TEXT NOT NULL DEFAULT '',
  verification_state  TEXT NOT NULL DEFAULT 'candidate'
                        CHECK (verification_state IN ('candidate','verified','rejected')),
  created_by          UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_by         UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_at         TIMESTAMPTZ,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_investment_milestones_mou
  ON investment_milestones (mou_id, milestone_on DESC NULLS LAST, id DESC);

CREATE TABLE IF NOT EXISTS investment_constraints (
  id            BIGSERIAL PRIMARY KEY,
  district_id   INTEGER REFERENCES districts (id) ON DELETE SET NULL,
  mou_id        BIGINT REFERENCES investment_mous (id) ON DELETE CASCADE,
  category      TEXT NOT NULL
                  CHECK (category IN ('land','power','water','logistics','skills','approvals','finance','evidence','other')),
  severity      TEXT NOT NULL DEFAULT 'medium'
                  CHECK (severity IN ('low','medium','high','critical')),
  title         TEXT NOT NULL,
  detail        TEXT NOT NULL DEFAULT '',
  status        TEXT NOT NULL DEFAULT 'open'
                  CHECK (status IN ('open','monitoring','resolved')),
  owner         TEXT NOT NULL DEFAULT '',
  source_id     BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url    TEXT NOT NULL DEFAULT '',
  raised_on     DATE NOT NULL DEFAULT CURRENT_DATE,
  resolved_on   DATE,
  public        BOOLEAN NOT NULL DEFAULT FALSE,
  created_by    UUID REFERENCES users (id) ON DELETE SET NULL,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (district_id IS NOT NULL OR mou_id IS NOT NULL)
);

CREATE INDEX IF NOT EXISTS idx_investment_constraints_open
  ON investment_constraints (status, severity, district_id);

CREATE TABLE IF NOT EXISTS industry_ingestion_candidates (
  id                  BIGSERIAL PRIMARY KEY,
  source_id           BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  run_id              BIGINT REFERENCES industry_sync_runs (id) ON DELETE SET NULL,
  entity_type         TEXT NOT NULL CHECK (entity_type IN ('mou','milestone','constraint','event')),
  external_ref        TEXT NOT NULL DEFAULT '',
  dedupe_key          TEXT NOT NULL,
  payload             JSONB NOT NULL,
  confidence          NUMERIC,
  review_status       TEXT NOT NULL DEFAULT 'pending'
                        CHECK (review_status IN ('pending','accepted','rejected')),
  review_note         TEXT NOT NULL DEFAULT '',
  created_by          UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_by         UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_at         TIMESTAMPTZ,
  created_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at          TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (dedupe_key)
);

CREATE INDEX IF NOT EXISTS idx_industry_candidates_review
  ON industry_ingestion_candidates (review_status, created_at DESC);

-- 2026-27 Policy Note modelling: official aggregate commitments and
-- implementation figures (distinct from per-company verified MoUs), the
-- official SIPCOT park register, page-level citations and nullable event
-- counts that the official note does not publish.
ALTER TABLE industry_state_metrics ADD COLUMN IF NOT EXISTS source_note TEXT NOT NULL DEFAULT '';
ALTER TABLE investment_event_reported_summaries
  ALTER COLUMN project_count DROP NOT NULL, ALTER COLUMN project_count DROP DEFAULT,
  ALTER COLUMN sector_count DROP NOT NULL, ALTER COLUMN sector_count DROP DEFAULT,
  ALTER COLUMN district_count DROP NOT NULL, ALTER COLUMN district_count DROP DEFAULT;
ALTER TABLE investment_event_reported_summaries ADD COLUMN IF NOT EXISTS institutional_partners TEXT[] NOT NULL DEFAULT '{}';
ALTER TABLE investment_event_reported_summaries ADD COLUMN IF NOT EXISTS source_page TEXT NOT NULL DEFAULT '';
ALTER TABLE investment_event_breakdowns ADD COLUMN IF NOT EXISTS source_page TEXT NOT NULL DEFAULT '';
CREATE TABLE IF NOT EXISTS investment_official_aggregates (
  id BIGSERIAL PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  kind TEXT NOT NULL CHECK (kind IN ('commitments','implementation')),
  title TEXT NOT NULL,
  scope_note TEXT NOT NULL DEFAULT '',
  period_label TEXT NOT NULL DEFAULT '',
  period_start DATE,
  as_of DATE,
  event_id BIGINT REFERENCES investment_events (id) ON DELETE SET NULL,
  mou_count INTEGER CHECK (mou_count IS NULL OR mou_count >= 0),
  investment_crore NUMERIC CHECK (investment_crore IS NULL OR investment_crore >= 0),
  jobs INTEGER CHECK (jobs IS NULL OR jobs >= 0),
  jobs_basis TEXT NOT NULL DEFAULT '',
  base_mou_count INTEGER,
  base_investment_crore NUMERIC,
  base_jobs INTEGER,
  named_parties TEXT[] NOT NULL DEFAULT '{}',
  headline BOOLEAN NOT NULL DEFAULT FALSE,
  sort_order INTEGER NOT NULL DEFAULT 0,
  evidence_note TEXT NOT NULL DEFAULT '',
  source_id BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url TEXT NOT NULL DEFAULT '',
  source_page TEXT NOT NULL DEFAULT '',
  public BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_official_aggregates_one_headline ON investment_official_aggregates (headline) WHERE headline;
CREATE TABLE IF NOT EXISTS industrial_park_register (
  id BIGSERIAL PRIMARY KEY,
  source_id BIGINT NOT NULL REFERENCES industry_sources (id) ON DELETE RESTRICT,
  sl_no INTEGER NOT NULL,
  name TEXT NOT NULL,
  district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL,
  source_district TEXT NOT NULL DEFAULT '',
  total_extent_acres NUMERIC NOT NULL CHECK (total_extent_acres >= 0),
  sez_acres NUMERIC CHECK (sez_acres IS NULL OR sez_acres >= 0),
  source_page TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (source_id, sl_no)
);
CREATE INDEX IF NOT EXISTS idx_park_register_district ON industrial_park_register (district_id);
