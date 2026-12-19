package store

import (
	"strings"
	"testing"
)

// TestNormalizeFacilityName pins the display-name hygiene against real rows from
// the production police-station and hospital tables (community/importer sourced).
func TestNormalizeFacilityName(t *testing.T) {
	cases := []struct{ in, want string }{
		// Whitespace.
		{"Ammapet B 6  Police Station", "Ammapet B 6 Police Station"},
		{"  Perambur Police Station ", "Perambur Police Station"},
		// Shouted / lowercased entries get Title Case...
		{"B1 POLICE STATION", "B1 Police Station"},
		{"kanjanur police station", "Kanjanur Police Station"},
		{"bhuvanagiri government hospital", "Bhuvanagiri Government Hospital"},
		// ...with acronyms and Chennai station codes kept upper.
		{"ESIC HOSPITAL ARAKKONAM", "ESIC Hospital Arakkonam"},
		{"T15 SRMC PS", "T15 SRMC PS"},
		{"R6 KUMARAN NAGAR POLICE STATION", "R6 Kumaran Nagar Police Station"},
		// Punctuation-joined words are cased too.
		{"ESI DISPENSARY,PALANGANATHAM", "ESI Dispensary,Palanganatham"},
		// Known misspellings, including inside a lowercased name.
		{"anna nagar police superitendent station", "Anna Nagar Police Superintendent Station"},
		{"superitendent of police", "Superintendent of Police"},
		// Small words stay lowercase mid-name, but a leading one is capitalised.
		{"office of assistant superintendent of police", "Office of Assistant Superintendent of Police"},
		{"the nilgiris police station", "The Nilgiris Police Station"},
		{"Goverment Primary Health Center, Rasipalayam", "Government Primary Health Center, Rasipalayam"},
		{"Office of the Govt. Head Quat. Hospital", "Office of the Govt. Headquarters Hospital"},
		// A deliberate mixed-case name keeps its casing.
		{"Government primary health centre, Kooram", "Government primary health centre, Kooram"},
		// Non-ASCII (Tamil) text is left untouched.
		{"Goverment Hospital, அரசு மருத்துவமனை", "Government Hospital, அரசு மருத்துவமனை"},
		// Empty / whitespace-only input is returned as-is.
		{"", ""},
	}
	for _, c := range cases {
		if got := NormalizeFacilityName(c.in); got != c.want {
			t.Errorf("NormalizeFacilityName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// TestNormalizeFacilityNameIdempotent guards the boot pass: it runs on every
// start, so normalising an already-clean name must never change it again.
func TestNormalizeFacilityNameIdempotent(t *testing.T) {
	for _, in := range []string{
		"B1 POLICE STATION", "kanjanur police station", "ESIC HOSPITAL ARAKKONAM",
		"anna nagar police superitendent station", "Ammapet B 6  Police Station",
		"Goverment Medical College Hospital,Virudhunagar. அரசு மருத்துவ கல்லூரி",
	} {
		once := NormalizeFacilityName(in)
		if twice := NormalizeFacilityName(once); twice != once {
			t.Errorf("not idempotent for %q: %q -> %q", in, once, twice)
		}
	}
}

// TestGenericFacilityNameLists guards the locality-append pass. Every entry must
// already be in the comparison-key shape the SQL computes (lowercase letters and
// single spaces), or it can never match a row; and its canonical rendering — what
// the row is rewritten to — must be correctly cased.
func TestGenericFacilityNameLists(t *testing.T) {
	keyShape := func(s string) bool {
		for _, r := range s {
			if (r < 'a' || r > 'z') && r != ' ' {
				return false
			}
		}
		return s != "" && strings.TrimSpace(s) == s && !strings.Contains(s, "  ")
	}
	for _, list := range [][]string{genericPoliceNames, genericHospitalNames} {
		seen := map[string]bool{}
		for _, k := range list {
			if !keyShape(k) {
				t.Errorf("generic key %q is not in comparison-key shape", k)
			}
			if seen[k] {
				t.Errorf("duplicate generic key %q", k)
			}
			seen[k] = true
		}
	}
	// The rewrite uses NormalizeFacilityName on the key as the display form.
	for in, want := range map[string]string{
		"police station":              "Police Station",
		"all women police station":    "All Women Police Station",
		"superintendent of police":    "Superintendent of Police",
		"government hospital":         "Government Hospital",
		"urban primary health centre": "Urban Primary Health Centre",
		"uphc":                        "UPHC",
		"phc":                         "PHC",
	} {
		if got := NormalizeFacilityName(in); got != want {
			t.Errorf("display form of %q = %q, want %q", in, got, want)
		}
	}
}

// TestCanonicalFacilityName pins the duplicate-comparison key: importer spelling
// variants must collapse, but genuinely different facilities must NOT.
func TestCanonicalFacilityName(t *testing.T) {
	same := [][2]string{
		{"Govt District Head Quarters Hospital", "Government District Headquarters Hospital"},
		{"Thudiyalur Police Station", "Thudiyalur  police   station"},
		{"Goverment Hospital", "Government Hosp"},
	}
	for _, p := range same {
		if canonicalFacilityName(p[0]) != canonicalFacilityName(p[1]) {
			t.Errorf("expected same key: %q vs %q", p[0], p[1])
		}
	}
	// These co-located pairs are real, distinct facilities — never merge them.
	different := [][2]string{
		{"All Women Police Station", "Police Station"},
		{"C1 Flower Bazaar Police Booth", "C1 Flower Bazaar Police Station"},
		{"Blood Bank, Government Sivagangai Medical College Hospital", "Government Sivagangai Medical College Hospital"},
		{"Government District Headquarters Siddha Hospital", "Govt District Head Quarters Hospital"},
	}
	for _, p := range different {
		if canonicalFacilityName(p[0]) == canonicalFacilityName(p[1]) {
			t.Errorf("expected DIFFERENT keys: %q vs %q", p[0], p[1])
		}
	}
}
