package policedata

import "testing"

func TestPlausibleDesignation(t *testing.T) {
	const igp = "INSPECTOR GENERAL OF POLICE"
	cases := []struct {
		desig, posting, want string
		corrected            bool
	}{
		{igp, "AWPS  THIRUTHURAIPOONDI", "INSPECTOR OF POLICE", true},
		{igp, "MUTHUPETTAI", "INSPECTOR OF POLICE", true},
		{igp, "IS - FLOWER BAZZAR", "INSPECTOR OF POLICE", true},
		{igp, "TIW - KOLATHUR", "INSPECTOR OF POLICE", true},
		{igp, "SP FPB", "SUPERINTENDENT OF POLICE", true},
		{igp, "ADSP FPB", "ADDITIONAL SUPERINTENDENT OF POLICE", true},
		{igp, "DCP HIGH COURT SECURITY", "DEPUTY COMMISSIONER OF POLICE", true},
		{igp, "ADDL COP TRAFFIC", igp, false},
		{igp, "JCOP HQRS CHENNAI CITY", igp, false},
		{igp, "ADDL. COP L&O NORTH", igp, false},
		{igp, "COIMBATORE CITY", igp, false},
		{igp, "SCS NOTH ZONE", igp, false},
		{igp, "JC IS", igp, false},
		{igp, "", igp, false},
		{"ADDITIONAL DIRECTOR GENERAL OF POLICE", "NEELANKARAI", "INSPECTOR OF POLICE", true},
		{"INSPECTOR OF POLICE", "MUTHUPETTAI", "INSPECTOR OF POLICE", false},
		{"SUPERINTENDENT OF POLICE", "SP OFFICE", "SUPERINTENDENT OF POLICE", false},
	}
	for _, c := range cases {
		got, corr := PlausibleDesignation(c.desig, c.posting)
		if got != c.want || corr != c.corrected {
			t.Errorf("PlausibleDesignation(%q,%q) = %q,%v; want %q,%v", c.desig, c.posting, got, corr, c.want, c.corrected)
		}
	}
}

func TestRankOrderDIGBeforeIGP(t *testing.T) {
	if r := RankOrder("DEPUTY INSPECTOR GENERAL OF POLICE"); r != 4 {
		t.Fatalf("DIG rank = %d, want 4", r)
	}
	if r := RankOrder("INSPECTOR GENERAL OF POLICE"); r != 3 {
		t.Fatalf("IGP rank = %d, want 3", r)
	}
}
