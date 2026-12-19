package store

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// IndustryStore owns the Industries & Investment Observatory. It intentionally
// does not reuse the generic commitments table: agreement validity, physical
// implementation, and evidence verification are independent dimensions.
type IndustryStore struct {
	pool *pgxpool.Pool
}

func NewIndustryStore(pool *pgxpool.Pool) *IndustryStore { return &IndustryStore{pool: pool} }

// Public industry facts must be backed by a primary government publication or
// a first-party operator/company disclosure. Derived and media sources remain
// useful for discovery, but they are never publication evidence.
func isPublishableIndustrySourceKind(kind string) bool {
	return kind == "official" || kind == "operator"
}

// EnsureSchema keeps existing database volumes aligned with db/init/019_industries.sql.
// db/init only runs when Postgres creates a fresh volume, so every domain store
// repeats its idempotent schema here.
func (s *IndustryStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, industrySchemaSQL)
	return err
}

const industrySchemaSQL = `
CREATE TABLE IF NOT EXISTS industry_sources (
  id BIGSERIAL PRIMARY KEY,
  source_key TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  publisher TEXT NOT NULL DEFAULT '',
  source_url TEXT NOT NULL DEFAULT '',
  resource_id TEXT NOT NULL DEFAULT '',
  source_kind TEXT NOT NULL DEFAULT 'official' CHECK (source_kind IN ('official','operator','derived')),
  cadence TEXT NOT NULL DEFAULT '',
  methodology_note TEXT NOT NULL DEFAULT '',
  licence_note TEXT NOT NULL DEFAULT '',
  data_as_of DATE,
  last_success_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS industry_sync_runs (
  id BIGSERIAL PRIMARY KEY,
  source_id BIGINT NOT NULL REFERENCES industry_sources (id) ON DELETE CASCADE,
  trigger_kind TEXT NOT NULL DEFAULT 'manual' CHECK (trigger_kind IN ('seed','manual','scheduled','webhook')),
  status TEXT NOT NULL DEFAULT 'running' CHECK (status IN ('running','succeeded','failed','needs_review')),
  records_received INTEGER NOT NULL DEFAULT 0,
  records_written INTEGER NOT NULL DEFAULT 0,
  checksum TEXT NOT NULL DEFAULT '',
  error_text TEXT NOT NULL DEFAULT '',
  started_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  finished_at TIMESTAMPTZ
);
CREATE TABLE IF NOT EXISTS industry_district_metrics (
  id BIGSERIAL PRIMARY KEY,
  district_id INTEGER NOT NULL REFERENCES districts (id) ON DELETE CASCADE,
  source_id BIGINT NOT NULL REFERENCES industry_sources (id) ON DELETE RESTRICT,
  metric_key TEXT NOT NULL,
  period_label TEXT NOT NULL,
  value NUMERIC NOT NULL,
  unit TEXT NOT NULL,
  provisional BOOLEAN NOT NULL DEFAULT FALSE,
  source_record_name TEXT NOT NULL DEFAULT '',
  observed_on DATE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (district_id, source_id, metric_key, period_label)
);
CREATE INDEX IF NOT EXISTS idx_industry_metrics_district ON industry_district_metrics (district_id, metric_key);
CREATE INDEX IF NOT EXISTS idx_industry_metrics_key ON industry_district_metrics (metric_key, period_label);
CREATE TABLE IF NOT EXISTS industry_state_metrics (
  id BIGSERIAL PRIMARY KEY,
  source_id BIGINT NOT NULL REFERENCES industry_sources (id) ON DELETE RESTRICT,
  metric_key TEXT NOT NULL,
  period_label TEXT NOT NULL,
  value NUMERIC NOT NULL,
  unit TEXT NOT NULL,
  provisional BOOLEAN NOT NULL DEFAULT FALSE,
  observed_on DATE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (source_id, metric_key, period_label)
);
CREATE TABLE IF NOT EXISTS industrial_sites (
  id BIGSERIAL PRIMARY KEY,
  source_id BIGINT NOT NULL REFERENCES industry_sources (id) ON DELETE RESTRICT,
  source_ref TEXT NOT NULL,
  name TEXT NOT NULL,
  district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL,
  source_district TEXT NOT NULL DEFAULT '',
  district_category TEXT NOT NULL DEFAULT '',
  site_type TEXT NOT NULL DEFAULT 'industrial_park',
  industrial_available_acres NUMERIC,
  industrial_cost_lakh_per_acre NUMERIC,
  commercial_available_acres NUMERIC,
  commercial_cost_lakh_per_acre NUMERIC,
  geom geometry(Point, 4326),
  active BOOLEAN NOT NULL DEFAULT TRUE,
  last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (source_id, source_ref)
);
CREATE INDEX IF NOT EXISTS idx_industrial_sites_district ON industrial_sites (district_id);
CREATE INDEX IF NOT EXISTS idx_industrial_sites_geom ON industrial_sites USING GIST (geom);
CREATE TABLE IF NOT EXISTS investment_events (
  id BIGSERIAL PRIMARY KEY,
  slug TEXT NOT NULL UNIQUE,
  name TEXT NOT NULL,
  occurred_on DATE,
  venue TEXT NOT NULL DEFAULT '',
  description TEXT NOT NULL DEFAULT '',
  capture_status TEXT NOT NULL DEFAULT 'planned' CHECK (capture_status IN ('planned','capture_open','concluded','cancelled')),
  verification_state TEXT NOT NULL DEFAULT 'candidate' CHECK (verification_state IN ('candidate','verified','rejected')),
  source_id BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url TEXT NOT NULL DEFAULT '',
  public BOOLEAN NOT NULL DEFAULT TRUE,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE IF NOT EXISTS investment_event_reported_summaries (
  event_id BIGINT PRIMARY KEY REFERENCES investment_events (id) ON DELETE CASCADE,
  company_mou_count INTEGER NOT NULL DEFAULT 0,
  institutional_pact_count INTEGER NOT NULL DEFAULT 0,
  project_count INTEGER NOT NULL DEFAULT 0,
  committed_investment_crore NUMERIC NOT NULL DEFAULT 0,
  projected_jobs INTEGER NOT NULL DEFAULT 0,
  first_100_days_investment_crore NUMERIC,
  first_100_days_projected_jobs INTEGER,
  sector_count INTEGER NOT NULL DEFAULT 0,
  district_count INTEGER NOT NULL DEFAULT 0,
  individual_register_status TEXT NOT NULL DEFAULT 'not_published' CHECK (individual_register_status IN ('not_published','partial','complete')),
  evidence_note TEXT NOT NULL DEFAULT '',
  status_as_of DATE,
  source_id BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (company_mou_count >= 0 AND institutional_pact_count >= 0 AND project_count >= 0),
  CHECK (committed_investment_crore >= 0 AND projected_jobs >= 0)
);
CREATE TABLE IF NOT EXISTS investment_event_breakdowns (
  id BIGSERIAL PRIMARY KEY,
  event_id BIGINT NOT NULL REFERENCES investment_events (id) ON DELETE CASCADE,
  scope TEXT NOT NULL DEFAULT 'event' CHECK (scope IN ('event','first_100_days','implementation')),
  dimension TEXT NOT NULL CHECK (dimension IN ('sector','district','geography','investor_profile','project_status')),
  category TEXT NOT NULL,
  district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL,
  project_count INTEGER,
  committed_investment_crore NUMERIC,
  projected_jobs INTEGER,
  evidence_note TEXT NOT NULL DEFAULT '',
  source_id BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url TEXT NOT NULL DEFAULT '',
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (event_id, scope, dimension, category),
  CHECK (project_count IS NULL OR project_count >= 0),
  CHECK (committed_investment_crore IS NULL OR committed_investment_crore >= 0),
  CHECK (projected_jobs IS NULL OR projected_jobs >= 0)
);
CREATE INDEX IF NOT EXISTS idx_event_breakdowns_event ON investment_event_breakdowns (event_id, scope, dimension);
CREATE TABLE IF NOT EXISTS investment_mous (
  id BIGSERIAL PRIMARY KEY,
  external_ref TEXT UNIQUE,
  event_id BIGINT REFERENCES investment_events (id) ON DELETE SET NULL,
  title TEXT NOT NULL,
  sector TEXT NOT NULL DEFAULT '',
  signed_on DATE,
  agreement_status TEXT NOT NULL DEFAULT 'announced' CHECK (agreement_status IN ('announced','signed','amended','expired','withdrawn')),
  project_stage TEXT NOT NULL DEFAULT 'status_not_published' CHECK (project_stage IN ('status_not_published','awaiting_details','site_identification','approvals','land_allotted','construction','operations','stalled','withdrawn')),
  verification_state TEXT NOT NULL DEFAULT 'candidate' CHECK (verification_state IN ('candidate','verified','rejected')),
  committed_investment_crore NUMERIC,
  committed_jobs INTEGER,
  source_id BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url TEXT NOT NULL DEFAULT '',
  evidence_note TEXT NOT NULL DEFAULT '',
  status_as_of DATE,
  public BOOLEAN NOT NULL DEFAULT FALSE,
  created_by UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_by UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (committed_investment_crore IS NULL OR committed_investment_crore >= 0),
  CHECK (committed_jobs IS NULL OR committed_jobs >= 0)
);
CREATE INDEX IF NOT EXISTS idx_investment_mous_stage ON investment_mous (project_stage);
CREATE INDEX IF NOT EXISTS idx_investment_mous_public ON investment_mous (public, verification_state);
CREATE INDEX IF NOT EXISTS idx_investment_mous_event ON investment_mous (event_id);
CREATE TABLE IF NOT EXISTS investment_mou_parties (
  id BIGSERIAL PRIMARY KEY,
  mou_id BIGINT NOT NULL REFERENCES investment_mous (id) ON DELETE CASCADE,
  name TEXT NOT NULL,
  party_role TEXT NOT NULL DEFAULT 'company' CHECK (party_role IN ('company','government','knowledge_partner','other')),
  is_primary BOOLEAN NOT NULL DEFAULT FALSE,
  UNIQUE (mou_id, name, party_role)
);
CREATE TABLE IF NOT EXISTS investment_mou_districts (
  mou_id BIGINT NOT NULL REFERENCES investment_mous (id) ON DELETE CASCADE,
  district_id INTEGER NOT NULL REFERENCES districts (id) ON DELETE RESTRICT,
  committed_investment_crore NUMERIC,
  committed_jobs INTEGER,
  PRIMARY KEY (mou_id, district_id)
);
CREATE INDEX IF NOT EXISTS idx_mou_districts_district ON investment_mou_districts (district_id);
CREATE TABLE IF NOT EXISTS investment_milestones (
  id BIGSERIAL PRIMARY KEY,
  mou_id BIGINT NOT NULL REFERENCES investment_mous (id) ON DELETE CASCADE,
  stage TEXT NOT NULL,
  milestone_status TEXT NOT NULL DEFAULT 'completed' CHECK (milestone_status IN ('planned','completed','delayed','blocked')),
  milestone_on DATE,
  note TEXT NOT NULL DEFAULT '',
  source_id BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url TEXT NOT NULL DEFAULT '',
  verification_state TEXT NOT NULL DEFAULT 'candidate' CHECK (verification_state IN ('candidate','verified','rejected')),
  created_by UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_by UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_investment_milestones_mou ON investment_milestones (mou_id, milestone_on DESC NULLS LAST, id DESC);
CREATE TABLE IF NOT EXISTS investment_constraints (
  id BIGSERIAL PRIMARY KEY,
  district_id INTEGER REFERENCES districts (id) ON DELETE SET NULL,
  mou_id BIGINT REFERENCES investment_mous (id) ON DELETE CASCADE,
  category TEXT NOT NULL CHECK (category IN ('land','power','water','logistics','skills','approvals','finance','evidence','other')),
  severity TEXT NOT NULL DEFAULT 'medium' CHECK (severity IN ('low','medium','high','critical')),
  title TEXT NOT NULL,
  detail TEXT NOT NULL DEFAULT '',
  status TEXT NOT NULL DEFAULT 'open' CHECK (status IN ('open','monitoring','resolved')),
  owner TEXT NOT NULL DEFAULT '',
  source_id BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  source_url TEXT NOT NULL DEFAULT '',
  raised_on DATE NOT NULL DEFAULT CURRENT_DATE,
  resolved_on DATE,
  public BOOLEAN NOT NULL DEFAULT FALSE,
  created_by UUID REFERENCES users (id) ON DELETE SET NULL,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  CHECK (district_id IS NOT NULL OR mou_id IS NOT NULL)
);
CREATE INDEX IF NOT EXISTS idx_investment_constraints_open ON investment_constraints (status, severity, district_id);
CREATE TABLE IF NOT EXISTS industry_ingestion_candidates (
  id BIGSERIAL PRIMARY KEY,
  source_id BIGINT REFERENCES industry_sources (id) ON DELETE SET NULL,
  run_id BIGINT REFERENCES industry_sync_runs (id) ON DELETE SET NULL,
  entity_type TEXT NOT NULL CHECK (entity_type IN ('mou','milestone','constraint','event')),
  external_ref TEXT NOT NULL DEFAULT '',
  dedupe_key TEXT NOT NULL,
  payload JSONB NOT NULL,
  confidence NUMERIC,
  review_status TEXT NOT NULL DEFAULT 'pending' CHECK (review_status IN ('pending','accepted','rejected')),
  review_note TEXT NOT NULL DEFAULT '',
  created_by UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_by UUID REFERENCES users (id) ON DELETE SET NULL,
  reviewed_at TIMESTAMPTZ,
  created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
  UNIQUE (dedupe_key)
);
CREATE INDEX IF NOT EXISTS idx_industry_candidates_review ON industry_ingestion_candidates (review_status, created_at DESC);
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
CREATE INDEX IF NOT EXISTS idx_park_register_district ON industrial_park_register (district_id);`

