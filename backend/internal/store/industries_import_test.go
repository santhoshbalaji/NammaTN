package store

import (
	"context"
	"math"
	"strings"
	"testing"

	"nammatn/backend/internal/industrydata"
)

func TestEmbeddedIndustrySnapshotsParseWithExpectedCoverage(t *testing.T) {
	total, err := ParseUDYAMCSV(industrydata.UDYAMTotalCSV, "source snapshot")
	if err != nil {
		t.Fatalf("parse UDYAM total: %v", err)
	}
	if got, want := len(total), 38*4; got != want {
		t.Fatalf("UDYAM metric rows = %d, want %d", got, want)
	}
	sums := map[string]float64{}
	districts := map[int]bool{}
	for _, row := range total {
		sums[row.MetricKey] += row.Value
		districts[row.LGDCode] = true
		if row.PeriodLabel != "source snapshot" || row.Unit != "registrations" {
			t.Fatalf("metric metadata not retained: %+v", row)
		}
	}
	if len(districts) != 38 {
		t.Fatalf("UDYAM district coverage = %d, want 38", len(districts))
	}
	wantSums := map[string]float64{
		"udyam_micro":  4113533,
		"udyam_small":  39407,
		"udyam_medium": 2836,
		"udyam_total":  4155776,
	}
	for key, want := range wantSums {
		if got := sums[key]; got != want {
			t.Errorf("%s sum = %.0f, want %.0f", key, got, want)
		}
	}

	manufacturing, err := ParseUDYAMActivityCSV(industrydata.UDYAMManufacturingCSV, "source snapshot", "udyam_manufacturing")
	if err != nil {
		t.Fatalf("parse manufacturing activity: %v", err)
	}
	services, err := ParseUDYAMActivityCSV(industrydata.UDYAMServicesCSV, "source snapshot", "udyam_services")
	if err != nil {
		t.Fatalf("parse services activity: %v", err)
	}
	if len(manufacturing) != 38 || len(services) != 38 {
		t.Fatalf("activity coverage manufacturing=%d services=%d, want 38 each", len(manufacturing), len(services))
	}
	var manufacturingTotal, servicesTotal float64
	for _, row := range manufacturing {
		manufacturingTotal += row.Value
	}
	for _, row := range services {
		servicesTotal += row.Value
	}
	if manufacturingTotal != 1166176 || servicesTotal != 2992317 {
		t.Fatalf("activity totals manufacturing=%.0f services=%.0f", manufacturingTotal, servicesTotal)
	}

	income, err := ParseDistrictIncomeCSV(industrydata.DistrictIncomeCSV)
	if err != nil {
		t.Fatalf("parse district income: %v", err)
	}
	if got, want := len(income), 38*3; got != want {
		t.Fatalf("district income metric rows = %d, want %d", got, want)
	}
	for _, row := range income {
		if !row.Provisional || row.PeriodLabel != "2023-24 (P)" {
			t.Fatalf("district income provisional metadata not retained: %+v", row)
		}
	}

	sites, err := ParseSIPCOTLandCSV(industrydata.SIPCOTLandCSV)
	if err != nil {
		t.Fatalf("parse SIPCOT land: %v", err)
	}
	if got, want := len(sites), 63; got != want {
		t.Fatalf("SIPCOT site rows = %d, want %d", got, want)
	}
	if sites[0].IndustrialAvailableAcres != nil || sites[0].CommercialAvailableAcres != nil {
		t.Fatalf("blank availability must remain unknown, got %+v", sites[0])
	}
	var bargur, manamadurai, manapparai, nemili, kadaladi, mambakkam *IndustrialSiteInput
	var industrialAcres, commercialAcres float64
	for i := range sites {
		if sites[i].IndustrialAvailableAcres != nil {
			industrialAcres += *sites[i].IndustrialAvailableAcres
		}
		if sites[i].CommercialAvailableAcres != nil {
			commercialAcres += *sites[i].CommercialAvailableAcres
		}
		switch sites[i].Name {
		case "Bargur Industrial Park":
			bargur = &sites[i]
		case "Manamadurai Industrial Park":
			manamadurai = &sites[i]
		case "Manapparai Industrial Park":
			manapparai = &sites[i]
		case "Nemili Industrial Park":
			nemili = &sites[i]
		case "Sipcot Industrial Park,Kadaladi Phase-I":
			kadaladi = &sites[i]
		case "Sriperumbudur Industrial Park Phase IV (Mambakkam)":
			mambakkam = &sites[i]
		}
	}
	if bargur == nil || bargur.CommercialAvailableAcres == nil || *bargur.CommercialAvailableAcres != 10.79 {
		t.Fatalf("Bargur commercial availability not parsed: %+v", bargur)
	}
	if math.Round(industrialAcres*100) != 91663 || math.Round(commercialAcres*100) != 14449 {
		t.Fatalf("SIPCOT availability industrial=%.2f commercial=%.2f, want 916.63 and 144.49", industrialAcres, commercialAcres)
	}
	if manamadurai == nil || manamadurai.IndustrialAvailableAcres == nil || *manamadurai.IndustrialAvailableAcres != 5.58 || manamadurai.CommercialAvailableAcres == nil || *manamadurai.CommercialAvailableAcres != 1.38 {
		t.Fatalf("Manamadurai snapshot mismatch: %+v", manamadurai)
	}
	if manapparai == nil || manapparai.IndustrialAvailableAcres == nil || *manapparai.IndustrialAvailableAcres != 143.5 {
		t.Fatalf("Manapparai snapshot mismatch: %+v", manapparai)
	}
	if nemili == nil || nemili.IndustrialAvailableAcres != nil || kadaladi == nil || kadaladi.IndustrialAvailableAcres != nil {
		t.Fatalf("unpublished availability must remain unknown: Nemili=%+v Kadaladi=%+v", nemili, kadaladi)
	}
	if mambakkam == nil || mambakkam.CommercialAvailableAcres == nil || *mambakkam.CommercialAvailableAcres != 2.56 {
		t.Fatalf("Mambakkam commercial snapshot mismatch: %+v", mambakkam)
	}
}

