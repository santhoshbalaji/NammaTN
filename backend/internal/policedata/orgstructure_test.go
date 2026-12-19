package policedata

import (
	"strings"
	"testing"
)

func mustStructure(t *testing.T) OrgStructure {
	t.Helper()
	s, err := Structure()
	if err != nil {
		t.Fatalf("structure: %v", err)
	}
	return s
}

// The dataset matches the counts the 2026-27 note publishes (pages 4-8).
func TestStructureCountsMatchNote(t *testing.T) {
	s := mustStructure(t)
	if s.NoteYear != "2026-27" || !strings.HasPrefix(s.SourceURL, "https://cms.tn.gov.in/") {
		t.Fatalf("source = %q %q", s.NoteYear, s.SourceURL)
	}
	kinds := map[string]int{}
	for _, u := range s.Units {
		kinds[u.Kind]++
	}
	want := map[string]int{"state_hq": 1, "zone": 4, "range": 11, "district": 37, "commissionerate": 9, "railway_district": 2}
	for k, n := range want {
		if kinds[k] != n {
			t.Errorf("%s: got %d, want %d", k, kinds[k], n)
		}
	}
	if s.StrengthTotal != 134667 || s.Counts["sub_divisions"] != 277 {
		t.Errorf("strength %d, sub-divisions %d", s.StrengthTotal, s.Counts["sub_divisions"])
	}
	stations := map[string]int{}
	sum := 0
	for _, st := range s.Stations {
		stations[st.Key] = st.Count
		if st.Key != "marine" {
			sum += st.Count
		}
	}
	if sum != s.StationsTotal || s.StationsTotal != 2050 {
		t.Errorf("station rows add to %d, total %d", sum, s.StationsTotal)
	}
	for k, n := range map[string]int{"law_and_order": 1385, "all_women": 245, "traffic": 290, "railway": 47, "cyber": 54, "marine": 42} {
		if stations[k] != n {
			t.Errorf("stations[%s] = %d, want %d", k, stations[k], n)
		}
	}
}

// Every police district sits under exactly one range, every range under a zone.
func TestEveryDistrictUnderOneRange(t *testing.T) {
	s := mustStructure(t)
	by := map[string]OrgNode{}
	for _, u := range s.Units {
		by[u.Slug] = u
	}
	perRange := map[string]int{}
	names := map[string]bool{}
	for _, u := range s.Units {
		if u.Kind != "district" {
			continue
		}
		if names[u.Name] {
			t.Errorf("district %q listed twice", u.Name)
		}
		names[u.Name] = true
		r := by[u.Parent]
		if r.Kind != "range" || by[r.Parent].Kind != "zone" {
			t.Errorf("district %s: parent %s (%s) → %s", u.Slug, r.Slug, r.Kind, r.Parent)
		}
		perRange[r.Slug]++
		if len(u.RevenueDistricts) != 1 || len(u.DigiGovOrgIDs) == 0 || u.HeadRank != "SP" {
			t.Errorf("district %s: revenue %v, org ids %v, head %q", u.Slug, u.RevenueDistricts, u.DigiGovOrgIDs, u.HeadRank)
		}
	}
	if len(perRange) != 11 {
		t.Errorf("districts spread over %d ranges, want 11", len(perRange))
	}
	// Spot-check the table on pages 6-7.
	for d, r := range map[string]string{"district-ariyalur": "range-tiruchirappalli", "district-kanniyakumari": "range-tirunelveli", "district-the-nilgiris": "range-coimbatore", "district-tirupathur": "range-vellore"} {
		if by[d].Parent != r {
			t.Errorf("%s under %s, want %s", d, by[d].Parent, r)
		}
	}
	if got := s.ChainOf("district-madurai"); len(got) != 3 || got[0].Slug != "tn-police" || got[1].Slug != "zone-south" || got[2].Slug != "range-madurai" {
		t.Errorf("chain of Madurai = %v", got)
	}
}

