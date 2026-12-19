package handler

import (
	"os"
	"strings"
	"testing"

	"nammatn/backend/internal/store"
)

// tnDistricts is the canonical 38-district list, matching the seeded districts table.
var tnDistricts = []string{
	"Ariyalur", "Chengalpattu", "Chennai", "Coimbatore", "Cuddalore", "Dharmapuri",
	"Dindigul", "Erode", "Kallakurichi", "Kancheepuram", "Kanyakumari", "Karur",
	"Krishnagiri", "Madurai", "Mayiladuthurai", "Nagapattinam", "Namakkal", "Nilgiris",
	"Perambalur", "Pudukkottai", "Ramanathapuram", "Ranipet", "Salem", "Sivaganga",
	"Tenkasi", "Thanjavur", "Theni", "Thoothukudi", "Tiruchirappalli", "Tirunelveli",
	"Tirupathur", "Tiruppur", "Tiruvallur", "Tiruvannamalai", "Tiruvarur", "Vellore",
	"Villupuram", "Virudhunagar",
}

func testDistrictLookup() map[string]store.DistrictRef {
	m := map[string]store.DistrictRef{}
	for i, name := range tnDistricts {
		m[store.NormalizeName(name)] = store.DistrictRef{ID: i + 1, Name: name}
	}
	return m
}

// TestBuildDMERecords runs the parser against a real cached DME page if present
// (scratchpad: /tmp/dme.html). It is a developer aid — skipped when the fixture
// is absent so it never breaks CI.
func TestBuildDMERecords(t *testing.T) {
	raw, err := os.ReadFile("/tmp/dme.html")
	if err != nil {
		t.Skip("no /tmp/dme.html fixture; skipping live-parse check")
	}
	lookup := testDistrictLookup()
	recs := buildDMERecords(string(raw), lookup)

	bilingual, matched := 0, 0
	for _, r := range recs {
		if r.NameLocal != "" {
			bilingual++
		}
		if r.DistrictID != nil {
			matched++
		}
		if r.HospitalType != "Medical College" {
			t.Errorf("unexpected type %q for %q", r.HospitalType, r.Name)
		}
		if !strings.HasPrefix(r.ExternalRef, "dme:") {
			t.Errorf("bad external_ref %q", r.ExternalRef)
		}
	}

	t.Logf("parsed %d records: %d bilingual, %d district-matched", len(recs), bilingual, matched)
	if len(recs) < 100 {
		t.Errorf("expected >=100 DME records, got %d", len(recs))
	}
	if bilingual < 60 {
		t.Errorf("expected >=60 bilingual records, got %d", bilingual)
	}
	// The unmatched remainder is the intended human-review queue: specialty
	// institutions whose name carries no district token. Force-matching them
	// would invent a wrong district, so we only require the bulk to resolve.
	if matched*100/len(recs) < 90 {
		t.Errorf("expected >=90%% district match, got %d/%d", matched, len(recs))
	}
}

func TestResolveDistrictVariants(t *testing.T) {
	lookup := testDistrictLookup()
	cases := []struct{ place, full, want string }{
		{"Chennai", "Rajiv Gandhi Govt General Hospital", "Chennai"},
		{"", "Govt. Chengalpattu Medical College Hospital", "Chengalpattu"}, // name-scan
		{"Sivagangai", "Govt Sivagangai Medical College", "Sivaganga"},      // alias
		{"Pudukottai", "Govt Pudukottai Medical College", "Pudukkottai"},    // alias
		{"Thiruvarur", "Govt Thiruvarur Medical College", "Tiruvarur"},      // NormalizeName
		{"Kanniyakumari", "Govt Kanniyakumari Medical College", "Kanyakumari"},
	}
	for _, c := range cases {
		d, how := resolveDistrict(c.place, c.full, lookup)
		if d.Name != c.want {
			t.Errorf("resolveDistrict(%q,%q) = %q (%s); want %q", c.place, c.full, d.Name, how, c.want)
		}
	}
}
