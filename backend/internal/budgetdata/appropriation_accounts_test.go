package budgetdata

import (
	"fmt"
	"regexp"
	"strings"
	"testing"

	"nammatn/backend/internal/cagappropriation"
)

func TestAppropriationSnapshot2024_25(t *testing.T) {
	years, err := AppropriationYears()
	if err != nil {
		t.Fatal(err)
	}
	if len(years) == 0 || years[0] != "2024-25" {
		t.Fatalf("years = %v, want 2024-25 first", years)
	}
	s, ok, err := Appropriation("2024-25")
	if err != nil || !ok {
		t.Fatalf("2024-25: ok=%v err=%v", ok, err)
	}
	if !strings.HasPrefix(s.SourceURL, "https://cag.gov.in/") {
		t.Errorf("source %q is not cag.gov.in", s.SourceURL)
	}
	// Grants 1–55 plus the two all-charged debt appropriations.
	if len(s.Grants) != 57 {
		t.Fatalf("grants = %d, want 57", len(s.Grants))
	}
	for n := 1; n <= 55; n++ {
		if _, ok := s.Grant(fmt.Sprint(n)); !ok {
			t.Errorf("grant %d missing", n)
		}
	}
	// The snapshot adds up to CAG's printed Grand Total, section by section.
	sum := map[string][2]int64{}
	for _, g := range s.Grants {
		for _, l := range g.Lines {
			v := sum[l.Section]
			v[0] += l.Provision
			v[1] += l.Actual
			sum[l.Section] = v
			if l.Saving != l.Provision-l.Actual || l.Original+l.Supplementary != l.Provision {
				t.Errorf("grant %s %s %s: inconsistent line %+v", g.Key, l.Section, l.Kind, l)
			}
		}
	}
	for sec, v := range sum {
		if v[0] != s.GrandTotal.Provision[sec] || v[1] != s.GrandTotal.Actual[sec] {
			t.Errorf("%s: snapshot %d/%d vs Grand Total %d/%d", sec, v[0], v[1], s.GrandTotal.Provision[sec], s.GrandTotal.Actual[sec])
		}
	}
	// CAG's own figures for grant 1 (printed p. 1): voted revenue
	// 83,84,42 + 9 = 83,84,51, actual 66,60,42, surrendered 17,21,81.
	g1, _ := s.Grant("1")
	l := g1.Lines[0]
	if l.Original != 838442 || l.Supplementary != 9 || l.Actual != 666042 || l.Surrendered == nil || *l.Surrendered != 172181 || g1.Page != 33 {
		t.Errorf("grant 1 voted revenue = %+v (page %d)", l, g1.Page)
	}
}

func TestEveryRegistryGrantIsInTheAccounts(t *testing.T) {
	reg, err := DepartmentDocuments()
	if err != nil {
		t.Fatal(err)
	}
	s, _, err := Appropriation("2024-25")
	if err != nil {
		t.Fatal(err)
	}
	owned := map[string]bool{}
	for _, d := range reg.Departments {
		for _, k := range reg.GrantKeysFor(d.Slug) {
			if _, ok := s.Grant(k); !ok {
				t.Errorf("%s: grant %s not in the 2024-25 accounts", d.Slug, k)
			}
			owned[k] = true
		}
	}
	// Every grant belongs to some department, so none is invisible on the
	// department pages.
	for _, g := range s.Grants {
		if !owned[g.Key] {
			t.Errorf("grant %s (%s) belongs to no department", g.Key, g.Name)
		}
	}
	if got := reg.GrantKeysFor("finance"); strings.Join(got, ",") != "16,50,debt-charges,public-debt-repayment" {
		t.Errorf("finance grant keys = %v", got)
	}
	if got := reg.GrantKeysFor("no-such-department"); got != nil {
		t.Errorf("unknown department keys = %v, want nil", got)
	}
}

// Every edition on file adds up to CAG's printed Grand Total, keeps its lines
// consistent and names the grants it prints net of recoveries.
var noSurrenderPrinted = map[string]bool{
	"2009-10/41/" + cagappropriation.SectionCapital: true,
	"2009-10/22/" + cagappropriation.SectionLoan:    true, // printed p. 142
	"2009-10/42/" + cagappropriation.SectionCapital: true, // printed p. 247
	"2010-11/41/" + cagappropriation.SectionCapital: true, // printed p. 221
}

