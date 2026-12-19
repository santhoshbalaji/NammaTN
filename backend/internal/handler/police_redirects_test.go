package handler

import (
	"testing"

	"nammatn/backend/internal/policedata"
)

// Every legacy office's covering block must still be a public Contact Us
// block, or its old page would silently stay a 404.
func TestLegacyPoliceOfficeRedirectsResolve(t *testing.T) {
	got := legacyPoliceOfficeRedirects()
	if len(got) != len(legacyPoliceOffices) {
		t.Fatalf("resolved %d of %d legacy offices", len(got), len(legacyPoliceOffices))
	}
	seen := map[int]bool{}
	for _, e := range got {
		if seen[e.OldID] {
			t.Errorf("office %d listed twice", e.OldID)
		}
		seen[e.OldID] = true
		if (e.Section == "") == (e.Path == "") {
			t.Errorf("office %d: want exactly one of section/path, got %q / %q", e.OldID, e.Section, e.Path)
		}
	}
}

// Structure targets must be real /police/structure/<slug> pages.
func TestLegacyPoliceOfficeStructureTargetsExist(t *testing.T) {
	s, err := policedata.Structure()
	if err != nil {
		t.Fatal(err)
	}
	slugs := map[string]bool{}
	for _, u := range s.Units {
		slugs[u.Slug] = true
	}
	for _, l := range legacyPoliceOffices {
		if l.structure != "" && !slugs[l.structure] {
			t.Errorf("office %d: no structure page %q", l.id, l.structure)
		}
	}
}
