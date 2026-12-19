package cagmki

import "testing"

// Rows as rebuilt from CAG's Accounts at a Glance, July 2026 (Tamil Nadu).
var july2026 = []string{
	"As at the end of July     -2026",
	"2026 - 2027",
	"(1) Revenue Receipts | 3,44,575.31 | 89,718.47 | 26.04 | 25.90",
	"(a) Tax Revenue (i+ii+iii+iv+v+vi+vii) | 2,92,109.77 | 82,566.57 | 28.27 | 27.33",
	"(b) Non-Tax Revenue | 27,703.87 | 4,069.98 | 14.69 | 13.21",
	"(c) Grants-in-Aid and Contributions | 24,761.66 | 3,081.92 | 12.45 | 24.55",
	"(4) Revenue Expenditure | 3,94,588.17 | 1,14,985.02 | 29.14 | 29.08",
	"(c) Expenditure on Salaries and Wages | 77,310.51 | $",
	"(5) Capital Expenditure | 59,602.71 | 7,730.51 | 12.97 | 12.90",
	"(a) Revenue | 1,67,371.28 | 47,258.76 | 28.24 | 30.21",
	"(11) Fiscal Surplus(+)/Deficit(-) | -1,23,306.88 | -32,925.09",
}

func TestParseLines(t *testing.T) {
	r, err := ParseLines(july2026)
	if err != nil {
		t.Fatal(err)
	}
	if r.Month != "2026-07" || r.FiscalYear != "2026-27" {
		t.Fatalf("month/year = %s %s", r.Month, r.FiscalYear)
	}
	byKey := map[string]Indicator{}
	for _, i := range r.Indicators {
		byKey[i.Key] = i
	}
	if got := byKey["capital_expenditure"]; got.Actual == nil || *got.Actual != 7730.51 || *got.PctOfBudget != 12.97 {
		t.Fatalf("capital expenditure = %+v", got)
	}
	if byKey["salaries"].Actual != nil {
		t.Fatal("'$' (compilation under progress) must stay unknown, not zero")
	}
	if got := byKey["fiscal_balance"]; got.Actual == nil || *got.Actual != -32925.09 || got.PctOfBudget != nil {
		t.Fatalf("fiscal balance = %+v", got)
	}
	if byKey["tax_revenue"].Label != "Tax Revenue" {
		t.Fatalf("label = %q", byKey["tax_revenue"].Label)
	}
}

func TestParseLinesRejectsInconsistentTotals(t *testing.T) {
	bad := append([]string{}, july2026...)
	bad[2] = "(1) Revenue Receipts | 3,44,575.31 | 99,718.47 | 26.04 | 25.90"
	if _, err := ParseLines(bad); err == nil {
		t.Fatal("expected a reconciliation error")
	}
}

// The September 2026 report sets the fiscal row's figures 2 pt below its
// label, so they arrive as a separate row.
func TestParseLinesJoinsSplitRow(t *testing.T) {
	split := append([]string{}, july2026[:len(july2026)-1]...)
	split = append(split, "(11)Fiscal Surplus(+)/Deficit(-)", "-1,23,306.88 | -32,925.09", "(12)Primary Deficit(-)/Surplus(+) | -46,855.08 | -11,749.36")
	r, err := ParseLines(split)
	if err != nil {
		t.Fatal(err)
	}
	for _, i := range r.Indicators {
		if i.Key == "fiscal_balance" {
			if i.Actual == nil || *i.Actual != -32925.09 || i.BudgetEstimate != -123306.88 {
				t.Fatalf("fiscal balance = %+v", i)
			}
			return
		}
	}
	t.Fatal("fiscal balance missing")
}

func TestCandidateURLs(t *testing.T) {
	got := candidateURLs("https://d1jmc0u14z2tmp.cloudfront.net/uploads/state_accounts_report/account-report-account-report-MKI-JULY-2026-06a859a5f281090-36012275-06aba05c88a9a06-72663339.pdf")
	want := "https://d1jmc0u14z2tmp.cloudfront.net/uploads/state_accounts_report/account-report-MKI-JULY-2026-06a859a5f281090-36012275.pdf"
	if len(got) != 2 || got[1] != want {
		t.Fatalf("candidates = %v", got)
	}
}

func TestEdition(t *testing.T) {
	cases := map[string]int{
		"https://x/state_accounts_report/account-report-MKI-March-S-2026-06a4742978edaa9-60878946.pdf": 2,
		"https://x/state_accounts_report/account-report-MKI-MARCH-26-P-069f9e0b7d553f8-37038219.pdf":   0,
		"https://x/state_accounts_report/account-report-Merged-MKI-March-P-2025-06826d55ea262f1-1.pdf": 0,
		"https://x/state_accounts_report/account-report-MKI-SEP-2026-1-06b03cb684453e3-30804855.pdf":   1,
		"https://x/state_accounts_report/account-report-April-2025-0683006ef4b38f5-73972343.pdf":       1,
	}
	for u, want := range cases {
		if got := Edition(u); got != want {
			t.Errorf("Edition(%s) = %d, want %d", u, got, want)
		}
	}
}

func TestListLinksLooseNames(t *testing.T) {
	page := `<a href="https://d/uploads/media/org-chart-069d889718db3d2-20567739.pdf">x</a>
<a href="https://d/uploads/state_accounts_report/account-report-April-2025-0683006ef4b38f5-73972343.pdf">x</a>
<a href="https://d/uploads/state_accounts_report/account-report-MKI-OCT-25-0691db262c26bd7-32604773.pdf">x</a>
<a href="https://d/uploads/state_accounts_report/account-report-MKI-August-26-06b07d1d7daa5a3-03579966.pdf">x</a>
<a href="https://d/uploads/state_accounts_report/account-report-MKI-MAY-2024-0aa-1.pdf">x</a>`
	got := filterLinks(page, []string{"2025", "2026"})
	if len(got) != 3 {
		t.Fatalf("links = %v", got)
	}
}
