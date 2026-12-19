package store

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/industrydata"
)

const (
	udyamTotalResourceID         = "f8cd85a1-f9b8-4ff1-b195-9f75c10eb338"
	udyamManufacturingResourceID = "ae789703-638a-4942-b79e-17868103dec8"
	udyamServicesResourceID      = "c3dfe7e6-0cfd-4ddb-8f79-9cb3695d9866"
	udyamTotalURL                = "https://www.data.gov.in/resource/district-wise-total-msme-registered-enterprises-under-udyam-registration-till-last-date"
	udyamManufacturingURL        = "https://ap.data.gov.in/resource/district-level-manufacturing-msme-registered-enterprises-under-udyam-registration-till"
	udyamServicesURL             = "https://www.data.gov.in/resource/district-wise-services-msme-registered-enterprises-under-udyam-registration-till-last-date"
	// DIPR Press Release No. 529 (13 Aug 2026, Tamil): the Chief Minister's
	// release on the Vettri conclave, naming ten company projects (PDF pp.3-4)
	// and the eight foundation stones and five launches (PDF pp.6-7).
	diprRelease529URL = "https://dipr.tn.gov.in/dipr_api/v1/uploads/tn_govt_press_release/DIPR-P.R.No.529_-_Hon_ble_CM_Press_Release_-_Industries_Dept_-__Vetri_Conclave_-_Date.13.08.2026.pdf"
	// SIPCOTLandSourceKey is the SIPCOT land-availability register's source.
	SIPCOTLandSourceKey = "sipcot-land-availability"
	sipcotLandSeedAsOf  = "2026-11-26"
	udyamSeedAsOf       = "2026-08-13"
)

// SIPCOTLandSource describes the SIPCOT land-availability report as of asOf.
func SIPCOTLandSource(asOf time.Time) IndustrySourceInput {
	return IndustrySourceInput{Key: SIPCOTLandSourceKey, Name: "SIPCOT industrial park land details", Publisher: "State Industries Promotion Corporation of Tamil Nadu", URL: "https://sipcot.tn.gov.in/portal/reports/landdetails", Kind: "operator", Cadence: "daily", DataAsOf: &asOf, MethodologyNote: "Park, source district/category, available industrial and commercial acres, and listed cost per acre. Blank availability is preserved as unknown, not zero. Parks SIPCOT still files under Kancheepuram or Vellore are placed in their current district (Chengalpattu, Ranipet).", LicenceNote: "Public operator table; verify reuse and GIS-layer terms with SIPCOT."}
}

// seedIsNewer reports whether an embedded snapshot dated asOf is newer than
// what the database holds for the source. Seeds run at every boot; once a live
// sync (or a newer snapshot) has written the source, an older seed must not
// overwrite it.
func (s *IndustryStore) seedIsNewer(ctx context.Context, sourceKey, asOf string) (bool, error) {
	var stored *time.Time
	err := s.pool.QueryRow(ctx, `SELECT data_as_of FROM industry_sources WHERE source_key=$1`, sourceKey).Scan(&stored)
	if err == pgx.ErrNoRows || (err == nil && stored == nil) {
		return true, nil
	}
	if err != nil {
		return false, err
	}
	return fixedDate(asOf).After(stored.UTC()), nil
}

func fixedDate(v string) *time.Time { t, _ := time.Parse("2006-01-02", v); return &t }

func udyamSource(key, name, resourceID string) IndustrySourceInput {
	sourceURL := map[string]string{
		udyamTotalResourceID:         udyamTotalURL,
		udyamManufacturingResourceID: udyamManufacturingURL,
		udyamServicesResourceID:      udyamServicesURL,
	}[resourceID]
	return IndustrySourceInput{
		Key: key, Name: name, Publisher: "Ministry of Micro, Small and Medium Enterprises / data.gov.in",
		URL: sourceURL, ResourceID: resourceID, Kind: "official",
		Cadence: "daily (publisher)", DataAsOf: fixedDate(udyamSeedAsOf),
		MethodologyNote: "District-wise UDYAM registration count. Activity datasets are independent publications and are not added together.",
		LicenceNote:     "Government Open Data License - India; re-verify source terms before redistribution.",
	}
}

