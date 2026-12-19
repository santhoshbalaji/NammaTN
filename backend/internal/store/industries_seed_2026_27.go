package store

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"nammatn/backend/internal/industrydata"
)

// Official 2026-27 sources for the Industries Observatory. Every figure below
// was checked against the PDF text; page references are PDF page numbers
// (IIP&C: printed + 2, MSME: printed + 3).
const (
	iipcPolicyNoteURL = "https://cms.tn.gov.in/cms_migrated/document/docfiles/ind_e_pn_2026_27.pdf"
	msmePolicyNoteURL = "https://cms.tn.gov.in/cms_migrated/document/docfiles/msme_e_pn_2026_27.pdf"
	asi2425PIBNoteURL = "https://www.mospi.gov.in/uploads/latestReleases/latest_release_1790768522303_b1ee6ba9-c9d3-481a-b30e-45a24c7f3729_PIB_Note_ASI_2024-25_English.pdf"
	// ASI 2024-25 Volume I (released 4 Nov 2026): the State tables with
	// Tamil Nadu's absolute workers, persons engaged and GVA.
	asi2425VolumeISlug = "mospi-asi-2024-25-vol1"
	asi2425VolumeIURL  = "https://www.mospi.gov.in/uploads/publications_reports/publications_reports1793774409703_2696ef1b-028b-4dbf-b247-41484d2473d2_Volume-I_ASI_2024-25.pdf"

	hyundaiShipbuildingMOURef = "iipc-pn-2026-27-nship-hyundai"
)

// Six of the seven institutional MoU partners are named in the note (PDF p.27).
var vettriInstitutionalPartners = []string{
	"Kazakh Invest",
	"India New Zealand Business Council",
	"Sberbank",
	"TIDCO–Bosch Centre of Excellence",
	"WOW semi Foundation",
	"AIC-IGCAR FAST Foundation",
}

// Companies the note names as "major investments" since 10 May 2026 (PDF
// p.26), without amounts. They are listed as named — never as priced MoUs.
var policyNoteNamedInvestors = []string{
	"Vikram Solar", "Hitachi Energy", "L&T Group", "Chubb India", "Nordex Group",
	"MotiveLink Korea", "University of Western Australia", "JK Tyre & Industries",
	"Daimler India Commercial Vehicles", "Saint-Gobain", "Lucas TVS", "Hinduja Group",
	"Airtel's Nxtra Data", "YKK India", "Avalon Technologies", "Supermicro",
	"Agnikul Cosmos", "Skyroot Aerospace", "Ultraviolette", "TVS Industrial & Logistics Parks",
}

func iipcPolicyNoteSource() IndustrySourceInput {
	return IndustrySourceInput{
		Key: "tn-iipc-policy-note-2026-27", Name: "Industries, Investment Promotion and Commerce Department Policy Note 2026-27",
		Publisher: "Industries, Investment Promotion and Commerce Department, Government of Tamil Nadu",
		URL:       iipcPolicyNoteURL, Kind: "official", Cadence: "annual",
		MethodologyNote: "Aggregate investment commitments since 10 May 2026 (PDF p.26), Vettri Tamil Nadu Investment Conclave 2026 totals (PDF pp.26-28; date on p.146), the NSHIP-TN shipbuilding MoU (PDF p.82), the SIPCOT park register (PDF pp.56, 63-66) and the department structure. Totals are reported without a company-wise list; they are never added to per-company verified MoUs.",
		LicenceNote:     "Government publication; figures reproduced with page references.",
	}
}

func msmePolicyNoteSource() IndustrySourceInput {
	return IndustrySourceInput{
		Key: "tn-msme-policy-note-2026-27", Name: "MSME Department Policy Note 2026-27",
		Publisher: "Micro, Small and Medium Enterprises Department, Government of Tamil Nadu",
		URL:       msmePolicyNoteURL, Kind: "official", Cadence: "annual", DataAsOf: fixedDate("2026-06-30"),
		MethodologyNote: "Udyam registrations by category as of 30 June 2026 (PDF p.8) — a state-department total, not the data.gov.in district snapshot. MSME-sector MoUs from the Tamil Nadu Global Investors Meet (January 2024) and how many commenced production by 31 May 2026 (PDF pp.69-70). Department structure (PDF pp.10-14).",
		LicenceNote:     "Government publication; figures reproduced with page references.",
	}
}

