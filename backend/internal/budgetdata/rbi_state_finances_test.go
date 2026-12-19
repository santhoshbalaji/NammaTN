package budgetdata

import (
	"math"
	"testing"
)

func approxEq(t *testing.T, what string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s = %v, want %v (±%v)", what, got, want, tol)
	}
}

func stateRow(t *testing.T, f StateFinances, code string) StateFinancesRow {
	t.Helper()
	for _, s := range f.States {
		if s.Code == code {
			return s
		}
	}
	t.Fatalf("no row %s", code)
	return StateFinancesRow{}
}

// The snapshot pins what RBI printed: 28 states and 3 UTs, each column's
// state rows adding up to the All States and UTs total, and Tamil Nadu equal
// to the figures the budget pages already show.
func TestStateFinancesSnapshot(t *testing.T) {
	f, err := StateFinancesData()
	if err != nil {
		t.Fatal(err)
	}
	if f.Edition != "2025-26" || f.Publisher != "Reserve Bank of India" || f.Released != "2026-01-23" {
		t.Fatalf("edition %q publisher %q released %q", f.Edition, f.Publisher, f.Released)
	}
	var states, uts int
	for _, s := range f.States {
		switch s.Kind {
		case "state":
			states++
		case "ut":
			uts++
		default:
			t.Errorf("%s: kind %q", s.Code, s.Kind)
		}
	}
	if states != 28 || uts != 3 {
		t.Fatalf("%d states and %d UTs, want 28 and 3", states, uts)
	}
	if got := [3]string{f.Years[0].Stage, f.Years[1].Stage, f.Years[2].Stage}; got != [3]string{"accounts", "revised", "budget"} {
		t.Fatalf("stages %v", got)
	}

	// State rows add up to RBI's printed All States and UTs totals (Rs crore).
	type col func(StateFinancesRaw) [3]float64
	for name, c := range map[string]col{
		"revenueReceipts":        func(r StateFinancesRaw) [3]float64 { return r.RevenueReceipts },
		"revenueExpenditure":     func(r StateFinancesRaw) [3]float64 { return r.RevenueExpenditure },
		"revenueDeficit":         func(r StateFinancesRaw) [3]float64 { return r.RevenueDeficit },
		"grossFiscalDeficit":     func(r StateFinancesRaw) [3]float64 { return r.GrossFiscalDeficit },
		"interestPayments":       func(r StateFinancesRaw) [3]float64 { return r.InterestPayments },
		"outstandingLiabilities": func(r StateFinancesRaw) [3]float64 { return r.OutstandingLiabilities },
	} {
		for j := 0; j < 3; j++ {
			var sum float64
			for _, s := range f.States {
				sum += c(s.Raw)[j]
			}
			approxEq(t, name+" "+f.Years[j].Key+" states vs All States and UTs", sum, c(f.AllStates.Raw)[j], 1.0)
		}
	}

	// All-states totals, printed in Appendix Table 1: GFD 8,77,194.6 and RD
	// 93,436.9 for 2023-24; 11,61,160.6 / 1,90,220.6 for the 2024-25 RE;
	// 11,75,074.7 / 81,573.9 for the 2025-26 BE.
	approxEq(t, "all-states GFD 2023-24", f.AllStates.Raw.GrossFiscalDeficit[0], 877194.6, 0.05)
	approxEq(t, "all-states RD 2023-24", f.AllStates.Raw.RevenueDeficit[0], 93436.9, 0.05)
	approxEq(t, "all-states GFD 2024-25", f.AllStates.Raw.GrossFiscalDeficit[1], 1161160.6, 0.05)
	approxEq(t, "all-states RD 2024-25", f.AllStates.Raw.RevenueDeficit[1], 190220.6, 0.05)
	approxEq(t, "all-states GFD 2025-26", f.AllStates.Raw.GrossFiscalDeficit[2], 1175074.7, 0.05)
	approxEq(t, "all-states RD 2025-26", f.AllStates.Raw.RevenueDeficit[2], 81573.9, 0.05)

	// Tamil Nadu: the same deficits the repo's budget pages show.
	tn := stateRow(t, f, "TN")
	if tn.Name != "Tamil Nadu" || tn.Kind != "state" {
		t.Fatalf("TN row %+v", tn)
	}
	approxEq(t, "TN GFD 2023-24 (budget_trend 90,430)", tn.Raw.GrossFiscalDeficit[0], 90430, 1)
	approxEq(t, "TN RD 2023-24 (budget_trend 45,121)", tn.Raw.RevenueDeficit[0], 45121, 1)
	approxEq(t, "TN RD 2025-26 BE (budget 41,635)", tn.Raw.RevenueDeficit[2], 41635, 1)
	approxEq(t, "TN GFD/GSDP 2023-24", tn.Values.GfdGsdp[0], 3.32, 0.01)
	approxEq(t, "TN liabilities/GSDP 2023-24 (RBI prints 31.0)", tn.Values.LiabGsdp[0], 31.0, 0)
	approxEq(t, "TN liabilities Mar 2024 (RBI Statement 19)", tn.Raw.OutstandingLiabilities[0], 843532, 1)
	approxEq(t, "TN interest/revenue receipts 2023-24", tn.Values.InterestRr[0], 20.2, 0)
	approxEq(t, "TN committed/revenue expenditure 2023-24", tn.Values.CommittedRe[0], 34.4, 0)
	// The GSDP implied by RBI's own liabilities ratio is the repo's 27,22,502 within 0.1%.
	approxEq(t, "TN implied GSDP 2023-24 vs repo", tn.Raw.ImpliedGsdp[0]/2722502, 1, 0.001)

	// RBI's all-states ratios are per cent of GDP.
	if f.AllStates.Denominator != "GDP" {
		t.Errorf("all-states denominator %q", f.AllStates.Denominator)
	}
	approxEq(t, "all-states liabilities/GDP 2023-24", f.AllStates.Values.LiabGsdp[0], 28.1, 0)
	approxEq(t, "all-states GFD/GDP 2023-24 (RBI 2.9)", f.AllStates.Values.GfdGsdp[0], 2.9, 0.05)

	// Every state has every figure (a missing one would decode as zero).
	for _, s := range f.States {
		for j := 0; j < 3; j++ {
			for what, v := range map[string]float64{
				"impliedGsdp": s.Raw.ImpliedGsdp[j], "liabilities": s.Raw.OutstandingLiabilities[j],
				"revenueReceipts": s.Raw.RevenueReceipts[j], "liab%": s.Values.LiabGsdp[j], "interest%": s.Values.InterestRr[j],
			} {
				if v <= 0 {
					t.Errorf("%s %s %s = %v", s.Code, f.Years[j].Key, what, v)
				}
			}
		}
	}
	if len(f.Documents) != 8 || len(f.Checks) < 20 {
		t.Errorf("%d documents, %d checks", len(f.Documents), len(f.Checks))
	}
}
