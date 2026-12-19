package store

import (
	"encoding/json"
	"testing"
)

// TestDetailedBoundarySnapshotWellFormed guards the embedded offline snapshot that
// backfills geom_detailed on hosts firewalled from TNGIS (prod). No DB needed — it
// validates the bundled JSON so a corrupt/empty/coarse snapshot fails the build,
// not production. Regenerate the snapshot per the note on ImportDetailedBoundarySnapshot.
func TestDetailedBoundarySnapshotWellFormed(t *testing.T) {
	var snap []struct {
		ACNumber int             `json:"acNumber"`
		Name     string          `json:"name"`
		Geometry json.RawMessage `json:"geometry"`
	}
	if err := json.Unmarshal(detailedBoundarySnapshot, &snap); err != nil {
		t.Fatalf("detailed-boundary snapshot is not valid JSON: %v", err)
	}
	if len(snap) < 20 {
		t.Fatalf("expected >=20 urban seats in the snapshot, got %d", len(snap))
	}
	seen := map[int]bool{}
	perambur := false
	for _, e := range snap {
		if e.ACNumber == 0 {
			t.Errorf("snapshot entry %q has no acNumber", e.Name)
		}
		if seen[e.ACNumber] {
			t.Errorf("duplicate acNumber %d in snapshot", e.ACNumber)
		}
		seen[e.ACNumber] = true

		var g struct {
			Type        string          `json:"type"`
			Coordinates json.RawMessage `json:"coordinates"`
		}
		if err := json.Unmarshal(e.Geometry, &g); err != nil {
			t.Errorf("ac %d (%s) geometry is not valid JSON: %v", e.ACNumber, e.Name, err)
			continue
		}
		if g.Type != "MultiPolygon" && g.Type != "Polygon" {
			t.Errorf("ac %d (%s) geometry type = %q, want (Multi)Polygon", e.ACNumber, e.Name, g.Type)
		}
		// The ward-dissolved boundary must be materially richer than the coarse
		// ~10-vertex TNGIS outline it replaces, or the snapshot is stale/wrong.
		if n := countCoordPairs(g.Coordinates); n < 50 {
			t.Errorf("ac %d (%s) has only %d coordinate pairs — snapshot looks coarse, expected the ward-dissolved boundary", e.ACNumber, e.Name, n)
		}
		if e.ACNumber == 12 { // Perambur — the pilot seat
			perambur = true
		}
	}
	if !perambur {
		t.Error("Perambur (ac 12) missing from the detailed-boundary snapshot")
	}
}

// countCoordPairs counts [lng,lat] pairs anywhere in a GeoJSON coordinates tree.
func countCoordPairs(raw json.RawMessage) int {
	var v any
	if err := json.Unmarshal(raw, &v); err != nil {
		return 0
	}
	var walk func(x any) int
	walk = func(x any) int {
		arr, ok := x.([]any)
		if !ok {
			return 0
		}
		if len(arr) >= 2 {
			_, a := arr[0].(float64)
			_, b := arr[1].(float64)
			if a && b {
				return 1
			}
		}
		n := 0
		for _, e := range arr {
			n += walk(e)
		}
		return n
	}
	return walk(v)
}
