package budgetdata

import (
	"math"
	"testing"
)

func TestDemandBooksReconcile(t *testing.T) {
	b, err := DemandBooks()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Demands) != 57 {
		t.Fatalf("want 55 demands + debt charges + debt repayment, got %d", len(b.Demands))
	}
	var net float64
	for _, d := range b.Demands {
		net += d.Net.RBE2026_27
		s := d.NetSplit(func(n NetTotals) float64 { return n.RBE2026_27 })
		if math.Abs(s.Total-d.Net.RBE2026_27) > 0.001 {
			t.Errorf("demand %d: net split %.4f != net %.4f", d.DemandNo, s.Total, d.Net.RBE2026_27)
		}
	}
	// RBE speech: revenue expenditure 4,05,802.46 + capital 56,985.11 + gross
	// loans 9,797.55 + public-debt repayment 51,970.58 = 5,24,555.70 (₹ crore).
	if math.Abs(net-524555.70) > 1 {
		t.Fatalf("net RBE total %.2f does not reconcile to the speech's 5,24,555.70", net)
	}
	school := b.Demands[42]
	if school.DemandNo != 43 || math.Abs(school.Gross().Total-44527.3745) > 0.001 {
		t.Fatalf("demand 43 gross = %+v", school.Gross())
	}
}
