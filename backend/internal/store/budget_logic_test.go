package store

import (
	"testing"
	"time"
)

func TestStateBudgetDerived(t *testing.T) {
	b := StateBudget{
		OwnTaxRevenue: 100, OwnNonTaxRevenue: 20, CentralTaxShare: 50, GrantsInAid: 30,
		RevenueExpenditure: 200, CapitalExpenditure: 40, LoansDisbursed: 10,
	}
	if got := b.revenueReceipts(); got != 200 {
		t.Errorf("revenueReceipts = %v, want 200", got)
	}
	if got := b.totalOutlay(); got != 250 {
		t.Errorf("totalOutlay = %v, want 250", got)
	}
}

func TestRBE2026PublishedFinancingConceptsRemainSeparate(t *testing.T) {
	receipts := rbe2026OwnTaxRevenue + rbe2026OwnNonTaxRevenue + rbe2026CentralTaxShare + rbe2026CitizenGrants
	if receipts != 350027 {
		t.Fatalf("Citizen Budget revenue components = %.0f, want 350027", receipts)
	}
	if rbe2026GrossBorrowings-rbe2026PrincipalRepayment != 121474 {
		t.Errorf("gross borrowing minus principal repayment = %.0f, want 121474", rbe2026GrossBorrowings-rbe2026PrincipalRepayment)
	}
	if rbe2026FiscalDeficit == rbe2026NetPublicDebtIncrease {
		t.Error("fiscal deficit and net public-debt increase must remain distinct published measures")
	}
	if whitePaperPowerPSUDebt+whitePaperTransportPSUDebt+whitePaperCivilSuppliesPSUDebt != whitePaperMajorPSUDebt {
		t.Errorf("White Paper PSU components do not reconcile to total %.0f", whitePaperMajorPSUDebt)
	}
}

func TestOfficialSectorAllocations2026(t *testing.T) {
	rows := officialSectorAllocations("2026-27")
	if len(rows) != 13 {
		t.Fatalf("sector allocations = %d rows, want 13", len(rows))
	}
	want := map[string]float64{
		"Education":           52920,
		"Rural Development":   39609,
		"Urban Development":   38715,
		"Health":              23357,
		"Food & Co-operation": 22859,
		"Highways":            21524,
		"Energy":              15828,
		"Police":              14552,
		"Transport":           13561,
		"Social Welfare":      9819,
		"Water Resources":     9264,
		"Industries and MSME": 6556,
		"Social Justice":      3938,
	}
	for _, row := range rows {
		if got, ok := want[row.Sector]; !ok || got != row.Allocation {
			t.Errorf("unexpected sector row: %+v", row)
		}
		if row.SourceURL != revisedBudget2026Source {
			t.Errorf("%s source = %q, want official revised-budget PDF", row.Sector, row.SourceURL)
		}
	}
	if got := officialSectorAllocations("2025-26"); len(got) != 0 {
		t.Errorf("2025-26 official revised-sector rows = %d, want 0", len(got))
	}
}

func TestSlaForCategory(t *testing.T) {
	cases := map[string]int{
		"streetlights":  7,
		"water-supply":  15,
		"unknown-xyzzy": 30, // default
	}
	for slug, want := range cases {
		if got := slaForCategory(slug); got != want {
			t.Errorf("slaForCategory(%q) = %d, want %d", slug, got, want)
		}
	}
}

func TestDeriveSLA(t *testing.T) {
	now := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	due := func(days int) *time.Time { d := now.AddDate(0, 0, days); return &d }

	tests := []struct {
		name   string
		status string
		due    *time.Time
		want   string
	}{
		{"resolved", "resolved", nil, "resolved"},
		{"rejected", "rejected", due(-1), "rejected"},
		{"open when unacknowledged", "acknowledged", nil, "open"},
		{"on time", "in_progress", due(10), "on_time"},
		{"due soon", "in_progress", due(2), "due_soon"},
		{"breached", "acknowledged", due(-3), "breached"},
	}
	for _, tc := range tests {
		got, daysLeft := deriveSLA(tc.status, tc.due, now)
		if got != tc.want {
			t.Errorf("%s: deriveSLA = %q, want %q", tc.name, got, tc.want)
		}
		if tc.want == "breached" && (daysLeft == nil || *daysLeft >= 0) {
			t.Errorf("%s: breached should report negative daysLeft, got %v", tc.name, daysLeft)
		}
	}
}