// SeedReferenceData loads reviewed public snapshots. Event aggregates and
// agreement rows extracted from secondary reporting stay private until primary
// government or first-party evidence is checked.
func (s *IndustryStore) SeedReferenceData(ctx context.Context) error {
	period := "snapshot " + udyamSeedAsOf
	observed := fixedDate(udyamSeedAsOf)
	udyamSeeds := []struct {
		key, name, resourceID string
		parse                 func() ([]DistrictMetricInput, error)
		raw                   []byte
	}{
		{"udyam-district-total", "UDYAM district registrations", udyamTotalResourceID, func() ([]DistrictMetricInput, error) { return ParseUDYAMCSV(industrydata.UDYAMTotalCSV, period) }, industrydata.UDYAMTotalCSV},
		{"udyam-district-manufacturing", "UDYAM manufacturing activity registrations", udyamManufacturingResourceID, func() ([]DistrictMetricInput, error) {
			return ParseUDYAMActivityCSV(industrydata.UDYAMManufacturingCSV, period, "udyam_manufacturing")
		}, industrydata.UDYAMManufacturingCSV},
		{"udyam-district-services", "UDYAM services activity registrations", udyamServicesResourceID, func() ([]DistrictMetricInput, error) {
			return ParseUDYAMActivityCSV(industrydata.UDYAMServicesCSV, period, "udyam_services")
		}, industrydata.UDYAMServicesCSV},
	}
	for _, u := range udyamSeeds {
		newer, err := s.seedIsNewer(ctx, u.key, udyamSeedAsOf)
		if err != nil {
			return err
		}
		if !newer {
			continue // a live sync (or this seed) already wrote the source
		}
		rows, err := u.parse()
		if err != nil {
			return fmt.Errorf("parse %s: %w", u.key, err)
		}
		for i := range rows {
			rows[i].ObservedOn = observed
		}
		if _, err = s.ImportDistrictMetrics(ctx, udyamSource(u.key, u.name, u.resourceID), rows, "seed", u.raw); err != nil {
			return err
		}
		if u.key == "udyam-district-total" {
			if err = s.ImportStateMetrics(ctx, udyamSource(u.key, u.name, u.resourceID), []StateMetricInput{{MetricKey: "udyam_total", PeriodLabel: period, Value: 4155776, Unit: "registrations", ObservedOn: observed, SourceNote: "Sum of the district rows"}, {MetricKey: "udyam_micro", PeriodLabel: period, Value: 4113533, Unit: "registrations", ObservedOn: observed}, {MetricKey: "udyam_small", PeriodLabel: period, Value: 39407, Unit: "registrations", ObservedOn: observed}, {MetricKey: "udyam_medium", PeriodLabel: period, Value: 2836, Unit: "registrations", ObservedOn: observed}}, "seed"); err != nil {
				return err
			}
		}
	}

	income, err := ParseDistrictIncomeCSV(industrydata.DistrictIncomeCSV)
	if err != nil {
		return fmt.Errorf("parse district income: %w", err)
	}
	desSource := IndustrySourceInput{Key: "des-district-income-2023-24", Name: "District Income 2011-12 to 2023-24 (Provisional)", Publisher: "Department of Economics and Statistics, Government of Tamil Nadu", URL: "https://www.des.tn.gov.in/en/node/346", Kind: "official", Cadence: "annual", DataAsOf: fixedDate("2024-03-31"), MethodologyNote: "Current-price sector-wise GDDP. Original source unit is rupees lakh; public API also derives crore for display.", LicenceNote: "Government publication; verify redistribution terms against the official publication."}
	if _, err = s.ImportDistrictMetrics(ctx, desSource, income, "seed", industrydata.DistrictIncomeCSV); err != nil {
		return err
	}

	asiSource := IndustrySourceInput{Key: "mospi-asi-2023-24", Name: "Annual Survey of Industries 2023-24", Publisher: "Ministry of Statistics and Programme Implementation, Government of India", URL: "https://www.mospi.gov.in/uploads/latestreleasesfiles/1759232761372-ASI%20Vol%20I%202023-24C-2.pdf", Kind: "official", Cadence: "annual", DataAsOf: fixedDate("2024-03-31"), MethodologyNote: "Tamil Nadu statewide factory-sector estimates: total factories, workers and persons engaged. These are not district employment estimates; persons engaged is not relabelled as employees.", LicenceNote: "Government publication; verify redistribution terms against the official publication."}
	if err = s.ImportStateMetrics(ctx, asiSource, []StateMetricInput{{MetricKey: "asi_registered_factories", PeriodLabel: "2023-24", Value: 40121, Unit: "factories", ObservedOn: fixedDate("2024-03-31")}, {MetricKey: "asi_workers", PeriodLabel: "2023-24", Value: 2475675, Unit: "workers", ObservedOn: fixedDate("2024-03-31")}, {MetricKey: "asi_persons_engaged", PeriodLabel: "2023-24", Value: 2984439, Unit: "persons", ObservedOn: fixedDate("2024-03-31")}}, "seed"); err != nil {
		return err
	}
	if newer, err := s.seedIsNewer(ctx, SIPCOTLandSourceKey, sipcotLandSeedAsOf); err != nil {
		return err
	} else if newer {
		sites, err := ParseSIPCOTLandCSV(industrydata.SIPCOTLandCSV)
		if err != nil {
			return fmt.Errorf("parse SIPCOT land: %w", err)
		}
		if _, err = s.ImportIndustrialSites(ctx, SIPCOTLandSource(*fixedDate(sipcotLandSeedAsOf)), sites, "seed", industrydata.SIPCOTLandCSV); err != nil {
			return err
		}
	}

	if err = s.seedEventsAndReviewedMOUs(ctx); err != nil {
		return err
	}
	if err = s.seedPolicyNotes2026(ctx); err != nil {
		return err
	}
	return s.seedDIPR1118(ctx)
}

