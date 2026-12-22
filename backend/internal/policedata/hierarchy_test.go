package policedata

import "testing"

func division(t *testing.T, h UnitHierarchy, name string) HierarchyDivision {
	t.Helper()
	for _, d := range h.Divisions {
		if d.Name == name {
			return d
		}
	}
	t.Fatalf("no division %q in %+v", name, h.Divisions)
	return HierarchyDivision{}
}

func TestBuildUnitHierarchyDistrict(t *testing.T) {
	const sp, addl, dsp = "SUPERINTENDENT OF POLICE", "ADDITIONAL SUPERINTENDENT OF POLICE", "DEPUTY SUPERINTENDENT OF POLICE"
	h := BuildUnitHierarchy("ARIYALUR", []UnitPost{
		{Post: sp, Place: "Ariyalur", Holder: "Officer A"},
		{Post: addl, Place: "Ariyalur", Vacant: true},
		{Post: dsp, Place: "Ariyalur", Holder: "Officer B"},
		{Post: dsp, Place: "Jayankondam", Vacant: true},
		{Post: "Station House Officer", Place: "Ariyalur Town", SubDivision: "ARIYALUR", Station: true, Holder: "Officer C"},
		{Post: "Station House Officer", Place: "Jeyamkondam", SubDivision: "JEYAMKONDAM", Station: true},
		{Post: "Station House Officer", Place: "PEW-Ariyalur", SubDivision: "PEW", Station: true, Holder: "Officer D"},
	})
	if h.PostCount != 7 || h.VacantCount != 2 || h.StationCount != 3 || len(h.Levels) != 2 || h.HeadVacant() {
		t.Fatalf("counts: %+v", h)
	}
	if len(h.Divisions) != 3 || h.Divisions[2].Name != "Prohibition Enforcement Wing (PEW)" || !h.Divisions[2].Special {
		t.Fatalf("divisions: %+v", h.Divisions)
	}
	// The officer table and the station heading spell it differently.
	j := h.Divisions[1]
	if len(j.Officers) != 1 || !j.Officers[0].Vacant || len(j.Stations) != 1 || j.Stations[0].Officer != "" || j.Stations[0].Vacant {
		t.Errorf("Jeyamkondam: %+v", j)
	}
}

func TestBuildUnitHierarchyHeadVacant(t *testing.T) {
	h := BuildUnitHierarchy("X", []UnitPost{{Post: "SUPERINTENDENT OF POLICE", Place: "X", Vacant: true}})
	if !h.HeadVacant() {
		t.Error("vacant SP post not reported")
	}
	if h = BuildUnitHierarchy("X", []UnitPost{{Post: "ADDITIONAL SUPERINTENDENT OF POLICE", Vacant: true}}); h.HeadVacant() {
		t.Error("a vacant Addl. SP is not a vacant head")
	}
}

// Tiruppur City lists its stations under the Deputy Commissioners' halves.
func TestBuildUnitHierarchyCityHalves(t *testing.T) {
	h := BuildUnitHierarchy("TIRUPPUR CITY", []UnitPost{
		{Post: "DEPUTY COMMISSIONER OF POLICE", Place: "North , Tiruppur City", Holder: "Officer A"},
		{Post: "DEPUTY COMMISSIONER OF POLICE", Place: "South, Tiruppur City", Holder: "Officer B"},
		{Post: "ASSISTANT COMMISSIONER OF POLICE", Place: "CCB", Holder: "Officer C"},
		{Post: "Station House Officer", Place: "Tiruppur North", SubDivision: "NORTH RANGE", Station: true},
		{Post: "Station House Officer", Place: "CCB", SubDivision: "AC CCB", Station: true},
	})
	n := division(t, h, "NORTH")
	if len(n.Officers) != 1 || n.Officers[0].Name != "Officer A" {
		t.Errorf("north: %+v", n)
	}
	if c := division(t, h, "Central Crime Branch (CCB)"); len(c.Officers) != 1 || len(c.Stations) != 1 {
		t.Errorf("ccb: %+v", c)
	}
	if h.PostCount != 5 {
		t.Errorf("posts %d, want 5: the copied officer is not another post", h.PostCount)
	}
}

func TestPostStationKeys(t *testing.T) {
	a, _ := PostStationKeys("AWPS-Ambur")
	b, _ := PostStationKeys("Ambur AWPS")
	if a == "" || a != b {
		t.Errorf("all-women station either way round: %q, %q", a, b)
	}
	if c, _ := PostStationKeys("Ambur"); c == a {
		t.Error("the law and order station matches the all-women one")
	}
}
