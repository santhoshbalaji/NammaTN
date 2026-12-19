package policedata

import (
	"strings"
	"testing"
)

func TestDuplicateUnits(t *testing.T) {
	// The live directory as seen on 17 Nov 2026 (a subset).
	units := []UnitRef{
		{ID: 50, OrgID: "70000523", Name: "ERODE", UnitType: "District", Officers: 73, Stations: 37},
		{ID: 45, OrgID: "70027261", Name: "ERODE", UnitType: "District", Officers: 1},
		{ID: 76, OrgID: "70000540", Name: "SIVAGANGAI", UnitType: "District", Officers: 94, Stations: 44},
		{ID: 70, OrgID: "70027259", Name: "Sivagangai ", UnitType: "District"},
		{ID: 80, OrgID: "70000534", Name: "THE NILGIRIS", UnitType: "District", Officers: 55},
		{ID: 78, OrgID: "70027262", Name: "THE  NILGIRIS", UnitType: "District"},
		// Same district, different unit type: a district police + a city commissionerate.
		{ID: 33, OrgID: "70000519", Name: "COIMBATORE", UnitType: "District", Officers: 81},
		{ID: 34, OrgID: "70002113", Name: "COIMBATORE", UnitType: "City", Officers: 80},
		// Unique names are untouched.
		{ID: 7, OrgID: "70000517", Name: "ARIYALUR", UnitType: "District", Officers: 35},
	}
	got := DuplicateUnits(units)
	want := map[int]int{45: 50, 70: 76, 78: 80}
	if len(got) != len(want) {
		t.Fatalf("got %d duplicates, want %d: %+v", len(got), len(want), got)
	}
	for _, d := range got {
		if want[d.ID] != d.PrimaryID {
			t.Errorf("unit %d → %d, want %d", d.ID, d.PrimaryID, want[d.ID])
		}
		if d.Reason == "" || !strings.Contains(d.Reason, "police.tn.gov.in") {
			t.Errorf("unit %d: reason must cite the source, got %q", d.ID, d.Reason)
		}
	}
	if !strings.Contains(got[0].Reason, "70027261") || !strings.Contains(got[0].Reason, "70000523") {
		t.Errorf("reason must keep both official org IDs traceable: %q", got[0].Reason)
	}
}

func TestDuplicateUnitsTieBreak(t *testing.T) {
	// Equal rosters: more stations wins, then the oldest (lowest) org ID.
	got := DuplicateUnits([]UnitRef{
		{ID: 2, OrgID: "70027258", Name: "THENI", UnitType: "District", Officers: 1, Stations: 0},
		{ID: 1, OrgID: "70000543", Name: "THENI", UnitType: "District", Officers: 1, Stations: 0},
	})
	if len(got) != 1 || got[0].ID != 2 || got[0].PrimaryID != 1 {
		t.Fatalf("lowest org id should be kept: %+v", got)
	}
	got = DuplicateUnits([]UnitRef{
		{ID: 1, OrgID: "70000543", Name: "THENI", UnitType: "District", Officers: 1},
		{ID: 2, OrgID: "70027258", Name: "THENI", UnitType: "District", Officers: 1, Stations: 3},
	})
	if len(got) != 1 || got[0].ID != 1 || got[0].PrimaryID != 2 {
		t.Fatalf("office with stations should be kept: %+v", got)
	}
	if DuplicateUnits(nil) != nil {
		t.Fatal("no units → no duplicates")
	}
}
