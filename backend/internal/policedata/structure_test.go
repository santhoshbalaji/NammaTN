package policedata

import "testing"

func TestRankAbbr(t *testing.T) {
	cases := map[string]string{
		"DIRECTOR GENERAL OF POLICE":               "DGP",
		"ADDITIONAL DIRECTOR GENERAL OF POLICE":    "ADGP",
		"INSPECTOR GENERAL OF POLICE":              "IGP",
		"DEPUTY INSPECTOR GENERAL OF POLICE":       "DIG",
		"COMMISSIONER OF POLICE":                   "CP",
		"ADDITIONAL DEPUTY COMMISSIONER OF POLICE": "Addl. DCP",
		"DEPUTY COMMISSIONER OF POLICE":            "DCP",
		"ASSISTANT COMMISSIONER OF POLICE":         "ACP",
		"SUPERINTENDENT OF POLICE":                 "SP",
		"ADDITIONAL SUPERINTENDENT OF POLICE":      "Addl. SP",
		"ASSISTANT SUPERINTENDENT OF POLICE":       "ASP",
		"DEPUTY SUPERINTENDENT OF POLICE":          "DSP",
		"CIRCLE INSPECTOR":                         "CI",
		"INSPECTOR OF POLICE":                      "Insp.",
		"SUB INSPECTOR OF POLICE":                  "SI",
		"SPECIAL SUB INSPECTOR OF POLICE (SSI)":    "SSI",
		"HEAD CONSTABLE":                           "HC",
		"HEAD CONSTABLE (AR)":                      "HC",
		"POLICE CONSTABLE GRADE I":                 "PC Gr.I",
		"POLICE CONSTABLE GRADE II":                "PC Gr.II",
	}
	for in, want := range cases {
		if got := RankAbbr(in); got != want {
			t.Errorf("RankAbbr(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestClassifyWing(t *testing.T) {
	type want struct {
		unitType string
		category string
		abbr     string
	}
	cases := []struct {
		name    string
		matched bool
		w       want
	}{
		{"CBCID - CYBER CELL", false, want{"Special Unit", "crime_branch", "CB-CID"}},
		{"CHENNAI CCB", false, want{"Special Unit", "central_crime_branch", "CCB"}},
		{"AVADI CITY CCB", false, want{"Special Unit", "central_crime_branch", "CCB"}},
		{"IS AVADI CITY", false, want{"Special Unit", "internal_security", "IS"}},
		{"IS - I", false, want{"Special Unit", "internal_security", "IS"}},
		{"CHENNAI CITY", false, want{"City", "commissionerate", ""}},
		{"TRICHY CITY", false, want{"City", "commissionerate", ""}},
		{"CHENNAI PEW EAST", false, want{"Special Unit", "prohibition", "PEW"}},
		{"CSCID - CHENNAI", false, want{"Special Unit", "civil_supplies", "CSCID"}},
		{"CSGCID - NAGAPATTINAM", false, want{"Special Unit", "coastal", "CSG-CID"}},
		{"EOW", false, want{"Special Unit", "economic_offences", "EOW"}},
		{"GRP CHENNAI", false, want{"Special Unit", "railway", "GRP"}},
		{"NIB - CID", false, want{"Special Unit", "narcotics", "NIB-CID"}},
		{"Q-BRANCH CID", false, want{"Special Unit", "intelligence", "Q"}},
		{"SBCID SP 1", false, want{"Special Unit", "special_branch", "SB-CID"}},
		{"SP OCIU", false, want{"Special Unit", "organised_crime", "OCIU"}},
		{"ANTI TERRORISM SQUAD - I", false, want{"Special Unit", "anti_terrorism", "ATS"}},
		{"CCD I", false, want{"Special Unit", "city_crime", "CCD"}},
		{"DSP - THANJAVUR", false, want{"Special Unit", "sub_division", "DSP"}},
		{"CWC", false, want{"Special Unit", "other", "CWC"}},
		{"IPREC", false, want{"Special Unit", "other", "IPREC"}},
		{"NAMAKKAL", true, want{"District", "district", ""}},
	}
	for _, c := range cases {
		got := ClassifyWing(c.name, c.matched)
		if got.UnitType != c.w.unitType || got.Category != c.w.category || got.Abbr != c.w.abbr {
			t.Errorf("ClassifyWing(%q,%v) = {%q,%q,%q}, want {%q,%q,%q}",
				c.name, c.matched, got.UnitType, got.Category, got.Abbr, c.w.unitType, c.w.category, c.w.abbr)
		}
	}
	// CCD/CWC/IPREC must NOT assert an expansion.
	for _, n := range []string{"CCD I", "CWC", "IPREC"} {
		if ClassifyWing(n, false).DisplayName != "" {
			t.Errorf("ClassifyWing(%q) should leave DisplayName empty (unconfirmed)", n)
		}
	}
}

func TestZoneForDistrict(t *testing.T) {
	cases := map[string]string{
		"Namakkal":        "West",
		"Chennai":         "North",
		"Madurai":         "South",
		"Thanjavur":       "Central",
		"Trichy":          "Central",
		"Tiruchirappalli": "Central",
		"The Nilgiris":    "West",
		"Kanniyakumari":   "South",
	}
	for in, wantZone := range cases {
		if got := ZoneForDistrict(in); got != wantZone {
			t.Errorf("ZoneForDistrict(%q) = %q, want %q", in, got, wantZone)
		}
	}
}
