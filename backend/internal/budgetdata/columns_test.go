package budgetdata

import "testing"

func TestColumnKeysAndLabels(t *testing.T) {
	for _, c := range []struct{ stage, fy, key, label string }{
		{StageAccounts, "2024-25", "accounts_2024_25", "Accounts 2024-25"},
		{StageRE, "2025-26", "re_2025_26", "RE 2025-26"},
		{StageIBE, "2026-27", "ibe_2026_27", "IBE 2026-27"},
		{StageRBE, "2026-27", "rbe_2026_27", "RBE 2026-27"},
		{StageBE, "2027-28", "be_2027_28", "BE 2027-28"},
		{StageEstimate, "", "estimate", "Estimate"},
		{StageSpentToDate, "2024-25", "spent_to_2024_25", "Spent to end of 2024-25"},
	} {
		got := NewColumn(c.stage, c.fy)
		if got.Key != c.key || got.Label != c.label || got.Stage != c.stage || got.FiscalYear != c.fy {
			t.Errorf("NewColumn(%s, %s) = %+v", c.stage, c.fy, got)
		}
	}
}

// The 2026-27 files carry named fields; the loader derives the columns and
// keyed values, which must equal the named fields exactly.
func TestLegacyFilesGainColumns(t *testing.T) {
	b, err := DemandBooks()
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Columns) != 4 || b.HeadlineColumn().Key != "rbe_2026_27" {
		t.Fatalf("demand book columns %+v", b.Columns)
	}
	check := func(where string, n NetTotals) {
		if len(n.Values) != 4 || n.Values["accounts_2024_25"] != n.Accounts2024_25 || n.Values["re_2025_26"] != n.RE2025_26 ||
			n.Values["ibe_2026_27"] != n.IBE2026_27 || n.Values["rbe_2026_27"] != n.RBE2026_27 {
			t.Errorf("%s: values %v do not match the named fields %+v", where, n.Values, n)
		}
	}
	for _, d := range b.Demands {
		check("demand", d.Net)
		for _, h := range d.MajorHeads {
			check("head "+h.Code, h.NetTotals)
		}
	}

	w, err := Works()
	if err != nil {
		t.Fatal(err)
	}
	if len(w.Columns) != 5 || w.HeadlineColumn().Key != "rbe_2026_27" {
		t.Fatalf("works columns %+v", w.Columns)
	}
	eq := func(a, b *int64) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
	for _, l := range w.Works {
		a := l.WorkAmounts
		if len(a.Values) != 5 || !eq(a.Values["estimate"], a.Estimate) || !eq(a.Values["spent_to_2024_25"], a.SpentTo2025) ||
			!eq(a.Values["re_2025_26"], a.RE2025) || !eq(a.Values["ibe_2026_27"], a.IBE2026) || !eq(a.Values["rbe_2026_27"], a.RBE2026) {
			t.Fatalf("%s: values do not match the named fields", l.ID)
		}
	}
	for _, h := range w.Heads {
		if len(h.DifferenceValues) != len(h.Difference) {
			t.Errorf("%s: difference %v → %v", h.Key, h.Difference, h.DifferenceValues)
		}
		for k, v := range h.DifferenceValues {
			if h.Difference[LegacyWorksName(k)] != v {
				t.Errorf("%s: difference %s", h.Key, k)
			}
		}
	}

	est, err := CentralEstimatesState()
	if err != nil {
		t.Fatal(err)
	}
	if len(est.Columns) != 4 || est.Columns[3].Key != "rbe_2026_27" || est.Columns[2].Key != "ibe_2026_27" {
		t.Fatalf("estimate columns %+v", est.Columns)
	}
	same := func(a, b *float64) bool { return a == nil && b == nil || a != nil && b != nil && *a == *b }
	for _, s := range append([]EstimateSeries{est.TaxShare, est.Grants, est.CSS}, func() []EstimateSeries {
		out := []EstimateSeries{}
		for _, sc := range est.Schemes {
			out = append(out, sc.Values)
		}
		return out
	}()...) {
		c := s.ByColumn
		if !same(c["accounts_2024_25"], s.Accounts) || !same(c["re_2025_26"], s.Revised) ||
			!same(c["ibe_2026_27"], s.Interim) || !same(c["rbe_2026_27"], s.Budget) {
			t.Fatalf("series %+v does not match byColumn %v", s, c)
		}
	}
}
