package store

import (
	"context"
	"database/sql"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/budgetdata"
)

// BudgetTransparencyStore is the source-linked RBE/IBE and delivery layer that
// sits beside the live budget ledger. It deliberately keeps source-catalogued
// rows separate from official expenditure actuals: a demand-book allocation is
// not the same thing as a treasury release or a department-reported spend.
type BudgetTransparencyStore struct{ pool *pgxpool.Pool }

func NewBudgetTransparencyStore(pool *pgxpool.Pool) *BudgetTransparencyStore {
	return &BudgetTransparencyStore{pool: pool}
}

const (
	transparencyFY      = "2026-27"
	rbeSpeechURL        = "https://financedept.tn.gov.in/en/my-documents/2020/07/RBE-English_Speech_2026-27_Final-1.pdf"
	publicationIndexURL = "https://financedept.tn.gov.in/en/budget-publications/"
	citizenBudgetURL    = "https://financedept.tn.gov.in/en/my-documents/2020/07/CITIZEN-BUDGET-2026-27-ENGLISH.pdf"
	ibeWorkbookNote     = "IBE figures are the Interim Budget 2026-27 estimates (they match the Budget Estimates column of CAG's monthly accounts); RBE figures are from the Revised Budget 2026-27 speech. Per-demand IBE and RBE totals are in each demand book."
	mtfpRBEURL          = "https://financedept.tn.gov.in/en/my-documents/2020/07/MTFP-ENG_RBE_2026_27.pdf"
)

