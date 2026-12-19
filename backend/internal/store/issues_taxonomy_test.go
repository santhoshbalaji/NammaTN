package store

import "testing"

// TestSeedCategoriesHighwaysPWD pins the Highways & Minor Ports / Public Works
// taxonomy: the new categories exist, route to the right departments, and every
// declared field schema is well-formed (selects have options, keys are unique).
func TestSeedCategoriesHighwaysPWD(t *testing.T) {
	wantDept := map[string]string{
		"roads-potholes":    "highways",
		"bridges-flyovers":  "highways",
		"road-safety":       "highways",
		"port-facilities":   "highways",
		"water-bodies":      "public-works",
		"dams-canals":       "public-works",
		"flooding-drainage": "public-works",
		"govt-buildings":    "public-works",
	}
	bySlug := map[string]IssueCategory{}
	for _, c := range seedCategories {
		if _, dup := bySlug[c.Slug]; dup {
			t.Errorf("duplicate category slug %q", c.Slug)
		}
		bySlug[c.Slug] = c
	}
	for slug, dept := range wantDept {
		c, ok := bySlug[slug]
		if !ok {
			t.Errorf("category %q missing from seedCategories", slug)
			continue
		}
		if c.DepartmentSlug != dept {
			t.Errorf("category %q routes to %q, want %q", slug, c.DepartmentSlug, dept)
		}
		if c.NameLocal == "" {
			t.Errorf("category %q has no Tamil name", slug)
		}
	}
	for slug, fields := range categoryFields {
		if _, ok := bySlug[slug]; !ok {
			t.Errorf("categoryFields declares %q which is not a seeded category", slug)
		}
		seen := map[string]bool{}
		for _, f := range fields {
			if seen[f.Key] {
				t.Errorf("category %q: duplicate field key %q", slug, f.Key)
			}
			seen[f.Key] = true
			if f.Type == "select" && len(f.Options) == 0 {
				t.Errorf("category %q field %q: select with no options", slug, f.Key)
			}
		}
	}
}

// TestSeedCategoryMiningQuarrying pins the Natural Resources grievance category:
// it exists, routes to natural-resources, is confidential (reporter-safety), has a
// Tamil name, and its non-identifying field schema is well-formed.
func TestSeedCategoryMiningQuarrying(t *testing.T) {
	var c IssueCategory
	found := false
	for _, x := range seedCategories {
		if x.Slug == "mining-quarrying" {
			c, found = x, true
			break
		}
	}
	if !found {
		t.Fatal("mining-quarrying missing from seedCategories")
	}
	if c.DepartmentSlug != "natural-resources" {
		t.Errorf("mining-quarrying routes to %q, want natural-resources", c.DepartmentSlug)
	}
	if !c.Confidential {
		t.Error("mining-quarrying must be Confidential (reporter-safety)")
	}
	if !SensitiveCategory("mining-quarrying") {
		t.Error("mining-quarrying must be in votingDisabledCategories (SensitiveCategory)")
	}
	if c.NameLocal == "" {
		t.Error("mining-quarrying has no Tamil name")
	}
	if len(categoryFields["mining-quarrying"]) == 0 {
		t.Error("mining-quarrying declares no report fields")
	}
	// The activity field carries the routing-agnostic detail and must be required.
	for _, f := range categoryFields["mining-quarrying"] {
		if f.Key == "activity" && !f.Required {
			t.Error("mining-quarrying: expected the activity field to be required")
		}
	}
}

func TestRoadClassDepartment(t *testing.T) {
	cases := []struct {
		roadClass string
		want      string
	}{
		{"National highway", "highways"},
		{"State highway", "highways"},
		{"District road", "highways"},
		{"City / town street", "municipal-admin"},
		{"Village / panchayat road", "rural-development"},
		{"", ""},               // unset → no opinion
		{"something else", ""}, // unknown → no opinion
	}
	for _, c := range cases {
		attrs := map[string]any{}
		if c.roadClass != "" {
			attrs["roadClass"] = c.roadClass
		}
		if got := roadClassDepartment(attrs); got != c.want {
			t.Errorf("roadClassDepartment(roadClass=%q) = %q, want %q", c.roadClass, got, c.want)
		}
	}
	if got := roadClassDepartment(nil); got != "" {
		t.Errorf("roadClassDepartment(nil) = %q, want empty", got)
	}
	// Every routing target must be resolvable from the declared select options so
	// the form options and the routing switch cannot drift apart silently.
	for _, f := range categoryFields["roads-potholes"] {
		if f.Key != "roadClass" {
			continue
		}
		for _, opt := range f.Options {
			if roadClassDepartment(map[string]any{"roadClass": opt}) == "" {
				t.Errorf("roadClass option %q has no routing target", opt)
			}
		}
	}
}

func TestSlaForNewCategories(t *testing.T) {
	cases := map[string]int{
		"flooding-drainage": 7,
		"road-safety":       14,
		"dams-canals":       15,
		"bridges-flyovers":  30,
		"water-bodies":      30,
		"govt-buildings":    30,
		"port-facilities":   30,
		"mining-quarrying":  7,
	}
	for slug, want := range cases {
		if got := slaForCategory(slug); got != want {
			t.Errorf("slaForCategory(%q) = %d, want %d", slug, got, want)
		}
	}
}

func TestValidateAttributesWaterBodies(t *testing.T) {
	// Required selects enforced, unknown keys dropped, options validated.
	got, msg := ValidateAttributes("water-bodies", map[string]any{
		"waterbodyType": "Tank / ery",
		"issueType":     "Encroachment",
		"waterbodyName": "  Velachery ery  ",
		"bogus":         "dropped",
	})
	if msg != "" {
		t.Fatalf("valid attributes rejected: %s", msg)
	}
	if got["waterbodyType"] != "Tank / ery" || got["issueType"] != "Encroachment" {
		t.Errorf("selects not preserved: %v", got)
	}
	if got["waterbodyName"] != "Velachery ery" {
		t.Errorf("text not trimmed: %q", got["waterbodyName"])
	}
	if _, ok := got["bogus"]; ok {
		t.Errorf("unknown key not dropped")
	}
	if _, msg := ValidateAttributes("water-bodies", map[string]any{"waterbodyType": "Tank / ery"}); msg == "" {
		t.Errorf("missing required issueType accepted")
	}
	if _, msg := ValidateAttributes("water-bodies", map[string]any{"waterbodyType": "Ocean", "issueType": "Encroachment"}); msg == "" {
		t.Errorf("invalid select option accepted")
	}
}