func asi2425Source() IndustrySourceInput {
	return IndustrySourceInput{
		Key: "mospi-asi-2024-25", Name: "Annual Survey of Industries 2024-25 (PIB note)",
		Publisher: "Ministry of Statistics and Programme Implementation, Government of India",
		URL:       asi2425PIBNoteURL, Kind: "official", Cadence: "annual", DataAsOf: fixedDate("2025-03-31"),
		MethodologyNote: "Tamil Nadu's factory count and its shares of all-India factories, total persons engaged and GVA (PIB note pp.3-6; the same shares appear in the ASI 2024-25 factsheet, Table 5). The absolute 2024-25 workers, persons engaged and GVA come from the ASI 2024-25 Volume I State tables.",
		LicenceNote:     "Government publication; verify redistribution terms against the official publication.",
	}
}

func asi2425VolumeISource() IndustrySourceInput {
	return IndustrySourceInput{
		Key: asi2425VolumeISlug, Name: "Annual Survey of Industries 2024-25, Volume I",
		Publisher: "Ministry of Statistics and Programme Implementation, Government of India",
		URL:       asi2425VolumeIURL, Kind: "official", Cadence: "annual", DataAsOf: fixedDate("2025-03-31"),
		MethodologyNote: "Tamil Nadu State tables (all industries): Table 2 (printed T2-139, PDF p.179) for factories in operation and gross value added (Rs lakh, shown here in crore), and Table 4 (printed T4-139, PDF p.473) for workers and total persons engaged. Statewide factory-sector estimates, not district figures; persons engaged is not relabelled as employees.",
		LicenceNote:     "Government publication; figures reproduced with table and page references.",
	}
}