func (s *IndustryStore) seedEventsAndReviewedMOUs(ctx context.Context) error {
	diprSource := IndustrySourceInput{Key: "dipr-press-releases", Name: "Tamil Nadu DIPR press releases", Publisher: "Department of Information and Public Relations, Government of Tamil Nadu", URL: "https://dipr.tn.gov.in/", Kind: "official", Cadence: "event-driven", MethodologyNote: "Press-release facts are candidates until a reviewer verifies the named parties, date, place, investment and jobs.", LicenceNote: "Official government press release."}
	diprID, err := s.UpsertSource(ctx, diprSource)
	if err != nil {
		return err
	}
	vettriURL := "https://www.newindianexpress.com/states/tamil-nadu/2026/Aug/13/tn-government-secures-over-rs-1-lakh-crore-in-investments-in-100-days-conclave-data"
	vettriSource := IndustrySourceInput{
		Key: "tnie-vettri-conclave-2026", Name: "Vettri Tamil Nadu Investment Conclave 2026 report",
		Publisher: "The New Indian Express", URL: vettriURL, Kind: "derived", Cadence: "event report",
		DataAsOf:        fixedDate("2026-08-13"),
		MethodologyNote: "Secondary reporting used only for private discovery and reconciliation. Neither event aggregates nor named MoUs are published until an official register or first-party filing is reviewed.",
		LicenceNote:     "Facts extracted with attribution; article text is not redistributed.",
	}
	vettriID, err := s.UpsertSource(ctx, vettriSource)
	if err != nil {
		return err
	}
	vettriDistrictURL := "https://www.newindianexpress.com/states/tamil-nadu/2026/Aug/14/two-southern-districts-attract-rs-28337-crore-in-investments"
	vettriDistrictSource := IndustrySourceInput{
		Key: "tnie-vettri-districts-2026", Name: "Vettri conclave district and named-project follow-up",
		Publisher: "The New Indian Express", URL: vettriDistrictURL, Kind: "derived", Cadence: "event report",
		DataAsOf:        fixedDate("2026-08-14"),
		MethodologyNote: "Secondary follow-up used to stage named projects and district figures. Rows remain private candidates until agreement-level official or company evidence is reviewed.",
		LicenceNote:     "Facts extracted with attribution; article text is not redistributed.",
	}
	vettriDistrictID, err := s.UpsertSource(ctx, vettriDistrictSource)
	if err != nil {
		return err
	}
	// The IIP&C Policy Note 2026-27 is the primary source for the conclave
	// (date on PDF p.146, totals on PDF pp.26-28). The TNIE sources above stay
	// as private discovery material for the named-project candidates only.
	iipcID, err := s.UpsertSource(ctx, iipcPolicyNoteSource())
	if err != nil {
		return err
	}
	var vettriEventID int64
	err = s.pool.QueryRow(ctx, `INSERT INTO investment_events(slug,name,occurred_on,venue,description,capture_status,verification_state,source_id,source_url,public,updated_at)
		VALUES('vettri-conclave-2026','Vettri Tamil Nadu Investment Conclave 2026',$1,'Chennai, Tamil Nadu','Theme "Where Vision Becomes Victory". Event totals are as reported in the IIP&C Department Policy Note 2026-27; the note does not publish a company-wise list.','concluded','verified',$2,$3,true,now())
		ON CONFLICT(slug) DO UPDATE SET name=EXCLUDED.name,occurred_on=EXCLUDED.occurred_on,
		venue=EXCLUDED.venue,description=EXCLUDED.description,capture_status='concluded',
		verification_state='verified',source_id=EXCLUDED.source_id,source_url=EXCLUDED.source_url,
		public=true,updated_at=now() RETURNING id`, fixedDate("2026-08-13"), iipcID, iipcPolicyNoteURL).Scan(&vettriEventID)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `INSERT INTO investment_event_reported_summaries
		(event_id,company_mou_count,institutional_pact_count,project_count,committed_investment_crore,
		 projected_jobs,first_100_days_investment_crore,first_100_days_projected_jobs,sector_count,
		 district_count,individual_register_status,evidence_note,status_as_of,source_id,source_url,
		 institutional_partners,source_page,updated_at)
		VALUES($1,97,7,NULL,67452,106998,102514,121788,NULL,NULL,'not_published',
		 'The Policy Note reports 97 company MoUs (Rs.67,452 crore, 1,06,998 potential jobs) and seven institutional MoUs, and names six institutional partners. It does not publish a company-wise list, a project count or a district split, so none is shown.',
		 DATE '2026-08-13',$2,$3,$4,'26-28, 146',now())
		ON CONFLICT(event_id) DO UPDATE SET company_mou_count=EXCLUDED.company_mou_count,
		institutional_pact_count=EXCLUDED.institutional_pact_count,project_count=EXCLUDED.project_count,
		committed_investment_crore=EXCLUDED.committed_investment_crore,projected_jobs=EXCLUDED.projected_jobs,
		first_100_days_investment_crore=EXCLUDED.first_100_days_investment_crore,
		first_100_days_projected_jobs=EXCLUDED.first_100_days_projected_jobs,
		sector_count=EXCLUDED.sector_count,district_count=EXCLUDED.district_count,
		individual_register_status=EXCLUDED.individual_register_status,evidence_note=EXCLUDED.evidence_note,
		status_as_of=EXCLUDED.status_as_of,source_id=EXCLUDED.source_id,source_url=EXCLUDED.source_url,
		institutional_partners=EXCLUDED.institutional_partners,source_page=EXCLUDED.source_page,updated_at=now()`,
		vettriEventID, iipcID, iipcPolicyNoteURL, vettriInstitutionalPartners)
	if err != nil {
		return err
	}
	type reportedBreakdown struct {
		scope, dimension, category, note string
		districtLGD                      int
		projects                         *int
		investment                       *float64
		jobs                             *int
	}
	breakdowns := []reportedBreakdown{
		{scope: "first_100_days", dimension: "sector", category: "Data centres", investment: floatPtr(26417)},
		{scope: "first_100_days", dimension: "sector", category: "Automotive", investment: floatPtr(17073)},
		{scope: "first_100_days", dimension: "sector", category: "Renewable energy", investment: floatPtr(15787)},
		{scope: "first_100_days", dimension: "sector", category: "Critical engineering", investment: floatPtr(9525)},
		{scope: "first_100_days", dimension: "geography", category: "Outside four core industrial districts", projects: intPtr(54), investment: floatPtr(40722), jobs: intPtr(61480)},
		{scope: "first_100_days", dimension: "investor_profile", category: "Greenfield projects", projects: intPtr(56)},
		{scope: "first_100_days", dimension: "investor_profile", category: "First venture in Tamil Nadu", projects: intPtr(25)},
		{scope: "first_100_days", dimension: "investor_profile", category: "Foreign-headquartered projects", projects: intPtr(30), investment: floatPtr(22268), jobs: intPtr(38357)},
		{scope: "implementation", dimension: "project_status", category: "Inaugurated or foundation stone laid", projects: intPtr(13), investment: floatPtr(7152), jobs: intPtr(6624)},
		{scope: "event", dimension: "district", category: "Kancheepuram", districtLGD: 574, projects: intPtr(20), investment: floatPtr(31004), jobs: intPtr(18070)},
		{scope: "event", dimension: "district", category: "Thoothukudi", districtLGD: 594, projects: intPtr(10), note: "The follow-up report publishes a project count but not a standalone district total separate from Tirunelveli."},
		{scope: "event", dimension: "district", category: "Tirunelveli", districtLGD: 592, projects: intPtr(1), investment: floatPtr(15037), jobs: intPtr(2670), note: "The follow-up report says this appears to be the Vikram Solar MoU signed in July; it is retained as reported context, not counted as a newly verified conclave agreement."},
		{scope: "event", dimension: "district", category: "Ramanathapuram", districtLGD: 583, projects: intPtr(1), investment: floatPtr(1000), jobs: intPtr(10000)},
	}
	for _, b := range breakdowns {
		breakdownSourceID, breakdownSourceURL := vettriID, vettriURL
		if b.dimension == "district" {
			breakdownSourceID, breakdownSourceURL = vettriDistrictID, vettriDistrictURL
		}
		_, err = s.pool.Exec(ctx, `INSERT INTO investment_event_breakdowns
			(event_id,scope,dimension,category,district_id,project_count,committed_investment_crore,
			 projected_jobs,evidence_note,source_id,source_url,updated_at)
			VALUES($1,$2,$3,$4,CASE WHEN $5::int=0 THEN NULL ELSE (SELECT id FROM districts WHERE lgd_code=$5) END,
			 $6,$7,$8,$9,$10,$11,now())
			ON CONFLICT(event_id,scope,dimension,category) DO UPDATE SET district_id=EXCLUDED.district_id,
			project_count=EXCLUDED.project_count,committed_investment_crore=EXCLUDED.committed_investment_crore,
			projected_jobs=EXCLUDED.projected_jobs,evidence_note=EXCLUDED.evidence_note,
			source_id=EXCLUDED.source_id,source_url=EXCLUDED.source_url,updated_at=now()`,
			vettriEventID, b.scope, b.dimension, b.category, b.districtLGD, b.projects,
			b.investment, b.jobs, b.note, breakdownSourceID, breakdownSourceURL)
		if err != nil {
			return err
		}
	}

	vettriCandidates := []struct {
		externalRef string
		confidence  float64
		payload     MOUPayload
	}{
		{"vettri-2026-lighthouse-green-datacentre", .85, MOUPayload{Title: "Hybrid hyperscale AI data centre", Sector: "Data centres", EventSlug: "vettri-conclave-2026", SignedOn: "2026-08-13", AgreementStatus: "signed", ProjectStage: "status_not_published", CommittedInvestmentCrore: floatPtr(10000), CommittedJobs: intPtr(400), CompanyNames: []string{"Lighthouse Green Datacentre Pvt Ltd"}, DistrictLGDCodes: []int{594}, SourceURL: vettriDistrictURL, EvidenceNote: "A follow-up TNIE report attributes this commitment and projected employment to the conclave. Financing and project-stage assertions require direct official or company evidence before publication.", StatusAsOf: "2026-08-14"}},
		{"vettri-2026-eurotech-pivot", .85, MOUPayload{Title: "Hovercraft manufacturing facility", Sector: "Critical engineering", EventSlug: "vettri-conclave-2026", SignedOn: "2026-08-13", AgreementStatus: "signed", ProjectStage: "status_not_published", CommittedInvestmentCrore: floatPtr(150), CommittedJobs: intPtr(300), CompanyNames: []string{"Eurotech Pivot Solutions Pvt Ltd"}, DistrictLGDCodes: []int{594}, SourceURL: vettriDistrictURL, EvidenceNote: "Named commitment extracted from TNIE follow-up reporting; agreement-level government evidence remains pending.", StatusAsOf: "2026-08-14"}},
		{"vettri-2026-fuso-glass", .8, MOUPayload{Title: "Solar glass fibre manufacturing", Sector: "Renewable energy supply chain", EventSlug: "vettri-conclave-2026", SignedOn: "2026-08-13", AgreementStatus: "signed", ProjectStage: "status_not_published", CommittedInvestmentCrore: floatPtr(150), CompanyNames: []string{"Fuso Glass India Pvt Ltd"}, DistrictLGDCodes: []int{594}, SourceURL: vettriDistrictURL, EvidenceNote: "TNIE publishes the company, location and commitment but no company-level job count; official agreement evidence remains pending.", StatusAsOf: "2026-08-14"}},
		{"vettri-2026-vajra-heavy-engineering", .85, MOUPayload{Title: "Container manufacturing project", Sector: "Maritime and advanced manufacturing", EventSlug: "vettri-conclave-2026", SignedOn: "2026-08-13", AgreementStatus: "signed", ProjectStage: "status_not_published", CommittedInvestmentCrore: floatPtr(500), CommittedJobs: intPtr(800), CompanyNames: []string{"Vajra Heavy Engineering Pvt Ltd"}, DistrictLGDCodes: []int{594}, SourceURL: vettriDistrictURL, EvidenceNote: "Named commitment extracted from TNIE follow-up reporting; agreement-level government or company evidence remains pending.", StatusAsOf: "2026-08-14"}},
		{"vettri-2026-vikram-solar-context", .55, MOUPayload{Title: "Battery energy storage systems manufacturing plant", Sector: "Renewable energy", EventSlug: "vettri-conclave-2026", AgreementStatus: "signed", ProjectStage: "status_not_published", CommittedInvestmentCrore: floatPtr(15037), CommittedJobs: intPtr(2670), CompanyNames: []string{"Vikram Solar"}, DistrictLGDCodes: []int{592}, SourceURL: vettriDistrictURL, EvidenceNote: "TNIE says the Tirunelveli figure appears to refer to a MoU signed in July. The date is intentionally blank and the record requires deduplication against the earlier agreement before acceptance.", StatusAsOf: "2026-08-14"}},
	}
	for _, candidate := range vettriCandidates {
		raw, _ := json.Marshal(candidate.payload)
		_, err = s.CreateCandidates(ctx, []CandidateInput{{SourceKey: vettriDistrictSource.Key, EntityType: "mou", ExternalRef: candidate.externalRef, DedupeKey: "seed:" + candidate.externalRef, Payload: raw, Confidence: floatPtr(candidate.confidence)}}, "")
		if err != nil {
			return err
		}
	}
	// The 2024 Chicago visit records (Jabil, Rockwell Automation, Autodesk) cited
	// DIPR Press Release No. 1396, whose link now returns 404; no working
	// official copy was found (2026-11-26). They stay in the database for the
	// Data Desk but are not public until a live official source is attached.
	if _, err = s.pool.Exec(ctx, `UPDATE investment_mous SET public=false, updated_at=now()
		WHERE external_ref LIKE 'dipr-1396-%' AND public`); err != nil {
		return err
	}
	if _, err = s.pool.Exec(ctx, `UPDATE investment_events SET public=false, updated_at=now()
		WHERE slug='usa-investment-visit-2024' AND public`); err != nil {
		return err
	}
	// DIPR 529 now gives official figures for two projects staged from news
	// reports; the news candidates are closed in its favour.
	if _, err = s.pool.Exec(ctx, `UPDATE industry_ingestion_candidates
		SET review_status='rejected', review_note='Superseded by DIPR Press Release No. 529 (official)', reviewed_at=now(), updated_at=now()
		WHERE dedupe_key IN ('seed:vettri-2026-skyroot','seed:vettri-2026-agnikul') AND review_status='pending'`); err != nil {
		return err
	}
	return s.seedDIPR529(ctx, vettriEventID, diprID)
}