// Head ranks changed in 2026-27 for these wings (vs 2023-24).
func TestWingHeadRanks2026(t *testing.T) {
	s := mustStructure(t)
	want := map[string]string{"cb-cid": "DGP", "cyber-crime-wing": "DGP", "sjhr": "ADGP", "intelligence": "IGP", "singappen-stf": "IGP", "csg": "IGP"}
	for _, u := range s.Units {
		if r, ok := want[u.Slug]; ok {
			if u.HeadRank != r {
				t.Errorf("%s head %q, want %q", u.Slug, u.HeadRank, r)
			}
			delete(want, u.Slug)
		}
	}
	if len(want) > 0 {
		t.Errorf("missing wings %v", want)
	}
}

// DigiGov organisation IDs map to at most one node each.
func TestDigiGovIDsUnique(t *testing.T) {
	s := mustStructure(t)
	seen := map[string]string{}
	for _, u := range s.Units {
		for _, id := range u.DigiGovOrgIDs {
			if prev, dup := seen[id]; dup {
				t.Errorf("org %s on %s and %s", id, prev, u.Slug)
			}
			seen[id] = u.Slug
		}
	}
}

func TestValidateStructureRejectsBadTree(t *testing.T) {
	s := mustStructure(t)
	bad := s
	bad.Units = append([]OrgNode{}, s.Units...)
	for i, u := range bad.Units {
		if u.Kind == "district" {
			bad.Units[i].Parent = "zone-north" // district directly under a zone
			break
		}
	}
	if err := ValidateStructure(bad); err == nil {
		t.Error("want an error for a district outside a range")
	}
}

func TestOfficialStationSnapshot(t *testing.T) {
	ps, err := OfficialStationLists()
	if err != nil {
		t.Fatal(err)
	}
	s := mustStructure(t)
	slugs := map[string]bool{}
	for _, u := range s.Units {
		slugs[u.Slug] = true
	}
	n := 0
	for _, l := range ps.Lists {
		if !slugs[l.Unit] {
			t.Errorf("list %s → unknown node %s", l.DistOrgID, l.Unit)
		}
		n += len(l.Stations)
	}
	if n < 1000 {
		t.Errorf("only %d official stations in the snapshot", n)
	}
}

func TestStationKey(t *testing.T) {
	cases := map[string]string{
		"B-2 R.S.Puram police station": "RSPURAM",
		"R.S.PURAM":                    "RSPURAM",
		"Awps Jayamkondam":             "AWPS JAYAMKONDAM",
		"AWPS  JAYAMKONDAM":            "AWPS JAYAMKONDAM",
		"C1 Katoor Police Station":     "KATOOR",
		"Peelamedu":                    "PEELAMEDU",
		"T.Palur":                      "TPALUR",
	}
	for in, want := range cases {
		if got := StationKey(in); got != want {
			t.Errorf("StationKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestHeadRankOrder(t *testing.T) {
	for in, want := range map[string]int{"DGP": 1, "DGP/ADGP": 2, "IGP/DIG": 4, "SP": 7, "": 0} {
		if got := HeadRankOrder(in); got != want {
			t.Errorf("HeadRankOrder(%q) = %d, want %d", in, got, want)
		}
	}
}

func TestLooseStationKey(t *testing.T) {
	pairs := [][2]string{
		{"Hasthampatti", "HASTHAMPATTY"}, {"Thevur", "THEVOOR"}, {"Karumalaikoodal", "KARUMALAIKUDAL"},
		{"Sevapet", "SHEVAPET"}, {"Kannankurichi B 8 Police Station", "KANNANKURICHI"},
	}
	for _, p := range pairs {
		if a, b := LooseStationKey(p[0]), LooseStationKey(p[1]); a != b {
			t.Errorf("%q → %q, %q → %q", p[0], a, p[1], b)
		}
	}
	if LooseStationKey("Mettur") == LooseStationKey("Melur") {
		t.Error("distinct names collapsed")
	}
}