type IndustrySource struct {
	ID              int64      `json:"id"`
	Key             string     `json:"key"`
	Name            string     `json:"name"`
	Publisher       string     `json:"publisher"`
	URL             string     `json:"url"`
	ResourceID      string     `json:"resourceId,omitempty"`
	Kind            string     `json:"kind"`
	Cadence         string     `json:"cadence,omitempty"`
	MethodologyNote string     `json:"methodologyNote,omitempty"`
	LicenceNote     string     `json:"licenceNote,omitempty"`
	DataAsOf        *time.Time `json:"dataAsOf,omitempty"`
	LastSuccessAt   *time.Time `json:"lastSuccessAt,omitempty"`
}

type DistrictIndustry struct {
	ID                        int      `json:"id"`
	LGDCode                   int      `json:"lgdCode"`
	Slug                      string   `json:"slug"`
	Name                      string   `json:"name"`
	NameLocal                 string   `json:"nameLocal,omitempty"`
	Population                int      `json:"population,omitempty"`
	PopulationYear            int      `json:"populationYear,omitempty"`
	MajorIndustries           []string `json:"majorIndustries"`
	LeadingSectors            []string `json:"leadingSectors"`
	UDYAMTotal                int      `json:"udyamTotal"`
	UDYAMMicro                int      `json:"udyamMicro"`
	UDYAMSmall                int      `json:"udyamSmall"`
	UDYAMMedium               int      `json:"udyamMedium"`
	UDYAMManufacturing        int      `json:"udyamManufacturing"`
	UDYAMServices             int      `json:"udyamServices"`
	GDDPCrore                 float64  `json:"gddpCrore"`
	ManufacturingGVACrore     float64  `json:"manufacturingGvaCrore"`
	PerCapitaIncomeRupees     int      `json:"perCapitaIncomeRupees"`
	BusinessRegistrations10K  float64  `json:"businessRegistrationsPer10k,omitempty"`
	ManufacturingSharePct     float64  `json:"manufacturingSharePct,omitempty"`
	MOUCount                  int      `json:"mouCount"`
	CommittedInvestmentCrore  float64  `json:"committedInvestmentCrore"`
	CommittedJobs             int      `json:"committedJobs"`
	OperatingProjects         int      `json:"operatingProjects"`
	IndustrialSites           int      `json:"industrialSites"`
	IndustrialAvailableAcres  float64  `json:"industrialAvailableAcres"`
	CommercialAvailableAcres  float64  `json:"commercialAvailableAcres"`
	OpenConstraints           int      `json:"openConstraints"`
	DataCompletenessPct       int      `json:"dataCompletenessPct"`
	HasDistrictEmploymentData bool     `json:"hasDistrictEmploymentData"`
}