func TestEveryAppropriationEditionAddsUp(t *testing.T) {
	years, err := AppropriationYears()
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"2024-25", "2023-24", "2022-23", "2021-22", "2020-21", "2019-20", "2018-19", "2017-18",
		"2016-17", "2015-16", "2014-15", "2013-14", "2012-13", "2011-12", "2010-11", "2009-10"}
	scanned := map[string]bool{"2012-13": true, "2013-14": true, "2015-16": true, "2022-23": true, "2023-24": true}
	if strings.Join(years, " ") != strings.Join(want, " ") {
		t.Fatalf("years = %v, want %v", years, want)
	}
	for _, y := range years {
		s, _, _ := Appropriation(y)
		if !strings.HasPrefix(s.SourceURL, "https://cag.gov.in/uploads/") || !strings.HasPrefix(s.ListingURL, "https://cag.gov.in/") {
			t.Errorf("%s: source %q listing %q", y, s.SourceURL, s.ListingURL)
		}
		if s.ReadByOCR != scanned[y] {
			t.Errorf("%s: readByOcr = %v (only the scanned editions are read by OCR)", y, s.ReadByOCR)
		}
		if s.Transcribed != (y == "2014-15") {
			t.Errorf("%s: transcribed = %v (only 2014-15 was typed from the page images)", y, s.Transcribed)
		}
		if strings.Join(s.NetBasisGrants, ",") != "21,39,40" {
			t.Errorf("%s: net basis grants %v", y, s.NetBasisGrants)
		}
		sum := map[string][2]int64{}
		for _, g := range s.Grants {
			if g.Name == "" || strings.Contains(g.Name, "  ") || strings.Count(g.Name, "(") != strings.Count(g.Name, ")") {
				t.Errorf("%s grant %s: name %q", y, g.Key, g.Name)
			}
			for _, l := range g.Lines {
				v := sum[l.Section]
				v[0] += l.Provision
				v[1] += l.Actual
				sum[l.Section] = v
				if l.Saving != l.Provision-l.Actual || l.Original+l.Supplementary != l.Provision {
					t.Errorf("%s grant %s: inconsistent line %+v", y, g.Key, l)
				}
				// Blocks CAG printed without a surrender line (checked on the
				// page images): 2009-10 grant 41 capital lost its
				// supplementary, total and surrender lines (the figures come
				// from the summary); the others end at the foot of a page and
				// the next page starts with the notes. No surrender is
				// recorded for them.
				if l.Saving > 0 && l.Surrendered == nil && !noSurrenderPrinted[y+"/"+g.Key+"/"+l.Section] {
					t.Errorf("%s grant %s %s %s: unspent but no surrender line read", y, g.Key, l.Section, l.Kind)
				}
			}
		}
		for sec, v := range sum {
			if v[0] != s.GrandTotal.Provision[sec] || v[1] != s.GrandTotal.Actual[sec] {
				t.Errorf("%s %s: snapshot %d/%d vs Grand Total %d/%d", y, sec, v[0], v[1], s.GrandTotal.Provision[sec], s.GrandTotal.Actual[sec])
			}
		}
		keys := []string{"1", "22", "51", cagappropriation.KeyDebtCharges, cagappropriation.KeyDebtRepayment}
		if y >= "2011-12" {
			// Grants 52 (differently abled), 53 (special programme
			// implementation) and 54 (forests, split from grant 15) were
			// first voted in 2011-12.
			keys = append(keys, "52", "53", "54")
		}
		for _, k := range keys {
			if _, ok := s.Grant(k); !ok {
				t.Errorf("%s: grant %s missing", y, k)
			}
		}
	}
	// 2023-24 was read by OCR; CAG's figures for grant 19 (Health, printed
	// p. 108 = PDF p. 140): voted revenue 1,75,25,38,15 + 5,78,79,07, actual
	// 1,70,83,06,67, surrendered 9,32,88,97.
	{
		s, _, _ := Appropriation("2023-24")
		g, _ := s.Grant("19")
		l := g.Lines[0]
		if g.Page != 140 || l.Original != 175253815 || l.Supplementary != 5787907 || l.Actual != 170830667 ||
			l.Surrendered == nil || *l.Surrendered != 9328897 {
			t.Errorf("2023-24 grant 19 = p.%d %+v", g.Page, l)
		}
	}
	// CAG's figures for one grant of each older edition (voted revenue, as
	// printed on the grant's opening page).
	for _, c := range []struct {
		year, key                       string
		page                            int
		orig, supp, actual, surrendered int64
	}{
		// Police, printed p. 142.
		{"2009-10", "22", 149, 27_06_34_67, 10_73_33, 24_53_66_73, 2_98_84_56},
		// Health, printed p. 114 (the charged block beside it is overprinted
		// and was corrected from the summary and the notes).
		{"2010-11", "19", 118, 38_79_07_50, 6_18_84_75, 43_90_53_60, 57_80_20},
		// School Education, printed p. 315.
		{"2011-12", "43", 320, 1_29_19_90_93, 3_76_73_26, 1_26_50_64_34, 4_83_26_02},
		// School Education, printed p. 223 (scanned; OCR).
		{"2012-13", "43", 252, 1_42_51_04_32, 53, 1_37_34_58_35, 5_24_41_33},
		// Health and Family Welfare, printed p. 74 (scanned; OCR).
		{"2013-14", "19", 112, 62_65_94_58, 6_12_63, 59_73_35_12, 2_61_82_95},
		// Police, printed p. 139 (72-ppi scan; tables transcribed from the
		// page images).
		{"2014-15", "22", 174, 44_15_62_77, 5_43_27_02, 47_15_53_78, 3_19_73_60},
		// Police, printed p. 98 (scanned; OCR).
		{"2015-16", "22", 128, 50_08_12_18, 4_30_86_94, 49_30_34_71, 4_00_61_28},
		// Municipal Administration and Water Supply, printed p. 194.
		{"2016-17", "34", 223, 69_53_95_79, 2_98_72_54, 70_50_36_95, 2_74_06_11},
	} {
		s, _, _ := Appropriation(c.year)
		g, _ := s.Grant(c.key)
		if len(g.Lines) == 0 {
			t.Errorf("%s grant %s missing", c.year, c.key)
			continue
		}
		l := g.Lines[0]
		if g.Page != c.page || l.Section != cagappropriation.SectionRevenue || l.Kind != cagappropriation.KindVoted ||
			l.Original != c.orig || l.Supplementary != c.supp || l.Actual != c.actual || l.Surrendered == nil || *l.Surrendered != c.surrendered {
			t.Errorf("%s grant %s = p.%d %+v", c.year, c.key, g.Page, l)
		}
	}
	// 2019-20 is printed in a broken font; CAG's figures for grant 22
	// (Police, printed p. 124): voted revenue 76,45,13,38 + 9,54,35,44,
	// actual 78,02,65,96, surrendered 7,45,36,26.
	s, _, _ := Appropriation("2019-20")
	g, _ := s.Grant("22")
	l := g.Lines[0]
	if g.Name != "Police (Home, Prohibition and Excise Department)" || g.Page != 158 || l.Original != 76451338 ||
		l.Supplementary != 9543544 || l.Actual != 78026596 || l.Surrendered == nil || *l.Surrendered != 7453626 {
		t.Errorf("2019-20 grant 22 = %q p.%d %+v", g.Name, g.Page, l)
	}
}