func TestValidServiceStatus(t *testing.T) {
	for _, s := range []string{"received", "acknowledged", "in_progress", "resolved", "rejected"} {
		if !validServiceStatus[s] {
			t.Errorf("%q should be a valid service status", s)
		}
	}
	if validServiceStatus["bogus"] {
		t.Error("bogus must not be a valid service status")
	}
}

func TestAnnouncementGeographyClassification(t *testing.T) {
	tests := []struct {
		id        string
		geography string
		slugs     []string
		scope     string
	}{
		{"A-035", "Chennai", []string{"chennai"}, "district"},
		{"A-043", "Thanjavur, Tiruvannamalai, Salem, Cuddalore and Virudhunagar", []string{"thanjavur", "tiruvannamalai", "salem", "cuddalore", "virudhunagar"}, "multi_district"},
		{"A-001", "Statewide", nil, "statewide"},
		{"A-015", "Statewide / five zones", nil, "statewide"},
		{"A-023", "Rural Tamil Nadu", nil, "multi_district"},
	}
	for _, tc := range tests {
		mapping := districtMappingForAnnouncement(tc.id, tc.geography)
		if len(mapping.DistrictSlugs) != len(tc.slugs) {
			t.Errorf("districtMappingForAnnouncement(%q) = %v, want %v", tc.geography, mapping.DistrictSlugs, tc.slugs)
		}
		for i := range tc.slugs {
			if mapping.DistrictSlugs[i] != tc.slugs[i] {
				t.Errorf("districtMappingForAnnouncement(%q)[%d] = %q, want %q", tc.geography, i, mapping.DistrictSlugs[i], tc.slugs[i])
			}
		}
		if got := announcementGeographyScope(tc.geography, mapping.DistrictSlugs); got != tc.scope {
			t.Errorf("announcementGeographyScope(%q) = %q, want %q", tc.geography, got, tc.scope)
		}
	}
}

func TestSpeechDistrictMappingsPreserveExactAndPooledAmounts(t *testing.T) {
	tests := []struct {
		id             string
		wantDistricts  int
		wantFirst      string
		wantAllocation *float64
	}{
		{id: "A-035", wantDistricts: 1, wantFirst: "chennai"},
		{id: "A-041", wantDistricts: 38, wantFirst: "ariyalur"},
		{id: "A-050", wantDistricts: 8, wantFirst: "cuddalore"},
		{id: "A-054", wantDistricts: 1, wantFirst: "tiruppur"},
		{id: "A-057", wantDistricts: 1, wantFirst: "chengalpattu"},
	}
	for _, tc := range tests {
		mapping, ok := budgetAnnouncementDistrictMappings[tc.id]
		if !ok {
			t.Fatalf("missing district mapping for %s", tc.id)
		}
		if len(mapping.DistrictSlugs) != tc.wantDistricts {
			t.Errorf("%s maps %d districts, want %d", tc.id, len(mapping.DistrictSlugs), tc.wantDistricts)
		}
		if len(mapping.DistrictSlugs) == 0 || mapping.DistrictSlugs[0] != tc.wantFirst {
			t.Errorf("%s first district = %v, want %q", tc.id, mapping.DistrictSlugs, tc.wantFirst)
		}
		if tc.wantAllocation == nil {
			if mapping.DistrictAllocation != nil {
				t.Errorf("%s should retain a pooled/unstated district allocation, got %v", tc.id, *mapping.DistrictAllocation)
			}
			continue
		}
		if mapping.DistrictAllocation == nil || *mapping.DistrictAllocation != *tc.wantAllocation {
			t.Errorf("%s district allocation = %v, want %v", tc.id, mapping.DistrictAllocation, *tc.wantAllocation)
		}
	}
}

func TestAmbiguousRegionalReferencesAreNotCollapsedIntoChennaiDistrict(t *testing.T) {
	for _, id := range []string{"A-021", "A-047", "A-048"} {
		mapping := districtMappingForAnnouncement(id, "Chennai Metropolitan Area")
		if len(mapping.DistrictSlugs) != 0 {
			t.Errorf("%s has unsupported Chennai-only mapping: %v", id, mapping.DistrictSlugs)
		}
	}
}

func TestDistrictMappingsNeverPublishProjectValuesAsDistrictAllocations(t *testing.T) {
	for id, mapping := range budgetAnnouncementDistrictMappings {
		if mapping.DistrictAllocation != nil {
			t.Errorf("%s publishes project/programme value as district allocation: %.2f", id, *mapping.DistrictAllocation)
		}
		if mapping.Basis == "" {
			t.Errorf("%s is missing an explicit mapping basis", id)
		}
	}
}