type MOUParty struct {
	Name      string `json:"name"`
	Role      string `json:"role"`
	IsPrimary bool   `json:"isPrimary"`
}

type MOUDistrict struct {
	ID                       int      `json:"id"`
	LGDCode                  int      `json:"lgdCode"`
	Name                     string   `json:"name"`
	NameLocal                string   `json:"nameLocal,omitempty"`
	CommittedInvestmentCrore *float64 `json:"committedInvestmentCrore,omitempty"`
	CommittedJobs            *int     `json:"committedJobs,omitempty"`
}

type MOURecord struct {
	ID                       int64         `json:"id"`
	ExternalRef              string        `json:"externalRef,omitempty"`
	Title                    string        `json:"title"`
	Sector                   string        `json:"sector,omitempty"`
	EventID                  *int64        `json:"eventId,omitempty"`
	EventSlug                string        `json:"eventSlug,omitempty"`
	EventName                string        `json:"eventName,omitempty"`
	SignedOn                 *time.Time    `json:"signedOn,omitempty"`
	AgreementStatus          string        `json:"agreementStatus"`
	ProjectStage             string        `json:"projectStage"`
	VerificationState        string        `json:"verificationState"`
	CommittedInvestmentCrore *float64      `json:"committedInvestmentCrore,omitempty"`
	CommittedJobs            *int          `json:"committedJobs,omitempty"`
	Parties                  []MOUParty    `json:"parties"`
	Districts                []MOUDistrict `json:"districts"`
	SourceName               string        `json:"sourceName,omitempty"`
	SourceURL                string        `json:"sourceUrl,omitempty"`
	EvidenceNote             string        `json:"evidenceNote,omitempty"`
	StatusAsOf               *time.Time    `json:"statusAsOf,omitempty"`
	LastMilestone            string        `json:"lastMilestone,omitempty"`
	LastMilestoneOn          *time.Time    `json:"lastMilestoneOn,omitempty"`
	ImplementationStatusGap  bool          `json:"implementationStatusGap"`
}

type MOUFilter struct {
	Stage       string
	Sector      string
	DistrictLGD int
	EventSlug   string
}

type InvestmentEvent struct {
	ID                int64                 `json:"id"`
	Slug              string                `json:"slug"`
	Name              string                `json:"name"`
	OccurredOn        *time.Time            `json:"occurredOn,omitempty"`
	Venue             string                `json:"venue,omitempty"`
	Description       string                `json:"description,omitempty"`
	CaptureStatus     string                `json:"captureStatus"`
	VerificationState string                `json:"verificationState"`
	SourceName        string                `json:"sourceName,omitempty"`
	SourceURL         string                `json:"sourceUrl,omitempty"`
	MOUCount          *int                  `json:"mouCount,omitempty"`
	InvestmentCrore   *float64              `json:"investmentCrore,omitempty"`
	CommittedJobs     *int                  `json:"committedJobs,omitempty"`
	ReportedSummary   *EventReportedSummary `json:"reportedSummary,omitempty"`
	Breakdowns        []EventBreakdown      `json:"breakdowns"`
}

