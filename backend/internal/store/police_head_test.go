package store

import (
	"testing"

	"nammatn/backend/internal/policedata"
)

func TestPickHeadOfWing(t *testing.T) {
	roster := func(pairs ...string) []PoliceOfficer {
		var out []PoliceOfficer
		for i := 0; i < len(pairs); i += 2 {
			out = append(out, PoliceOfficer{Name: pairs[i], Designation: pairs[i+1], RankOrder: policedata.RankOrder(pairs[i+1])})
		}
		return out
	}
	for name, c := range map[string]struct {
		officers []PoliceOfficer
		want     string
	}{
		"ADGP over SP":            {roster("I. Eswaran", "SP, TN Commando Force", "Najmul Hoda", "ADGP Operations"), "Najmul Hoda"},
		"vacant top post":         {roster("Vacant", "ADGP", "D. Magesh Kumar", "DIG"), "D. Magesh Kumar"},
		"peers have no head":      {roster("A", "DSP, Ariyalur", "B", "DSP, Karur"), ""},
		"lone director":           {roster("B. Maheswari, IAS", "Director"), "B. Maheswari, IAS"},
		"a phone line is no head": {roster("Control Room", "-", "K", "CHENNAI POLICE HOSPITAL"), ""},
	} {
		got := ""
		if h := pickHead("Special Unit", c.officers); h != nil {
			got = h.Name
		}
		if got != c.want {
			t.Errorf("%s: head = %q, want %q", name, got, c.want)
		}
	}
	// A district keeps its rule: the SP, never a stray range officer.
	if h := pickHead("District", roster("X", "INSPECTOR GENERAL OF POLICE", "Y", "SUPERINTENDENT OF POLICE")); h == nil || h.Name != "Y" {
		t.Errorf("district head = %+v", h)
	}
}
