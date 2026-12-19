package commitwatch

import (
	"os"
	"strings"
	"testing"
)

func TestParsePressReleases(t *testing.T) {
	b, err := os.ReadFile("testdata/press-2026-11-26.html")
	if err != nil {
		t.Fatal(err)
	}
	items := ParsePressReleases(string(b))
	if len(items) < 20 {
		t.Fatalf("parsed %d press releases, want ≥ 20", len(items))
	}
	first := items[0]
	if first.Date.Format("2006-01-02") != "2026-11-26" || !strings.Contains(first.Title, "Dakshina Chitra") || !strings.HasPrefix(first.URL, "https://cms.tn.gov.in/") {
		t.Errorf("first item = %+v", first)
	}
	for _, it := range items {
		if it.Title == "" || !strings.HasPrefix(it.URL, "https://") {
			t.Errorf("bad item %+v", it)
		}
		if strings.Contains(it.Title, "Paternity Leave") && !strings.HasSuffix(it.URL, ".pdf") {
			t.Errorf("prefers the PDF: %s", it.URL)
		}
	}
}

func TestParseGazetteExtraordinary(t *testing.T) {
	b, err := os.ReadFile("testdata/gazette-ext-2026.html")
	if err != nil {
		t.Fatal(err)
	}
	items := ParseGazetteExtraordinary(string(b), gazetteBase)
	if len(items) < 30 {
		t.Fatalf("parsed %d gazette items, want ≥ 30", len(items))
	}
	it := items[0]
	if it.Date.Format("2006-01-02") != "2026-11-26" || !strings.HasPrefix(it.URL, "https://stationeryprinting.tn.gov.in/extraordinary/2026/") || !strings.Contains(it.Title, "Registration") {
		t.Errorf("first item = %+v", it)
	}
}

func TestMatch(t *testing.T) {
	cases := map[string]string{
		"Hon'ble Chief Minister distributes gold coins under Annan Seer Thittam":        "8 grams of gold and a silk saree for brides",
		"Cooperative Crop Loan Waiver – additional amount sanctioned":                   "Full crop-loan waiver for small farmers",
		"Rule 110 statement: CMCHIS cover enhanced":                                     "₹25 lakh family health insurance",
		"Distribution of LPG cylinder reimbursement under Annapoorani Super-6":          "Six free LPG cylinders a year",
		"Business Facilitation (Amendment) Act – Investment Promotion Commission meets": "Business licences within 21 days",
	}
	for title, want := range cases {
		got, phrases := Match(title)
		found := false
		for _, g := range got {
			found = found || g == want
		}
		if !found || len(phrases) == 0 {
			t.Errorf("Match(%q) = %v %v, want %q", title, got, phrases, want)
		}
	}
	// Whole words only, and unrelated news does not match.
	for _, title := range []string{"Chief Minister meets Australian Ambassador", "Minister inaugurates Training of Trainers Programme", "Citizens visit Dakshina Chitra"} {
		if got, _ := Match(title); len(got) != 0 {
			t.Errorf("Match(%q) = %v, want none", title, got)
		}
	}
}

// Every keyword rule must name a pledge that exists in the manifesto seed.
func TestKeywordsNamePledges(t *testing.T) {
	src, err := os.ReadFile("../store/progress.go")
	if err != nil {
		t.Fatal(err)
	}
	for title := range pledgeKeywords {
		if !strings.Contains(string(src), `"`+title+`"`) {
			t.Errorf("keyword rule for unknown pledge %q", title)
		}
	}
	if len(pledgeKeywords) != 24 {
		t.Errorf("rules for %d pledges, want 24", len(pledgeKeywords))
	}
}

func TestAnnouncementRules(t *testing.T) {
	rules := AnnouncementRules(map[string]string{
		"A-006": "Vetri Laptop Scheme", "A-026": "Food subsidy", "A-049": "Chennai Ring Main Pipeline", "A-022": "State Transport Undertaking support",
	})
	got := map[string]string{}
	for _, r := range rules {
		got[r.id] = r.phrase
	}
	if got["A-006"] != "vetri laptop" || got["A-049"] != "chennai ring main pipeline" || got["A-026"] != "" || got["A-022"] != "" {
		t.Fatalf("rules = %v", got)
	}
	ids, _ := MatchAnnouncements(rules, "Hon’ble Chief Minister orders implementation of the Vetri Laptop Scheme at a cost of Rs. 2,000 crore")
	if len(ids) != 1 || ids[0] != "A-006" {
		t.Errorf("match = %v", ids)
	}
	if ids, _ := MatchAnnouncements(rules, "Food subsidy released for PDS"); len(ids) != 0 {
		t.Errorf("generic title matched: %v", ids)
	}
}
