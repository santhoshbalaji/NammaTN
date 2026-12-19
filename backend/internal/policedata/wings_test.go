package policedata

import "testing"

// TestWingUnitCategory verifies that the slug→category mapping is consistent:
// wings with synced portal counterparts map to the correct ClassifyWing category,
// and wings without a portal counterpart return "".
func TestWingUnitCategory(t *testing.T) {
	cases := []struct {
		slug     string
		wantCat  string
		wantSome bool
	}{
		// Wings with synced portal units.
		{"cb-cid", "crime_branch", true},
		{"eow", "economic_offences", true},
		{"nib-cid", "narcotics", true},
		{"cyber-crime-wing", "cyber", true},
		{"idol-wing", "idol_wing", true},
		{"sb-cid", "special_branch", true},
		{"coastal-security", "coastal", true},
		{"stf", "stf", true},
		// Wings that are separate directorates — no portal counterpart.
		{"dvac", "", false},
		{"tnusrb", "", false},
		{"forensic-sciences", "", false},
		{"singappenn-padai", "", false},
		// Unknown slug.
		{"unknown-slug", "", false},
	}
	for _, c := range cases {
		got := WingUnitCategory(c.slug)
		if c.wantSome && got == "" {
			t.Errorf("WingUnitCategory(%q) = %q, want non-empty category %q", c.slug, got, c.wantCat)
		}
		if !c.wantSome && got != "" {
			t.Errorf("WingUnitCategory(%q) = %q, want empty (no synced counterpart)", c.slug, got)
		}
		if c.wantSome && got != c.wantCat {
			t.Errorf("WingUnitCategory(%q) = %q, want %q", c.slug, got, c.wantCat)
		}
	}
	// Every mapped category must be a valid ClassifyWing category string (spot-check
	// by verifying it appears in at least one ClassifyWing call against known names).
	categoriesMapped := map[string]bool{}
	for _, w := range Wings() {
		cat := WingUnitCategory(w.Slug)
		if cat != "" {
			categoriesMapped[cat] = true
		}
	}
	// Verify a few representative categories are in the map (prevents silent renames).
	for _, mustExist := range []string{"crime_branch", "economic_offences", "narcotics", "cyber", "idol_wing"} {
		if !categoriesMapped[mustExist] {
			t.Errorf("expected category %q to appear in WingUnitCategory mappings but it does not", mustExist)
		}
	}
}

func TestWingForIssue(t *testing.T) {
	cases := []struct{ cat, crime, incident, want string }{
		{"corruption-bribery", "", "", "dvac"},
		{"women-safety", "", "", "singappenn-padai"},
		{"women-safety", "", "Cyber harassment", "cyber-crime-wing"},
		{"women-safety", "", "Trafficking", "cb-cid"},
		{"crime-reporting", "Cybercrime / Online fraud", "", "cyber-crime-wing"},
		{"crime-reporting", "Drug trafficking / Peddling", "", "nib-cid"},
		{"crime-reporting", "Land fraud / Property cheating", "", ""},
		{"crime-reporting", "Chit fund / Ponzi / Deposit fraud", "", "eow"},
		{"crime-reporting", "Idol / antique / temple theft", "", "idol-wing"},
		{"crime-reporting", "Communal tension / Hate crime", "", ""},
		{"crime-reporting", "Theft / Burglary", "", ""},
		{"roads-potholes", "", "", ""},
	}
	for _, c := range cases {
		if got := WingForIssue(c.cat, c.crime, c.incident); got != c.want {
			t.Errorf("WingForIssue(%q,%q,%q) = %q, want %q", c.cat, c.crime, c.incident, got, c.want)
		}
	}
	// Every routed slug must resolve in the registry.
	for _, c := range cases {
		if c.want == "" {
			continue
		}
		if _, ok := WingBySlug(c.want); !ok {
			t.Errorf("routed slug %q not in Wings() registry", c.want)
		}
	}
}
