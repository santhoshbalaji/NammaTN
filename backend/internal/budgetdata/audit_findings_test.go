package budgetdata

import (
	"regexp"
	"strings"
	"testing"
)

func TestAuditFindingsFile(t *testing.T) {
	file, err := AuditFindings()
	if err != nil {
		t.Fatal(err)
	}
	reg, err := DepartmentDocuments()
	if err != nil {
		t.Fatal(err)
	}
	meta := map[string]AuditReport{}
	for _, r := range reg.AuditReports {
		meta[r.ID] = r
	}
	known := map[string]bool{}
	for _, d := range reg.Departments {
		known[d.Slug] = true
	}
	// paragraph rows per report (the first extractor), unchanged by the later kinds
	wantParas := map[string]int{"121536": 6, "121017": 11, "119491": 12, "117577": 12, "114346": 10, "113965": 12, "113963": 14,
		// scanned reports, read by OCR
		"121015": 14, "118796": 8, "115656": 13, "113961": 7, "113962": 11, "113964": 9, "114335": 5}
	// recommendation, conclusion, overview rows per report (extract_more.py)
	wantMore := map[string][3]int{
		"121067": {14, 0, 0}, "119757": {20, 5, 0}, "119744": {18, 4, 0}, "119489": {27, 0, 0},
		"118795": {12, 5, 0}, "118797": {17, 4, 0}, "117921": {16, 4, 0}, "113965": {24, 5, 0}, "113963": {11, 3, 0},
		"123411": {0, 0, 14}, "119773": {15, 0, 17}, "118799": {0, 0, 10},
		"122036": {13, 0, 0}, "121041": {14, 0, 0}, "118794": {11, 0, 0}, "115403": {15, 0, 0}, "sep-sfar": {13, 0, 0},
		// scanned reports, read by OCR (scripts/cag-findings/ocr/more_build.py)
		"114335": {39, 3, 16}, "117576": {13, 6, 0}, "118800": {27, 0, 0}, "119486": {16, 0, 0}, "115657": {16, 0, 0},
		"118798": {30, 0, 0}, "116197": {7, 1, 0}, "113967": {5, 0, 0}, "117579": {13, 0, 0}, "112857": {4, 3, 11},
		"117578": {13, 1, 5}, "118801": {33, 3, 18},
	}
	amount := regexp.MustCompile(`(\S+)\s(crore|lakh)\b(?:\s+([A-Za-z]+|\())?`)
	totals := map[string]int{}
	for _, rep := range file.Reports {
		m, ok := meta[rep.ReportID]
		if !ok || m.PDFURL == "" {
			t.Fatalf("report %s: not in the registry with a PDF", rep.ReportID)
		}
		n := map[string]int{}
		seen := map[string]bool{}
		for _, f := range rep.Findings {
			kind := f.KindOrDefault()
			n[kind]++
			totals[kind]++
			id := rep.ReportID + " " + kind + " " + f.Para + " " + f.Section
			key := kind + "|" + f.Para + "|" + f.Section + "|" + f.Summary
			if seen[key] {
				t.Errorf("%s: listed twice", id)
			}
			seen[key] = true
			if len(f.Summary) < 40 || f.PDFPage < 1 || f.Department == "" && kind == KindParagraph {
				t.Errorf("%s: incomplete %+v", id, f)
			}
			switch kind {
			case KindParagraph:
				if f.Title == "" || f.Para == "" || len(f.Summary) < 60 {
					t.Errorf("%s: incomplete paragraph", id)
				}
			case KindRecommendation, KindConclusion:
				if f.Section == "" || f.Chapter == "" {
					t.Errorf("%s: no section or chapter", id)
				}
			case KindOverview:
				if f.Section == "" || len(f.RefParas) == 0 || f.RefPDFPage < 1 || f.Para == "" {
					t.Errorf("%s: overview without its paragraph reference", id)
				}
			default:
				t.Errorf("%s: unknown kind", id)
			}
			if f.PDFPageEnd != 0 && f.PDFPageEnd <= f.PDFPage {
				t.Errorf("%s: page end %d before %d", id, f.PDFPageEnd, f.PDFPage)
			}
			if strings.ContainsAny(f.Summary+f.Title, "`\uf0d8\ufffd") {
				t.Errorf("%s: symbol-font debris in %q", id, f.Summary)
			}
			// every amount carries its rupee sign; a quantity ("1.55 lakh cubic
			// metres") is not money
			for _, a := range amount.FindAllStringSubmatch(f.Summary, -1) {
				if quantityUnit[strings.ToLower(a[3])] || numberWords[strings.ToLower(a[1])] {
					continue
				}
				if !strings.HasPrefix(a[1], "₹") {
					t.Errorf("%s: amount without ₹: %q", id, a[0])
				}
			}
			if len(f.DepartmentSlugs) == 0 {
				t.Errorf("%s: no department", id)
			}
			for _, s := range f.DepartmentSlugs {
				if !known[s] {
					t.Errorf("%s: unknown department %q", id, s)
				}
				// the report is listed on every department its findings name
				if !contains(m.DepartmentSlugs, s) {
					t.Errorf("%s names %s, but report %s is not mapped to it", id, s, rep.ReportID)
				}
			}
		}
		if got := n[KindParagraph]; got != wantParas[rep.ReportID] {
			t.Errorf("report %s: %d paragraphs, want %d", rep.ReportID, got, wantParas[rep.ReportID])
		}
		w := wantMore[rep.ReportID]
		if n[KindRecommendation] != w[0] || n[KindConclusion] != w[1] || n[KindOverview] != w[2] {
			t.Errorf("report %s: recommendations/conclusions/overview %d/%d/%d, want %v", rep.ReportID,
				n[KindRecommendation], n[KindConclusion], n[KindOverview], w)
		}
	}
	if totals[KindParagraph] != 144 || totals[KindRecommendation] != 456 || totals[KindConclusion] != 47 || totals[KindOverview] != 91 {
		t.Errorf("totals %v, want 144 paragraphs, 456 recommendations, 47 conclusions, 91 overview", totals)
	}
}

