package store

// This file contains the corrections and semantic annotations from the
// 2026-08-07 workbook audit (nammatn_rbe_2026_27_live_gap_audit.xlsx). The
// generated 40-row speech seed remains untouched; audit corrections are
// applied as a small, reviewable overlay during seeding.

type budgetAnnouncementAuditMetadata struct {
	AmountType           string
	AmountPurpose        string
	FundingSource        string
	FundingStatus        string
	ProgrammePeriod      string
	CurrentYearProvision *float64
	NonAdditive          bool
	ReconciliationStatus string
	ReconciliationNote   string
	ParentRegistryID     string
	ComponentType        string
	AuditCandidateID     string
	CurationPriority     string
}

var budgetAnnouncementAuditSupplementSeeds = []budgetAnnouncementSeed{
	{
		ID: "A-007-B", DepartmentGroup: "Higher Education / 20", DepartmentSlug: "higher-education", DemandNo: 20,
		Title:     "Tamil Nadu Student Housing & Infrastructure Corporation initial equity",
		RBEAmount: 10, HasRBE: true, TargetScope: "Create TNSHIC SPV", Geography: "Statewide",
		Type: "Initial equity component", InitialStatus: "Budgeted",
		TrackingFields:  "SPV incorporation, equity release, governance, hostels financed",
		SpeechReference: "Para 22, p. 14", URL: rbeSpeechURL,
	},
	{
		ID: "A-044-B", DepartmentGroup: "Energy / 14", DepartmentSlug: "energy", DemandNo: 14,
		Title:       "Smart meters for statewide industrial and commercial consumers",
		TargetScope: "50 lakh industrial and commercial consumers across Tamil Nadu", Geography: "Tamil Nadu",
		Type: "Energy infrastructure component", InitialStatus: "Announced",
		TrackingFields:  "Consumer, meter, installation, uptime, billing accuracy, complaint",
		SpeechReference: "Para 98, pp. 48–49", URL: rbeSpeechURL,
	},
	{
		ID: "A-055-B", DepartmentGroup: "Tourism – Art and Culture / 29", DepartmentSlug: "tourism-culture", DemandNo: 29,
		Title: "District Food and Arts Festivals", RBEAmount: 20, HasRBE: true,
		TargetScope: "District cultural festivals", Geography: "Tamil Nadu",
		Type: "Tourism and culture component", InitialStatus: "Announced",
		TrackingFields:  "Districts, festivals held, participation, expenditure, local artists",
		SpeechReference: "Para 167, p. 80", URL: rbeSpeechURL,
	},
	{
		ID: "A-056-B", DepartmentGroup: "Tourism – Art and Culture / 29", DepartmentSlug: "tourism-culture", DemandNo: 29,
		Title: "Senior-citizen pilgrimage programme", RBEAmount: 20, HasRBE: true,
		TargetScope: "Eligible senior citizens", Geography: "Tamil Nadu",
		Type: "Pilgrimage programme component", InitialStatus: "Announced",
		TrackingFields:  "Beneficiaries, destinations, trips, expenditure, feedback",
		SpeechReference: "Para 168, p. 80", URL: rbeSpeechURL,
	},
	{
		ID: "A-038-B", DepartmentGroup: "HR&CE / 47", DepartmentSlug: "hr-ce", DemandNo: 47,
		Title:       "Five-year temple renovation, tank and temple-car programme",
		TargetScope: "3,000 consecrations; 250 temple tanks; 75 wooden temple cars", Geography: "Tamil Nadu",
		Type: "Heritage works component", InitialStatus: "Announced",
		TrackingFields:  "Temples, tanks, temple cars, sanction, milestone, completion",
		SpeechReference: "Para 176, p. 83", URL: rbeSpeechURL,
	},
}