// EventReportedSummary is an event headline backed by reviewed primary
// evidence. Derived summaries may remain stored for comparison in the review
// desk, but ListEvents never exposes them to the public API.
type EventReportedSummary struct {
	CompanyMOUCount             int        `json:"companyMouCount"`
	InstitutionalPactCount      int        `json:"institutionalPactCount"`
	ProjectCount                *int       `json:"projectCount,omitempty"`
	CommittedInvestmentCrore    float64    `json:"committedInvestmentCrore"`
	ProjectedJobs               int        `json:"projectedJobs"`
	First100DaysInvestmentCrore *float64   `json:"first100DaysInvestmentCrore,omitempty"`
	First100DaysProjectedJobs   *int       `json:"first100DaysProjectedJobs,omitempty"`
	SectorCount                 *int       `json:"sectorCount,omitempty"`
	DistrictCount               *int       `json:"districtCount,omitempty"`
	InstitutionalPartners       []string   `json:"institutionalPartners"`
	IndividualRegisterStatus    string     `json:"individualRegisterStatus"`
	EvidenceNote                string     `json:"evidenceNote,omitempty"`
	StatusAsOf                  *time.Time `json:"statusAsOf,omitempty"`
	SourceName                  string     `json:"sourceName,omitempty"`
	SourceURL                   string     `json:"sourceUrl,omitempty"`
	SourcePage                  string     `json:"sourcePage,omitempty"`
}

type EventBreakdown struct {
	ID                       int64    `json:"id"`
	Scope                    string   `json:"scope"`
	Dimension                string   `json:"dimension"`
	Category                 string   `json:"category"`
	DistrictLGD              *int     `json:"districtLgd,omitempty"`
	DistrictName             string   `json:"districtName,omitempty"`
	ProjectCount             *int     `json:"projectCount,omitempty"`
	CommittedInvestmentCrore *float64 `json:"committedInvestmentCrore,omitempty"`
	ProjectedJobs            *int     `json:"projectedJobs,omitempty"`
	EvidenceNote             string   `json:"evidenceNote,omitempty"`
	SourceURL                string   `json:"sourceUrl,omitempty"`
	SourcePage               string   `json:"sourcePage,omitempty"`
}

type IndustryHeadline struct {
	UDYAMRegistrations       int     `json:"udyamRegistrations"`
	RegisteredFactories      int     `json:"registeredFactories"`
	FactoryWorkers           int     `json:"factoryWorkers"`
	FactoryPersonsEngaged    int     `json:"factoryPersonsEngaged"`
	VerifiedMOUs             int     `json:"verifiedMous"`
	CommittedInvestmentCrore float64 `json:"committedInvestmentCrore"`
	CommittedJobs            int     `json:"committedJobs"`
	OperatingProjects        int     `json:"operatingProjects"`
	IndustrialSites          int     `json:"industrialSites"`
	IndustrialAvailableAcres float64 `json:"industrialAvailableAcres"`
	CommercialAvailableAcres float64 `json:"commercialAvailableAcres"`
	// Official aggregate commitments (the headline OfficialAggregate). Never
	// added to the per-company verified figures above.
	OfficialMOUs                     *int     `json:"officialMous,omitempty"`
	OfficialCommittedInvestmentCrore *float64 `json:"officialCommittedInvestmentCrore,omitempty"`
	OfficialJobs                     *int     `json:"officialJobs,omitempty"`
	OfficialPeriodLabel              string   `json:"officialPeriodLabel,omitempty"`
}

type IndustryEvidenceCoverage struct {
	Districts               int `json:"districts"`
	UDYAMDistricts          int `json:"udyamDistricts"`
	IncomeDistricts         int `json:"incomeDistricts"`
	EmploymentDistricts     int `json:"employmentDistricts"`
	MOUStatusNotPublished   int `json:"mouStatusNotPublished"`
	IndustrialSites         int `json:"industrialSites"`
	GeocodedIndustrialSites int `json:"geocodedIndustrialSites"`
	PendingCandidates       int `json:"pendingCandidates"`
}

type IndustryGap struct {
	Key      string `json:"key"`
	Severity string `json:"severity"`
	Title    string `json:"title"`
	Detail   string `json:"detail"`
	Action   string `json:"action"`
	Count    int    `json:"count"`
	Derived  bool   `json:"derived"`
}

type StageCount struct {
	Stage string `json:"stage"`
	Count int    `json:"count"`
}

type IndustryOverview struct {
	GeneratedAt time.Time                `json:"generatedAt"`
	DataAsOf    *time.Time               `json:"dataAsOf,omitempty"`
	Headline    IndustryHeadline         `json:"headline"`
	Coverage    IndustryEvidenceCoverage `json:"coverage"`
	Stages      []StageCount             `json:"stages"`
	Gaps        []IndustryGap            `json:"gaps"`
	Districts   []DistrictIndustry       `json:"districts"`
	MOUs        []MOURecord              `json:"mous"`
	Events      []InvestmentEvent        `json:"events"`
	Sources     []IndustrySource         `json:"sources"`
	// Official, government-reported totals (no company-wise list).
	OfficialAggregates []OfficialAggregate `json:"officialAggregates"`
	// The official SIPCOT park register (Policy Note), distinct from the
	// land-availability portal rows behind IndustrialSites.
	ParkRegister *ParkRegister `json:"parkRegister,omitempty"`
	// Every statewide metric with its own period and citation.
	StateMetrics []StateMetric `json:"stateMetrics"`
}