// Department pages attribute grants by number (DepartmentSources.GrantKeysFor
// uses the 2024-25 numbers for every year). That holds only while each
// number keeps its subject, so every edition's printed grant names are pinned
// here: a renumbering in a new or older edition fails this test instead of
// silently landing on the wrong department. Renamed departments keep their
// grant ("Irrigation" → "Water Resources Department"); in 2009-10 and
// 2010-11 grant 15 is the whole Environment and Forests Department, before
// Forests became grant 54 — both belong to the environment-forests page.
func TestGrantNumbersKeepTheirSubject(t *testing.T) {
	subject := map[string]string{
		"1": `State Legislature`, "2": `Governor and Council of Ministers`, "3": `Administration of Justice`,
		"4": `Adi-Dravidar and Tribal Welfare`, "5": `Agriculture`, "6": `(?i)Animal Husbandry`,
		"7": `(?i)Fisheries`, "8": `(?i)Dairy Development`, "9": `Backward Classes`,
		"10": `Commercial Taxes`, "11": `Stamps and Registration`, "12": `Co-operation`,
		"13": `Food and Consumer Protection`, "14": `Energy`,
		"15": `(?i)Environment( and Climate Change| and Forests Department)?$`, "16": `Finance`,
		"17": `Handlooms and Textiles`, "18": `Khadi, Village Industries`, "19": `Health and Family Welfare`,
		"20": `Higher Education`, "21": `Highways`, "22": `Police`, "23": `Fire and Rescue`, "24": `Prisons`,
		"25": `Motor Veh(icles|ilces) Acts`, "26": `Housing and Urban Development`, "27": `Industries`,
		"28": `Information and Publicity`, "29": `Tourism - Art and Culture`, "30": `Stationery and Printing`,
		"31": `Information Technology`, "32": `Labour`, "33": `Law`, "34": `Municipal Administration`,
		"35": `Personnel and Administrative Reforms|Human Resources Management`, "36": `Planning, Development`,
		"37": `Prohibition and Excise`, "38": `Public Department`, "39": `Buildings`,
		"40": `Irrigation|Water Resources`, "41": `Revenue`, "42": `Rural Development`, "43": `School Education`,
		"44": `Micro, Small and Medium Enterprises`, "45": `Social Welfare`, "46": `Tamil Development`,
		"47": `Hindu Religious and Charitable Endowments`, "48": `Transport`, "49": `Youth Welfare`,
		"50": `Pension`, "51": `Relief on account of Natural Calamities`, "52": `Differently Abled`,
		"53": `Special Programme Implementation`, "54": `(?i)^Forests$`, "55": `Natural Resources`,
		cagappropriation.KeyDebtCharges: `^Debt Charges$`, cagappropriation.KeyDebtRepayment: `^Public Debt - Repayment$`,
	}
	years, err := AppropriationYears()
	if err != nil {
		t.Fatal(err)
	}
	for _, y := range years {
		s, _, _ := Appropriation(y)
		for _, g := range s.Grants {
			re, ok := subject[g.Key]
			if !ok {
				t.Errorf("%s: unexpected grant %s (%s)", y, g.Key, g.Name)
				continue
			}
			head := strings.TrimSpace(strings.SplitN(g.Name, "(", 2)[0])
			if !regexp.MustCompile(re).MatchString(head) {
				t.Errorf("%s grant %s is %q, not %s", y, g.Key, g.Name, re)
			}
		}
	}
}
