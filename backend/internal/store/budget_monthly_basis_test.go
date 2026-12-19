package store

import "testing"

func TestBudgetBasisChanged(t *testing.T) {
	month := func(m string, be float64) MonthlyActuals {
		return MonthlyActuals{Month: m, Indicators: []MonthlyIndicator{{Key: "revenue_receipts", BudgetEstimate: be}}}
	}
	interim := []MonthlyActuals{month("2026-04", 344575.31), month("2026-07", 344575.31)}
	if budgetBasisChanged(interim) {
		t.Fatal("same budget figure all year is not a change")
	}
	switched := append(interim, month("2026-09", 350026.44))
	if !budgetBasisChanged(switched) {
		t.Fatal("interim → revised must be reported")
	}
	if budgetBasisChanged([]MonthlyActuals{{Month: "2026-04"}}) {
		t.Fatal("no revenue receipts row → no claim")
	}
}
