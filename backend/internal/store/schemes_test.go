package store

import (
	"strings"
	"testing"
)

func TestCitizenBudget2026SchemeAmounts(t *testing.T) {
	if got, want := len(citizenBudget2026SchemeAmounts), 35; got != want {
		t.Fatalf("major ongoing scheme count = %d, want %d", got, want)
	}

	checks := map[string]float64{
		"Magalir Urimai Thittam":                                  14414,
		"National Health Mission":                                 3231,
		"Chennai Metro Rail Project - Phase II":                   3731,
		"Comprehensive Road Infrastructure Development Programme": 9300,
		"Assistance to Power Utilities":                           22626,
	}
	for name, want := range checks {
		if got := citizenBudget2026SchemeAmounts[name]; got != want {
			t.Errorf("%s amount = %.0f, want %.0f", name, got, want)
		}
	}

	var publishedTotal float64
	for name, amount := range citizenBudget2026SchemeAmounts {
		if amount <= 0 {
			t.Errorf("%s has non-positive amount %.0f", name, amount)
		}
		publishedTotal += amount
	}
	if want := float64(116515); publishedTotal != want {
		t.Errorf("published figure total = %.0f, want %.0f", publishedTotal, want)
	}

	annualTotal := publishedTotal
	annualTotal -= citizenBudget2026SchemeAmounts["Annal Ambedkar Overseas Higher Education Assistance Scheme"]
	annualTotal -= citizenBudget2026SchemeAmounts["HR & CE Temple Renovation Amenities"]
	if want := float64(115966); annualTotal != want {
		t.Errorf("additive annual allocation total = %.0f, want %.0f", annualTotal, want)
	}
}

func TestCitizenBudgetSchemeRowsDoNotInventDistrictFootprints(t *testing.T) {
	for _, input := range []schemeRow{
		{name: "Chennai Metro Rail Project - Phase II", geographyScope: "named_district_reference", districtSlugs: []string{"chennai"}, description: "editorial expansion"},
		{name: "Chennai Peripheral Ring Road Project", geographyScope: "named_district_reference", districtSlugs: []string{"chennai"}, description: "editorial expansion"},
		{name: "Desalination Plant at Perur (400 MLD)", geographyScope: "named_district_reference", districtSlugs: []string{"chennai"}, description: "editorial expansion"},
	} {
		got := reviewedCitizenBudgetSchemeRow(input)
		if got.geographyScope != "source_not_published" || len(got.districtSlugs) != 0 {
			t.Errorf("%s retained unsupported district geography: scope=%q districts=%v", input.name, got.geographyScope, got.districtSlugs)
		}
		if !strings.Contains(got.description, "no administrative district breakdown") {
			t.Errorf("%s description does not disclose the source limitation: %q", input.name, got.description)
		}
	}
}
