package store

import "testing"

// tnDistrictNames mirrors the authoritative district set seeded by
// JurisdictionStore.SeedDistricts. Corporation seeds resolve their district by
// exact name, so a typo (e.g. "Thoothukudi" instead of the district "Tuticorin")
// would silently leave district_id NULL — this set catches it at test time.
var tnDistrictNames = map[string]bool{
	"Ariyalur": true, "Chengalpattu": true, "Chennai": true, "Coimbatore": true,
	"Cuddalore": true, "Dharmapuri": true, "Dindigul": true, "Erode": true,
	"Kallakurichi": true, "Kanchipuram": true, "Kanniyakumari": true, "Karur": true,
	"Krishnagiri": true, "Madurai": true, "Mayiladuthurai": true, "Nagapattinam": true,
	"Namakkal": true, "Perambalur": true, "Pudukkottai": true, "Ramanathapuram": true,
	"Ranipet": true, "Salem": true, "Sivaganga": true, "Tenkasi": true,
	"Thanjavur": true, "Theni": true, "The Nilgiris": true, "Thiruvallur": true,
	"Thiruvarur": true, "Tiruchirappalli": true, "Tirunelveli": true, "Tirupathur": true,
	"Tiruppur": true, "Tiruvannamalai": true, "Tuticorin": true, "Vellore": true,
	"Villupuram": true, "Virudhunagar": true,
}

// TestSeedCorporationsIntegrity pins the corporation registry: exactly the 25 TN
// City/Municipal Corporations, each with a unique source_ref, a Tamil name, a
// district that exists in the jurisdiction seed, and a centroid inside the Tamil
// Nadu bounding box.
func TestSeedCorporationsIntegrity(t *testing.T) {
	if len(seedCorporations) != 25 {
		t.Fatalf("expected 25 corporations, got %d", len(seedCorporations))
	}
	seenRef := map[string]bool{}
	seenName := map[string]bool{}
	for _, c := range seedCorporations {
		if seenRef[c.SourceRef] {
			t.Errorf("duplicate source_ref %q", c.SourceRef)
		}
		seenRef[c.SourceRef] = true
		if seenName[c.Name] {
			t.Errorf("duplicate name %q", c.Name)
		}
		seenName[c.Name] = true
		if len(c.SourceRef) < 6 || c.SourceRef[:5] != "corp:" {
			t.Errorf("corporation %q: source_ref %q must be 'corp:'-prefixed", c.Name, c.SourceRef)
		}
		if c.Name == "" || c.NameLocal == "" {
			t.Errorf("corporation %q: missing name or Tamil name", c.SourceRef)
		}
		if !tnDistrictNames[c.District] {
			t.Errorf("corporation %q: district %q not in the jurisdiction seed", c.Name, c.District)
		}
		// Tamil Nadu bbox: lat ~8.0–13.6, lng ~76.2–80.4.
		if c.Lat < 8.0 || c.Lat > 13.7 || c.Lng < 76.0 || c.Lng > 80.5 {
			t.Errorf("corporation %q: centroid (%.4f,%.4f) outside TN bbox", c.Name, c.Lat, c.Lng)
		}
	}
}

// TestLocalBodyRoutableCategories pins the set of categories that route to a
// local body: each must be a real seeded category, and the expected civic-service
// categories must be present.
func TestLocalBodyRoutableCategories(t *testing.T) {
	bySlug := map[string]bool{}
	for _, c := range seedCategories {
		bySlug[c.Slug] = true
	}
	for slug := range localBodyRoutableCategories {
		if !bySlug[slug] {
			t.Errorf("localBodyRoutableCategories has %q which is not a seeded category", slug)
		}
	}
	for _, slug := range []string{
		"streetlights", "water-supply", "drainage-sewage", "garbage-sanitation",
		"stray-animals", "public-safety-hazards", "encroachment", "roads-potholes",
		"flooding-drainage",
	} {
		if !localBodyRoutableCategories[slug] {
			t.Errorf("expected %q to route to a local body", slug)
		}
	}
	// Sensitive / state-only categories must NOT route to a local body.
	for _, slug := range []string{"corruption-bribery", "crime-reporting", "women-safety", "electricity", "mining-quarrying"} {
		if localBodyRoutableCategories[slug] {
			t.Errorf("%q must not route to a local body", slug)
		}
	}
}

func TestNormalizeLocalBodyName(t *testing.T) {
	cases := map[string]string{
		"Coimbatore Corporation":  "coimbatore",
		"COIMBATORE":              "coimbatore",
		"Ambur Municipality":      "ambur",
		"Surandai Town Panchayat": "surandai",
		"  Greater Chennai  ":     "greater chennai",
	}
	for in, want := range cases {
		if got := NormalizeLocalBodyName(in); got != want {
			t.Errorf("NormalizeLocalBodyName(%q) = %q, want %q", in, got, want)
		}
	}
}