func TestIndustrySeedSourcesUseStablePublicEvidenceLinks(t *testing.T) {
	tests := []struct {
		resourceID string
		wantURL    string
	}{
		{udyamTotalResourceID, udyamTotalURL},
		{udyamManufacturingResourceID, udyamManufacturingURL},
		{udyamServicesResourceID, udyamServicesURL},
	}
	for _, tt := range tests {
		source := udyamSource("test", "Test", tt.resourceID)
		if source.ResourceID != tt.resourceID || source.URL != tt.wantURL || strings.Contains(source.URL, tt.resourceID) {
			t.Fatalf("UDYAM source is not a stable public page: %+v", source)
		}
	}
	if !strings.HasPrefix(diprRelease529URL, "https://dipr.tn.gov.in/dipr_api/v1/uploads/") || !strings.HasSuffix(diprRelease529URL, ".pdf") {
		t.Fatalf("DIPR release link is not the published PDF: %s", diprRelease529URL)
	}
}

func TestIndustryAdminValidationRejectsUnsourcedOrInvalidPublicRecords(t *testing.T) {
	store := &IndustryStore{}
	ctx := context.Background()
	tests := []struct {
		name string
		call func() error
		want string
	}{
		{
			name: "public event without source",
			call: func() error {
				_, err := store.UpsertEvent(ctx, EventInput{Slug: "test-event", Name: "Test", CaptureStatus: "capture_open", VerificationState: "candidate", Public: true})
				return err
			},
			want: "requires a registered source",
		},
		{
			name: "invalid event state",
			call: func() error {
				_, err := store.UpsertEvent(ctx, EventInput{Slug: "test-event", Name: "Test", CaptureStatus: "finished", VerificationState: "candidate"})
				return err
			},
			want: "invalid event capture status",
		},
		{
			name: "milestone without source",
			call: func() error {
				_, err := store.AddVerifiedMilestone(ctx, MilestoneInput{Stage: "construction", MilestoneStatus: "completed", Note: "Work started"}, "")
				return err
			},
			want: "requires a registered source",
		},
		{
			name: "invalid constraint category",
			call: func() error {
				_, err := store.AddConstraint(ctx, ConstraintInput{DistrictLGD: 568, Category: "anything", Severity: "medium", Status: "open", Title: "Test"}, "")
				return err
			},
			want: "invalid constraint category",
		},
		{
			name: "invalid source key",
			call: func() error {
				_, err := store.UpsertSource(ctx, IndustrySourceInput{Key: "Bad Key", Name: "Source", Publisher: "Publisher", MethodologyNote: "Note"})
				return err
			},
			want: "source key",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestIndustryCSVParsersFailClosedOnSchemaAndNumericErrors(t *testing.T) {
	tests := []struct {
		name string
		call func() error
		want string
	}{
		{
			name: "UDYAM missing total",
			call: func() error {
				_, err := ParseUDYAMCSV([]byte("lgd_code,source_district,micro,small,medium\n568,Chennai,1,2,3\n"), "snapshot")
				return err
			},
			want: "missing total",
		},
		{
			name: "activity missing district",
			call: func() error {
				_, err := ParseUDYAMActivityCSV([]byte("lgd_code,total\n568,2\n"), "snapshot", "udyam_services")
				return err
			},
			want: "missing source_district",
		},
		{
			name: "income missing metric",
			call: func() error {
				_, err := ParseDistrictIncomeCSV([]byte("lgd_code,source_district,gddp_current_lakh,manufacturing_gva_lakh\n568,Chennai,1,2\n"))
				return err
			},
			want: "missing per_capita_income_rupees",
		},
		{
			name: "SIPCOT invalid numeric",
			call: func() error {
				raw := "name,source_district,lgd_code,district_category,industrial_available_acres,industrial_cost_lakh_per_acre,commercial_available_acres,commercial_cost_lakh_per_acre\nPark,Chennai,568,A,not-a-number,2,,\n"
				_, err := ParseSIPCOTLandCSV([]byte(raw))
				return err
			},
			want: "industrial_available_acres",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("error = %v, want substring %q", err, tt.want)
			}
		})
	}
}

func TestOfficialParkRegisterReconcilesToPolicyNote(t *testing.T) {
	parks, err := ParseParkRegisterCSV(industrydata.SIPCOTParkRegisterCSV)
	if err != nil {
		t.Fatalf("parse park register: %v", err)
	}
	// IIP&C Policy Note 2026-27, PDF p.56 and the table on pp.63-66.
	if len(parks) != 54 {
		t.Fatalf("parks = %d, want 54", len(parks))
	}
	var acres float64
	sez, districts := 0, map[int]bool{}
	for i, p := range parks {
		if p.SlNo != i+1 {
			t.Fatalf("row %d has sl_no %d; register must keep the note's order", i+1, p.SlNo)
		}
		acres += p.TotalExtentAcres
		districts[p.LGDCode] = true
		if p.SEZAcres != nil {
			sez++
		}
	}
	if got := int64(acres*100 + 0.5); got != 5005975 {
		t.Fatalf("total extent = %.2f acres, want 50,059.75", acres)
	}
	if sez != 8 || len(districts) != 27 {
		t.Fatalf("SEZs = %d (want 8), districts = %d (want 27)", sez, len(districts))
	}
}

func TestPolicyNoteNamedInvestorsCarryNoAmounts(t *testing.T) {
	if len(policyNoteNamedInvestors) != 20 || len(vettriInstitutionalPartners) != 6 {
		t.Fatalf("named investors = %d (want 20), institutional partners = %d (want 6)", len(policyNoteNamedInvestors), len(vettriInstitutionalPartners))
	}
	for _, url := range []string{iipcPolicyNoteURL, msmePolicyNoteURL, asi2425PIBNoteURL} {
		if !strings.HasPrefix(url, "https://cms.tn.gov.in/") && !strings.HasPrefix(url, "https://www.mospi.gov.in/") {
			t.Fatalf("official source must be a government URL: %s", url)
		}
	}
}