// seedPolicyNotes2026 applies the 2026-27 Policy Note and ASI 2024-25 facts on
// every boot. Each write is an idempotent upsert keyed on a stable slug.
func (s *IndustryStore) seedPolicyNotes2026(ctx context.Context) error {
	iipcID, err := s.UpsertSource(ctx, iipcPolicyNoteSource())
	if err != nil {
		return err
	}
	msmeID, err := s.UpsertSource(ctx, msmePolicyNoteSource())
	if err != nil {
		return err
	}

	type aggregate struct {
		slug, kind, title, scope, period, periodStart, asOf, event string
		mous                                                       *int
		investment                                                 *float64
		jobs                                                       *int
		jobsBasis                                                  string
		baseMOUs                                                   *int
		baseInvestment                                             *float64
		baseJobs                                                   *int
		named                                                      []string
		headline                                                   bool
		order                                                      int
		note, page                                                 string
		sourceID                                                   int64
		sourceURL                                                  string
	}
	aggregates := []aggregate{
		{
			// An earlier dated snapshot; the newest running total (DIPR 1118) is the headline.
			slug: "iipc-commitments-since-2026-05-10", kind: "commitments", order: 2,
			title:  "Investment commitments since 10 May 2026 — Policy Note snapshot",
			scope:  "All MoUs the State reports since 10 May 2026, including the Vettri Conclave.",
			period: "Since 10 May 2026", periodStart: "2026-05-10",
			mous: intPtr(104), investment: floatPtr(102514), jobs: intPtr(121788), jobsBasis: "direct and indirect jobs (potential)",
			named: policyNoteNamedInvestors,
			note:  "Reported as a total. The note names the companies above as major investments but gives no company-wise amounts, so they are not added to the verified MoU ledger.",
			page:  "26", sourceID: iipcID, sourceURL: iipcPolicyNoteURL,
		},
		{
			slug: "iipc-vettri-conclave-2026", kind: "commitments", order: 3, event: "vettri-conclave-2026",
			title:  "Vettri Tamil Nadu Investment Conclave 2026",
			scope:  "Company MoUs exchanged at the Conclave on 13 August 2026 — part of the total since 10 May 2026, not in addition to it.",
			period: "13 August 2026", periodStart: "2026-08-13", asOf: "2026-08-13",
			mous: intPtr(97), investment: floatPtr(67452), jobs: intPtr(106998), jobsBasis: "potential jobs",
			named: vettriInstitutionalPartners,
			note:  "Plus seven institutional MoUs (six partners are named). 13 projects worth Rs.7,152 crore were inaugurated during the Conclave.",
			page:  "26-28, 146", sourceID: iipcID, sourceURL: iipcPolicyNoteURL,
		},
		{
			slug: "msme-tngim-2024-commenced-production", kind: "implementation", order: 4,
			title:  "MSME-sector MoUs from the Global Investors Meet 2024 now in production",
			scope:  "MSME-sector MoUs signed at the Tamil Nadu Global Investors Meet, January 2024.",
			period: "TNGIM January 2024 → 31 May 2026", asOf: "2026-05-31",
			mous: intPtr(2921), investment: floatPtr(30330.36), jobs: intPtr(121863), jobsBasis: "persons employed",
			baseMOUs: intPtr(5068), baseInvestment: floatPtr(63573.11), baseJobs: intPtr(250000),
			note: "Of 5,068 MSME-sector MoUs (Rs.63,573.11 crore, expected to create about 2.5 lakh jobs), 2,921 had commenced production as on 31.05.2026. This covers the MSME sector only — the note gives no comparable figure for large-industry MoUs.",
			page: "69-70", sourceID: msmeID, sourceURL: msmePolicyNoteURL,
		},
	}
	for _, a := range aggregates {
		named := a.named
		if named == nil {
			named = []string{}
		}
		periodStart, _ := parseDate(a.periodStart)
		asOf, _ := parseDate(a.asOf)
		_, err := s.pool.Exec(ctx, `INSERT INTO investment_official_aggregates
			(slug,kind,title,scope_note,period_label,period_start,as_of,event_id,mou_count,investment_crore,
			 jobs,jobs_basis,base_mou_count,base_investment_crore,base_jobs,named_parties,headline,sort_order,
			 evidence_note,source_id,source_url,source_page,public,updated_at)
			VALUES($1,$2,$3,$4,$5,$6,$7,(SELECT id FROM investment_events WHERE slug=NULLIF($8,'')),$9,$10,
			 $11,$12,$13,$14,$15,$16,$17,$18,$19,$20,$21,$22,true,now())
			ON CONFLICT(slug) DO UPDATE SET kind=EXCLUDED.kind,title=EXCLUDED.title,scope_note=EXCLUDED.scope_note,
			 period_label=EXCLUDED.period_label,period_start=EXCLUDED.period_start,as_of=EXCLUDED.as_of,
			 event_id=EXCLUDED.event_id,mou_count=EXCLUDED.mou_count,investment_crore=EXCLUDED.investment_crore,
			 jobs=EXCLUDED.jobs,jobs_basis=EXCLUDED.jobs_basis,base_mou_count=EXCLUDED.base_mou_count,
			 base_investment_crore=EXCLUDED.base_investment_crore,base_jobs=EXCLUDED.base_jobs,
			 named_parties=EXCLUDED.named_parties,headline=EXCLUDED.headline,sort_order=EXCLUDED.sort_order,
			 evidence_note=EXCLUDED.evidence_note,source_id=EXCLUDED.source_id,source_url=EXCLUDED.source_url,
			 source_page=EXCLUDED.source_page,public=true,updated_at=now()`,
			a.slug, a.kind, a.title, a.scope, a.period, periodStart, asOf, a.event, a.mous, a.investment,
			a.jobs, a.jobsBasis, a.baseMOUs, a.baseInvestment, a.baseJobs, named, a.headline, a.order,
			a.note, a.sourceID, a.sourceURL, a.page)
		if err != nil {
			return fmt.Errorf("official aggregate %s: %w", a.slug, err)
		}
	}

	// The only company-level agreement the note prices (PDF p.82).
	if err := s.seedOfficialMOU(ctx, iipcPolicyNoteSource().Key, hyundaiShipbuildingMOURef, MOUPayload{
		Title: "Greenfield shipbuilding cluster, Thoothukudi — anchor investor", Sector: "Shipbuilding",
		AgreementStatus: "signed", ProjectStage: "status_not_published",
		CommittedInvestmentCrore: floatPtr(38000), CommittedJobs: intPtr(15000),
		CompanyNames:     []string{"Hyundai Korean Shipbuilding Offshore Engineering", "Sagarmala Finance Corporation Ltd"},
		DistrictLGDCodes: []int{594}, SourceURL: iipcPolicyNoteURL,
		EvidenceNote: "IIP&C Policy Note 2026-27, §2.5.7 (PDF p.82): NSHIP-TN, the State's shipbuilding-cluster SPV, signed an MoU with the anchor investor Hyundai Korean Shipbuilding Offshore Engineering along with Sagarmala Finance Corporation Ltd for USD 4 billion (Rs.38,000 crore) and 15,000 jobs. The note gives no signing date; the cluster's DPR is under preparation by VOC Port Authority (PDF p.83), so no project stage is asserted.",
	}); err != nil {
		return err
	}
	if _, err := s.pool.Exec(ctx, `INSERT INTO investment_mou_parties(mou_id,name,party_role,is_primary)
		SELECT id,'National Shipbuilding & Heavy Industries Park Tamilnadu Limited (NSHIP-TN)','government',false
		FROM investment_mous WHERE external_ref=$1 ON CONFLICT DO NOTHING`, hyundaiShipbuildingMOURef); err != nil {
		return err
	}

	// Statewide figures with their own periods and page citations.
	if err := s.ImportStateMetrics(ctx, asi2425Source(), []StateMetricInput{
		{MetricKey: "asi_registered_factories", PeriodLabel: "2024-25", Value: 41221, Unit: "factories", ObservedOn: fixedDate("2025-03-31"), SourceNote: "PIB note p.3 — highest of all States"},
		{MetricKey: "asi_share_factories_pct", PeriodLabel: "2024-25", Value: 15.44, Unit: "percent", ObservedOn: fixedDate("2025-03-31"), SourceNote: "PIB note p.4, Table 1"},
		{MetricKey: "asi_rank_factories", PeriodLabel: "2024-25", Value: 1, Unit: "rank", ObservedOn: fixedDate("2025-03-31"), SourceNote: "PIB note p.3"},
		{MetricKey: "asi_share_persons_engaged_pct", PeriodLabel: "2024-25", Value: 14.99, Unit: "percent", ObservedOn: fixedDate("2025-03-31"), SourceNote: "PIB note p.5, Table 2"},
		{MetricKey: "asi_rank_persons_engaged", PeriodLabel: "2024-25", Value: 1, Unit: "rank", ObservedOn: fixedDate("2025-03-31"), SourceNote: "PIB note p.5, Table 2"},
		{MetricKey: "asi_share_gva_pct", PeriodLabel: "2024-25", Value: 10.90, Unit: "percent", ObservedOn: fixedDate("2025-03-31"), SourceNote: "PIB note p.4, Table 1"},
		{MetricKey: "asi_rank_gva", PeriodLabel: "2024-25", Value: 3, Unit: "rank", ObservedOn: fixedDate("2025-03-31"), SourceNote: "PIB note p.4 — after Maharashtra and Gujarat"},
		{MetricKey: "asi_india_factories", PeriodLabel: "2024-25", Value: 266931, Unit: "factories", ObservedOn: fixedDate("2025-03-31"), SourceNote: "PIB note p.6 — all India"},
	}, "seed"); err != nil {
		return err
	}
	if err := s.ImportStateMetrics(ctx, asi2425VolumeISource(), []StateMetricInput{
		{MetricKey: "asi_workers", PeriodLabel: "2024-25", Value: 2605996, Unit: "workers", ObservedOn: fixedDate("2025-03-31"), SourceNote: "Volume I, Table 4, T4-139 (PDF p.473)"},
		{MetricKey: "asi_persons_engaged", PeriodLabel: "2024-25", Value: 3147520, Unit: "persons", ObservedOn: fixedDate("2025-03-31"), SourceNote: "Volume I, Table 4, T4-139 (PDF p.473)"},
		{MetricKey: "asi_factories_in_operation", PeriodLabel: "2024-25", Value: 32482, Unit: "factories", ObservedOn: fixedDate("2025-03-31"), SourceNote: "Volume I, Table 2, T2-139 (PDF p.179)"},
		{MetricKey: "asi_gva_crore", PeriodLabel: "2024-25", Value: 293664.52, Unit: "crore", ObservedOn: fixedDate("2025-03-31"), SourceNote: "Volume I, Table 2, T2-139 (PDF p.179): Rs 2,93,66,452 lakh"},
	}, "seed"); err != nil {
		return err
	}
	if err := s.ImportStateMetrics(ctx, msmePolicyNoteSource(), []StateMetricInput{
		{MetricKey: "udyam_note_total", PeriodLabel: "as of 30 Jun 2026", Value: 4347982, Unit: "registrations", ObservedOn: fixedDate("2026-06-30"), SourceNote: "PDF p.8"},
		{MetricKey: "udyam_note_micro", PeriodLabel: "as of 30 Jun 2026", Value: 4297232, Unit: "registrations", ObservedOn: fixedDate("2026-06-30"), SourceNote: "PDF p.8"},
		{MetricKey: "udyam_note_small", PeriodLabel: "as of 30 Jun 2026", Value: 46814, Unit: "registrations", ObservedOn: fixedDate("2026-06-30"), SourceNote: "PDF p.8"},
		{MetricKey: "udyam_note_medium", PeriodLabel: "as of 30 Jun 2026", Value: 3936, Unit: "registrations", ObservedOn: fixedDate("2026-06-30"), SourceNote: "PDF p.8"},
	}, "seed"); err != nil {
		return err
	}
	if err := s.ImportStateMetrics(ctx, iipcPolicyNoteSource(), []StateMetricInput{
		{MetricKey: "sipcot_units_facilitated", PeriodLabel: "Policy Note 2026-27", Value: 3596, Unit: "units", SourceNote: "PDF p.56"},
		{MetricKey: "sipcot_investment_attracted_crore", PeriodLabel: "Policy Note 2026-27", Value: 247000, Unit: "Rs crore", SourceNote: "PDF p.56 — Rs.2.47 lakh crore"},
		{MetricKey: "sipcot_jobs_generated", PeriodLabel: "Policy Note 2026-27", Value: 960000, Unit: "jobs", SourceNote: "PDF p.56 — 9.60 lakh jobs"},
	}, "seed"); err != nil {
		return err
	}

	parks, err := ParseParkRegisterCSV(industrydata.SIPCOTParkRegisterCSV)
	if err != nil {
		return fmt.Errorf("parse SIPCOT park register: %w", err)
	}
	return s.ImportParkRegister(ctx, iipcPolicyNoteSource(), parks, "56, 63-66")
}

// seedOfficialMOU stages and accepts one agreement backed by an official
// source. Re-running is a no-op once accepted (the candidate is no longer
// pending), so a later reviewer edit is not overwritten.
func (s *IndustryStore) seedOfficialMOU(ctx context.Context, sourceKey, externalRef string, p MOUPayload) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	dedupe := "seed:" + externalRef
	if _, err = s.CreateCandidates(ctx, []CandidateInput{{SourceKey: sourceKey, EntityType: "mou", ExternalRef: externalRef, DedupeKey: dedupe, Payload: raw, Confidence: floatPtr(1)}}, ""); err != nil {
		return err
	}
	var id int64
	if err = s.pool.QueryRow(ctx, `SELECT id FROM industry_ingestion_candidates WHERE dedupe_key=$1`, dedupe).Scan(&id); err != nil {
		return err
	}
	if err = s.ReviewCandidate(ctx, id, true, "Code-reviewed record from an official Policy Note", ""); err != nil && !strings.Contains(err.Error(), "no rows") {
		return err
	}
	return nil
}