func TestP0GapCandidatesAreSourceBackedAndTraceable(t *testing.T) {
	if got, want := len(budgetP0AnnouncementSeeds), 63; got != want {
		t.Fatalf("P0 announcement additions = %d, want %d", got, want)
	}
	registryIDs := map[string]bool{}
	candidateIDs := map[string]bool{}
	for _, seed := range budgetP0AnnouncementSeeds {
		if registryIDs[seed.ID] {
			t.Fatalf("duplicate registry ID %s", seed.ID)
		}
		if candidateIDs[seed.AuditCandidateID] {
			t.Fatalf("duplicate audit candidate ID %s", seed.AuditCandidateID)
		}
		registryIDs[seed.ID], candidateIDs[seed.AuditCandidateID] = true, true
		if seed.SpeechReference == "" || seed.Title == "" || seed.DepartmentSlug == "" || seed.DemandNo == 0 {
			t.Errorf("incomplete P0 seed: %+v", seed)
		}
	}

	resolved := map[string]bool{}
	for _, seed := range allBudgetAnnouncementSeeds() {
		candidateID, priority := budgetAnnouncementAuditCandidateFor(seed.ID)
		if candidateID == "" {
			continue
		}
		if priority != "P0" {
			t.Errorf("resolved audit candidate %s has priority %q", candidateID, priority)
		}
		resolved[candidateID] = true
	}
	if got, want := len(resolved), budgetAuditP0CandidateTotal; got != want {
		t.Fatalf("resolved P0 candidates = %d, want %d", got, want)
	}
}

func TestP0AmountSemanticsKeepUnlikeFiguresSeparate(t *testing.T) {
	byID := make(map[string]budgetAnnouncementSeed)
	for _, seed := range allBudgetAnnouncementSeeds() {
		byID[seed.ID] = seed
	}
	cases := []struct {
		id, amountType, fundingStatus, parent string
		currentYear                           *float64
		nonAdditive                           bool
	}{
		{id: "A-064", amountType: "estimated_cost", fundingStatus: "published_estimate"},
		{id: "A-089", amountType: "five_year_estimated_cost", fundingStatus: "programme_estimate"},
		{id: "A-092", amountType: "current_year_rbe_with_programme_total", fundingStatus: "confirmed", currentYear: ptr(60)},
		{id: "A-096", amountType: "project_value_funding_sought", fundingStatus: "funding_sought"},
		{id: "A-100", amountType: "current_year_rbe", fundingStatus: "confirmed", parent: "A-101", currentYear: ptr(1545), nonAdditive: true},
		{id: "A-113", amountType: "subsidy_cap_and_credit_target", fundingStatus: "target_not_state_rbe"},
	}
	for _, tc := range cases {
		meta := budgetAnnouncementAuditFor(byID[tc.id])
		if meta.AmountType != tc.amountType || meta.FundingStatus != tc.fundingStatus || meta.ParentRegistryID != tc.parent || meta.NonAdditive != tc.nonAdditive {
			t.Errorf("%s metadata = %+v", tc.id, meta)
		}
		if (meta.CurrentYearProvision == nil) != (tc.currentYear == nil) || meta.CurrentYearProvision != nil && *meta.CurrentYearProvision != *tc.currentYear {
			t.Errorf("%s current-year provision = %v, want %v", tc.id, meta.CurrentYearProvision, tc.currentYear)
		}
	}
}

func TestWorkbookAuditCorrectsCriticalAnnouncements(t *testing.T) {
	byID := make(map[string]budgetAnnouncementSeed)
	for _, seed := range allBudgetAnnouncementSeeds() {
		byID[seed.ID] = auditedBudgetAnnouncementSeed(seed)
	}
	for id, want := range map[string]struct {
		title string
		rbe   float64
	}{
		"A-033": {title: "End-to-end mineral management system", rbe: 3},
		"A-050": {title: "TN-SHORE mangrove afforestation and restoration", rbe: 322},
		"A-051": {title: "Human–Wildlife Conflict Mitigation Scheme", rbe: 20},
	} {
		got, ok := byID[id]
		if !ok {
			t.Fatalf("missing audited seed %s", id)
		}
		if got.Title != want.title || got.RBEAmount != want.rbe || !got.HasRBE {
			t.Errorf("%s = title %q, amount %v, hasRBE %v; want %q, %v, true", id, got.Title, got.RBEAmount, got.HasRBE, want.title, want.rbe)
		}
	}
}