var budgetAnnouncementAuditOverrides = map[string]budgetAnnouncementAuditMetadata{
	"A-007": {
		AmountType: "phased_state_grant", AmountPurpose: "20% State capital construction grant for TN-SUDAR hostels",
		FundingSource: "state_rbe", FundingStatus: "phased_programme", ProgrammePeriod: "2026-27 to 2027-28",
		ReconciliationStatus: "timing_unresolved", ReconciliationNote: "The speech describes ₹640 crore as a 20% capital construction grant phased over two fiscal years; a standalone 2026-27 provision is not separately stated.",
	},
	"A-007-B": {
		AmountType: "initial_equity", AmountPurpose: "Initial equity for the Tamil Nadu Student Housing & Infrastructure Corporation",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(10),
		ParentRegistryID: "A-007", ComponentType: "child_component",
	},
	"A-021": {
		AmountType: "current_year_rbe", AmountPurpose: "Bus-depot electrical and mechanical fixtures for 1,000 buses",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(500),
	},
	"A-023": {
		AmountType: "current_year_rbe", AmountPurpose: "Vetri Veedu Thittam unit assistance for 70,000 rural houses",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(3500),
	},
	"A-024": {
		AmountType: "derived_parent_total", AmountPurpose: "TN-VETRI rural infrastructure parent allocation; peri-urban and hill-village components are not additive child rows",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(6000), NonAdditive: true, ComponentType: "parent_total",
		ReconciliationStatus: "non_additive", ReconciliationNote: "₹6,000 crore is the parent rural-infrastructure allocation; the speech separately mentions ₹1,000 crore for peri-urban panchayats and ₹100 crore for hill-village panchayats, which must not be added to the parent total.",
	},
	"A-025": {
		AmountType: "programme_total_with_state_component", AmountPurpose: "₹12,642 crore rural-employment allocation including ₹5,057 crore State contribution",
		FundingSource: "state_and_union", FundingStatus: "mixed_funding", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(12642), NonAdditive: true, ComponentType: "parent_total",
		ReconciliationStatus: "non_additive", ReconciliationNote: "The ₹5,057 crore State contribution is a component of the ₹12,642 crore programme total and must not be summed as a second programme allocation.",
	},
	"A-022": {
		AmountType: "derived_parent_total", AmountPurpose: "₹7,675 crore subsidy + ₹2,650 crore gap funding + ₹1,005 crore share capital",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(11330),
		NonAdditive: true, ComponentType: "parent_total",
		ReconciliationStatus: "non_additive", ReconciliationNote: "This is a combined State Transport Undertaking parent total; its components must not be summed again as separate demand or announcement totals.",
	},
	"A-029": {
		AmountType: "csr_target", AmountPurpose: "Revolving disaster-response fund to be raised through CSR",
		FundingSource: "csr", FundingStatus: "target_not_state_rbe", ProgrammePeriod: transparencyFY,
		ReconciliationStatus: "funding_source_distinct", ReconciliationNote: "The speech describes ₹50 crore as a CSR-funded revolving fund, not State RBE expenditure; it is excluded from current-year State provision totals.",
	},
	"A-033": {
		AmountType: "current_year_rbe", AmountPurpose: "End-to-end mineral management system implementation",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(3),
	},
	"A-035": {
		AmountType: "initial_allocation", AmountPurpose: "Preliminary allocation for the Integrated Court Complex at Broadway",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(10),
		ReconciliationStatus: "work_line_pending", ReconciliationNote: "The ₹10 crore speech allocation is retained; the exact Publication 58 work-book line and account head remain pending.",
	},
	"A-038": {
		AmountType: "current_year_rbe", AmountPurpose: "₹418 crore for restoration of 213 ancient temples; additional five-year temple commitments are tracked as a child component",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(418),
	},
	"A-038-B": {
		AmountType: "not_stated", AmountPurpose: "Five-year temple renovation, tank and temple-car commitments",
		FundingSource: "state_rbe", FundingStatus: "not_stated", ProgrammePeriod: "five-year programme", ParentRegistryID: "A-038", ComponentType: "child_component",
		ReconciliationStatus: "scope_split", ReconciliationNote: "The speech adds 3,000 consecrations, 250 temple tanks and 75 wooden temple cars without a standalone amount; do not infer one from the ₹418 crore temple-restoration allocation.",
	},
	"A-044": {
		AmountType: "not_stated", AmountPurpose: "Smart-meter rollout for consumers in Chennai city",
		FundingSource: "state_rbe", FundingStatus: "not_stated", ProgrammePeriod: transparencyFY,
		ComponentType:        "primary_scope",
		ReconciliationStatus: "scope_split", ReconciliationNote: "The speech paragraph also covers 50 lakh industrial and commercial consumers statewide; that component is represented separately as A-044-B.",
	},
	"A-044-B": {
		AmountType: "not_stated", AmountPurpose: "Smart-meter rollout for 50 lakh industrial and commercial consumers statewide",
		FundingSource: "state_rbe", FundingStatus: "not_stated", ProgrammePeriod: transparencyFY,
		ParentRegistryID: "A-044", ComponentType: "scope_component",
		ReconciliationStatus: "scope_split", ReconciliationNote: "This is the statewide industrial/commercial component of speech paragraph 98; no standalone amount is stated.",
	},
	"A-055-B": {
		AmountType: "current_year_rbe", AmountPurpose: "District Food and Arts Festivals", FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(20), ParentRegistryID: "A-055", ComponentType: "child_component",
	},
	"A-056-B": {
		AmountType: "current_year_rbe", AmountPurpose: "Senior-citizen pilgrimage programme", FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(20), ParentRegistryID: "A-056", ComponentType: "child_component",
	},
	"A-048": {
		AmountType: "vgf_envelope", AmountPurpose: "Viability-gap funding through the Tamil Nadu Shelter Fund for a seven-year PPP",
		FundingSource: "state_shelter_fund_vgf", FundingStatus: "programme_envelope", ProgrammePeriod: "seven-year programme",
		ReconciliationStatus: "not_current_year_rbe", ReconciliationNote: "The ₹3,500 crore figure is a VGF envelope supporting a seven-year PPP; a verified 2026-27 provision is not separately stated.",
	},
	"A-050": {
		AmountType: "speech_stated_programme_envelope", AmountPurpose: "TN-SHORE mangrove afforestation and restoration across 2,500 hectares",
		FundingSource: "state_rbe_and_tncrm_reconciliation", FundingStatus: "reconciliation_required", ProgrammePeriod: "2026-27 and programme period not stated", CurrentYearProvision: ptr(72),
		ReconciliationStatus: "source_amount_conflict", ReconciliationNote: "The speech says “Rs.322” without a unit, while Demand 15 p. 26 states ₹72 crore for TN-SHORE/TNCRM major works in 2026-27. Treat ₹322 crore as the speech-stated programme envelope/uncertain amount and ₹72 crore as the verified current-year demand provision; never add both.",
	},
	"A-051": {
		AmountType: "current_year_rbe", AmountPurpose: "Human–wildlife conflict mitigation in 100 villages across 11 districts",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(20),
	},
	"A-057": {
		AmountType: "proposed_union_grant", AmountPurpose: "Proposed iconic-destination grant for Mahabalipuram visitor amenities and connectivity",
		FundingSource: "union_government", FundingStatus: "proposal_submitted", ProgrammePeriod: "programme period not stated",
		ReconciliationStatus: "not_state_rbe", ReconciliationNote: "The ₹200 crore figure is a proposed Union Government grant, not a confirmed State RBE amount or established total project cost.",
	},
	"A-012": {
		AmountType: "cross_cutting_allocation", AmountPurpose: "Special Components Plan for Adi Dravidars across departments",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(25225), NonAdditive: true, ComponentType: "cross_cutting_total",
		ReconciliationStatus: "non_additive", ReconciliationNote: "Cross-department allocation; do not sum it with the department-level allocations that implement the plan.",
	},
	"A-013": {
		AmountType: "cross_cutting_allocation", AmountPurpose: "Tribal Sub-Plan across departments",
		FundingSource: "state_rbe", FundingStatus: "confirmed", ProgrammePeriod: transparencyFY, CurrentYearProvision: ptr(2079), NonAdditive: true, ComponentType: "cross_cutting_total",
		ReconciliationStatus: "non_additive", ReconciliationNote: "Cross-department allocation; do not sum it with the department-level allocations that implement the plan.",
	},
}