// seedDIPR529 publishes the company projects and milestone split that DIPR
// Press Release No. 529 (13 Aug 2026) names for the Vettri conclave. They are
// examples the release chose to describe, not the 97-MoU list, and are never
// summed into the conclave total.
func (s *IndustryStore) seedDIPR529(ctx context.Context, vettriEventID, diprID int64) error {
	type project struct {
		ref, company, title, sector string
		investment                  float64
		jobs                        *int
		districts                   []int
		page, note                  string
	}
	projects := []project{
		{"skyroot", "Skyroot Aerospace", "Launch vehicle manufacturing, storage, integration and testing facilities", "Aerospace and space", 250, intPtr(500), []int{594}, "3", ""},
		{"agnikul", "Agnikul Cosmos", "Reusable liquid-propellant launch vehicle integration and manufacturing", "Aerospace and space", 400, intPtr(1500), []int{594}, "3", ""},
		{"ultraviolette", "Ultraviolette", "Electric two-wheeler manufacturing plant", "Electric vehicles", 779, intPtr(4000), []int{577}, "3", ""},
		{"supermicro", "Supermicro", "Server manufacturing and integration centre", "Electronics manufacturing", 477, intPtr(150), []int{568}, "3", ""},
		{"ykk", "YKK", "Zipper and fastening products plant", "Manufacturing", 1651, intPtr(4316), []int{589}, "3-4", ""},
		{"shaily", "Shaily Engineering Plastics", "Components for consumer electronics", "Electronics manufacturing", 500, intPtr(400), nil, "4", " The release does not name a district."},
		{"avid", "Avid Group", "Urban infrastructure, tourism, health and mining-equipment manufacturing (first phase)", "Infrastructure and manufacturing", 7000, intPtr(12000), []int{589, 594}, "4", " The amount is the first phase of a five-year plan; the 12,000 jobs are direct and indirect; the release does not split either between Tiruvallur and Thoothukudi."},
		{"bitzer", "BITZER", "HVAC compressor manufacturing plant", "Manufacturing", 300, nil, []int{574}, "4", " The release says \"about\" Rs.300 crore and gives no job count."},
		{"jk-tyre", "JK Tyre", "Tyre manufacturing expansion", "Automotive", 5143, intPtr(3510), []int{574}, "4", ""},
		{"daimler", "Daimler", "Commercial-vehicle design, R&D and manufacturing centre upgrade, SIPCOT Oragadam", "Automotive", 4000, intPtr(400), []int{574}, "4", ""},
	}
	for _, p := range projects {
		if err := s.seedOfficialMOU(ctx, "dipr-press-releases", "dipr-529-"+p.ref, MOUPayload{
			Title: p.title, Sector: p.sector, EventSlug: "vettri-conclave-2026", SignedOn: "2026-08-13",
			AgreementStatus: "signed", ProjectStage: "status_not_published",
			CommittedInvestmentCrore: floatPtr(p.investment), CommittedJobs: p.jobs,
			CompanyNames: []string{p.company}, DistrictLGDCodes: p.districts, SourceURL: diprRelease529URL,
			EvidenceNote: "DIPR Press Release No. 529 (13 Aug 2026), PDF p." + p.page + ", names this agreement signed at the Vettri conclave." + p.note + " No later project stage is published.",
			StatusAsOf:   "2026-08-13",
		}); err != nil {
			return fmt.Errorf("DIPR 529 %s: %w", p.ref, err)
		}
	}
	// The Policy Note counts 13 projects (Rs.7,152 crore) as inaugurated; DIPR
	// 529 splits them into 8 foundation stones and 5 launches.
	if _, err := s.pool.Exec(ctx, `DELETE FROM investment_event_breakdowns
		WHERE event_id=$1 AND scope='implementation' AND category='Projects inaugurated during the Conclave'`, vettriEventID); err != nil {
		return err
	}
	for _, b := range []struct {
		category       string
		projects, jobs int
		investment     float64
		note           string
	}{
		{"Foundation stones laid at the Conclave", 8, 5074, 4476, "DIPR Press Release No. 529 lists eight projects whose foundation stones the Chief Minister laid (Rs.4,476 crore, 5,074 jobs), with company, sector and place for each."},
		{"Projects launched at the Conclave", 5, 1550, 2676, "DIPR Press Release No. 529 lists five projects the Chief Minister launched (Rs.2,676 crore, 1,550 jobs). With the eight foundation stones these are the 13 projects (Rs.7,152 crore) the Policy Note reports."},
	} {
		if _, err := s.pool.Exec(ctx, `INSERT INTO investment_event_breakdowns
			(event_id,scope,dimension,category,project_count,committed_investment_crore,projected_jobs,
			 evidence_note,source_id,source_url,source_page,updated_at)
			VALUES($1,'implementation','project_status',$2,$3,$4,$5,$6,$7,$8,'6-7',now())
			ON CONFLICT(event_id,scope,dimension,category) DO UPDATE SET project_count=EXCLUDED.project_count,
			committed_investment_crore=EXCLUDED.committed_investment_crore,projected_jobs=EXCLUDED.projected_jobs,
			evidence_note=EXCLUDED.evidence_note,source_id=EXCLUDED.source_id,source_url=EXCLUDED.source_url,
			source_page=EXCLUDED.source_page,updated_at=now()`, vettriEventID, b.category, b.projects, b.investment, b.jobs, b.note, diprID, diprRelease529URL); err != nil {
			return err
		}
	}
	return nil
}

func floatPtr(v float64) *float64 { return &v }
func intPtr(v int) *int           { return &v }
