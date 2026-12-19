package store

import (
	"encoding/json"
	"testing"
)

// TestWardSnapshotWellFormed guards the embedded ward registry that populates
// local_bodies on hosts firewalled from TNGIS (prod). No DB needed — it
// validates the bundled JSON so a corrupt/empty snapshot fails the build, not
// production. Regenerate via scripts/ward-boundaries/.
func TestWardSnapshotWellFormed(t *testing.T) {
	var snap wardSnapshotDoc
	if err := json.Unmarshal(wardBoundarySnapshot, &snap); err != nil {
		t.Fatalf("ward snapshot is not valid JSON: %v", err)
	}
	// Coverage floors: every TN town outline (~649) and the ward-mapped ULBs
	// (all 25 corporations + larger municipalities → 3,000+ wards).
	if len(snap.ULBs) < 600 {
		t.Fatalf("expected >=600 ULB outlines in the snapshot, got %d", len(snap.ULBs))
	}
	if len(snap.Wards) < 2500 {
		t.Fatalf("expected >=2500 wards in the snapshot, got %d", len(snap.Wards))
	}

	validGeom := func(label string, raw json.RawMessage) {
		var g struct {
			Type        string          `json:"type"`
			Coordinates json.RawMessage `json:"coordinates"`
		}
		if err := json.Unmarshal(raw, &g); err != nil {
			t.Errorf("%s geometry is not valid JSON: %v", label, err)
			return
		}
		if g.Type != "MultiPolygon" && g.Type != "Polygon" {
			t.Errorf("%s geometry type = %q, want (Multi)Polygon", label, g.Type)
		}
		if countCoordPairs(g.Coordinates) < 4 {
			t.Errorf("%s geometry has fewer than 4 coordinate pairs", label)
		}
	}

	ulbKeys := map[string]bool{}
	for _, u := range snap.ULBs {
		if u.Key == "" || u.Name == "" {
			t.Errorf("ULB entry %+q missing key/name", u.Name)
		}
		if ulbKeys[u.Key] {
			t.Errorf("duplicate ULB key %q", u.Key)
		}
		ulbKeys[u.Key] = true
		validGeom("ulb "+u.Name, u.Geometry)
	}
	wardKeys := map[string]bool{}
	for _, w := range snap.Wards {
		if w.Ward == "" {
			t.Error("ward entry with empty ward number")
		}
		if !ulbKeys[w.ULBKey] {
			t.Errorf("ward %s references unknown ULB key %q", w.Ward, w.ULBKey)
		}
		k := w.ULBKey + ":" + w.Ward
		if wardKeys[k] {
			t.Errorf("duplicate ward %q", k)
		}
		wardKeys[k] = true
		validGeom("ward "+k, w.Geometry)
	}
	// Chennai (GCC) must be present with its full 200 wards — locate it by name
	// since the LGD code can shift between TNGIS exports.
	gccKey := ""
	for _, u := range snap.ULBs {
		if NormalizeLocalBodyName(u.Name) == "chennai" || NormalizeLocalBodyName(u.Name) == "greater chennai" {
			gccKey = u.Key
			break
		}
	}
	if gccKey == "" {
		t.Fatal("Chennai missing from the ward snapshot ULBs")
	}
	n := 0
	for _, w := range snap.Wards {
		if w.ULBKey == gccKey {
			n++
		}
	}
	if n != 200 {
		t.Errorf("Chennai should carry exactly 200 wards, got %d", n)
	}
}