// Verbatim items whose text and page were checked against the rendered PDF page.
func TestAuditFindingsVerbatim(t *testing.T) {
	file, err := AuditFindings()
	if err != nil {
		t.Fatal(err)
	}
	type pin struct {
		report, kind, section string
		page                  int
		contains              string
	}
	pins := []pin{
		{"118797", KindConclusion, "2.10 Conclusion", 29, "central assistance of ₹1,515.60 crore as of March 2021"},
		{"118797", KindConclusion, "2.10 Conclusion", 29, "diversion of ₹45 crore from Roof Cost account"},
		{"118795", KindConclusion, "5.3 Conclusion", 70, "had a total outlay of ₹2,400.63 crore during 2020-21"},
		{"118795", KindRecommendation, "5.4 Recommendations", 70, "Government may ensure adequate budgetary provision for the Bread Winner Scheme"},
		{"121067", KindRecommendation, "Recommendation 12", 136, "the eligible women under 'Janani Suraksha Yojana' and 'Janani Shishu Suraksha Karyakram'."},
		{"118799", KindOverview, "IV Taxes on Vehicles", 9, "non-levy of Green Tax in respect of Transport and Non-Transport vehicles amounting to ₹4 crore"},
		{"118799", KindOverview, "III Stamp Duty and Registration Fee", 9, "Short collection of Stamp Duty and Registration Fee amounting to ₹3.53 crore due to undervaluation of properties"},
		{"122036", KindRecommendation, "2.9 Recommendations", 96, "The State Government should mobilise its resources to minimise dependence on borrowings."},
		// 119744 prints "17 recommendations"; this is the 18th, left out of its summary
		{"119744", KindRecommendation, "5.9 Recommendations", 81, "should not allow the bidders to access their office computer systems for submission of bids."},
		{"118801", KindRecommendation, "Recommendations", 55, "ensure completion of quality assurance testing periodically"},
		{"118801", KindOverview, "III Application Development", 12, "a credit difference of ₹1,175 crore (as on 31 January 2020)"},
		// printed in paragraph 3.3.10.5 as ₹102.70 lakh
		{"114335", KindOverview, "III State Excise", 15, "short collection of duty of ₹1.03 crore due to incorrect proof strength"},
	}
	for _, p := range pins {
		found := false
		for _, rep := range file.Reports {
			if rep.ReportID != p.report {
				continue
			}
			for _, f := range rep.Findings {
				if f.KindOrDefault() == p.kind && f.Section == p.section && f.PDFPage == p.page && strings.Contains(f.Summary, p.contains) {
					found = true
				}
			}
		}
		if !found {
			t.Errorf("%s %s %q p%d: %q not found", p.report, p.kind, p.section, p.page, p.contains)
		}
	}
}

