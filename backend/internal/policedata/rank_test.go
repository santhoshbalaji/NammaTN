package policedata

import "testing"

// The Contact Us pages of wings and Police Headquarters word posts with rank
// abbreviations; districts and cities write them out in full.
func TestRankReadsBothWordings(t *testing.T) {
	for d, want := range map[string]struct {
		order int
		abbr  string
	}{
		"DGP/ Head of Police Force,":            {1, "DGP"},
		"ADGP Operations":                       {2, "ADGP"},
		"IGP, SIC II":                           {3, "IGP"},
		"IGP/ Addl.Director":                    {3, "IGP"},
		"DIGP Vellore":                          {4, "DIG"},
		"DIG, Small Arms":                       {4, "DIG"},
		"Addl COP Hqrs":                         {6, "Addl. CP"},
		"SIC SP I":                              {7, "SP"},
		"SP, TN Commando Force":                 {7, "SP"},
		"AIG Law and Order":                     {7, "AIG"},
		"Assistant IGP":                         {7, "AIG"},
		"ASSISTANT INSPECTOR GENERAL OF POLICE": {7, "AIG"},
		"Commandant, V Battalion":               {7, "Commandant"},
		"ADSP Corecell":                         {8, "Addl. SP"},
		"DC CHENNAI CITY":                       {10, "DCP"},
		"DSP, Thanjavur":                        {11, "DSP"},
		"ACP Salem City":                        {12, "ACP"},
		"INSPECTOR GENERAL OF POLICE":           {3, "IGP"},
		"DEPUTY SUPERINTENDENT OF POLICE":       {11, "DSP"},
		"Station House Officer":                 {99, ""},
		"The Appellate Authority":               {99, ""},
		"Public Information Officer":            {99, ""},
		"Director":                              {99, ""},
		"-":                                     {99, ""},
	} {
		if got := RankOrder(d); got != want.order {
			t.Errorf("RankOrder(%q) = %d, want %d", d, got, want.order)
		}
		if got := RankAbbr(d); got != want.abbr {
			t.Errorf("RankAbbr(%q) = %q, want %q", d, got, want.abbr)
		}
	}
	// An abbreviated wing post is never "corrected" to a station inspector.
	if d, fixed := PlausibleDesignation("IGP Crime", "Crime"); fixed {
		t.Errorf("IGP Crime became %q", d)
	}
}