func auditedBudgetAnnouncementSeed(a budgetAnnouncementSeed) budgetAnnouncementSeed {
	switch a.ID {
	case "A-033":
		a.Title = "End-to-end mineral management system"
		a.RBEAmount, a.HasRBE = 3, true
	case "A-050":
		a.Title = "TN-SHORE mangrove afforestation and restoration"
	case "A-051":
		a.Title = "Human–Wildlife Conflict Mitigation Scheme"
	}
	return a
}

func budgetAnnouncementAuditFor(a budgetAnnouncementSeed) budgetAnnouncementAuditMetadata {
	if m, ok := budgetAnnouncementP0AuditFor(a); ok {
		return m
	}
	m := budgetAnnouncementAuditMetadata{
		AmountType: "not_stated", FundingSource: "not_stated", FundingStatus: "not_stated",
		ProgrammePeriod: transparencyFY, ReconciliationStatus: "aligned", ComponentType: "primary",
	}
	if a.HasRBE {
		m.AmountType, m.FundingSource, m.FundingStatus = "current_year_rbe", "state_rbe", "confirmed"
		m.CurrentYearProvision = ptr(a.RBEAmount)
	}
	if a.HasTotalProjectCost {
		m.AmountType = "programme_total"
		m.CurrentYearProvision = nil
	}
	if override, ok := budgetAnnouncementAuditOverrides[a.ID]; ok {
		if override.AmountType != "" {
			m.AmountType = override.AmountType
		}
		if override.AmountPurpose != "" {
			m.AmountPurpose = override.AmountPurpose
		}
		if override.FundingSource != "" {
			m.FundingSource = override.FundingSource
		}
		if override.FundingStatus != "" {
			m.FundingStatus = override.FundingStatus
		}
		if override.ProgrammePeriod != "" {
			m.ProgrammePeriod = override.ProgrammePeriod
		}
		if override.CurrentYearProvision != nil || override.AmountType == "phased_state_grant" || override.AmountType == "csr_target" || override.AmountType == "vgf_envelope" || override.AmountType == "proposed_union_grant" {
			m.CurrentYearProvision = override.CurrentYearProvision
		}
		m.NonAdditive = override.NonAdditive
		if override.ReconciliationStatus != "" {
			m.ReconciliationStatus = override.ReconciliationStatus
		}
		if override.ReconciliationNote != "" {
			m.ReconciliationNote = override.ReconciliationNote
		}
		if override.ParentRegistryID != "" {
			m.ParentRegistryID = override.ParentRegistryID
		}
		if override.ComponentType != "" {
			m.ComponentType = override.ComponentType
		}
	}
	m.AuditCandidateID, m.CurationPriority = budgetAnnouncementAuditCandidateFor(a.ID)
	return m
}

func budgetDemandCompletenessStatus(d budgetDemandSeed) string {
	if !d.HasAllocation {
		return "demand_book_pending"
	}
	if d.AllocationScope == "combined" {
		return "combined_parent_context"
	}
	return "speech_mapped"
}

const (
	budgetAuditCandidateTotal              = 112
	budgetAuditP0CandidateTotal            = 67
	budgetAuditP1CandidateTotal            = 45
	budgetAuditCriticalDefectTotal         = 4
	budgetAuditResolvedCriticalDefectCount = 4
)
