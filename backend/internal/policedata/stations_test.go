package policedata

import "testing"

func TestClassifyStationType(t *testing.T) {
	cases := map[string]string{
		"All Women Police Station, Adyar": StationAllWomen,
		"AWPS Tambaram":                   StationAllWomen,
		"Traffic Investigation Wing":      StationTraffic,
		"Cyber Crime Police Station":      StationCyber,
		"Chennai Central RPF":             StationRailway,
		"Coastal Security Group":          StationCoastal,
		"Armed Reserve Police Line":       StationArmed,
		"Velachery Check Post":            StationOutpost,
		"Mambalam Police Station":         StationLawOrder,
	}
	for name, want := range cases {
		if got := ClassifyStationType(name); got != want {
			t.Errorf("ClassifyStationType(%q) = %q, want %q", name, got, want)
		}
	}
}

func TestStationTypeForCategory(t *testing.T) {
	if got := StationTypeForCategory("women-safety"); got != StationAllWomen {
		t.Errorf("women-safety should prefer all_women, got %q", got)
	}
	if got := StationTypeForCategory("crime-reporting"); got != "" {
		t.Errorf("crime-reporting should have no preferred type, got %q", got)
	}
}

func TestSeedStationsLoads(t *testing.T) {
	s := SeedStations()
	if len(s) < 100 {
		t.Fatalf("expected the embedded OSM snapshot to load many stations, got %d", len(s))
	}
	for i, st := range s {
		if st.Name == "" || st.Lat == 0 || st.Lon == 0 {
			t.Fatalf("seed %d invalid (name/coords): %+v", i, st)
		}
		if st.SourceKey() == "" {
			t.Fatalf("seed %d has empty source key", i)
		}
	}
}