func paragraphsOnly(in []AuditFinding) []AuditFinding {
	out := []AuditFinding{}
	for _, f := range in {
		if f.Kind == KindParagraph {
			out = append(out, f)
		}
	}
	return out
}

func kindCounts(in []AuditFinding) map[string]int {
	out := map[string]int{}
	for _, f := range in {
		out[f.Kind]++
	}
	return out
}

func TestAuditFindingsFor(t *testing.T) {
	all, err := AuditFindingsFor("municipal-admin")
	if err != nil {
		t.Fatal(err)
	}
	ma := paragraphsOnly(all)
	if len(ma) != 17 {
		t.Fatalf("municipal-admin: %d paragraphs, want 17", len(ma))
	}
	for i := 1; i < len(all); i++ {
		if all[i].TabledDate > all[i-1].TabledDate {
			t.Fatalf("not newest first at %d", i)
		}
	}
	first := ma[0]
	if first.ReportNumber != "1/2024" || first.Para != "4.1.1" || !strings.HasSuffix(first.PageURL, "#page=107") {
		t.Errorf("first municipal finding: %+v", first)
	}

	finAll, _ := AuditFindingsFor("finance")
	fin := paragraphsOnly(finAll)
	if len(fin) != 1 || fin[0].Title != "Excess payment of electricity charges" ||
		len(fin[0].AmountsCr) != 2 || fin[0].AmountsCr[0] != 4.88 || fin[0].AmountsCr[1] != 1.68 {
		t.Errorf("finance: %+v", fin)
	}
	if !strings.Contains(fin[0].Summary, "resulted in an excess expenditure of ₹4.88 crore") {
		t.Errorf("finance summary: %q", fin[0].Summary)
	}
	// the State Finances recommendations (66), IFHRMS ones (27), eProcurement
	// ones (18) and the cross-government audit's conclusions are on the finance page
	if c := kindCounts(finAll); c[KindRecommendation] != 13+14+11+15+13+27+18+18 || c[KindConclusion] != 4 {
		t.Errorf("finance kinds: %v", c)
	}

	// a paragraph printed under two departments is on both pages
	psAll, _ := AuditFindingsFor("public-works")
	hsAll, _ := AuditFindingsFor("health")
	ps, hs := paragraphsOnly(psAll), paragraphsOnly(hsAll)
	shared := false
	for _, f := range ps {
		shared = shared || (f.Para == "3.2.5" && !f.Scanned)
	}
	if len(ps) != 6 || !shared || len(hs) != 10 {
		t.Errorf("public-works %d (shared 3.2.5: %v), health %d", len(ps), shared, len(hs))
	}

	// findings from a scanned report say so
	en, _ := AuditFindingsFor("energy")
	scanned := 0
	for _, f := range en {
		if f.Scanned {
			scanned++
		}
	}
	if scanned == 0 {
		t.Error("energy: no finding from a scanned report")
	}

	// revenue Overview items sit on the tax department pages and link both pages
	ct, _ := AuditFindingsFor("commercial-taxes")
	linked := false
	for _, f := range ct {
		if f.Kind == KindOverview && f.RefPageURL != "" && f.RefPageURL != f.PageURL && len(f.RefParas) > 0 {
			linked = true
		}
	}
	if !linked {
		t.Error("commercial-taxes: no overview item with both page links")
	}

	if none, _ := AuditFindingsFor("tamil-development"); len(none) != 0 {
		t.Errorf("tamil-development: %d", len(none))
	}
}

func TestParaLess(t *testing.T) {
	if !paraLess("3.2.9", "3.2.10") || paraLess("3.3.1", "3.2.7") || !paraLess("3.4", "3.4.1") {
		t.Error("paragraph order")
	}
}

// quantityUnit words follow a lakh/crore count that is not an amount of money.
var quantityUnit = map[string]bool{"cubic": true, "metric": true, "tonnes": true, "mt": true, "litres": true, "units": true,
	"households": true, "inter": true, "(": true, "out": true, "houses": true, "records": true, "private": true, "computerised": true, "persons": true, "people": true, "beneficiaries": true, "students": true, "trees": true, "saplings": true, "identified": true}

// numberWords written out in words ("one crore and fifty lakh rupees" in a rule) are not figures.
var numberWords = map[string]bool{"one": true, "fifty": true, "ten": true, "five": true}
