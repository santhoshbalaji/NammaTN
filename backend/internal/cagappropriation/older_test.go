package cagappropriation

import (
	"strings"
	"testing"
)

// sh encodes text the way the broken font of the 2018-19 to 2020-21
// editions prints it: every glyph 29 code points down (space → 0x03).
func sh(s string) string {
	b := []rune(s)
	for i, r := range b {
		b[i] = r - 29
	}
	return string(b)
}

func TestDecodeShifted(t *testing.T) {
	for in, want := range map[string]string{
		sh("Amount surrendered during the year"):                      "Amount surrendered during the year",
		"Supplementary        " + sh("3,12,20"):                       "Supplementary        3,12,20",
		"Agriculture   Charged   5,0" + sh("3") + "   ..":             "Agriculture   Charged   5,03   ..", // one amount in two fonts
		"Public Debt - Repayment" + sh(" ") + " " + sh("All Charged"): "Public Debt - Repayment  All Charged",
		sh("Original") + "      2018-19   REVENUE  Voted":             "Original      2018-19   REVENUE  Voted",
		"Supplementary   " + string(rune(0x1e)) + "..   2":            "Supplementary    ..   2", // a stray glyph is dropped
	} {
		if got := decodeShifted(in); got != want {
			t.Errorf("decode(%q) = %q, want %q", in, got, want)
		}
	}
	if shifted("Original   37,35,74,18") {
		t.Error("a normal line is not shifted")
	}
}

func TestCleanName(t *testing.T) {
	for in, want := range map[string]string{
		"Police  Home, Prohibition and Excise Department":                                        "Police (Home, Prohibition and Excise Department)",
		"Tamil Development ETamil Development and Information Department)":                       "Tamil Development (Tamil Development and Information Department)",
		"Tamil Development Tamil Development and Information Department":                         "Tamil Development (Tamil Development and Information Department)",
		"Dairy Development (Animal Husbandry, Dairying and Fisheries Department) -":              "Dairy Development (Animal Husbandry, Dairying and Fisheries Department)",
		"Information and Publicity (Tamil Development and Information Department) - (All voted)": "Information and Publicity (Tamil Development and Information Department)",
		"Information and Publicity  Tamil Development and Information Department  - All Voted":   "Information and Publicity (Tamil Development and Information Department)",
		"State Legislature":                       "State Legislature",
		"Relief on account of Natural Calamities": "Relief on account of Natural Calamities",
	} {
		if got := cleanName(in); got != want {
			t.Errorf("cleanName(%q) = %q, want %q", in, got, want)
		}
	}
}

// olderFixture follows the 2017-18 to 2019-20 layouts: debt appropriations
// numbered 56/57 in the summary and headed "Grant No.56 - …", a negative
// actual, a surrender line wrapped onto the next line, a surrender printed
// without its label, and the net-of-recoveries sentence of the introduction.
const olderFixture = "However, under certain suspense heads (Grant Nos.21, 39 and 40) net budget provision was made.\n" +
	"                                   SUMMARY OF\n" +
	"1. State Legislature        Voted        83,84,51          ..           1,02,87        66,60,42              ..        (-)5,88\n" +
	"56. Debt Charges  All       Charged      6,36,35,22,36     ..           ..             6,01,70,86,19         ..        ..\n" +
	"   Grand Total         6,37,19,06,87        ..      1,02,87      6,02,37,46,61          ..    (-)5,88\n" +
	"\f                     Grant No.1 - State Legislature\n" +
	"\n" +
	"                   Total grant            Actual          Excess (+) /\n" +
	"REVENUE\n" +
	"Voted\n" +
	"Original                        83,84,42\n" +
	"Supplementary                           9                       83,84,51               66,60,42            (-)17,24,09\n" +
	"Amount surrendered during the year (March\n" +
	"                                       2020)                                                               17,21,81\n" +
	"LOANS\n" +
	"Voted\n" +
	"Original                        1,00,00\n" +
	"Supplementary                      2,87                          1,02,87                  (-)5,88                 (-)1,08,75\n" +
	"Notes and Comments -\n" +
	"\f                     Grant No.56 - Debt Charges\n" +
	"REVENUE\n" +
	"Charged\n" +
	"Original                 6,36,35,22,36\n" +
	"Supplementary                      ..          6,36,35,22,36          6,01,70,86,19       (-)34,64,36,17\n" +
	"                                   (March 2020 )                                           34,64,36,17\n" +
	"Notes and Comments -\n"

