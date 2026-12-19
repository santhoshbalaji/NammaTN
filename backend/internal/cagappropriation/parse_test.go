package cagappropriation

import (
	"strings"
	"testing"
)

// fixture copies the real 2024-25 layout (pdftotext -layout): a summary with
// two grants and a debt appropriation, then each grant's opening table —
// including Finance's quirks (a stray ")" after Charged, "LOANSLoans…" run
// together, and a supplementary-only Contingency Fund block).
const fixture = "                                   SUMMARY OF\n" +
	"1. State Legislature        Voted        83,84,51          ..           1,02,87        66,60,42              ..          89,87\n" +
	"\n" +
	"                          Charged           88,98          ..              ..              75,92             ..           ..\n" +
	"16. Finance Department         Voted     22,06,58,38     1,50,20,06      4,57,33,23    21,22,45,26         48,12,50    4,20,62,30\n" +
	"                             Charged            8,65           ..             ..               8,49            ..           ..\n" +
	"   Debt Charges                    Voted            ..                 ..                 ..               ..                 ..               ..\n" +
	"                                 Charged     6,36,35,22,36             ..                 ..        6,01,70,86,19             ..               ..\n" +
	"                   Total Voted         1,00,00,00          ..        ..   ..   ..   ..\n" +
	"                   Grand Total         65,92,66,288        15,02,006      45,83,610      62,36,07,628          4,81,250    42,15,217\n" +
	"\f                                       Grant No.1 - State Legislature\n" +
	"REVENUE\n" +
	" 2011 Parliament / State / Union Territory\n" +
	"Voted\n" +
	"Original                        83,84,42\n" +
	"Supplementary                           9                       83,84,51               66,60,42            (-)17,24,09\n" +
	"Amount surrendered during the year (March2025 )                                                               17,21,81\n" +
	"Charged\n" +
	"Original                           57,18\n" +
	"Supplementary                      31,80                              88,98               75,92                 (-)13,06\n" +
	"LOANS\n" +
	"Voted\n" +
	"Original                        1,00,00\n" +
	"Supplementary                      2,87                          1,02,87                  89,87                 (-)13,00\n" +
	"Amount surrendered during the year (March 2025 )                                                                   13,00\n" +
	"Notes and Comments -\n" +
	"Original works                    12,00\n" +
	"\f                                     Grant No.1 - State Legislature - Concld.\n" +
	"\f                              Grant No.16 - Finance Department\n" +
	"REVENUE\n" +
	"Voted\n" +
	"Original                     17,14,15,10\n" +
	"Supplementary                 4,92,43,28         22,06,58,38        21,22,45,26              (-)84,13,12\n" +
	"Amount surrendered during the year (March2025                                                ( ) 83,67,05\n" +
	"Charged                                       )\n" +
	"Original                               20\n" +
	"Supplementary                        8,45               8,65               8,49                     (-)16\n" +
	"CAPITAL\n" +
	"Voted\n" +
	"Original                     1,50,20,03\n" +
	"Supplementary                         3                   1,50,20,06        48,12,50        (-)1,02,07,56\n" +
	"LOANSLoans to Government Servants,\n" +
	" Voted\n" +
	" Original                     1,07,33,22\n" +
	" Supplementary                         1              1,07,33,23            70,62,30         (-)36,70,93\n" +
	" 7999 Appropriation to the Contingency Fund\n" +
	"  Supplementary              3,50,00,00                   3,50,00,00      3,50,00,00               ..\n" +
	"Note -\n" +
	"\f                                       Debt Charges (All Charged)\n" +
	"REVENUE\n" +
	"Charged\n" +
	"Original                   6,36,34,26,76\n" +
	"Supplementary                      95,60        6,36,35,22,36               6,01,70,86,19         (-)34,64,36,17\n" +
	"Amount surrendered during the year (March2025 )                                                       34,64,21,04\n" +
	"Notes and Comments -\n"

func TestParse(t *testing.T) {
	acc, err := Parse(fixture)
	if err != nil {
		t.Fatal(err)
	}
	if len(acc.Grants) != 3 {
		t.Fatalf("grants = %d, want 3", len(acc.Grants))
	}
	g1 := acc.Grants[0]
	if g1.Key != "1" || g1.Number != 1 || g1.Name != "State Legislature" || g1.Page != 2 || len(g1.Lines) != 3 {
		t.Fatalf("grant 1 = %+v", g1)
	}
	if l := g1.Lines[0]; l.Section != SectionRevenue || l.Kind != KindVoted || l.Original != 838442 || l.Supplementary != 9 ||
		l.Provision != 838451 || l.Actual != 666042 || l.Saving != 172409 || l.Surrendered == nil || *l.Surrendered != 172181 {
		t.Errorf("grant 1 voted revenue = %+v", l)
	}
	if l := g1.Lines[1]; l.Kind != KindCharged || l.Surrendered != nil || l.Saving != 1306 {
		t.Errorf("grant 1 charged revenue = %+v", l)
	}
	fin := acc.Grants[1]
	var loan *Line
	for i := range fin.Lines {
		if fin.Lines[i].Section == SectionLoan {
			loan = &fin.Lines[i]
		}
	}
	// Loans to staff + the Contingency Fund appropriation are summed.
	if loan == nil || loan.Provision != 4573323 || loan.Actual != 4206230 || loan.Original != 1073322 || loan.Supplementary != 3500001 {
		t.Errorf("finance loans = %+v", loan)
	}
	debt := acc.Grants[2]
	if debt.Key != KeyDebtCharges || debt.Number != 0 || len(debt.Lines) != 1 || debt.Lines[0].Kind != KindCharged {
		t.Errorf("debt charges = %+v", debt)
	}
}

func TestParseRejectsMismatch(t *testing.T) {
	// A grant account that disagrees with the summary must fail, not produce
	// a snapshot.
	bad := strings.Replace(fixture, "Supplementary                           9                       83,84,51               66,60,42",
		"Supplementary                           9                       83,84,51               66,60,43", 1)
	if _, err := Parse(bad); err == nil || !strings.Contains(err.Error(), "does not match summary") {
		t.Fatalf("err = %v, want a summary mismatch", err)
	}
	// So must a summary that no longer adds up to the Grand Total.
	bad = strings.Replace(fixture, "Grand Total         65,92,66,288", "Grand Total         65,92,66,289", 1)
	if _, err := Parse(bad); err == nil || !strings.Contains(err.Error(), "Grand Total") {
		t.Fatalf("err = %v, want a Grand Total mismatch", err)
	}
}

func TestAmount(t *testing.T) {
	for in, want := range map[string]int64{"..": 0, "Nil": 0, "1,02,87": 10287, "(-)17,24,09": -172409, "(+)5": 5, "6": 6} {
		if got, err := amount(in); err != nil || got != want {
			t.Errorf("amount(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
}
