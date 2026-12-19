package deliverydata

import "testing"

// TestAgenciesCatalogIntegrity pins the catalog: unique slugs, every agency has a
// name/abbr/function and a parent department, and every slug is resolvable.
func TestAgenciesCatalogIntegrity(t *testing.T) {
	seen := map[string]bool{}
	for _, a := range Agencies() {
		if a.Slug == "" || a.Name == "" || a.Abbr == "" || a.Function == "" {
			t.Errorf("agency %q missing a required field: %+v", a.Slug, a)
		}
		if a.DepartmentSlug == "" {
			t.Errorf("agency %q has no parent department", a.Slug)
		}
		if seen[a.Slug] {
			t.Errorf("duplicate agency slug %q", a.Slug)
		}
		seen[a.Slug] = true
		if _, ok := AgencyBySlug(a.Slug); !ok {
			t.Errorf("agency %q not resolvable via AgencyBySlug", a.Slug)
		}
	}
	if _, ok := AgencyBySlug("does-not-exist"); ok {
		t.Error("AgencyBySlug returned ok for an unknown slug")
	}
}

// TestAgencyForCategory pins the unambiguous statewide mappings and that
// water/other categories are NOT auto-mapped here (water is locality-dependent).
func TestAgencyForCategory(t *testing.T) {
	cases := map[string]string{
		"electricity":    "tangedco",
		"environment":    "tnpcb",
		"ration-pds":     "tncsc",
		"water-supply":   "", // handled separately via WaterBoard
		"streetlights":   "",
		"roads-potholes": "",
	}
	for cat, want := range cases {
		if got := AgencyForCategory(cat); got != want {
			t.Errorf("AgencyForCategory(%q) = %q, want %q", cat, got, want)
		}
	}
	// Every non-empty mapping must resolve to a real catalog entry.
	for _, cat := range []string{"electricity", "environment", "ration-pds"} {
		if _, ok := AgencyBySlug(AgencyForCategory(cat)); !ok {
			t.Errorf("AgencyForCategory(%q) points at an unknown agency", cat)
		}
	}
}

// TestWaterBoardSplit pins the CMWSSB(Chennai)/TWAD(rest) split and that both
// resolve to real agencies.
func TestWaterBoardSplit(t *testing.T) {
	if !WaterBoardCategory("water-supply") || !WaterBoardCategory("drainage-sewage") {
		t.Error("water-supply/drainage-sewage must be water-board categories")
	}
	if WaterBoardCategory("electricity") {
		t.Error("electricity must not be a water-board category")
	}
	if got := WaterBoard("Chennai"); got != "cmwssb" {
		t.Errorf("WaterBoard(Chennai) = %q, want cmwssb", got)
	}
	if got := WaterBoard("chennai"); got != "cmwssb" {
		t.Errorf("WaterBoard is not case-insensitive: got %q", got)
	}
	if got := WaterBoard("Madurai"); got != "twad" {
		t.Errorf("WaterBoard(Madurai) = %q, want twad", got)
	}
	if got := WaterBoard(""); got != "twad" {
		t.Errorf("WaterBoard(empty) = %q, want twad fallback", got)
	}
	for _, slug := range []string{"twad", "cmwssb"} {
		if _, ok := AgencyBySlug(slug); !ok {
			t.Errorf("water board %q missing from catalog", slug)
		}
	}
}
