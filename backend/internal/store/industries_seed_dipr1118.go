package store

import (
	"context"
	"fmt"
)

// The second Vettri conclave, 25 Nov 2026. DIPR Press Release No. 1118 (Tamil)
// was read page by page against the rendered PDF on 26 Nov 2026:
//   - p.1: 78 MoUs, Rs.58,214 crore, 65,786 jobs; 15 foundation stones
//     (Rs.7,925 crore, 19,965 jobs); 6 projects launched (Rs.1,430 crore, 1,710).
//   - p.2: in the 200 days since taking office, 190 MoUs, more than Rs.1.73
//     lakh crore, 1,98,557 jobs.
//   - pp.4-6: a table of 20 named MoUs (company, place, Rs crore, jobs, sector).
//   - pp.9-10: the 15 foundation stones and 6 launches, each with company,
//     amount, jobs, sector and place.
//
// Guidance Tamil Nadu's "200 days" progress report (PDF p.5) gives the 112
// MoUs signed before this conclave as Rs.1,14,811.91 crore and 1,32,771 jobs;
// with the conclave's 78 (Rs.58,214 crore, 65,786 jobs) that is exactly the 190
// MoUs and 1,98,557 jobs DIPR prints, and Rs.1,73,025.91 crore ("more than
// Rs.1.73 lakh crore").
const (
	diprRelease1118URL   = "https://dipr.tn.gov.in/dipr_api/v1/uploads/tn_govt_press_release/DIPR_-_PR.NO.1118_-_Hon_ble_CM_Press_Release_-_Industries_Dept_-_Vettri_Tamil_Nadu_Investment_and_Conversion_Conclave_2026_-_Date_-_25.11.2026.pdf"
	guidance200DaysURL   = "https://storage.investingintamilnadu.com/Guidance/Uploads/Documents/200-days-iipc-progress-report.pdf"
	vettriNovEventSlug   = "vettri-conversion-conclave-2026-11"
	guidance200DaysSlug  = "guidance-200-days-progress-2026"
	diprCumulativeAggRef = "dipr-commitments-200-days-2026-11-25"
)

func guidance200DaysSource() IndustrySourceInput {
	return IndustrySourceInput{
		Key: guidance200DaysSlug, Name: "Vettri Tamizhagam Vision Document — IIP&C Department 200-day progress report",
		Publisher: "Guidance Tamil Nadu, Government of Tamil Nadu", URL: guidance200DaysURL, Kind: "official", Cadence: "event-driven",
		DataAsOf:        fixedDate("2026-11-24"),
		MethodologyNote: "MoUs signed since May 2026 and before the 25 Nov 2026 Conclave: 112 MoUs, Rs.1,14,811.91 crore, 1,32,771 potential jobs, with a district split (PDF p.5).",
		LicenceNote:     "Government publication; figures reproduced with page references.",
	}
}