func (s *IndustryStore) ListSources(ctx context.Context) ([]IndustrySource, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, source_key, name, publisher, source_url, resource_id, source_kind,
		       cadence, methodology_note, licence_note, data_as_of, last_success_at
		FROM industry_sources
		WHERE source_kind IN ('official','operator')
		  AND (
		    EXISTS (SELECT 1 FROM industry_district_metrics metric
		      WHERE metric.source_id=industry_sources.id
		        AND metric.id=(SELECT latest.id FROM industry_district_metrics latest
		          WHERE latest.district_id=metric.district_id AND latest.metric_key=metric.metric_key
		          ORDER BY latest.observed_on DESC NULLS LAST, latest.id DESC LIMIT 1))
		    OR EXISTS (SELECT 1 FROM industry_state_metrics metric
		      WHERE metric.source_id=industry_sources.id
		        AND metric.id=(SELECT latest.id FROM industry_state_metrics latest
		          WHERE latest.metric_key=metric.metric_key
		          ORDER BY latest.observed_on DESC NULLS LAST, latest.id DESC LIMIT 1))
		    OR EXISTS (SELECT 1 FROM industrial_sites site
		      WHERE site.source_id=industry_sources.id AND site.active)
		    OR EXISTS (SELECT 1 FROM investment_mous mou
		      WHERE mou.source_id=industry_sources.id AND mou.public AND mou.verification_state='verified')
		    OR EXISTS (SELECT 1 FROM investment_milestones milestone
		      JOIN investment_mous mou ON mou.id=milestone.mou_id
		      WHERE milestone.source_id=industry_sources.id AND milestone.verification_state='verified'
		        AND mou.public AND mou.verification_state='verified')
		    OR EXISTS (SELECT 1 FROM investment_events event
		      WHERE event.source_id=industry_sources.id AND event.public AND event.verification_state='verified')
		    OR EXISTS (SELECT 1 FROM investment_event_reported_summaries summary
		      JOIN investment_events event ON event.id=summary.event_id
		      WHERE summary.source_id=industry_sources.id AND event.public AND event.verification_state='verified')
		    OR EXISTS (SELECT 1 FROM investment_event_breakdowns breakdown
		      JOIN investment_events event ON event.id=breakdown.event_id
		      WHERE breakdown.source_id=industry_sources.id AND event.public AND event.verification_state='verified')
		    OR EXISTS (SELECT 1 FROM investment_official_aggregates aggregate
		      WHERE aggregate.source_id=industry_sources.id AND aggregate.public)
		    OR EXISTS (SELECT 1 FROM industrial_park_register park
		      WHERE park.source_id=industry_sources.id)
		    OR EXISTS (SELECT 1 FROM investment_constraints constraint_row
		      WHERE constraint_row.source_id=industry_sources.id AND constraint_row.public)
		  )
		ORDER BY publisher, name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []IndustrySource{}
	for rows.Next() {
		var x IndustrySource
		if err := rows.Scan(&x.ID, &x.Key, &x.Name, &x.Publisher, &x.URL, &x.ResourceID,
			&x.Kind, &x.Cadence, &x.MethodologyNote, &x.LicenceNote, &x.DataAsOf, &x.LastSuccessAt); err != nil {
			return nil, err
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *IndustryStore) ListDistrictIndustries(ctx context.Context) ([]DistrictIndustry, error) {
	rows, err := s.pool.Query(ctx, `
		WITH latest AS (
		  -- One value per district and metric: the most recently observed
		  -- (a live sync outranks an older embedded snapshot).
		  SELECT DISTINCT ON (idm.district_id, idm.metric_key) idm.district_id, idm.metric_key, idm.value
		  FROM industry_district_metrics idm
		  JOIN industry_sources metric_source ON metric_source.id=idm.source_id
		    AND metric_source.source_kind IN ('official','operator')
		  ORDER BY idm.district_id, idm.metric_key, idm.observed_on DESC NULLS LAST, idm.id DESC
		), m AS (
		  SELECT district_id,
		    MAX(value::double precision) FILTER (WHERE metric_key='udyam_total') AS udyam_total,
		    MAX(value::double precision) FILTER (WHERE metric_key='udyam_micro') AS udyam_micro,
		    MAX(value::double precision) FILTER (WHERE metric_key='udyam_small') AS udyam_small,
		    MAX(value::double precision) FILTER (WHERE metric_key='udyam_medium') AS udyam_medium,
		    MAX(value::double precision) FILTER (WHERE metric_key='udyam_manufacturing') AS udyam_manufacturing,
		    MAX(value::double precision) FILTER (WHERE metric_key='udyam_services') AS udyam_services,
		    MAX(value::double precision) FILTER (WHERE metric_key='gddp_current_lakh') AS gddp_lakh,
		    MAX(value::double precision) FILTER (WHERE metric_key='manufacturing_gva_current_lakh') AS manufacturing_lakh,
		    MAX(value::double precision) FILTER (WHERE metric_key='per_capita_income_rupees') AS per_capita,
		    COUNT(*) FILTER (WHERE metric_key='district_employment') AS employment_rows
		  FROM latest
		  GROUP BY district_id
		), sites AS (
		  SELECT district_id, COUNT(*) FILTER (WHERE active) AS site_count,
		    COALESCE(SUM(industrial_available_acres) FILTER (WHERE active),0)::double precision AS industrial_acres,
		    COALESCE(SUM(commercial_available_acres) FILTER (WHERE active),0)::double precision AS commercial_acres
		  FROM industrial_sites si
		  JOIN industry_sources site_source ON site_source.id=si.source_id
		    AND site_source.source_kind IN ('official','operator')
		  GROUP BY district_id
		), mous AS (
		  SELECT md.district_id, COUNT(DISTINCT im.id) AS mou_count,
		    -- An agreement naming several districts without a split is not
		    -- credited in full to each of them.
		    COALESCE(SUM(COALESCE(md.committed_investment_crore, CASE WHEN nd.n=1 THEN im.committed_investment_crore END)),0)::double precision AS investment,
		    COALESCE(SUM(COALESCE(md.committed_jobs, CASE WHEN nd.n=1 THEN im.committed_jobs END)),0)::bigint AS jobs,
		    COUNT(DISTINCT im.id) FILTER (WHERE im.project_stage='operations') AS operating
		  FROM investment_mou_districts md
		  JOIN investment_mous im ON im.id=md.mou_id
		  JOIN (SELECT mou_id, count(*) AS n FROM investment_mou_districts GROUP BY mou_id) nd ON nd.mou_id=md.mou_id
		  JOIN industry_sources mou_source ON mou_source.id=im.source_id
		    AND mou_source.source_kind IN ('official','operator')
		  WHERE im.public AND im.verification_state='verified'
		  GROUP BY md.district_id
		), constraints AS (
		  SELECT district_id, COUNT(*) AS open_count FROM investment_constraints
		  WHERE public AND status <> 'resolved' AND district_id IS NOT NULL GROUP BY district_id
		)
		SELECT d.id, d.lgd_code, `+slugExpr+`, d.name, COALESCE(d.name_local,''),
		       0, 0,
		       '{}'::text[], '{}'::text[],
		       COALESCE(m.udyam_total,0)::int, COALESCE(m.udyam_micro,0)::int,
		       COALESCE(m.udyam_small,0)::int, COALESCE(m.udyam_medium,0)::int,
		       COALESCE(m.udyam_manufacturing,0)::int, COALESCE(m.udyam_services,0)::int,
		       COALESCE(m.gddp_lakh,0)/100.0, COALESCE(m.manufacturing_lakh,0)/100.0,
		       COALESCE(m.per_capita,0)::int, COALESCE(mous.mou_count,0)::int,
		       COALESCE(mous.investment,0), COALESCE(mous.jobs,0)::int, COALESCE(mous.operating,0)::int,
		       COALESCE(sites.site_count,0)::int, COALESCE(sites.industrial_acres,0),
		       COALESCE(sites.commercial_acres,0), COALESCE(constraints.open_count,0)::int,
		       COALESCE(m.employment_rows,0) > 0
		FROM districts d
		LEFT JOIN m ON m.district_id=d.id
		LEFT JOIN sites ON sites.district_id=d.id
		LEFT JOIN mous ON mous.district_id=d.id
		LEFT JOIN constraints ON constraints.district_id=d.id
		ORDER BY COALESCE(m.udyam_total,0) DESC, d.name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DistrictIndustry{}
	for rows.Next() {
		var d DistrictIndustry
		if err := rows.Scan(&d.ID, &d.LGDCode, &d.Slug, &d.Name, &d.NameLocal,
			&d.Population, &d.PopulationYear, &d.MajorIndustries, &d.LeadingSectors,
			&d.UDYAMTotal, &d.UDYAMMicro, &d.UDYAMSmall, &d.UDYAMMedium,
			&d.UDYAMManufacturing, &d.UDYAMServices, &d.GDDPCrore,
			&d.ManufacturingGVACrore, &d.PerCapitaIncomeRupees, &d.MOUCount,
			&d.CommittedInvestmentCrore, &d.CommittedJobs, &d.OperatingProjects,
			&d.IndustrialSites, &d.IndustrialAvailableAcres, &d.CommercialAvailableAcres,
			&d.OpenConstraints, &d.HasDistrictEmploymentData); err != nil {
			return nil, err
		}
		if d.Population > 0 {
			d.BusinessRegistrations10K = float64(d.UDYAMTotal) * 10000 / float64(d.Population)
		}
		if d.UDYAMTotal > 0 {
			d.ManufacturingSharePct = float64(d.UDYAMManufacturing) * 100 / float64(d.UDYAMTotal)
		}
		coverage := 0
		if d.UDYAMTotal > 0 {
			coverage++
		}
		if d.GDDPCrore > 0 {
			coverage++
		}
		if len(d.MajorIndustries) > 0 || len(d.LeadingSectors) > 0 {
			coverage++
		}
		if d.HasDistrictEmploymentData {
			coverage++
		}
		d.DataCompletenessPct = coverage * 25
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *IndustryStore) ListMOUs(ctx context.Context, f MOUFilter) ([]MOURecord, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT im.id, COALESCE(im.external_ref,''), im.title, im.sector, im.event_id,
		       COALESCE(ev.slug,''), COALESCE(ev.name,''), im.signed_on,
		       im.agreement_status, im.project_stage, im.verification_state,
		       im.committed_investment_crore::double precision, im.committed_jobs,
		       COALESCE((SELECT jsonb_agg(jsonb_build_object(
		         'name', p.name, 'role', p.party_role, 'isPrimary', p.is_primary)
		         ORDER BY p.is_primary DESC, p.name) FROM investment_mou_parties p WHERE p.mou_id=im.id),'[]'::jsonb),
		       COALESCE((SELECT jsonb_agg(jsonb_build_object(
		         'id', d.id, 'lgdCode', d.lgd_code, 'name', d.name, 'nameLocal', COALESCE(d.name_local,''),
		         'committedInvestmentCrore', md.committed_investment_crore::double precision,
		         'committedJobs', md.committed_jobs) ORDER BY d.name)
		         FROM investment_mou_districts md JOIN districts d ON d.id=md.district_id
		         WHERE md.mou_id=im.id),'[]'::jsonb),
		       COALESCE(src.name,''), COALESCE(NULLIF(im.source_url,''),src.source_url,''),
		       im.evidence_note, im.status_as_of,
		       COALESCE((SELECT m.note FROM investment_milestones m
		         JOIN industry_sources milestone_source ON milestone_source.id=m.source_id
		           AND milestone_source.source_kind IN ('official','operator')
		         WHERE m.mou_id=im.id AND m.verification_state='verified'
		         ORDER BY m.milestone_on DESC NULLS LAST, m.id DESC LIMIT 1),''),
		       (SELECT m.milestone_on FROM investment_milestones m
		         JOIN industry_sources milestone_source ON milestone_source.id=m.source_id
		           AND milestone_source.source_kind IN ('official','operator')
		         WHERE m.mou_id=im.id AND m.verification_state='verified'
		         ORDER BY m.milestone_on DESC NULLS LAST, m.id DESC LIMIT 1)
		FROM investment_mous im
		LEFT JOIN investment_events ev ON ev.id=im.event_id
		JOIN industry_sources src ON src.id=im.source_id AND src.source_kind IN ('official','operator')
		WHERE im.public AND im.verification_state='verified'
		  AND ($1='' OR im.project_stage=$1)
		  AND ($2='' OR lower(im.sector)=lower($2))
		  AND ($3=0 OR EXISTS (SELECT 1 FROM investment_mou_districts md
		    JOIN districts d ON d.id=md.district_id WHERE md.mou_id=im.id AND d.lgd_code=$3))
		  AND ($4='' OR ev.slug=$4)
		ORDER BY im.signed_on DESC NULLS LAST, im.id DESC`, f.Stage, f.Sector, f.DistrictLGD, f.EventSlug)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []MOURecord{}
	for rows.Next() {
		var x MOURecord
		var partyJSON, districtJSON []byte
		if err := rows.Scan(&x.ID, &x.ExternalRef, &x.Title, &x.Sector, &x.EventID,
			&x.EventSlug, &x.EventName, &x.SignedOn, &x.AgreementStatus, &x.ProjectStage,
			&x.VerificationState, &x.CommittedInvestmentCrore, &x.CommittedJobs,
			&partyJSON, &districtJSON, &x.SourceName, &x.SourceURL, &x.EvidenceNote,
			&x.StatusAsOf, &x.LastMilestone, &x.LastMilestoneOn); err != nil {
			return nil, err
		}
		if err := json.Unmarshal(partyJSON, &x.Parties); err != nil {
			return nil, fmt.Errorf("decode mou parties: %w", err)
		}
		if err := json.Unmarshal(districtJSON, &x.Districts); err != nil {
			return nil, fmt.Errorf("decode mou districts: %w", err)
		}
		x.ImplementationStatusGap = x.ProjectStage == "status_not_published" || x.StatusAsOf == nil
		out = append(out, x)
	}
	return out, rows.Err()
}

func (s *IndustryStore) ListEvents(ctx context.Context) ([]InvestmentEvent, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ev.id, ev.slug, ev.name, ev.occurred_on, ev.venue, ev.description,
		       ev.capture_status, ev.verification_state, COALESCE(src.name,''),
		       CASE WHEN src.id IS NULL THEN '' ELSE COALESCE(NULLIF(ev.source_url,''),src.source_url,'') END,
		       COUNT(im.id) FILTER (WHERE im.public AND im.verification_state='verified')::int,
		       COALESCE(SUM(im.committed_investment_crore) FILTER (WHERE im.public AND im.verification_state='verified'),0)::double precision,
		       COALESCE(SUM(im.committed_jobs) FILTER (WHERE im.public AND im.verification_state='verified'),0)::int,
		       ers.event_id, COALESCE(ers.company_mou_count,0)::int,
		       COALESCE(ers.institutional_pact_count,0)::int, ers.project_count,
		       COALESCE(ers.committed_investment_crore,0)::double precision,
		       COALESCE(ers.projected_jobs,0)::int,
		       ers.first_100_days_investment_crore::double precision,
		       ers.first_100_days_projected_jobs, ers.sector_count,
		       ers.district_count, COALESCE(ers.individual_register_status,''),
		       COALESCE(ers.evidence_note,''), ers.status_as_of,
		       COALESCE(ersrc.name,''), COALESCE(NULLIF(ers.source_url,''),ersrc.source_url,''),
		       COALESCE(ers.institutional_partners,'{}'::text[]), COALESCE(ers.source_page,'')
		FROM investment_events ev
		LEFT JOIN industry_sources src ON src.id=ev.source_id AND src.source_kind IN ('official','operator')
		LEFT JOIN investment_mous im ON im.event_id=ev.id
		  AND EXISTS (SELECT 1 FROM industry_sources mou_source
		    WHERE mou_source.id=im.source_id AND mou_source.source_kind IN ('official','operator'))
		LEFT JOIN investment_event_reported_summaries ers ON ers.event_id=ev.id
		  AND ev.verification_state='verified'
		  AND EXISTS (SELECT 1 FROM industry_sources publication_source
		    WHERE publication_source.id=ers.source_id
		      AND publication_source.source_kind IN ('official','operator'))
		LEFT JOIN industry_sources ersrc ON ersrc.id=ers.source_id
		  AND ersrc.source_kind IN ('official','operator')
		WHERE ev.public
		GROUP BY ev.id, src.id, src.name, src.source_url, ers.event_id, ers.company_mou_count,
		         ers.institutional_pact_count, ers.project_count, ers.committed_investment_crore,
		         ers.projected_jobs, ers.first_100_days_investment_crore,
		         ers.first_100_days_projected_jobs, ers.sector_count, ers.district_count,
		         ers.individual_register_status, ers.evidence_note, ers.status_as_of,
		         ersrc.name, ersrc.source_url, ers.source_url, ers.institutional_partners, ers.source_page
		ORDER BY ev.occurred_on DESC NULLS LAST, ev.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []InvestmentEvent{}
	for rows.Next() {
		var x InvestmentEvent
		var mouCount, committedJobs int
		var investmentCrore float64
		var summaryEventID *int64
		var summary EventReportedSummary
		if err := rows.Scan(&x.ID, &x.Slug, &x.Name, &x.OccurredOn, &x.Venue,
			&x.Description, &x.CaptureStatus, &x.VerificationState, &x.SourceName,
			&x.SourceURL, &mouCount, &investmentCrore, &committedJobs,
			&summaryEventID, &summary.CompanyMOUCount, &summary.InstitutionalPactCount,
			&summary.ProjectCount, &summary.CommittedInvestmentCrore, &summary.ProjectedJobs,
			&summary.First100DaysInvestmentCrore, &summary.First100DaysProjectedJobs,
			&summary.SectorCount, &summary.DistrictCount, &summary.IndividualRegisterStatus,
			&summary.EvidenceNote, &summary.StatusAsOf, &summary.SourceName, &summary.SourceURL,
			&summary.InstitutionalPartners, &summary.SourcePage); err != nil {
			return nil, err
		}
		if summaryEventID != nil {
			x.ReportedSummary = &summary
		}
		if x.VerificationState == "verified" {
			x.MOUCount = &mouCount
			x.InvestmentCrore = &investmentCrore
			x.CommittedJobs = &committedJobs
		}
		x.Breakdowns = []EventBreakdown{}
		out = append(out, x)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	breakdownRows, err := s.pool.Query(ctx, `
		SELECT eb.event_id, eb.id, eb.scope, eb.dimension, eb.category, d.lgd_code,
		       COALESCE(d.name,''), eb.project_count, eb.committed_investment_crore::double precision,
		       eb.projected_jobs, eb.evidence_note, eb.source_page,
		       COALESCE(NULLIF(eb.source_url,''),src.source_url,'')
		FROM investment_event_breakdowns eb
		JOIN investment_events ev ON ev.id=eb.event_id AND ev.public
		  AND ev.verification_state='verified'
		LEFT JOIN districts d ON d.id=eb.district_id
		JOIN industry_sources src ON src.id=eb.source_id
		  AND src.source_kind IN ('official','operator')
		ORDER BY eb.event_id, eb.scope, eb.dimension, eb.committed_investment_crore DESC NULLS LAST, eb.id`)
	if err != nil {
		return nil, err
	}
	defer breakdownRows.Close()
	eventIndex := make(map[int64]int, len(out))
	for i := range out {
		eventIndex[out[i].ID] = i
	}
	for breakdownRows.Next() {
		var eventID int64
		var item EventBreakdown
		if err := breakdownRows.Scan(&eventID, &item.ID, &item.Scope, &item.Dimension,
			&item.Category, &item.DistrictLGD, &item.DistrictName, &item.ProjectCount,
			&item.CommittedInvestmentCrore, &item.ProjectedJobs, &item.EvidenceNote, &item.SourcePage,
			&item.SourceURL); err != nil {
			return nil, err
		}
		if i, ok := eventIndex[eventID]; ok {
			out[i].Breakdowns = append(out[i].Breakdowns, item)
		}
	}
	return out, breakdownRows.Err()
}

func (s *IndustryStore) stateMetric(ctx context.Context, key string) (float64, error) {
	var v float64
	err := s.pool.QueryRow(ctx, `SELECT COALESCE((SELECT ism.value::double precision
		FROM industry_state_metrics ism
		JOIN industry_sources src ON src.id=ism.source_id AND src.source_kind IN ('official','operator')
		WHERE ism.metric_key=$1 ORDER BY ism.observed_on DESC NULLS LAST, ism.id DESC LIMIT 1),0)`, key).Scan(&v)
	return v, err
}

func (s *IndustryStore) Overview(ctx context.Context) (*IndustryOverview, error) {
	districts, err := s.ListDistrictIndustries(ctx)
	if err != nil {
		return nil, err
	}
	mous, err := s.ListMOUs(ctx, MOUFilter{})
	if err != nil {
		return nil, err
	}
	events, err := s.ListEvents(ctx)
	if err != nil {
		return nil, err
	}
	sources, err := s.ListSources(ctx)
	if err != nil {
		return nil, err
	}

	aggregates, err := s.ListOfficialAggregates(ctx)
	if err != nil {
		return nil, err
	}
	parkRegister, err := s.ParkRegister(ctx)
	if err != nil {
		return nil, err
	}
	stateMetrics, err := s.ListStateMetrics(ctx)
	if err != nil {
		return nil, err
	}

	o := &IndustryOverview{GeneratedAt: time.Now().UTC(), Districts: districts, MOUs: mous, Events: events, Sources: sources,
		OfficialAggregates: aggregates, ParkRegister: parkRegister, StateMetrics: stateMetrics}
	for _, a := range aggregates {
		if a.Headline && a.Kind == "commitments" {
			o.Headline.OfficialMOUs = a.MOUCount
			o.Headline.OfficialCommittedInvestmentCrore = a.InvestmentCrore
			o.Headline.OfficialJobs = a.Jobs
			o.Headline.OfficialPeriodLabel = a.PeriodLabel
			break
		}
	}
	for _, source := range sources {
		if source.DataAsOf == nil || (o.DataAsOf != nil && !source.DataAsOf.After(*o.DataAsOf)) {
			continue
		}
		latest := *source.DataAsOf
		o.DataAsOf = &latest
	}
	udyam, err := s.stateMetric(ctx, "udyam_total")
	if err != nil {
		return nil, err
	}
	factories, err := s.stateMetric(ctx, "asi_registered_factories")
	if err != nil {
		return nil, err
	}
	workers, err := s.stateMetric(ctx, "asi_workers")
	if err != nil {
		return nil, err
	}
	personsEngaged, err := s.stateMetric(ctx, "asi_persons_engaged")
	if err != nil {
		return nil, err
	}
	o.Headline.UDYAMRegistrations = int(udyam)
	o.Headline.RegisteredFactories = int(factories)
	o.Headline.FactoryWorkers = int(workers)
	o.Headline.FactoryPersonsEngaged = int(personsEngaged)

	stageMap := map[string]int{}
	for _, m := range mous {
		o.Headline.VerifiedMOUs++
		if m.CommittedInvestmentCrore != nil {
			o.Headline.CommittedInvestmentCrore += *m.CommittedInvestmentCrore
		}
		if m.CommittedJobs != nil {
			o.Headline.CommittedJobs += *m.CommittedJobs
		}
		if m.ProjectStage == "operations" {
			o.Headline.OperatingProjects++
		}
		stageMap[m.ProjectStage]++
		if m.ImplementationStatusGap {
			o.Coverage.MOUStatusNotPublished++
		}
	}
	stageOrder := []string{"status_not_published", "awaiting_details", "site_identification", "approvals", "land_allotted", "construction", "operations", "stalled", "withdrawn"}
	for _, stage := range stageOrder {
		if n := stageMap[stage]; n > 0 {
			o.Stages = append(o.Stages, StageCount{Stage: stage, Count: n})
		}
	}

	o.Coverage.Districts = len(districts)
	for _, d := range districts {
		if d.UDYAMTotal > 0 {
			o.Coverage.UDYAMDistricts++
		}
		if d.GDDPCrore > 0 {
			o.Coverage.IncomeDistricts++
		}
		if d.HasDistrictEmploymentData {
			o.Coverage.EmploymentDistricts++
		}
		o.Headline.IndustrialSites += d.IndustrialSites
		o.Headline.IndustrialAvailableAcres += d.IndustrialAvailableAcres
		o.Headline.CommercialAvailableAcres += d.CommercialAvailableAcres
	}
	o.Coverage.IndustrialSites = o.Headline.IndustrialSites
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*) FILTER (WHERE si.geom IS NOT NULL)::int,
		COUNT(*) FILTER (WHERE si.active)::int FROM industrial_sites si
		JOIN industry_sources src ON src.id=si.source_id AND src.source_kind IN ('official','operator')`).Scan(&o.Coverage.GeocodedIndustrialSites, &o.Coverage.IndustrialSites); err != nil {
		return nil, err
	}
	if err := s.pool.QueryRow(ctx, `SELECT COUNT(*)::int FROM industry_ingestion_candidates WHERE review_status='pending'`).Scan(&o.Coverage.PendingCandidates); err != nil {
		return nil, err
	}

	if o.Coverage.EmploymentDistricts < o.Coverage.Districts {
		o.Gaps = append(o.Gaps, IndustryGap{Key: "district-employment", Severity: "high", Title: "District employment coverage is incomplete", Detail: fmt.Sprintf("Current district-level employment is available for %d of %d districts. Statewide ASI workers and employees are shown separately.", o.Coverage.EmploymentDistricts, o.Coverage.Districts), Action: "Add a reviewed district employment source with definition, period and unit.", Count: o.Coverage.Districts - o.Coverage.EmploymentDistricts, Derived: true})
	}
	if o.Headline.OfficialMOUs != nil && *o.Headline.OfficialMOUs > 0 {
		o.Gaps = append(o.Gaps, IndustryGap{Key: "company-wise-register", Severity: "high", Title: "No official company-wise MoU register", Detail: fmt.Sprintf("The Policy Note reports %d MoUs (%s) only as a total and names some companies without amounts. NammaTN holds %d verified per-company agreement records; the two are never added together.", *o.Headline.OfficialMOUs, o.Headline.OfficialPeriodLabel, o.Headline.VerifiedMOUs), Action: "Attach an official company-wise list (amount, district, jobs) or first-party filings, then verify each agreement.", Count: *o.Headline.OfficialMOUs, Derived: false})
	}
	if o.Coverage.MOUStatusNotPublished > 0 {
		o.Gaps = append(o.Gaps, IndustryGap{Key: "mou-status", Severity: "high", Title: "Implementation status needs evidence", Detail: fmt.Sprintf("%d verified agreement records do not yet have a public project-stage update.", o.Coverage.MOUStatusNotPublished), Action: "Attach a source-backed milestone or mark the project stage from the Data Desk.", Count: o.Coverage.MOUStatusNotPublished, Derived: true})
	}
	for _, ev := range events {
		if (ev.CaptureStatus == "capture_open" || ev.CaptureStatus == "concluded") && ev.VerificationState != "verified" {
			state := "The capture desk is open"
			if ev.CaptureStatus == "concluded" {
				state = "The event has concluded"
			}
			o.Gaps = append(o.Gaps, IndustryGap{Key: "event-" + ev.Slug, Severity: "high", Title: ev.Name + " evidence is awaiting review", Detail: state + ", but no reviewed official event register has been attached. Secondary-source candidates remain non-public.", Action: "Attach the official register or first-party filings, then review each candidate against that evidence.", Count: 0, Derived: false})
		}
	}
	if o.Coverage.GeocodedIndustrialSites < o.Coverage.IndustrialSites {
		o.Gaps = append(o.Gaps, IndustryGap{Key: "industrial-site-geometry", Severity: "medium", Title: "Industrial park coordinates are incomplete", Detail: fmt.Sprintf("%d of %d active SIPCOT land records have local point geometry.", o.Coverage.GeocodedIndustrialSites, o.Coverage.IndustrialSites), Action: "Join SIPCOT GIS features to the site register and review unmatched parks.", Count: o.Coverage.IndustrialSites - o.Coverage.GeocodedIndustrialSites, Derived: true})
	}
	sort.SliceStable(o.Gaps, func(i, j int) bool {
		rank := map[string]int{"critical": 0, "high": 1, "medium": 2, "low": 3}
		return rank[o.Gaps[i].Severity] < rank[o.Gaps[j].Severity]
	})
	return o, nil
}

// SourceID resolves a stable source key for mutations and import runs.
func (s *IndustryStore) SourceID(ctx context.Context, key string) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `SELECT id FROM industry_sources WHERE source_key=$1`, strings.TrimSpace(key)).Scan(&id)
	return id, err
}
