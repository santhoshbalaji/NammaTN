package budgetwatch

import (
	"errors"
	"net/url"
	"os"
	"sort"
	"strings"
	"testing"
	"time"
)

func fixture(t *testing.T, name string) string {
	t.Helper()
	b, err := os.ReadFile("testdata/" + name)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func baseURL(t *testing.T, raw string) *url.URL {
	t.Helper()
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	return u
}

// summary is "dataset:item:file", sorted.
func summary(cs []Candidate) string {
	out := make([]string, len(cs))
	for i, c := range cs {
		out[i] = c.Dataset + ":" + c.Item + ":" + c.URL[strings.LastIndex(c.URL, "/")+1:]
	}
	sort.Strings(out)
	return strings.Join(out, "\n")
}

const financeBase = "https://financedept.tn.gov.in/en/budget-publications/"

func TestParseFinancePublications(t *testing.T) {
	got, total, err := parseFinance(fixture(t, "publications_2027.html"), baseURL(t, financeBase), pagePublications, "2027-28", SourcePublications)
	if err != nil {
		t.Fatal(err)
	}
	// The demand books carry the year only in their table row.
	want := strings.Join([]string{
		"citizen_budget::CITIZEN-BUDGET-2027-28-ENGLISH.pdf",
		"demand_books:1:DemandBook_1-4.pdf",
		"demand_books:40:d40-new.pdf",
		"demand_books:55:DemandBook_55-4.pdf",
		"pub60:60:Publication_No_60-4.pdf",
		"works_books:58:Publication_No_58-4.pdf",
	}, "\n")
	if summary(got) != want {
		t.Fatalf("candidates:\n%s\nwant:\n%s", summary(got), want)
	}
	if total != 13 {
		t.Fatalf("total links = %d", total)
	}
	for _, c := range got {
		if !strings.HasPrefix(c.URL, "https://financedept.tn.gov.in/") || strings.Contains(c.URL, "#") || c.Title == "" || c.FiscalYear != "2027-28" {
			t.Fatalf("bad candidate %+v", c)
		}
	}
}

func TestParseFinanceWithoutTheYear(t *testing.T) {
	got, total, err := parseFinance(fixture(t, "publications_2026.html"), baseURL(t, financeBase), pagePublications, "2027-28", SourcePublications)
	if err != nil || len(got) != 0 || total == 0 {
		t.Fatalf("got %d of %d, %v: %s", len(got), total, err, summary(got))
	}
	// A 200 page with no documents at all is a failed read, not "nothing yet".
	if _, _, err := parseFinance(fixture(t, "soft404.html"), baseURL(t, financeBase), pagePublications, "2027-28", SourcePublications); !errors.Is(err, errLayout) {
		t.Fatalf("layout: %v", err)
	}
}

func TestParseSpeechAndMTFP(t *testing.T) {
	got, _, err := parseFinance(fixture(t, "speech.html"), baseURL(t, financeBase), pageSpeech, "2027-28", SourceSpeech)
	if err != nil {
		t.Fatal(err)
	}
	// The 2026-27 file linked from the new row is a placeholder, not the speech.
	if want := "speech::BS-2027-28-English.pdf\nspeech::BS_Tamil_final.pdf"; summary(got) != want {
		t.Fatalf("speech:\n%s", summary(got))
	}
	got, _, err = parseFinance(fixture(t, "mtfp.html"), baseURL(t, financeBase), pageMTFP, "2027-28", SourceMTFP)
	if err != nil || summary(got) != "mtfp::MTFP-ENG_2027_28.pdf" {
		t.Fatalf("mtfp: %v\n%s", err, summary(got))
	}
}

func TestParseCAGAndRBI(t *testing.T) {
	got, total, err := parseCAG(fixture(t, "cag_appropriation.html"), baseURL(t, "https://cag.gov.in/ae/tamil-nadu/en/state-accounts-report"), pageCAGAppropriation, "2025-26", SourceCAGAppropriation)
	if err != nil {
		t.Fatal(err)
	}
	want := "cag_appropriation::account-report-Appropriation-Accounts-0699-1.pdf\ncag_appropriation::account-report-supplement.pdf"
	if summary(got) != want || total != 3 {
		t.Fatalf("cag (%d):\n%s", total, summary(got))
	}

	base := baseURL(t, DefaultSources().RBIIndex)
	rbi, _, err := parseRBI(fixture(t, "rbi.html"), base, "2026-27", SourceRBI)
	if err != nil || summary(rbi) != "rbi_state_finances::0SF.PDF" || !rbi[0].ListingOnly {
		t.Fatalf("rbi: %v %+v", err, rbi)
	}
	if next, total, err := parseRBI(fixture(t, "rbi.html"), base, "2027-28", SourceRBI); err != nil || len(next) != 0 || total != 1 {
		t.Fatalf("rbi next: %d %d %v", len(next), total, err)
	}
}

func TestYearSpellings(t *testing.T) {
	long, err := yearPattern("2027-28", false)
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range []string{"2027-28", "2027-2028", "bs_2027_28_eng.pdf", "2027 - 2028 (rbe)", "mtfp-2027_2028-eng.pdf"} {
		if !long.MatchString(s) {
			t.Errorf("%q should match", s)
		}
	}
	for _, s := range []string{"2026-2027", "2028-29", "12027-28", "2027-281", "27-28"} {
		if long.MatchString(s) {
			t.Errorf("%q should not match", s)
		}
	}
	short, _ := yearPattern("2025-26", true)
	if !short.MatchString("finance_accts_vol_i_25_26") || short.MatchString("account-0625-2699.pdf") {
		t.Error("short form")
	}
}

func TestBudgetTargetAndInterval(t *testing.T) {
	at := func(s string) time.Time {
		v, err := time.ParseInLocation("2006-01-02 15:04", s, ist)
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
	for day, want := range map[string]string{
		"2026-12-04 12:00": "2027-28",
		"2027-02-15 00:00": "2027-28",
		"2027-03-31 23:59": "2027-28",
		"2027-04-01 00:00": "2027-28", // Policy Notes are still being tabled
		"2027-06-30 23:59": "2027-28",
		"2027-07-01 00:00": "2028-29",
	} {
		if got := BudgetTarget(at(day)); got != want {
			t.Errorf("BudgetTarget(%s) = %s, want %s", day, got, want)
		}
	}
	for day, want := range map[string]time.Duration{
		"2027-01-31 23:00": 24 * time.Hour,
		"2027-02-01 00:30": 2 * time.Hour,
		"2027-06-30 23:00": 2 * time.Hour,
		"2027-07-01 00:30": 24 * time.Hour,
	} {
		if got := Interval(at(day)); got != want {
			t.Errorf("Interval(%s) = %s", day, got)
		}
	}
}

func TestTargetsFromDataOnFile(t *testing.T) {
	got, err := TargetsAt(time.Date(2026, 12, 4, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatal(err)
	}
	if got.Budget != "2027-28" || got.CAG <= "2024-25" || got.RBI <= "2025-26" {
		t.Fatalf("targets: %+v", got)
	}
	if len(got.PolicyCodes) < 50 || !strings.Contains(" "+strings.Join(got.PolicyCodes, " ")+" ", " public_elections ") {
		t.Fatalf("policy codes: %d %v", len(got.PolicyCodes), got.PolicyCodes)
	}
}