func (s *IndustryStore) seedDIPR1118(ctx context.Context) error {
	diprID, err := s.UpsertSource(ctx, IndustrySourceInput{Key: "dipr-press-releases", Name: "Tamil Nadu DIPR press releases", Publisher: "Department of Information and Public Relations, Government of Tamil Nadu", URL: "https://dipr.tn.gov.in/", Kind: "official", Cadence: "event-driven", MethodologyNote: "Press-release facts are candidates until a reviewer verifies the named parties, date, place, investment and jobs.", LicenceNote: "Official government press release."})
	if err != nil {
		return err
	}
	guidanceID, err := s.UpsertSource(ctx, guidance200DaysSource())
	if err != nil {
		return err
	}

	var eventID int64
	err = s.pool.QueryRow(ctx, `INSERT INTO investment_events(slug,name,occurred_on,venue,description,capture_status,verification_state,source_id,source_url,public,updated_at)
		VALUES($1,'Vettri Tamil Nadu Investment and Conversion Conclave 2026',$2,'Chennai, Tamil Nadu',
		 'The second Vettri conclave. Totals and the named projects are as published in DIPR Press Release No. 1118 (25 Nov 2026).','concluded','verified',$3,$4,true,now())
		ON CONFLICT(slug) DO UPDATE SET name=EXCLUDED.name,occurred_on=EXCLUDED.occurred_on,venue=EXCLUDED.venue,
		description=EXCLUDED.description,capture_status='concluded',verification_state='verified',source_id=EXCLUDED.source_id,
		source_url=EXCLUDED.source_url,public=true,updated_at=now() RETURNING id`,
		vettriNovEventSlug, fixedDate("2026-11-25"), diprID, diprRelease1118URL).Scan(&eventID)
	if err != nil {
		return err
	}
	if _, err = s.pool.Exec(ctx, `INSERT INTO investment_event_reported_summaries
		(event_id,company_mou_count,institutional_pact_count,project_count,committed_investment_crore,
		 projected_jobs,individual_register_status,evidence_note,status_as_of,source_id,source_url,source_page,updated_at)
		VALUES($1,78,0,NULL,58214,65786,'partial',
		 'DIPR reports 78 MoUs (Rs.58,214 crore, 65,786 jobs) and names 20 of them with amounts in a table (PDF pp.4-6). The rest are described only in groups, e.g. 12 multi-modal logistics parks (Rs.15,250 crore) and 18 MoUs in industrially backward districts (Rs.17,413 crore, 16,411 jobs).',
		 DATE '2026-11-25',$2,$3,'1-6',now())
		ON CONFLICT(event_id) DO UPDATE SET company_mou_count=EXCLUDED.company_mou_count,
		institutional_pact_count=EXCLUDED.institutional_pact_count,project_count=EXCLUDED.project_count,
		committed_investment_crore=EXCLUDED.committed_investment_crore,projected_jobs=EXCLUDED.projected_jobs,
		individual_register_status=EXCLUDED.individual_register_status,evidence_note=EXCLUDED.evidence_note,
		status_as_of=EXCLUDED.status_as_of,source_id=EXCLUDED.source_id,source_url=EXCLUDED.source_url,
		source_page=EXCLUDED.source_page,updated_at=now()`, eventID, diprID, diprRelease1118URL); err != nil {
		return err
	}
	for _, b := range []struct {
		category       string
		projects, jobs int
		investment     float64
		page, note     string
	}{
		{"Foundation stones laid at the Conclave", 15, 19965, 7925, "9-10", "DIPR Press Release No. 1118 lists the 15 projects (company, amount, jobs, sector, place). They include Ultraviolette (Rs.779 crore, Krishnagiri) and BITZER (Rs.300 crore, Kancheepuram), whose August MoUs are in the ledger, and shipbuilding by Chennai Radha Engineering Works (Thoothukudi) and Larsen & Toubro (Tiruvallur)."},
		{"Projects launched at the Conclave", 6, 1710, 1430, "10", "DIPR Press Release No. 1118 lists the six completed projects the Chief Minister launched (company, amount, jobs, sector, place)."},
	} {
		if _, err = s.pool.Exec(ctx, `INSERT INTO investment_event_breakdowns
			(event_id,scope,dimension,category,project_count,committed_investment_crore,projected_jobs,
			 evidence_note,source_id,source_url,source_page,updated_at)
			VALUES($1,'implementation','project_status',$2,$3,$4,$5,$6,$7,$8,$9,now())
			ON CONFLICT(event_id,scope,dimension,category) DO UPDATE SET project_count=EXCLUDED.project_count,
			committed_investment_crore=EXCLUDED.committed_investment_crore,projected_jobs=EXCLUDED.projected_jobs,
			evidence_note=EXCLUDED.evidence_note,source_id=EXCLUDED.source_id,source_url=EXCLUDED.source_url,
			source_page=EXCLUDED.source_page,updated_at=now()`, eventID, b.category, b.projects, b.investment, b.jobs, b.note, diprID, diprRelease1118URL, b.page); err != nil {
			return err
		}
	}

	// Newest official running total (headline) and the conclave's own total.
	// The Policy Note's "since 10 May 2026" figure stays as dated history.
	for _, a := range []struct {
		slug, title, scope, period, periodStart, asOf, event, jobsBasis, note, page, url string
		mous, jobs                                                                       int
		investment                                                                       float64
		headline                                                                         bool
		order                                                                            int
		sourceID                                                                         int64
	}{
		{
			slug: diprCumulativeAggRef, title: "Investment commitments since 10 May 2026",
			scope:  "All MoUs the State reports in its first 200 days (to 25 Nov 2026), including both Vettri conclaves.",
			period: "Since 10 May 2026 · to 25 Nov 2026", periodStart: "2026-05-10", asOf: "2026-11-25",
			mous: 190, investment: 173025.91, jobs: 198557, jobsBasis: "potential jobs", headline: true, order: 0,
			note: "DIPR prints 190 MoUs, \"more than Rs.1.73 lakh crore\" and 1,98,557 jobs (Press Release No. 1118, PDF p.2). The amount shown is the two official parts added: 112 MoUs before 25 Nov (Rs.1,14,811.91 crore, 1,32,771 jobs; Guidance Tamil Nadu 200-day report, PDF p.5) and 78 at the Conclave (Rs.58,214 crore, 65,786 jobs). Reported as a total; not a company-wise list.",
			page: "2", url: diprRelease1118URL, sourceID: diprID,
		},
		{
			slug: "dipr-vettri-conversion-conclave-2026-11", title: "Vettri Tamil Nadu Investment and Conversion Conclave 2026",
			scope:  "MoUs exchanged at the Conclave on 25 November 2026 — part of the total since 10 May 2026, not in addition to it.",
			period: "25 November 2026", periodStart: "2026-11-25", asOf: "2026-11-25", event: vettriNovEventSlug,
			mous: 78, investment: 58214, jobs: 65786, jobsBasis: "potential jobs", order: 1,
			note: "15 foundation stones (Rs.7,925 crore, 19,965 jobs) were laid and 6 completed projects (Rs.1,430 crore, 1,710 jobs) launched at the same event. The release names 20 of the 78 MoUs with amounts.",
			page: "1-6", url: diprRelease1118URL, sourceID: diprID,
		},
	} {
		periodStart, _ := parseDate(a.periodStart)
		asOf, _ := parseDate(a.asOf)
		if _, err = s.pool.Exec(ctx, `INSERT INTO investment_official_aggregates
			(slug,kind,title,scope_note,period_label,period_start,as_of,event_id,mou_count,investment_crore,
			 jobs,jobs_basis,named_parties,headline,sort_order,evidence_note,source_id,source_url,source_page,public,updated_at)
			VALUES($1,'commitments',$2,$3,$4,$5,$6,(SELECT id FROM investment_events WHERE slug=NULLIF($7,'')),$8,$9,
			 $10,$11,'{}',$12,$13,$14,$15,$16,$17,true,now())
			ON CONFLICT(slug) DO UPDATE SET kind=EXCLUDED.kind,title=EXCLUDED.title,scope_note=EXCLUDED.scope_note,
			 period_label=EXCLUDED.period_label,period_start=EXCLUDED.period_start,as_of=EXCLUDED.as_of,
			 event_id=EXCLUDED.event_id,mou_count=EXCLUDED.mou_count,investment_crore=EXCLUDED.investment_crore,
			 jobs=EXCLUDED.jobs,jobs_basis=EXCLUDED.jobs_basis,headline=EXCLUDED.headline,sort_order=EXCLUDED.sort_order,
			 evidence_note=EXCLUDED.evidence_note,source_id=EXCLUDED.source_id,source_url=EXCLUDED.source_url,
			 source_page=EXCLUDED.source_page,public=true,updated_at=now()`,
			a.slug, a.title, a.scope, a.period, periodStart, asOf, a.event, a.mous, a.investment,
			a.jobs, a.jobsBasis, a.headline, a.order, a.note, a.sourceID, a.url, a.page); err != nil {
			return fmt.Errorf("official aggregate %s: %w", a.slug, err)
		}
	}
	// Only one headline: the newest dated running total.
	if _, err = s.pool.Exec(ctx, `UPDATE investment_official_aggregates SET headline=false, updated_at=now()
		WHERE headline AND slug<>$1`, diprCumulativeAggRef); err != nil {
		return err
	}
	_ = guidanceID

	// The 20 MoUs the release names with amounts (PDF pp.4-6). Company names
	// are rendered from the Tamil release (English is used where it prints it).
	type project struct {
		ref, company, sector string
		investment           float64
		jobs                 int
		districts            []int
		place, page          string
	}
	for _, p := range []project{
		{"cse-development-india", "CSE Development India", "Renewable energy", 8140, 2000, []int{596, 570, 583, 595, 576, 588}, "Viluppuram, Cuddalore, Ramanathapuram, Vellore, Karur and Theni", "4"},
		{"jm-baxi-ports-logistics", "J M Baxi Ports & Logistics", "Logistics", 5200, 7500, nil, "several districts (not named)", "4"},
		{"tvs-motor", "TVS Motor Company", "Automotive components", 2000, 1000, []int{577}, "Krishnagiri", "5"},
		{"sanmar", "Sanmar Group", "Shipbuilding", 1950, 950, []int{594}, "Thoothukudi", "5"},
		{"titan", "Titan Company", "Electronics", 1500, 3000, []int{577}, "Krishnagiri", "5"},
		{"emami-agrotech", "Emami Agrotech", "Renewable energy", 1380, 1711, []int{597}, "Virudhunagar", "5"},
		{"apollo-tyres", "Apollo Tyres", "Automotive components", 1100, 900, []int{731}, "Ranipet", "5"},
		{"ampa-group", "Ampa Group", "Hospitality and tourism", 1072, 1265, nil, "several districts (not named)", "5"},
		{"refex-renewables", "Refex Renewables and Infrastructure", "Renewable energy", 1010, 1200, []int{569, 578, 584}, "Coimbatore, Madurai and Salem", "5"},
		{"big-bang-boom", "Big Bang Boom Solutions", "Aerospace and defence", 1000, 200, []int{568, 585}, "Chennai / Karaikudi", "5"},
		{"dhoot-automotive", "Dhoot Automotive Systems", "Engineering", 1000, 2000, []int{577}, "Krishnagiri", "5"},
		{"tanfac", "TANFAC Industries", "Chemicals", 1000, 510, []int{570}, "Cuddalore", "5"},
		{"subam-papers", "Subam Papers", "General manufacturing", 983, 2000, []int{589, 577}, "Tiruvallur / Krishnagiri", "5"},
		{"yeemak-jeanuvs", "Yeemak & Jeanuvs", "Electronics", 900, 550, []int{574}, "Kancheepuram", "5"},
		{"omspace", "Omspace Rocket and Exploration", "Aerospace and defence", 550, 500, []int{594}, "Thoothukudi", "5-6"},
		{"polynex", "Polynex", "Aerospace and defence", 500, 325, []int{585}, "Sivaganga", "6"},
		{"xagrotor-tek", "Xagrotor Tek", "Aerospace and defence", 500, 1000, []int{585}, "Karaikudi", "6"},
		{"mahindra", "Mahindra & Mahindra", "Automotive components", 500, 850, []int{574}, "Kancheepuram", "6"},
		{"krr-engineering", "KRR Engineering", "Engineering", 500, 750, []int{589}, "Tiruvallur", "6"},
		{"ascent-circuits", "Ascent Circuits", "Electronics", 500, 700, []int{577}, "Krishnagiri", "6"},
	} {
		if err := s.seedOfficialMOU(ctx, "dipr-press-releases", "dipr-1118-"+p.ref, MOUPayload{
			Title: p.sector + " project — " + p.place, Sector: p.sector, EventSlug: vettriNovEventSlug, SignedOn: "2026-11-25",
			AgreementStatus: "signed", ProjectStage: "status_not_published",
			CommittedInvestmentCrore: floatPtr(p.investment), CommittedJobs: intPtr(p.jobs),
			CompanyNames: []string{p.company}, DistrictLGDCodes: p.districts, SourceURL: diprRelease1118URL,
			EvidenceNote: "DIPR Press Release No. 1118 (25 Nov 2026), PDF p." + p.page + ", lists this MoU signed at the Vettri Investment and Conversion Conclave (place as printed: " + p.place + "). No later project stage is published.",
			StatusAsOf:   "2026-11-25",
		}); err != nil {
			return fmt.Errorf("DIPR 1118 %s: %w", p.ref, err)
		}
	}

	// Two August (DIPR 529) projects had their foundation stones laid on
	// 25 Nov (DIPR 1118, PDF p.9). Moved forward once; a later reviewer stage
	// is never overwritten.
	for _, m := range []struct{ ref, note string }{
		{"dipr-529-ultraviolette", "Foundation stone laid on 25 Nov 2026 (DIPR Press Release No. 1118, PDF p.9: Rs.779 crore, 4,000 jobs, Krishnagiri)."},
		{"dipr-529-bitzer", "Foundation stone laid on 25 Nov 2026 (DIPR Press Release No. 1118, PDF p.9: Rs.300 crore, 100 jobs, Kancheepuram)."},
	} {
		if _, err = s.pool.Exec(ctx, `UPDATE investment_mous SET project_stage='construction', status_as_of=DATE '2026-11-25',
			evidence_note=evidence_note || ' ' || $2::text, updated_at=now()
			WHERE external_ref=$1 AND project_stage='status_not_published'`, m.ref, m.note); err != nil {
			return err
		}
	}
	return nil
}