// EnsureSchema creates the canonical budget-to-delivery tables. All money is
// ₹ crore; nullable amount fields mean the reviewed source did not state a
// standalone amount and must not be inferred by the UI.
func (s *BudgetTransparencyStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS budget_sources (
			id BIGSERIAL PRIMARY KEY,
			fiscal_year TEXT NOT NULL,
			version TEXT NOT NULL,
			publication_no TEXT NOT NULL,
			title TEXT NOT NULL,
			category TEXT NOT NULL DEFAULT '',
			source_url TEXT NOT NULL DEFAULT '',
			source_page TEXT NOT NULL DEFAULT '',
			priority TEXT NOT NULL DEFAULT '',
			value_note TEXT NOT NULL DEFAULT '',
			note TEXT NOT NULL DEFAULT '',
			parse_status TEXT NOT NULL DEFAULT 'catalogued',
			checksum TEXT NOT NULL DEFAULT '',
			retrieved_at DATE NOT NULL DEFAULT CURRENT_DATE,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (fiscal_year, version, publication_no)
		);
		CREATE INDEX IF NOT EXISTS idx_budget_sources_year ON budget_sources (fiscal_year, version);

		CREATE TABLE IF NOT EXISTS budget_demands (
			id BIGSERIAL PRIMARY KEY,
			fiscal_year TEXT NOT NULL,
			version TEXT NOT NULL,
			demand_no INTEGER NOT NULL,
			demand_title TEXT NOT NULL,
			parent_group TEXT NOT NULL DEFAULT '',
			department_slug TEXT NOT NULL DEFAULT '',
			allocation NUMERIC,
			allocation_scope TEXT NOT NULL DEFAULT 'unallocated',
			scope_note TEXT NOT NULL DEFAULT '',
			key_content TEXT NOT NULL DEFAULT '',
			coverage_status TEXT NOT NULL DEFAULT '',
			nammatn_module_coverage TEXT NOT NULL DEFAULT '',
			data_completeness_status TEXT NOT NULL DEFAULT '',
			recommended_content TEXT NOT NULL DEFAULT '',
			source_publication_no TEXT NOT NULL DEFAULT '',
			source_page TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (fiscal_year, version, demand_no)
		);
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS nammatn_module_coverage TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_demands ADD COLUMN IF NOT EXISTS data_completeness_status TEXT NOT NULL DEFAULT '';
		CREATE INDEX IF NOT EXISTS idx_budget_demands_dept ON budget_demands (fiscal_year, department_slug);

		CREATE TABLE IF NOT EXISTS budget_revision_metrics (
			id BIGSERIAL PRIMARY KEY,
			fiscal_year TEXT NOT NULL,
			metric_key TEXT NOT NULL,
			label TEXT NOT NULL,
			unit TEXT NOT NULL DEFAULT '₹ crore',
			ibe_value NUMERIC,
			rbe_value NUMERIC,
			interpretation TEXT NOT NULL DEFAULT '',
			source_url TEXT NOT NULL DEFAULT '',
			UNIQUE (fiscal_year, metric_key)
		);

		CREATE TABLE IF NOT EXISTS budget_announcements_registry (
			id BIGSERIAL PRIMARY KEY,
			registry_id TEXT NOT NULL,
			fiscal_year TEXT NOT NULL,
			department_group TEXT NOT NULL DEFAULT '',
			department_slug TEXT NOT NULL DEFAULT '',
			demand_no INTEGER,
			title TEXT NOT NULL,
			rbe_amount NUMERIC,
			total_project_cost NUMERIC,
			target_scope TEXT NOT NULL DEFAULT '',
			geography TEXT NOT NULL DEFAULT '',
				district_slug TEXT NOT NULL DEFAULT '',
				district_slugs TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[],
			district_allocation NUMERIC,
			district_mapping_note TEXT NOT NULL DEFAULT '',
			district_mapping_basis TEXT NOT NULL DEFAULT 'not_mapped',
			geography_scope TEXT NOT NULL DEFAULT 'multi_district',
			amount_type TEXT NOT NULL DEFAULT 'not_stated',
			amount_purpose TEXT NOT NULL DEFAULT '',
			funding_source TEXT NOT NULL DEFAULT 'not_stated',
			funding_status TEXT NOT NULL DEFAULT 'not_stated',
			programme_period TEXT NOT NULL DEFAULT '',
			current_year_provision NUMERIC,
			non_additive BOOLEAN NOT NULL DEFAULT FALSE,
			reconciliation_status TEXT NOT NULL DEFAULT 'aligned',
			reconciliation_note TEXT NOT NULL DEFAULT '',
			parent_registry_id TEXT NOT NULL DEFAULT '',
			component_type TEXT NOT NULL DEFAULT 'primary',
			audit_candidate_id TEXT NOT NULL DEFAULT '',
			curation_priority TEXT NOT NULL DEFAULT '',
			announcement_type TEXT NOT NULL DEFAULT '',
			initial_status TEXT NOT NULL DEFAULT 'announced',
			tracking_fields TEXT NOT NULL DEFAULT '',
			speech_reference TEXT NOT NULL DEFAULT '',
			source_url TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (fiscal_year, registry_id)
		);
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS district_slug TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS district_slugs TEXT[] NOT NULL DEFAULT ARRAY[]::TEXT[];
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS district_allocation NUMERIC;
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS district_mapping_note TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS district_mapping_basis TEXT NOT NULL DEFAULT 'not_mapped';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS geography_scope TEXT NOT NULL DEFAULT 'multi_district';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS amount_type TEXT NOT NULL DEFAULT 'not_stated';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS amount_purpose TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS funding_source TEXT NOT NULL DEFAULT 'not_stated';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS funding_status TEXT NOT NULL DEFAULT 'not_stated';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS programme_period TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS current_year_provision NUMERIC;
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS non_additive BOOLEAN NOT NULL DEFAULT FALSE;
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS reconciliation_status TEXT NOT NULL DEFAULT 'aligned';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS reconciliation_note TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS parent_registry_id TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS component_type TEXT NOT NULL DEFAULT 'primary';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS audit_candidate_id TEXT NOT NULL DEFAULT '';
		ALTER TABLE budget_announcements_registry ADD COLUMN IF NOT EXISTS curation_priority TEXT NOT NULL DEFAULT '';
		UPDATE budget_announcements_registry SET district_slugs=ARRAY[]::TEXT[] WHERE district_slugs IS NULL;
		UPDATE budget_announcements_registry SET district_mapping_note='' WHERE district_mapping_note IS NULL;
		ALTER TABLE budget_announcements_registry ALTER COLUMN district_slugs SET DEFAULT ARRAY[]::TEXT[];
		ALTER TABLE budget_announcements_registry ALTER COLUMN district_slugs SET NOT NULL;
		ALTER TABLE budget_announcements_registry ALTER COLUMN district_mapping_note SET DEFAULT '';
		ALTER TABLE budget_announcements_registry ALTER COLUMN district_mapping_note SET NOT NULL;
		ALTER TABLE budget_announcements_registry ALTER COLUMN district_mapping_basis SET DEFAULT 'not_mapped';
		ALTER TABLE budget_announcements_registry ALTER COLUMN district_mapping_basis SET NOT NULL;
		CREATE INDEX IF NOT EXISTS idx_budget_announcements_dept ON budget_announcements_registry (fiscal_year, department_slug);
		CREATE INDEX IF NOT EXISTS idx_budget_announcements_district ON budget_announcements_registry (fiscal_year, district_slug);
		CREATE INDEX IF NOT EXISTS idx_budget_announcements_districts ON budget_announcements_registry USING GIN (district_slugs);

		CREATE TABLE IF NOT EXISTS budget_works (
			id BIGSERIAL PRIMARY KEY,
			work_id TEXT NOT NULL,
			fiscal_year TEXT NOT NULL,
			publication_no TEXT NOT NULL,
			department_slug TEXT NOT NULL DEFAULT '',
			title TEXT NOT NULL,
			work_type TEXT NOT NULL DEFAULT '',
			geography TEXT NOT NULL DEFAULT '',
			district_slug TEXT NOT NULL DEFAULT '',
			constituency_slug TEXT NOT NULL DEFAULT '',
			estimated_cost NUMERIC,
			rbe_allocation NUMERIC,
			released_amount NUMERIC,
			spent_amount NUMERIC,
			physical_progress NUMERIC,
			status TEXT NOT NULL DEFAULT 'source_catalogued',
			data_status TEXT NOT NULL DEFAULT '',
			latitude NUMERIC,
			longitude NUMERIC,
			issue_category_slug TEXT NOT NULL DEFAULT '',
			related_announcement_id TEXT NOT NULL DEFAULT '',
			source_url TEXT NOT NULL DEFAULT '',
			source_page TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (fiscal_year, work_id)
		);
		CREATE INDEX IF NOT EXISTS idx_budget_works_geo ON budget_works (fiscal_year, district_slug, publication_no);

		CREATE TABLE IF NOT EXISTS budget_mtfp (
			id BIGSERIAL PRIMARY KEY,
			fiscal_year TEXT NOT NULL UNIQUE,
			stage TEXT NOT NULL DEFAULT 'projection',
			receipts NUMERIC NOT NULL DEFAULT 0,
			revenue_expenditure NUMERIC NOT NULL DEFAULT 0,
			revenue_deficit NUMERIC NOT NULL DEFAULT 0,
			capital_expenditure NUMERIC NOT NULL DEFAULT 0,
			interest_payments NUMERIC NOT NULL DEFAULT 0,
			fiscal_deficit_gsdp NUMERIC NOT NULL DEFAULT 0,
			liabilities_gsdp NUMERIC NOT NULL DEFAULT 0,
			source_url TEXT NOT NULL DEFAULT '',
			note TEXT NOT NULL DEFAULT '',
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);

		CREATE TABLE IF NOT EXISTS budget_delivery_updates (
			id BIGSERIAL PRIMARY KEY,
			fiscal_year TEXT NOT NULL,
			entity_type TEXT NOT NULL,
			entity_id TEXT NOT NULL,
			stage TEXT NOT NULL DEFAULT 'announced',
			status TEXT NOT NULL DEFAULT 'announced',
			target_text TEXT NOT NULL DEFAULT '',
			achieved_text TEXT NOT NULL DEFAULT '',
			evidence_url TEXT NOT NULL DEFAULT '',
			note TEXT NOT NULL DEFAULT '',
			as_of_date DATE,
			source_url TEXT NOT NULL DEFAULT '',
			created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (fiscal_year, entity_type, entity_id)
		);
		CREATE INDEX IF NOT EXISTS idx_budget_delivery_type ON budget_delivery_updates (fiscal_year, entity_type, status);
	`)
	if err != nil {
		return err
	}
	if err := s.ensureDemandBookSchema(ctx); err != nil {
		return err
	}
	return s.ensureMonthlyActualsSchema(ctx)
}

// ---- Public types ---------------------------------------------------------

type BudgetSource struct {
	ID            int64  `json:"id"`
	FiscalYear    string `json:"fiscalYear"`
	Version       string `json:"version"`
	PublicationNo string `json:"publicationNo"`
	Title         string `json:"title"`
	Category      string `json:"category"`
	SourceURL     string `json:"sourceUrl"`
	SourcePage    string `json:"sourcePage,omitempty"`
	Priority      string `json:"priority,omitempty"`
	ValueNote     string `json:"valueNote,omitempty"`
	Note          string `json:"note,omitempty"`
	ParseStatus   string `json:"parseStatus"`
	Checksum      string `json:"checksum,omitempty"`
	RetrievedAt   string `json:"retrievedAt"`
}

type BudgetDemand struct {
	FiscalYear             string   `json:"fiscalYear"`
	Version                string   `json:"version"`
	DemandNo               int      `json:"demandNo"`
	DemandTitle            string   `json:"demandTitle"`
	ParentGroup            string   `json:"parentGroup"`
	DepartmentSlug         string   `json:"departmentSlug"`
	DepartmentName         string   `json:"departmentName"`
	Allocation             *float64 `json:"allocation,omitempty"`
	AllocationScope        string   `json:"allocationScope"`
	ScopeNote              string   `json:"scopeNote"`
	KeyContent             string   `json:"keyContent"`
	NammatnModuleCoverage  string   `json:"nammatnModuleCoverage"`
	DataCompletenessStatus string   `json:"dataCompletenessStatus"`
	// CoverageStatus is retained as a compatibility alias. New clients should
	// use NammatnModuleCoverage and DataCompletenessStatus separately.
	CoverageStatus    string `json:"coverageStatus"`
	Recommended       string `json:"recommendedContent"`
	SourcePublication string `json:"sourcePublication"`
	SourceURL         string `json:"sourceUrl"`
	SourcePage        string `json:"sourcePage,omitempty"`
	// Demand-book figures (₹ crore). Book* are the gross RBE 2026-27 amounts
	// from the book's "Estimate of the amounts required" box; Net* are the
	// book's net-expenditure totals for the four printed columns.
	BookRevenue        *float64 `json:"bookRevenue,omitempty"`
	BookCapital        *float64 `json:"bookCapital,omitempty"`
	BookLoan           *float64 `json:"bookLoan,omitempty"`
	BookTotal          *float64 `json:"bookTotal,omitempty"`
	BookVoted          *float64 `json:"bookVoted,omitempty"`
	BookCharged        *float64 `json:"bookCharged,omitempty"`
	NetAccounts2024_25 *float64 `json:"netAccounts2024_25,omitempty"`
	NetRE2025_26       *float64 `json:"netRe2025_26,omitempty"`
	NetIBE2026_27      *float64 `json:"netIbe2026_27,omitempty"`
	NetRBE2026_27      *float64 `json:"netRbe2026_27,omitempty"`
	StatewideCharge    bool     `json:"statewideCharge"`
	// Columns describe the book's net-expenditure columns and Values the
	// demand's net figure in each, keyed by column key (year-agnostic form of
	// the Net* fields, which stay for existing readers). Absent when the
	// demand has no book figures.
	Columns []budgetdata.FigureColumn `json:"columns,omitempty"`
	Values  map[string]float64        `json:"values,omitempty"`
}

type BudgetRevisionMetric struct {
	FiscalYear     string  `json:"fiscalYear"`
	MetricKey      string  `json:"metricKey"`
	Label          string  `json:"label"`
	Unit           string  `json:"unit"`
	IBEValue       float64 `json:"ibeValue"`
	RBEValue       float64 `json:"rbeValue"`
	Change         float64 `json:"change"`
	PercentChange  float64 `json:"percentChange"`
	Interpretation string  `json:"interpretation"`
	SourceURL      string  `json:"sourceUrl"`
}

type BudgetAnnouncement struct {
	RegistryID           string   `json:"registryId"`
	FiscalYear           string   `json:"fiscalYear"`
	DepartmentGroup      string   `json:"departmentGroup"`
	DepartmentSlug       string   `json:"departmentSlug"`
	DepartmentName       string   `json:"departmentName"`
	DemandNo             *int     `json:"demandNo,omitempty"`
	Title                string   `json:"title"`
	RBEAmount            *float64 `json:"rbeAmount,omitempty"`
	TotalProjectCost     *float64 `json:"totalProjectCost,omitempty"`
	AmountType           string   `json:"amountType"`
	AmountPurpose        string   `json:"amountPurpose,omitempty"`
	FundingSource        string   `json:"fundingSource"`
	FundingStatus        string   `json:"fundingStatus"`
	ProgrammePeriod      string   `json:"programmePeriod,omitempty"`
	CurrentYearProvision *float64 `json:"currentYearProvision,omitempty"`
	NonAdditive          bool     `json:"nonAdditive"`
	ReconciliationStatus string   `json:"reconciliationStatus"`
	ReconciliationNote   string   `json:"reconciliationNote,omitempty"`
	ParentRegistryID     string   `json:"parentRegistryId,omitempty"`
	ComponentType        string   `json:"componentType"`
	TargetScope          string   `json:"targetScope"`
	Geography            string   `json:"geography"`
	DistrictSlug         string   `json:"districtSlug,omitempty"`
	DistrictSlugs        []string `json:"districtSlugs,omitempty"`
	DistrictAllocation   *float64 `json:"districtAllocation,omitempty"`
	DistrictAmountType   string   `json:"districtAmountType"`
	DistrictMappingNote  string   `json:"districtMappingNote,omitempty"`
	DistrictMappingBasis string   `json:"districtMappingBasis"`
	GeographyScope       string   `json:"geographyScope"`
	AnnouncementType     string   `json:"announcementType"`
	InitialStatus        string   `json:"initialStatus"`
	TrackingFields       string   `json:"trackingFields"`
	SpeechReference      string   `json:"speechReference"`
	SourceURL            string   `json:"sourceUrl"`
	DeliveryStatus       string   `json:"deliveryStatus"`
	DeliveryStage        string   `json:"deliveryStage"`
	EvidenceURL          string   `json:"evidenceUrl,omitempty"`
	LastUpdated          *string  `json:"lastUpdated,omitempty"`
	AuditCandidateID     string   `json:"auditCandidateId,omitempty"`
	CurationPriority     string   `json:"curationPriority,omitempty"`
	// Delivery stage (commitment_evidence.go AnnouncementStage): announced or
	// funded from the speech, further only with a dated official document.
	Stage        string                 `json:"stage"`
	StagePartial bool                   `json:"stagePartial,omitempty"`
	Evidence     []AnnouncementEvidence `json:"evidence,omitempty"`
}

type BudgetWork struct {
	WorkID                string   `json:"workId"`
	FiscalYear            string   `json:"fiscalYear"`
	PublicationNo         string   `json:"publicationNo"`
	DepartmentSlug        string   `json:"departmentSlug"`
	DepartmentName        string   `json:"departmentName"`
	Title                 string   `json:"title"`
	WorkType              string   `json:"workType"`
	Geography             string   `json:"geography"`
	DistrictSlug          string   `json:"districtSlug,omitempty"`
	ConstituencySlug      string   `json:"constituencySlug,omitempty"`
	EstimatedCost         *float64 `json:"estimatedCost,omitempty"`
	RBEAllocation         *float64 `json:"rbeAllocation,omitempty"`
	ReleasedAmount        *float64 `json:"releasedAmount,omitempty"`
	SpentAmount           *float64 `json:"spentAmount,omitempty"`
	PhysicalProgress      *float64 `json:"physicalProgress,omitempty"`
	Status                string   `json:"status"`
	DataStatus            string   `json:"dataStatus"`
	Latitude              *float64 `json:"latitude,omitempty"`
	Longitude             *float64 `json:"longitude,omitempty"`
	IssueCategorySlug     string   `json:"issueCategorySlug,omitempty"`
	RelatedAnnouncementID string   `json:"relatedAnnouncementId,omitempty"`
	SourceURL             string   `json:"sourceUrl"`
	SourcePage            string   `json:"sourcePage,omitempty"`
}

type BudgetMTFP struct {
	FiscalYear         string  `json:"fiscalYear"`
	Stage              string  `json:"stage"`
	Receipts           float64 `json:"receipts"`
	RevenueExpenditure float64 `json:"revenueExpenditure"`
	RevenueDeficit     float64 `json:"revenueDeficit"`
	CapitalExpenditure float64 `json:"capitalExpenditure"`
	InterestPayments   float64 `json:"interestPayments"`
	FiscalDeficitGSDP  float64 `json:"fiscalDeficitGsdp"`
	LiabilitiesGSDP    float64 `json:"liabilitiesGsdp"`
	SourceURL          string  `json:"sourceUrl"`
	Note               string  `json:"note"`
}

type BudgetDeliveryUpdate struct {
	ID                 int64   `json:"id"`
	FiscalYear         string  `json:"fiscalYear"`
	EntityType         string  `json:"entityType"`
	EntityID           string  `json:"entityId"`
	Stage              string  `json:"stage"`
	Status             string  `json:"status"`
	VerificationStatus string  `json:"verificationStatus"`
	TargetText         string  `json:"targetText"`
	AchievedText       string  `json:"achievedText"`
	EvidenceURL        string  `json:"evidenceUrl,omitempty"`
	Note               string  `json:"note"`
	AsOfDate           *string `json:"asOfDate,omitempty"`
	SourceURL          string  `json:"sourceUrl"`
}

type BudgetDistrictSummary struct {
	FiscalYear                         string   `json:"fiscalYear"`
	DistrictID                         int      `json:"districtId"`
	DistrictSlug                       string   `json:"districtSlug"`
	DistrictName                       string   `json:"districtName"`
	DistrictAllocation                 *float64 `json:"districtAllocation"`
	AllocationStatus                   string   `json:"allocationStatus"`
	StatewideInitiatives               int      `json:"statewideInitiatives"`
	SharedAnnouncementCount            int      `json:"sharedAnnouncementCount"`
	SharedRBEAmount                    float64  `json:"sharedRbeAmount"`
	SharedCurrentYearProvision         float64  `json:"sharedCurrentYearProvision"`
	SharedNonAdditiveRBEAmount         float64  `json:"sharedNonAdditiveRbeAmount"`
	SharedProjectCost                  float64  `json:"sharedProjectCost"`
	DistrictAnnouncementCount          int      `json:"districtAnnouncementCount"`
	DistrictRBEAmount                  float64  `json:"districtRbeAmount"`
	DistrictProjectCost                float64  `json:"districtProjectCost"`
	DistrictPooledAnnouncementCount    int      `json:"districtPooledAnnouncementCount"`
	DistrictPooledRBEAmount            float64  `json:"districtPooledRbeAmount"`
	DistrictPooledCurrentYearProvision float64  `json:"districtPooledCurrentYearProvision"`
	DistrictPooledNonAdditiveRBEAmount float64  `json:"districtPooledNonAdditiveRbeAmount"`
	DistrictPooledProjectCost          float64  `json:"districtPooledProjectCost"`
	DistrictWorks                      int      `json:"districtWorks"`
	DistrictWorkRBEAmount              float64  `json:"districtWorkRbeAmount"`
	DistrictWorkEstimatedCost          float64  `json:"districtWorkEstimatedCost"`
	OpenIssueCount                     int      `json:"openIssueCount"`
	CoverageStatus                     string   `json:"coverageStatus"`
	Note                               string   `json:"note"`
	SourceURL                          string   `json:"sourceUrl"`
}

type BudgetTransparencySummary struct {
	SourceCount                        int     `json:"sourceCount"`
	OfficialRBESourceCount             int     `json:"officialRbeSourceCount"`
	ComparisonBaselineCount            int     `json:"comparisonBaselineCount"`
	DemandCount                        int     `json:"demandCount"`
	AllocatedDemandCount               int     `json:"allocatedDemandCount"`
	CombinedDemandCount                int     `json:"combinedDemandCount"`
	StandaloneAllocation               float64 `json:"standaloneAllocation"`
	AnnouncementCount                  int     `json:"announcementCount"`
	SharedAnnouncementCount            int     `json:"sharedAnnouncementCount"`
	DistrictAnnouncementCount          int     `json:"districtAnnouncementCount"`
	DistrictRBEAmount                  float64 `json:"districtRbeAmount"`
	DistrictPooledAnnouncementCount    int     `json:"districtPooledAnnouncementCount"`
	DistrictPooledRBEAmount            float64 `json:"districtPooledRbeAmount"`
	SharedCurrentYearProvision         float64 `json:"sharedCurrentYearProvision"`
	SharedNonAdditiveRBEAmount         float64 `json:"sharedNonAdditiveRbeAmount"`
	DistrictPooledCurrentYearProvision float64 `json:"districtPooledCurrentYearProvision"`
	DistrictPooledNonAdditiveRBEAmount float64 `json:"districtPooledNonAdditiveRbeAmount"`
	GapCandidateCount                  int     `json:"gapCandidateCount"`
	AuditCandidateCount                int     `json:"auditCandidateCount"`
	ResolvedAuditCandidateCount        int     `json:"resolvedAuditCandidateCount"`
	GapAbsentCandidateCount            int     `json:"gapAbsentCandidateCount"`
	GapMissingComponentCount           int     `json:"gapMissingComponentCount"`
	GapP0CandidateCount                int     `json:"gapP0CandidateCount"`
	GapP1CandidateCount                int     `json:"gapP1CandidateCount"`
	CriticalRowDefectCount             int     `json:"criticalRowDefectCount"`
	ResolvedCriticalRowDefectCount     int     `json:"resolvedCriticalRowDefectCount"`
	WorksCount                         int     `json:"worksCount"`
	LocatedWorksCount                  int     `json:"locatedWorksCount"`
	DistrictCount                      int     `json:"districtCount"`
	CoveredDistrictCount               int     `json:"coveredDistrictCount"`
}

type BudgetTransparency struct {
	FiscalYear    string                    `json:"fiscalYear"`
	Summary       BudgetTransparencySummary `json:"summary"`
	Sources       []BudgetSource            `json:"sources"`
	Revisions     []BudgetRevisionMetric    `json:"revisions"`
	Demands       []BudgetDemand            `json:"demands"`
	Announcements []BudgetAnnouncement      `json:"announcements"`
	Works         []BudgetWork              `json:"works"`
	MTFP          []BudgetMTFP              `json:"mtfp"`
	Districts     []BudgetDistrictSummary   `json:"districts"`
	Delivery      []BudgetDeliveryUpdate    `json:"delivery"`
}

// ---- Seed -----------------------------------------------------------------

func (s *BudgetTransparencyStore) Seed(ctx context.Context) error {
	for _, src := range budgetSourceSeeds {
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO budget_sources (fiscal_year, version, publication_no, title, category, source_url, source_page,
				priority, value_note, note, parse_status, retrieved_at, updated_at)
			VALUES ($1,'RBE',$2,$3,$4,$5,$6,$7,$8,$9,$10,CURRENT_DATE,now())
			ON CONFLICT (fiscal_year, version, publication_no) DO UPDATE SET
				title=EXCLUDED.title, category=EXCLUDED.category, source_url=EXCLUDED.source_url,
				source_page=EXCLUDED.source_page, priority=EXCLUDED.priority, value_note=EXCLUDED.value_note,
				note=EXCLUDED.note, parse_status=EXCLUDED.parse_status, updated_at=now()`,
			transparencyFY, src.PublicationNo, src.Title, src.Category, src.URL, src.PublicationNo, src.Priority, src.Value, src.Note, normalizeParseStatus(src.Status)); err != nil {
			return err
		}
	}
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO budget_sources (fiscal_year, version, publication_no, title, category, source_url, source_page, priority, value_note, note, parse_status)
		VALUES ($1,'IBE','IBE-2026-27','Interim Budget 2026–27 baseline','Version baseline',$2,'Fiscal Snapshot','P0','', $3,'transcribed')
		ON CONFLICT (fiscal_year, version, publication_no) DO UPDATE SET note=EXCLUDED.note, updated_at=now()`, transparencyFY, publicationIndexURL, ibeWorkbookNote); err != nil {
		return err
	}

	for _, d := range budgetDemandSeeds {
		var alloc any
		if d.HasAllocation {
			alloc = d.Allocation
		}
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO budget_demands (fiscal_year, version, demand_no, demand_title, parent_group, department_slug,
				allocation, allocation_scope, scope_note, key_content, coverage_status, nammatn_module_coverage, data_completeness_status,
				recommended_content, source_publication_no, source_page, updated_at)
			VALUES ($1,'RBE',$2,$3,$4,$5,$6,$7,$8,$9,$10,$10,$11,$12,$14,$13,now())
			ON CONFLICT (fiscal_year, version, demand_no) DO UPDATE SET
				demand_title=EXCLUDED.demand_title, parent_group=EXCLUDED.parent_group, department_slug=EXCLUDED.department_slug,
				allocation=EXCLUDED.allocation, allocation_scope=EXCLUDED.allocation_scope, scope_note=EXCLUDED.scope_note,
				key_content=EXCLUDED.key_content, coverage_status=EXCLUDED.coverage_status,
				nammatn_module_coverage=EXCLUDED.nammatn_module_coverage, data_completeness_status=EXCLUDED.data_completeness_status,
				recommended_content=EXCLUDED.recommended_content,
				source_publication_no=EXCLUDED.source_publication_no, source_page=EXCLUDED.source_page, updated_at=now()`,
			transparencyFY, d.DemandNo, d.Title, d.ParentGroup, d.DepartmentSlug, alloc, d.AllocationScope, d.ScopeNote,
			d.KeyContent, d.Coverage, budgetDemandCompletenessStatus(d), d.Recommended, d.URL, fmt.Sprintf("%d", d.DemandNo)); err != nil {
			return err
		}
	}
	if err := s.seedDemandBooks(ctx); err != nil {
		return fmt.Errorf("seed demand books: %w", err)
	}
	if err := s.seedMonthlyActuals(ctx); err != nil {
		return fmt.Errorf("seed monthly actuals: %w", err)
	}

	metrics := []struct {
		key, label     string
		ibe, rbe       float64
		interpretation string
	}{
		{"own-tax-revenue", "State own tax revenue", 229579, 226740, "Downward revision; the RBE speech attributes it to administrative decline and systemic leakages."},
		{"own-non-tax-revenue", "State own non-tax revenue", 27704, 27835, "Marginal upward revision."},
		{"central-tax-share", "Share in central taxes", 62531, 62531, "Unchanged from IBE."},
		{"grants-in-aid", "Grants-in-aid from Union", 24762, 32922, "Large upward revision linked to rural-employment and anticipated arrears."},
		{"revenue-receipts", "Total revenue receipts", 344575, 350027, "Receipts rise, but more slowly than revenue expenditure."},
		{"revenue-expenditure", "Revenue expenditure", 393272, 405802, "Upward revision for flagship, crop-loan, electricity and health/welfare commitments."},
		{"capital-expenditure", "Capital expenditure", 59562, 56985, "Reduced despite a higher recurring-expenditure envelope."},
		{"revenue-deficit", "Revenue deficit", 48696, 55775, "Worsened as revised revenue expenditure outpaced receipts."},
		{"fiscal-deficit", "Fiscal deficit", 121949, 121819, "Marginally lower in absolute terms; fiscal discipline remains constrained."},
		{"outstanding-liabilities", "Outstanding liabilities", 1099458, 1098768, "Slightly lower in the reviewed workbook; broader PSU/guarantee exposure is tracked separately."},
	}
	for _, m := range metrics {
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO budget_revision_metrics (fiscal_year, metric_key, label, ibe_value, rbe_value, interpretation, source_url)
			VALUES ($1,$2,$3,$4,$5,$6,$7)
			ON CONFLICT (fiscal_year, metric_key) DO UPDATE SET label=EXCLUDED.label, ibe_value=EXCLUDED.ibe_value,
				rbe_value=EXCLUDED.rbe_value, interpretation=EXCLUDED.interpretation, source_url=EXCLUDED.source_url`,
			transparencyFY, m.key, m.label, m.ibe, m.rbe, m.interpretation, rbeSpeechURL); err != nil {
			return err
		}
	}

	mtfp := []struct {
		fy, stage                                            string
		receipts, revExp, revDef, capExp, interest, fd, liab float64
	}{
		{"2027-28", "MTFP projection", 395386, 449319, 53933, 68382, 89698, 2.87, 26.57},
		{"2028-29", "MTFP projection", 446803, 497860, 51058, 83426, 102256, 2.80, 26.10},
	}
	for _, m := range mtfp {
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO budget_mtfp (fiscal_year, stage, receipts, revenue_expenditure, revenue_deficit, capital_expenditure,
				interest_payments, fiscal_deficit_gsdp, liabilities_gsdp, source_url, note, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,now())
			ON CONFLICT (fiscal_year) DO UPDATE SET stage=EXCLUDED.stage, receipts=EXCLUDED.receipts,
				revenue_expenditure=EXCLUDED.revenue_expenditure, revenue_deficit=EXCLUDED.revenue_deficit,
				capital_expenditure=EXCLUDED.capital_expenditure, interest_payments=EXCLUDED.interest_payments,
				fiscal_deficit_gsdp=EXCLUDED.fiscal_deficit_gsdp, liabilities_gsdp=EXCLUDED.liabilities_gsdp,
				source_url=EXCLUDED.source_url, note=EXCLUDED.note, updated_at=now()`,
			m.fy, m.stage, m.receipts, m.revExp, m.revDef, m.capExp, m.interest, m.fd, m.liab, mtfpRBEURL, "Medium Term Fiscal Plan 2026-27 (RBE) projections; fiscal deficit 2027-28 ₹1,33,206 cr, 2028-29 ₹1,47,770 cr."); err != nil {
			return err
		}
	}

	for _, raw := range allBudgetAnnouncementSeeds() {
		a := auditedBudgetAnnouncementSeed(raw)
		meta := budgetAnnouncementAuditFor(a)
		var rbe, total any
		if a.HasRBE {
			rbe = a.RBEAmount
		}
		if a.HasTotalProjectCost {
			total = a.TotalProjectCost
		}
		status := normalizeAnnouncementStatus(a.InitialStatus)
		mapping := districtMappingForAnnouncement(a.ID, a.Geography)
		// Pass an empty (non-nil) array for shared/unassigned announcements. A
		// nil Go slice is encoded as SQL NULL, which would violate the NOT NULL
		// constraint on the normalized district mapping column.
		if mapping.DistrictSlugs == nil {
			mapping.DistrictSlugs = []string{}
		}
		districtSlug := ""
		if len(mapping.DistrictSlugs) == 1 {
			districtSlug = mapping.DistrictSlugs[0]
		}
		geographyScope := announcementGeographyScope(a.Geography, mapping.DistrictSlugs)
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO budget_announcements_registry (registry_id, fiscal_year, department_group, department_slug, demand_no, title,
				rbe_amount, total_project_cost, target_scope, geography, district_slug, district_slugs, district_allocation, district_mapping_note, geography_scope,
				amount_type, amount_purpose, funding_source, funding_status, programme_period, current_year_provision, non_additive,
				reconciliation_status, reconciliation_note, parent_registry_id, component_type, audit_candidate_id, curation_priority,
				district_mapping_basis, announcement_type, initial_status, tracking_fields, speech_reference, source_url, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,$23,$24,$25,$26,$27,$28,$29,$30,$31,$32,$33,$34,now())
			ON CONFLICT (fiscal_year, registry_id) DO UPDATE SET department_group=EXCLUDED.department_group,
				department_slug=EXCLUDED.department_slug, demand_no=EXCLUDED.demand_no, title=EXCLUDED.title,
				rbe_amount=EXCLUDED.rbe_amount, total_project_cost=EXCLUDED.total_project_cost, target_scope=EXCLUDED.target_scope,
				geography=EXCLUDED.geography, district_slug=EXCLUDED.district_slug, district_slugs=EXCLUDED.district_slugs,
				district_allocation=EXCLUDED.district_allocation, district_mapping_note=EXCLUDED.district_mapping_note, geography_scope=EXCLUDED.geography_scope,
				amount_type=EXCLUDED.amount_type, amount_purpose=EXCLUDED.amount_purpose, funding_source=EXCLUDED.funding_source,
				funding_status=EXCLUDED.funding_status, programme_period=EXCLUDED.programme_period, current_year_provision=EXCLUDED.current_year_provision,
				non_additive=EXCLUDED.non_additive, reconciliation_status=EXCLUDED.reconciliation_status, reconciliation_note=EXCLUDED.reconciliation_note,
				parent_registry_id=EXCLUDED.parent_registry_id, component_type=EXCLUDED.component_type,
				audit_candidate_id=EXCLUDED.audit_candidate_id, curation_priority=EXCLUDED.curation_priority,
				district_mapping_basis=EXCLUDED.district_mapping_basis,
				announcement_type=EXCLUDED.announcement_type, initial_status=EXCLUDED.initial_status,
				tracking_fields=EXCLUDED.tracking_fields, speech_reference=EXCLUDED.speech_reference, source_url=EXCLUDED.source_url, updated_at=now()`,
			a.ID, transparencyFY, a.DepartmentGroup, a.DepartmentSlug, nullableInt(a.DemandNo), a.Title, rbe, total,
			a.TargetScope, a.Geography, districtSlug, mapping.DistrictSlugs, mapping.DistrictAllocation, mapping.Note, geographyScope,
			meta.AmountType, meta.AmountPurpose, meta.FundingSource, meta.FundingStatus, meta.ProgrammePeriod, meta.CurrentYearProvision, meta.NonAdditive,
			meta.ReconciliationStatus, meta.ReconciliationNote, meta.ParentRegistryID, meta.ComponentType,
			meta.AuditCandidateID, meta.CurationPriority, defaultDistrictMappingBasis(mapping.Basis, mapping.DistrictSlugs),
			a.Type, status, a.TrackingFields, a.SpeechReference, a.URL); err != nil {
			return err
		}
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO budget_delivery_updates (fiscal_year, entity_type, entity_id, stage, status, target_text, source_url, note, updated_at)
			VALUES ($1,'announcement',$2,'announced',$3,$4,$5,$6,now())
			ON CONFLICT (fiscal_year, entity_type, entity_id) DO UPDATE SET stage=EXCLUDED.stage, status=EXCLUDED.status,
				target_text=EXCLUDED.target_text, source_url=EXCLUDED.source_url, note=EXCLUDED.note, updated_at=now()`,
			transparencyFY, a.ID, status, a.TargetScope, a.URL, "Registry seed; delivery evidence is intentionally blank until an official update is linked."); err != nil {
			return err
		}
	}

	// The three works books (Publications 58, 59 and 67) are served line by
	// line from the embedded extraction (budgetdata.Works, GET
	// /budget/works-books); the placeholder "extraction queue" rows they
	// replace are removed here. This table keeps the one speech-backed project.
	if _, err := s.pool.Exec(ctx, `DELETE FROM budget_delivery_updates WHERE fiscal_year=$1 AND entity_type='work' AND entity_id = ANY($2)`, transparencyFY, retiredWorkQueues); err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, `DELETE FROM budget_works WHERE fiscal_year=$1 AND work_id = ANY($2)`, transparencyFY, retiredWorkQueues); err != nil {
		return err
	}
	works := []struct {
		id, pub, dept, title, typ, geo, district, status, dataStatus, issue, ann, url, page string
		cost, rbe, lat, lon                                                                 *float64
	}{
		{"W-035-BROADWAY", "58", "public-works", "Integrated Court Complex at Broadway", "court infrastructure", "Broadway, Chennai", "chennai", "initial_allocation", "Speech-backed project; also listed in the PWD works book (Publication 58, p. 30, head 4059 01 051 BJ) with ₹10 crore RBE 2026-27.", "", "A-035", rbeSpeechURL, "Para 163, p. 77", nil, nil, nil, nil},
	}
	works[0].cost = ptr(1375)
	works[0].rbe = ptr(10)
	works[0].lat = ptr(13.0827)
	works[0].lon = ptr(80.2707)
	for _, w := range works {
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO budget_works (work_id, fiscal_year, publication_no, department_slug, title, work_type, geography, district_slug,
				status, data_status, estimated_cost, rbe_allocation, latitude, longitude, issue_category_slug, related_announcement_id,
				source_url, source_page, updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14,$15,$16,$17,$18,now())
			ON CONFLICT (fiscal_year, work_id) DO UPDATE SET title=EXCLUDED.title, status=EXCLUDED.status, data_status=EXCLUDED.data_status,
				estimated_cost=EXCLUDED.estimated_cost, rbe_allocation=EXCLUDED.rbe_allocation, latitude=EXCLUDED.latitude, longitude=EXCLUDED.longitude,
				source_url=EXCLUDED.source_url, source_page=EXCLUDED.source_page, updated_at=now()`,
			w.id, transparencyFY, w.pub, w.dept, w.title, w.typ, w.geo, w.district, w.status, w.dataStatus, w.cost, w.rbe,
			w.lat, w.lon, w.issue, w.ann, w.url, w.page); err != nil {
			return err
		}
		if _, err := s.pool.Exec(ctx, `
			INSERT INTO budget_delivery_updates (fiscal_year, entity_type, entity_id, stage, status, source_url, note, updated_at)
			VALUES ($1,'work',$2,'source_catalogued',$3,$4,$5,now())
			ON CONFLICT (fiscal_year, entity_type, entity_id) DO UPDATE SET status=EXCLUDED.status, source_url=EXCLUDED.source_url, note=EXCLUDED.note, updated_at=now()`,
			transparencyFY, w.id, w.status, w.url, w.dataStatus); err != nil {
			return err
		}
	}
	return nil
}

// retiredWorkQueues are the placeholder rows that stood in for the works books
// before their lines were extracted.
var retiredWorkQueues = []string{"W-58-QUEUE", "W-59-QUEUE", "W-67-QUEUE"}

func normalizeParseStatus(status string) string {
	s := strings.ToLower(status)
	if strings.Contains(s, "parsed") {
		return "parsed"
	}
	if strings.Contains(s, "listed") {
		return "catalogued"
	}
	return "catalogued"
}

func normalizeAnnouncementStatus(status string) string {
	s := strings.ToLower(strings.TrimSpace(status))
	switch {
	case strings.Contains(s, "budgeted"):
		return "budgeted"
	case strings.Contains(s, "initial"):
		return "initial_allocation"
	default:
		return "announced"
	}
}

// announcementGeographyScope distinguishes exact single-district rows from
// named multi-district programmes. Broad scopes such as "Rural Tamil Nadu" or
// "Affected blocks" remain unassigned so the UI cannot imply a fabricated
// district split.
func announcementGeographyScope(geography string, districtSlugs []string) string {
	if len(districtSlugs) == 1 {
		return "district"
	}
	if len(districtSlugs) > 1 {
		return "multi_district"
	}
	s := strings.ToLower(strings.TrimSpace(geography))
	if strings.Contains(s, "statewide") || strings.Contains(s, "government-wide") {
		return "statewide"
	}
	return "multi_district"
}

func districtAmountType(districtSlugs []string, districtAllocation *float64) string {
	if len(districtSlugs) == 0 {
		return "not_published"
	}
	if districtAllocation != nil {
		return "exact_named_item"
	}
	return "named_pooled_programme"
}

func defaultDistrictMappingBasis(basis string, districtSlugs []string) string {
	basis = strings.TrimSpace(basis)
	if basis != "" {
		return basis
	}
	if len(districtSlugs) == 0 {
		return "not_mapped"
	}
	return "review_required"
}

func sourceURLForPublication(publication string) string {
	switch publication {
	case "58", "59", "67":
		return "https://financedept.tn.gov.in/en/my-documents/2020/07/Publication_No_" + publication + "-3.pdf"
	default:
		return publicationIndexURL
	}
}

func nullableInt(v int) any {
	if v == 0 {
		return nil
	}
	return v
}
func ptr(v float64) *float64 { return &v }

// ---- Reads ----------------------------------------------------------------

func (s *BudgetTransparencyStore) resolveYear(ctx context.Context, fy string) (string, error) {
	if strings.TrimSpace(fy) != "" {
		return strings.TrimSpace(fy), nil
	}
	var latest string
	err := s.pool.QueryRow(ctx, `SELECT COALESCE(MAX(fiscal_year), $1) FROM budget_sources`, transparencyFY).Scan(&latest)
	return latest, err
}

func (s *BudgetTransparencyStore) ListSources(ctx context.Context, fy, version string) ([]BudgetSource, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	args := []any{fy}
	where := `WHERE fiscal_year=$1`
	if v := strings.TrimSpace(version); v != "" {
		args = append(args, v)
		where += ` AND version=$2`
	}
	rows, err := s.pool.Query(ctx, `SELECT id, fiscal_year, version, publication_no, title, category, source_url, source_page, priority, value_note, note, parse_status, checksum, retrieved_at::text FROM budget_sources `+where+` ORDER BY CASE WHEN publication_no ~ '^[0-9]+$' THEN publication_no::int ELSE 999 END, publication_no, version`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BudgetSource{}
	for rows.Next() {
		var v BudgetSource
		if err := rows.Scan(&v.ID, &v.FiscalYear, &v.Version, &v.PublicationNo, &v.Title, &v.Category, &v.SourceURL, &v.SourcePage, &v.Priority, &v.ValueNote, &v.Note, &v.ParseStatus, &v.Checksum, &v.RetrievedAt); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *BudgetTransparencyStore) ListDemands(ctx context.Context, fy, version, department string) ([]BudgetDemand, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	args := []any{fy}
	// Only published years: a year cloned forward as a draft, or a later
	// year's books deployed before Finance publishes the year, stay hidden.
	where := `WHERE bd.fiscal_year=$1 AND bd.fiscal_year IN (` + publishedYearsSQL + `)`
	if v := strings.TrimSpace(version); v != "" {
		args = append(args, v)
		where += fmt.Sprintf(` AND bd.version=$%d`, len(args))
	}
	if d := strings.TrimSpace(department); d != "" {
		args = append(args, d)
		where += fmt.Sprintf(` AND bd.department_slug=$%d`, len(args))
	}
	rows, err := s.pool.Query(ctx, `SELECT bd.fiscal_year, bd.version, bd.demand_no, bd.demand_title, bd.parent_group, bd.department_slug,
		COALESCE(dep.name,bd.department_slug), bd.allocation, bd.allocation_scope, bd.scope_note, bd.key_content, bd.coverage_status,
		bd.nammatn_module_coverage, bd.data_completeness_status,
		bd.recommended_content, bd.source_publication_no, COALESCE(bs.source_url,''), bd.source_page,
		bd.book_revenue::float8, bd.book_capital::float8, bd.book_loan::float8, bd.book_total::float8, bd.book_voted::float8, bd.book_charged::float8,
		bd.net_accounts_2024_25::float8, bd.net_re_2025_26::float8, bd.net_ibe_2026_27::float8, bd.net_rbe_2026_27::float8, bd.statewide_charge,
		bd.net_figures::text
		FROM budget_demands bd LEFT JOIN departments dep ON dep.slug=bd.department_slug
		LEFT JOIN budget_sources bs ON bs.fiscal_year=bd.fiscal_year AND bs.version=bd.version AND bs.publication_no=bd.source_publication_no `+where+` ORDER BY bd.demand_no`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	cols, err := s.demandColumns(ctx, fy)
	if err != nil {
		return nil, err
	}
	out := []BudgetDemand{}
	for rows.Next() {
		var v BudgetDemand
		var alloc sql.NullFloat64
		var figures *string
		if err := rows.Scan(&v.FiscalYear, &v.Version, &v.DemandNo, &v.DemandTitle, &v.ParentGroup, &v.DepartmentSlug, &v.DepartmentName, &alloc, &v.AllocationScope, &v.ScopeNote, &v.KeyContent, &v.CoverageStatus, &v.NammatnModuleCoverage, &v.DataCompletenessStatus, &v.Recommended, &v.SourcePublication, &v.SourceURL, &v.SourcePage,
			&v.BookRevenue, &v.BookCapital, &v.BookLoan, &v.BookTotal, &v.BookVoted, &v.BookCharged,
			&v.NetAccounts2024_25, &v.NetRE2025_26, &v.NetIBE2026_27, &v.NetRBE2026_27, &v.StatewideCharge, &figures); err != nil {
			return nil, err
		}
		if v.Values, err = decodeFigures(figures); err != nil {
			return nil, err
		}
		if v.Values != nil {
			v.Columns = cols[v.Version]
		}
		if v.NammatnModuleCoverage == "" {
			v.NammatnModuleCoverage = v.CoverageStatus
		}
		if alloc.Valid {
			v.Allocation = &alloc.Float64
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *BudgetTransparencyStore) ListRevisions(ctx context.Context, fy string) ([]BudgetRevisionMetric, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT fiscal_year, metric_key, label, unit, COALESCE(ibe_value,0), COALESCE(rbe_value,0), interpretation, source_url FROM budget_revision_metrics WHERE fiscal_year=$1 ORDER BY id`, fy)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BudgetRevisionMetric{}
	for rows.Next() {
		var v BudgetRevisionMetric
		var ibe, rbe sql.NullFloat64
		if err := rows.Scan(&v.FiscalYear, &v.MetricKey, &v.Label, &v.Unit, &ibe, &rbe, &v.Interpretation, &v.SourceURL); err != nil {
			return nil, err
		}
		if ibe.Valid {
			v.IBEValue = ibe.Float64
		}
		if rbe.Valid {
			v.RBEValue = rbe.Float64
		}
		v.Change = v.RBEValue - v.IBEValue
		if v.IBEValue != 0 {
			v.PercentChange = v.Change * 100 / v.IBEValue
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *BudgetTransparencyStore) ListAnnouncements(ctx context.Context, fy, department, status string, filters ...string) ([]BudgetAnnouncement, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	args := []any{fy}
	where := `WHERE a.fiscal_year=$1`
	if d := strings.TrimSpace(department); d != "" {
		args = append(args, d)
		where += fmt.Sprintf(` AND a.department_slug=$%d`, len(args))
	}
	if st := strings.TrimSpace(status); st != "" {
		args = append(args, st)
		where += fmt.Sprintf(` AND COALESCE(u.status,a.initial_status)=$%d`, len(args))
	}
	if len(filters) > 0 {
		if d := strings.TrimSpace(filters[0]); d != "" {
			args = append(args, d)
			where += fmt.Sprintf(` AND a.district_slugs @> ARRAY[$%d]::text[]`, len(args))
		}
	}
	if len(filters) > 1 {
		if scope := strings.TrimSpace(filters[1]); scope != "" {
			args = append(args, scope)
			where += fmt.Sprintf(` AND a.geography_scope=$%d`, len(args))
		}
	}
	rows, err := s.pool.Query(ctx, `SELECT a.registry_id,a.fiscal_year,a.department_group,a.department_slug,COALESCE(dep.name,a.department_slug),a.demand_no,a.title,a.rbe_amount,a.total_project_cost,
		a.amount_type,a.amount_purpose,a.funding_source,a.funding_status,a.programme_period,a.current_year_provision,a.non_additive,
		a.reconciliation_status,a.reconciliation_note,a.parent_registry_id,a.component_type,a.audit_candidate_id,a.curation_priority,
		a.target_scope,a.geography,a.district_slug,a.district_slugs,a.district_allocation,a.district_mapping_note,a.district_mapping_basis,a.geography_scope,a.announcement_type,a.initial_status,a.tracking_fields,a.speech_reference,a.source_url,
		COALESCE(u.status,a.initial_status),COALESCE(u.stage,'announced'),NULLIF(u.evidence_url,''),to_char(u.updated_at,'YYYY-MM-DD')
		FROM budget_announcements_registry a LEFT JOIN departments dep ON dep.slug=a.department_slug
		LEFT JOIN budget_delivery_updates u ON u.fiscal_year=a.fiscal_year AND u.entity_type='announcement' AND u.entity_id=a.registry_id `+where+` ORDER BY a.registry_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BudgetAnnouncement{}
	for rows.Next() {
		var v BudgetAnnouncement
		var dno *int
		var rbe, total, currentYear sql.NullFloat64
		var nonAdditive sql.NullBool
		var evidence, last *string
		var districtAllocation sql.NullFloat64
		if err := rows.Scan(&v.RegistryID, &v.FiscalYear, &v.DepartmentGroup, &v.DepartmentSlug, &v.DepartmentName, &dno, &v.Title, &rbe, &total,
			&v.AmountType, &v.AmountPurpose, &v.FundingSource, &v.FundingStatus, &v.ProgrammePeriod, &currentYear, &nonAdditive,
			&v.ReconciliationStatus, &v.ReconciliationNote, &v.ParentRegistryID, &v.ComponentType, &v.AuditCandidateID, &v.CurationPriority,
			&v.TargetScope, &v.Geography, &v.DistrictSlug, &v.DistrictSlugs, &districtAllocation, &v.DistrictMappingNote, &v.DistrictMappingBasis, &v.GeographyScope, &v.AnnouncementType, &v.InitialStatus, &v.TrackingFields, &v.SpeechReference, &v.SourceURL,
			&v.DeliveryStatus, &v.DeliveryStage, &evidence, &last); err != nil {
			return nil, err
		}
		v.DemandNo = dno
		if rbe.Valid {
			v.RBEAmount = &rbe.Float64
		}
		if total.Valid {
			v.TotalProjectCost = &total.Float64
		}
		if currentYear.Valid {
			v.CurrentYearProvision = &currentYear.Float64
		}
		if nonAdditive.Valid {
			v.NonAdditive = nonAdditive.Bool
		}
		if districtAllocation.Valid {
			v.DistrictAllocation = &districtAllocation.Float64
		}
		if evidence != nil {
			v.EvidenceURL = *evidence
		}
		v.DistrictAmountType = districtAmountType(v.DistrictSlugs, v.DistrictAllocation)
		v.LastUpdated = last
		out = append(out, v)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	rows.Close()
	ev, err := s.announcementEvidence(ctx, fy)
	if err != nil {
		return nil, err
	}
	for i := range out {
		out[i].Evidence = ev[out[i].RegistryID]
		out[i].Stage, out[i].StagePartial = AnnouncementStage(out[i].CurrentYearProvision != nil, out[i].Evidence)
	}
	return out, nil
}

// announcementEvidence returns registry id → dated official documents for a
// fiscal year (empty before the commitments schema has created the table).
func (s *BudgetTransparencyStore) announcementEvidence(ctx context.Context, fy string) (map[string][]AnnouncementEvidence, error) {
	out := map[string][]AnnouncementEvidence{}
	var exists bool
	if err := s.pool.QueryRow(ctx, `SELECT to_regclass('announcement_evidence') IS NOT NULL`).Scan(&exists); err != nil || !exists {
		return out, err
	}
	rows, err := s.pool.Query(ctx, `SELECT id, registry_id, stage, to_char(evidence_date,'YYYY-MM-DD'), summary, publisher, url, coverage
		FROM announcement_evidence WHERE fiscal_year=$1 ORDER BY evidence_date, id`, fy)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var e AnnouncementEvidence
		if err := rows.Scan(&e.ID, &e.RegistryID, &e.Stage, &e.Date, &e.Summary, &e.Publisher, &e.URL, &e.Coverage); err != nil {
			return nil, err
		}
		out[e.RegistryID] = append(out[e.RegistryID], e)
	}
	return out, rows.Err()
}

func (s *BudgetTransparencyStore) ListWorks(ctx context.Context, fy, district, publication string) ([]BudgetWork, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	args := []any{fy}
	where := `WHERE w.fiscal_year=$1`
	if d := strings.TrimSpace(district); d != "" {
		args = append(args, d)
		where += fmt.Sprintf(` AND w.district_slug=$%d`, len(args))
	}
	if p := strings.TrimSpace(publication); p != "" {
		args = append(args, p)
		where += fmt.Sprintf(` AND w.publication_no=$%d`, len(args))
	}
	rows, err := s.pool.Query(ctx, `SELECT w.work_id,w.fiscal_year,w.publication_no,w.department_slug,COALESCE(dep.name,w.department_slug),w.title,w.work_type,w.geography,w.district_slug,w.constituency_slug,w.estimated_cost,w.rbe_allocation,w.released_amount,w.spent_amount,w.physical_progress,w.status,w.data_status,w.latitude,w.longitude,w.issue_category_slug,w.related_announcement_id,w.source_url,w.source_page FROM budget_works w LEFT JOIN departments dep ON dep.slug=w.department_slug `+where+` ORDER BY w.publication_no,w.work_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BudgetWork{}
	for rows.Next() {
		var v BudgetWork
		var cost, rbe, rel, spent, progress, lat, lon sql.NullFloat64
		if err := rows.Scan(&v.WorkID, &v.FiscalYear, &v.PublicationNo, &v.DepartmentSlug, &v.DepartmentName, &v.Title, &v.WorkType, &v.Geography, &v.DistrictSlug, &v.ConstituencySlug, &cost, &rbe, &rel, &spent, &progress, &v.Status, &v.DataStatus, &lat, &lon, &v.IssueCategorySlug, &v.RelatedAnnouncementID, &v.SourceURL, &v.SourcePage); err != nil {
			return nil, err
		}
		if cost.Valid {
			v.EstimatedCost = &cost.Float64
		}
		if rbe.Valid {
			v.RBEAllocation = &rbe.Float64
		}
		if rel.Valid {
			v.ReleasedAmount = &rel.Float64
		}
		if spent.Valid {
			v.SpentAmount = &spent.Float64
		}
		if progress.Valid {
			v.PhysicalProgress = &progress.Float64
		}
		if lat.Valid {
			v.Latitude = &lat.Float64
		}
		if lon.Valid {
			v.Longitude = &lon.Float64
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *BudgetTransparencyStore) ListMTFP(ctx context.Context, fy string) ([]BudgetMTFP, error) {
	rows, err := s.pool.Query(ctx, `SELECT fiscal_year,stage,receipts,revenue_expenditure,revenue_deficit,capital_expenditure,interest_payments,fiscal_deficit_gsdp,liabilities_gsdp,source_url,note FROM budget_mtfp WHERE ($1='' OR fiscal_year=$1) ORDER BY fiscal_year`, strings.TrimSpace(fy))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BudgetMTFP{}
	for rows.Next() {
		var v BudgetMTFP
		var receipts, revenueExpenditure, revenueDeficit, capitalExpenditure, interestPayments, fiscalDeficitGSDP, liabilitiesGSDP sql.NullFloat64
		if err := rows.Scan(&v.FiscalYear, &v.Stage, &receipts, &revenueExpenditure, &revenueDeficit, &capitalExpenditure, &interestPayments, &fiscalDeficitGSDP, &liabilitiesGSDP, &v.SourceURL, &v.Note); err != nil {
			return nil, err
		}
		if receipts.Valid {
			v.Receipts = receipts.Float64
		}
		if revenueExpenditure.Valid {
			v.RevenueExpenditure = revenueExpenditure.Float64
		}
		if revenueDeficit.Valid {
			v.RevenueDeficit = revenueDeficit.Float64
		}
		if capitalExpenditure.Valid {
			v.CapitalExpenditure = capitalExpenditure.Float64
		}
		if interestPayments.Valid {
			v.InterestPayments = interestPayments.Float64
		}
		if fiscalDeficitGSDP.Valid {
			v.FiscalDeficitGSDP = fiscalDeficitGSDP.Float64
		}
		if liabilitiesGSDP.Valid {
			v.LiabilitiesGSDP = liabilitiesGSDP.Float64
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *BudgetTransparencyStore) ListDelivery(ctx context.Context, fy, department string) ([]BudgetDeliveryUpdate, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	args := []any{fy}
	where := `WHERE u.fiscal_year=$1`
	if d := strings.TrimSpace(department); d != "" {
		args = append(args, d)
		where += fmt.Sprintf(` AND ((u.entity_type='announcement' AND EXISTS (SELECT 1 FROM budget_announcements_registry a WHERE a.fiscal_year=u.fiscal_year AND a.registry_id=u.entity_id AND a.department_slug=$%d)) OR (u.entity_type='work' AND EXISTS (SELECT 1 FROM budget_works w WHERE w.fiscal_year=u.fiscal_year AND w.work_id=u.entity_id AND w.department_slug=$%d)))`, len(args), len(args))
	}
	rows, err := s.pool.Query(ctx, `SELECT id,fiscal_year,entity_type,entity_id,stage,status,target_text,achieved_text,NULLIF(evidence_url,''),note,to_char(as_of_date,'YYYY-MM-DD'),source_url FROM budget_delivery_updates u `+where+` ORDER BY entity_type,entity_id`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BudgetDeliveryUpdate{}
	for rows.Next() {
		var v BudgetDeliveryUpdate
		var evidence sql.NullString
		if err := rows.Scan(&v.ID, &v.FiscalYear, &v.EntityType, &v.EntityID, &v.Stage, &v.Status, &v.TargetText, &v.AchievedText, &evidence, &v.Note, &v.AsOfDate, &v.SourceURL); err != nil {
			return nil, err
		}
		if evidence.Valid {
			v.EvidenceURL = evidence.String
		}
		if v.EvidenceURL != "" && v.AsOfDate != nil && *v.AsOfDate != "" {
			v.VerificationStatus = "official_update_linked"
		} else {
			v.VerificationStatus = "no_official_progress_update_linked"
		}
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *BudgetTransparencyStore) ListDistricts(ctx context.Context, fy string) ([]BudgetDistrictSummary, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	rows, err := s.pool.Query(ctx, `SELECT d.id,`+slugExpr+`,d.name,
		COALESCE(a.statewide_initiatives,0), COALESCE(a.shared_announcement_count,0),
		COALESCE(a.shared_rbe_amount,0), COALESCE(a.shared_current_year_provision,0), COALESCE(a.shared_non_additive_rbe_amount,0), COALESCE(a.shared_project_cost,0),
		COALESCE(a.district_announcement_count,0), COALESCE(a.district_rbe_amount,0),
		COALESCE(a.district_project_cost,0), COALESCE(a.district_pooled_announcement_count,0),
		COALESCE(a.district_pooled_rbe_amount,0), COALESCE(a.district_pooled_current_year_provision,0), COALESCE(a.district_pooled_non_additive_rbe_amount,0), COALESCE(a.district_pooled_project_cost,0),
		COALESCE(w.district_works,0),
		COALESCE(w.district_work_rbe_amount,0), COALESCE(w.district_work_estimated_cost,0),
		(SELECT count(*) FROM issues i WHERE i.district_id=d.id AND i.is_public AND i.status NOT IN ('resolved','closed','rejected'))
		FROM districts d
		LEFT JOIN LATERAL (
			SELECT
				COUNT(*) FILTER (WHERE a.geography ILIKE '%statewide%')::int AS statewide_initiatives,
				COUNT(*) FILTER (WHERE cardinality(a.district_slugs)=0)::int AS shared_announcement_count,
				COALESCE(SUM(a.rbe_amount) FILTER (WHERE cardinality(a.district_slugs)=0 AND NOT a.non_additive),0)::double precision AS shared_rbe_amount,
				COALESCE(SUM(a.current_year_provision) FILTER (WHERE cardinality(a.district_slugs)=0 AND NOT a.non_additive),0)::double precision AS shared_current_year_provision,
				COALESCE(SUM(a.rbe_amount) FILTER (WHERE cardinality(a.district_slugs)=0 AND a.non_additive),0)::double precision AS shared_non_additive_rbe_amount,
				COALESCE(SUM(a.total_project_cost) FILTER (WHERE cardinality(a.district_slugs)=0 AND NOT a.non_additive),0)::double precision AS shared_project_cost,
				COUNT(*) FILTER (WHERE a.district_slugs @> ARRAY[`+slugExpr+`]::text[])::int AS district_announcement_count,
				COALESCE(SUM(a.district_allocation) FILTER (WHERE a.district_slugs @> ARRAY[`+slugExpr+`]::text[] AND a.district_allocation IS NOT NULL AND NOT a.non_additive),0)::double precision AS district_rbe_amount,
				COALESCE(SUM(a.total_project_cost) FILTER (WHERE a.district_slugs @> ARRAY[`+slugExpr+`]::text[] AND a.district_allocation IS NOT NULL AND NOT a.non_additive),0)::double precision AS district_project_cost,
				COUNT(*) FILTER (WHERE a.district_slugs @> ARRAY[`+slugExpr+`]::text[] AND a.district_allocation IS NULL)::int AS district_pooled_announcement_count,
				COALESCE(SUM(a.rbe_amount) FILTER (WHERE a.district_slugs @> ARRAY[`+slugExpr+`]::text[] AND a.district_allocation IS NULL AND NOT a.non_additive),0)::double precision AS district_pooled_rbe_amount,
				COALESCE(SUM(a.current_year_provision) FILTER (WHERE a.district_slugs @> ARRAY[`+slugExpr+`]::text[] AND a.district_allocation IS NULL AND NOT a.non_additive),0)::double precision AS district_pooled_current_year_provision,
				COALESCE(SUM(a.rbe_amount) FILTER (WHERE a.district_slugs @> ARRAY[`+slugExpr+`]::text[] AND a.district_allocation IS NULL AND a.non_additive),0)::double precision AS district_pooled_non_additive_rbe_amount,
				COALESCE(SUM(a.total_project_cost) FILTER (WHERE a.district_slugs @> ARRAY[`+slugExpr+`]::text[] AND a.district_allocation IS NULL AND NOT a.non_additive),0)::double precision AS district_pooled_project_cost
			FROM budget_announcements_registry a
			WHERE a.fiscal_year=$1
		) a ON TRUE
		LEFT JOIN LATERAL (
			SELECT
				COUNT(*) FILTER (WHERE w.district_slug=`+slugExpr+`)::int AS district_works,
				COALESCE(SUM(w.rbe_allocation) FILTER (WHERE w.district_slug=`+slugExpr+`),0)::double precision AS district_work_rbe_amount,
				COALESCE(SUM(w.estimated_cost) FILTER (WHERE w.district_slug=`+slugExpr+`),0)::double precision AS district_work_estimated_cost
			FROM budget_works w
			WHERE w.fiscal_year=$1
		) w ON TRUE
		ORDER BY d.name`, fy)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []BudgetDistrictSummary{}
	for rows.Next() {
		var v BudgetDistrictSummary
		if err := rows.Scan(&v.DistrictID, &v.DistrictSlug, &v.DistrictName, &v.StatewideInitiatives,
			&v.SharedAnnouncementCount, &v.SharedRBEAmount, &v.SharedCurrentYearProvision, &v.SharedNonAdditiveRBEAmount, &v.SharedProjectCost,
			&v.DistrictAnnouncementCount, &v.DistrictRBEAmount, &v.DistrictProjectCost,
			&v.DistrictPooledAnnouncementCount, &v.DistrictPooledRBEAmount, &v.DistrictPooledCurrentYearProvision, &v.DistrictPooledNonAdditiveRBEAmount, &v.DistrictPooledProjectCost,
			&v.DistrictWorks, &v.DistrictWorkRBEAmount, &v.DistrictWorkEstimatedCost, &v.OpenIssueCount); err != nil {
			return nil, err
		}
		v.FiscalYear = fy
		v.AllocationStatus = "not_published"
		if v.DistrictRBEAmount > 0 {
			v.AllocationStatus = "partial_named_amounts"
		}
		v.CoverageStatus = "named announcement mappings + pooled scopes + source-catalogued works"
		v.Note = "The reviewed RBE sources do not publish a complete district budget split. Exact named-item amounts are additive only where the speech states them; pooled and shared current-year context is shown without dividing it between districts. Non-additive parent totals are excluded from district allocation sums."
		v.SourceURL = publicationIndexURL
		out = append(out, v)
	}
	return out, rows.Err()
}

func (s *BudgetTransparencyStore) District(ctx context.Context, fy, slug string) (*BudgetDistrictSummary, error) {
	rows, err := s.ListDistricts(ctx, fy)
	if err != nil {
		return nil, err
	}
	for _, v := range rows {
		if v.DistrictSlug == strings.TrimSpace(slug) {
			return &v, nil
		}
	}
	return nil, pgx.ErrNoRows
}

func (s *BudgetTransparencyStore) Transparency(ctx context.Context, fy string) (*BudgetTransparency, error) {
	fy, err := s.resolveYear(ctx, fy)
	if err != nil {
		return nil, err
	}
	sources, err := s.ListSources(ctx, fy, "")
	if err != nil {
		return nil, err
	}
	revisions, err := s.ListRevisions(ctx, fy)
	if err != nil {
		return nil, err
	}
	demands, err := s.ListDemands(ctx, fy, DemandBookVersion(fy), "")
	if err != nil {
		return nil, err
	}
	announcements, err := s.ListAnnouncements(ctx, fy, "", "")
	if err != nil {
		return nil, err
	}
	works, err := s.ListWorks(ctx, fy, "", "")
	if err != nil {
		return nil, err
	}
	mtfp, err := s.ListMTFP(ctx, "")
	if err != nil {
		return nil, err
	}
	districts, err := s.ListDistricts(ctx, fy)
	if err != nil {
		return nil, err
	}
	delivery, err := s.ListDelivery(ctx, fy, "")
	if err != nil {
		return nil, err
	}
	sum := BudgetTransparencySummary{
		SourceCount: len(sources), DemandCount: len(demands), AnnouncementCount: len(announcements),
		WorksCount: len(works), DistrictCount: len(districts), AuditCandidateCount: budgetAuditCandidateTotal,
		ResolvedCriticalRowDefectCount: budgetAuditResolvedCriticalDefectCount,
	}
	for _, source := range sources {
		if source.Version == "RBE" {
			sum.OfficialRBESourceCount++
		} else if source.Version == "IBE" {
			sum.ComparisonBaselineCount++
		}
	}
	resolvedCandidates := make(map[string]struct{}, budgetAuditP0CandidateTotal)
	resolvedP0, resolvedP1 := 0, 0
	for _, announcement := range announcements {
		if announcement.AuditCandidateID == "" {
			continue
		}
		if _, exists := resolvedCandidates[announcement.AuditCandidateID]; exists {
			continue
		}
		resolvedCandidates[announcement.AuditCandidateID] = struct{}{}
		switch announcement.CurationPriority {
		case "P0":
			resolvedP0++
		case "P1":
			resolvedP1++
		}
	}
	sum.ResolvedAuditCandidateCount = len(resolvedCandidates)
	sum.GapCandidateCount = budgetAuditCandidateTotal - sum.ResolvedAuditCandidateCount
	sum.GapP0CandidateCount = budgetAuditP0CandidateTotal - resolvedP0
	sum.GapP1CandidateCount = budgetAuditP1CandidateTotal - resolvedP1
	if sum.GapCandidateCount < 0 {
		sum.GapCandidateCount = 0
	}
	if sum.GapP0CandidateCount < 0 {
		sum.GapP0CandidateCount = 0
	}
	if sum.GapP1CandidateCount < 0 {
		sum.GapP1CandidateCount = 0
	}
	// Every remaining candidate in the reviewed workbook is an absent P1 row;
	// the four partial components and four critical defects are now resolved.
	sum.GapAbsentCandidateCount = sum.GapCandidateCount
	sum.GapMissingComponentCount = 0
	sum.CriticalRowDefectCount = budgetAuditCriticalDefectTotal - budgetAuditResolvedCriticalDefectCount
	for _, d := range demands {
		if d.Allocation != nil {
			sum.AllocatedDemandCount++
			if d.AllocationScope == "standalone" {
				sum.StandaloneAllocation += *d.Allocation
			}
		}
		if d.AllocationScope == "combined" {
			sum.CombinedDemandCount++
		}
	}
	for _, w := range works {
		if w.Latitude != nil && w.Longitude != nil {
			sum.LocatedWorksCount++
		}
	}
	for _, a := range announcements {
		if len(a.DistrictSlugs) == 0 {
			sum.SharedAnnouncementCount++
			if a.NonAdditive {
				if a.RBEAmount != nil {
					sum.SharedNonAdditiveRBEAmount += *a.RBEAmount
				}
			} else {
				if a.CurrentYearProvision != nil {
					sum.SharedCurrentYearProvision += *a.CurrentYearProvision
				}
			}
			continue
		}
		sum.DistrictAnnouncementCount++
		if a.DistrictAllocation != nil && !a.NonAdditive {
			sum.DistrictRBEAmount += *a.DistrictAllocation
		} else {
			sum.DistrictPooledAnnouncementCount++
			if a.NonAdditive && a.RBEAmount != nil {
				sum.DistrictPooledNonAdditiveRBEAmount += *a.RBEAmount
			} else if a.RBEAmount != nil {
				sum.DistrictPooledRBEAmount += *a.RBEAmount
			}
			if !a.NonAdditive && a.CurrentYearProvision != nil {
				sum.DistrictPooledCurrentYearProvision += *a.CurrentYearProvision
			}
		}
	}
	for _, d := range districts {
		if d.DistrictAnnouncementCount > 0 || d.DistrictWorks > 0 {
			sum.CoveredDistrictCount++
		}
	}
	return &BudgetTransparency{FiscalYear: fy, Summary: sum, Sources: sources, Revisions: revisions, Demands: demands, Announcements: announcements, Works: works, MTFP: mtfp, Districts: districts, Delivery: delivery}, nil
}

func nullableString(v *string) string {
	if v == nil {
		return ""
	}
	return *v
}