func TestBudgetAnnouncementDepartmentAliasesUseCanonicalSlugs(t *testing.T) {
	byID := make(map[string]budgetAnnouncementSeed)
	for _, seed := range allBudgetAnnouncementSeeds() {
		byID[seed.ID] = seed
	}

	for id, want := range map[string]string{
		"A-047": "housing-urban",
		"A-048": "housing-urban",
		"A-049": "municipal-admin",
		"A-054": "handlooms",
	} {
		if got := byID[id].DepartmentSlug; got != want {
			t.Fatalf("%s department slug = %q; want %q", id, got, want)
		}
	}
}

func TestWorkbookAuditAmountSemantics(t *testing.T) {
	byID := make(map[string]budgetAnnouncementSeed)
	for _, seed := range allBudgetAnnouncementSeeds() {
		byID[seed.ID] = auditedBudgetAnnouncementSeed(seed)
	}
	cases := []struct {
		id, amountType, fundingStatus, reconciliation string
		currentYear                                   *float64
		nonAdditive                                   bool
		parent                                        string
	}{
		{id: "A-050", amountType: "speech_stated_programme_envelope", fundingStatus: "reconciliation_required", reconciliation: "source_amount_conflict", currentYear: ptr(72)},
		{id: "A-029", amountType: "csr_target", fundingStatus: "target_not_state_rbe", reconciliation: "funding_source_distinct"},
		{id: "A-057", amountType: "proposed_union_grant", fundingStatus: "proposal_submitted", reconciliation: "not_state_rbe"},
		{id: "A-022", amountType: "derived_parent_total", fundingStatus: "confirmed", reconciliation: "non_additive", currentYear: ptr(11330), nonAdditive: true},
		{id: "A-007-B", amountType: "initial_equity", fundingStatus: "confirmed", reconciliation: "aligned", currentYear: ptr(10), parent: "A-007"},
		{id: "A-055-B", amountType: "current_year_rbe", fundingStatus: "confirmed", reconciliation: "aligned", currentYear: ptr(20), parent: "A-055"},
		{id: "A-056-B", amountType: "current_year_rbe", fundingStatus: "confirmed", reconciliation: "aligned", currentYear: ptr(20), parent: "A-056"},
		{id: "A-038-B", amountType: "not_stated", fundingStatus: "not_stated", reconciliation: "scope_split", parent: "A-038"},
	}
	for _, tc := range cases {
		meta := budgetAnnouncementAuditFor(byID[tc.id])
		if meta.AmountType != tc.amountType || meta.FundingStatus != tc.fundingStatus || meta.ReconciliationStatus != tc.reconciliation || meta.NonAdditive != tc.nonAdditive || meta.ParentRegistryID != tc.parent {
			t.Errorf("%s metadata = %+v", tc.id, meta)
		}
		if (meta.CurrentYearProvision == nil) != (tc.currentYear == nil) || meta.CurrentYearProvision != nil && *meta.CurrentYearProvision != *tc.currentYear {
			t.Errorf("%s current-year provision = %v, want %v", tc.id, meta.CurrentYearProvision, tc.currentYear)
		}
	}
}

func TestBudgetDemandCompletenessStatus(t *testing.T) {
	if got := budgetDemandCompletenessStatus(budgetDemandSeed{}); got != "demand_book_pending" {
		t.Errorf("unallocated demand completeness = %q", got)
	}
	if got := budgetDemandCompletenessStatus(budgetDemandSeed{HasAllocation: true, AllocationScope: "combined"}); got != "combined_parent_context" {
		t.Errorf("combined demand completeness = %q", got)
	}
	if got := budgetDemandCompletenessStatus(budgetDemandSeed{HasAllocation: true, AllocationScope: "standalone"}); got != "speech_mapped" {
		t.Errorf("standalone demand completeness = %q", got)
	}
}

func TestDistrictAmountType(t *testing.T) {
	if got := districtAmountType(nil, nil); got != "not_published" {
		t.Errorf("shared district amount type = %q", got)
	}
	if got := districtAmountType([]string{"chennai"}, ptr(10)); got != "exact_named_item" {
		t.Errorf("exact district amount type = %q", got)
	}
	if got := districtAmountType([]string{"chennai", "salem"}, nil); got != "named_pooled_programme" {
		t.Errorf("pooled district amount type = %q", got)
	}
}