func TestParseOlderLayout(t *testing.T) {
	acc, err := Parse(olderFixture)
	if err != nil {
		t.Fatal(err)
	}
	if len(acc.Grants) != 2 || acc.Grants[1].Key != KeyDebtCharges || acc.Grants[1].Number != 0 {
		t.Fatalf("grants = %+v", acc.Grants)
	}
	if got := strings.Join(acc.NetBasisGrants, ","); got != "21,39,40" {
		t.Errorf("net basis grants = %s", got)
	}
	g1 := acc.Grants[0]
	if s := g1.Lines[0].Surrendered; s == nil || *s != 172181 {
		t.Errorf("wrapped surrender = %v", s)
	}
	if l := g1.Lines[1]; l.Actual != -588 || l.Saving != 10287+588 {
		t.Errorf("negative actual line = %+v", l)
	}
	if s := acc.Grants[1].Lines[0].Surrendered; s == nil || *s != 34643617 {
		t.Errorf("unlabelled surrender = %v", s)
	}
}

// oldestFixture follows the 2009-10 to 2011-12 layouts: grant numbers
// printed "1 State …" and "51 . Relief …" in the summary, "Grand Total:",
// debt appropriations numbered 53/54 and headed "(All Charged)", and an
// all-voted grant whose account prints no Voted line.
const oldestFixture = "                                   SUMMARY OF\n" +
	"1 State Legislature      Charged        32,25           ..           ..          25,08            ..         ..\n" +
	"                           Voted     31,22,35           ..           ..       27,99,93            ..         ..\n" +
	"51 . Relief on account   Voted       3,42,19,79          ..           ..     2,86,98,45           ..         ..\n" +
	"53 Debt Charges          Charged     69,27,56,82           ..             ..     68,49,69,49           ..             ..\n" +
	"               Total Charged:        69,27,89,07      ..    ..  68,49,94,57   ..   ..\n" +
	"                   Grand Total:      73,01,31,21      ..    ..  71,64,92,95   ..   ..\n" +
	"\f                           Grant No.       1 - State Legislature\n" +
	"REVENUE\n" +
	"Voted\n" +
	"Original                      31,22,35\n" +
	"Supplementary                       ..          31,22,35          27,99,93          -3,22,42\n" +
	"Amount surrendered during the year(March 2010)                                 3,22,40\n" +
	"Charged\n" +
	"Original                         32,25\n" +
	"Supplementary                       ..             32,25             25,08             -7,17\n" +
	"Amount surrendered during the year                                              Nil\n" +
	"\f       Grant No. 51 - Relief on account of Natural Calamities (All Voted)\n" +
	"     REVENUE\n" +
	"     Original                         2,50,01,91\n" +
	"     Supplementary                     92,17,88              3,42,19,79             2,86,98,45              -55,21,34\n" +
	"     Amount surrendered during the year(March 2010)                                                          56,66,73\n" +
	"\f                  Grant No. 53 - Debt Charges (All Charged)\n" +
	"REVENUE\n" +
	"Charged\n" +
	"Original                 69,27,56,82\n" +
	"Supplementary                      ..          69,27,56,82          68,49,69,49       -77,87,33\n" +
	"Amount surrendered during the year                                             77,87,33\n"

func TestParseOldestLayout(t *testing.T) {
	acc, err := Parse(oldestFixture)
	if err != nil {
		t.Fatal(err)
	}
	if len(acc.Grants) != 3 || acc.Grants[1].Key != "51" || acc.Grants[2].Key != KeyDebtCharges || acc.Grants[2].Name != "Debt Charges" {
		t.Fatalf("grants = %+v", acc.Grants)
	}
	if l := acc.Grants[1].Lines; len(l) != 1 || l[0].Kind != KindVoted || l[0].Original != 2500191 || *l[0].Surrendered != 566673 {
		t.Errorf("all-voted grant lines = %+v", l)
	}
	if acc.Grants[1].Name != "Relief on account of Natural Calamities" {
		t.Errorf("name = %q", acc.Grants[1].Name)
	}
}

func TestApplyCorrections(t *testing.T) {
	text := "p1 Original 1,0 0\fp2 Original 1,0 0"
	got, err := ApplyCorrections(text, []Correction{{Page: 2, Find: "1,0 0", Replace: "1,00", Why: "image shows 1,00"}})
	if err != nil || got != "p1 Original 1,0 0\fp2 Original 1,00" {
		t.Fatalf("got %q, %v", got, err)
	}
	for _, bad := range []Correction{
		{Page: 2, Find: "absent", Replace: "x", Why: "w"},
		{Page: 3, Find: "p", Replace: "x", Why: "w"},
		{Page: 1, Find: "p1", Replace: "x"},
	} {
		if _, err := ApplyCorrections(text, []Correction{bad}); err == nil {
			t.Errorf("correction %+v applied, want an error", bad)
		}
	}
}
