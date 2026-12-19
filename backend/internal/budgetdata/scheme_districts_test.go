package budgetdata

import (
	"encoding/json"
	"math"
	"os"
	"strings"
	"testing"
)

func geoDistrictCodes(t *testing.T) map[int]bool {
	t.Helper()
	b, err := os.ReadFile("../../../public/geo/tn-districts.geojson")
	if err != nil {
		t.Fatal(err)
	}
	var g struct {
		Features []struct {
			Properties struct {
				LGD int `json:"lgd_code"`
			} `json:"properties"`
		} `json:"features"`
	}
	if err := json.Unmarshal(b, &g); err != nil {
		t.Fatal(err)
	}
	out := map[int]bool{}
	for _, f := range g.Features {
		out[f.Properties.LGD] = true
	}
	if len(out) != 38 {
		t.Fatalf("geojson has %d districts", len(out))
	}
	return out
}

func within(a, b, tol float64) bool { return math.Abs(a-b) <= tol }

// The Jal Jeevan Mission snapshot as read on 2026-12-02 (scripts/scheme-districts/jjm/build.py).
func TestJJMSnapshotTotals(t *testing.T) {
	s, ok, err := SchemeDistrictsData(SchemeJJM)
	if err != nil || !ok || s.JJM == nil {
		t.Fatalf("jjm: %v %v", err, ok)
	}
	j := s.JJM
	if s.AsOf != "2026-12-02" {
		t.Errorf("asOf %s", s.AsOf)
	}
	st := j.State
	if st.Households != 12522219 || st.WithTap != 11594000 || st.WithTapAtStart != 2176071 ||
		st.DistrictsFull != 18 || st.DistrictsCertified != 16 ||
		st.Villages != 11792 || st.VillagesFull != 8913 || st.VillagesCertified != 8635 {
		t.Errorf("state %+v", st)
	}
	if pct := 100 * float64(st.WithTap) / float64(st.Households); !within(pct, 92.59, 0.005) {
		t.Errorf("coverage %.3f%%", pct)
	}
	geo := geoDistrictCodes(t)
	if len(j.Districts) != 37 {
		t.Fatalf("%d districts", len(j.Districts))
	}
	var hh, tap, start, full, cert int
	seen := map[int]bool{}
	years := map[string]float64{}
	for _, d := range j.Districts {
		if !geo[d.LGDCode] || d.LGDCode == 568 || seen[d.LGDCode] {
			t.Errorf("district %s lgd %d", d.Name, d.LGDCode)
		}
		seen[d.LGDCode] = true
		if d.WithTap > d.Households || len(d.Spend) != len(j.Years) {
			t.Errorf("%s: %d/%d taps, %d spend years", d.Name, d.WithTap, d.Households, len(d.Spend))
		}
		hh, tap, start = hh+d.Households, tap+d.WithTap, start+d.WithTapAtStart
		if d.WithTap == d.Households {
			full++
		}
		if d.Certified {
			cert++
		}
		for _, sp := range d.Spend {
			years[sp.FY] += sp.CentralLakh + sp.StateLakh
		}
	}
	if hh != st.Households || tap != st.WithTap || start != st.WithTapAtStart || full != st.DistrictsFull || cert != st.DistrictsCertified {
		t.Errorf("districts add up to %d/%d/%d, %d full, %d certified", hh, tap, start, full, cert)
	}
	if len(j.Years) != 7 || j.Years[0].FY != "2019-20" || j.Years[6].FY != "2025-26" {
		t.Fatalf("years %+v", j.Years)
	}
	var rel, exp float64
	for _, y := range j.Years {
		rel += y.CentralReleaseCr
		exp += y.ExpTotalCr
		// The district report's printed total equals the districts' sum.
		if !within(years[y.FY], y.SchemeSpendLakh, 0.02) {
			t.Errorf("%s: districts spend %.3f lakh, total %.3f", y.FY, years[y.FY], y.SchemeSpendLakh)
		}
		// Identity of the mission account, and the scheme-tagged spend never exceeds it.
		if !within(y.OpeningCr+y.CentralReleaseCr-y.ExpCentralCr+y.InterestCr+y.OtherDepositsCr, y.ClosingCr, 0.05) {
			t.Errorf("%s: closing balance does not follow", y.FY)
		}
		if y.SchemeSpendLakh/100 > y.ExpTotalCr+0.005 {
			t.Errorf("%s: scheme spend above total expenditure", y.FY)
		}
	}
	if !within(rel, 5899.54, 0.005) || !within(exp, 14291.61, 0.005) || !within(j.Cumulative.CentralReleaseCr, 5899.54, 0.005) || !within(j.Cumulative.ExpTotalCr, 14291.61, 0.005) {
		t.Errorf("cumulative release %.2f spent %.2f", rel, exp)
	}
	y := j.Years[5]
	if y.FY != "2024-25" || !within(y.SchemeSpendLakh, 462430.602, 0.001) || y.StateReleaseCr == nil || !within(*y.StateReleaseCr, 4910.67, 0.001) {
		t.Errorf("2024-25 %+v", y)
	}
	// 2025-26: no Union release, all spending from the State's funds.
	if y := j.Years[6]; y.CentralReleaseCr != 0 || y.ExpCentralCr != 0 || !within(y.ExpStateCr, 983.10, 0.001) {
		t.Errorf("2025-26 %+v", y)
	}
}

// The mission's own account agrees with CAG's Finance Accounts 2024-25,
// Vol II, Appendix VI (the Union's direct releases), within a crore.
func TestJJMMatchesCAGAppendixVI(t *testing.T) {
	s, _, _ := SchemeDistrictsData(SchemeJJM)
	d, err := DirectTransferRows()
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, r := range d.Rows {
		if !strings.HasPrefix(r.Scheme, "Jal Jeevan Mission") || r.AmountLakh == nil || r.AmountPrevLakh == nil {
			continue
		}
		found = true
		for fy, lakh := range map[string]float64{"2024-25": *r.AmountLakh, "2023-24": *r.AmountPrevLakh} {
			for _, y := range s.JJM.Years {
				if y.FY == fy && math.Abs(lakh/100-y.CentralReleaseCr) > 1 {
					t.Errorf("%s: CAG %.2f cr, mission account %.2f cr", fy, lakh/100, y.CentralReleaseCr)
				}
			}
		}
	}
	if !found {
		t.Fatal("no JJM row in Appendix VI")
	}
}

// The WDC-PMKSY 2.0 snapshot as read on 2026-12-03 (scripts/scheme-districts/wdc/build.py).
func TestWDCSnapshotTotals(t *testing.T) {
	s, ok, err := SchemeDistrictsData(SchemeWDC)
	if err != nil || !ok || s.WDC == nil {
		t.Fatalf("wdc: %v %v", err, ok)
	}
	w := s.WDC
	st := w.State
	if st.Projects != 34 || st.AreaHa != 166207 || !within(st.CostLakh, 36865.54, 0.005) || !within(st.CentralLakh, 22119.29, 0.005) ||
		!within(st.StateLakh, 14746.18, 0.005) || st.ExpenditureRs != 2709913751 || st.StateLevelExpenditureRs != 181344985 ||
		st.PersonDays != 1408637 || st.Farmers != 162718 {
		t.Errorf("state %+v", st)
	}
	geo := geoDistrictCodes(t)
	if len(w.Districts) != 8 {
		t.Fatalf("%d districts", len(w.Districts))
	}
	var n int
	var area, cost, pd, farmers float64
	var sp int64
	for _, d := range w.Districts {
		if !geo[d.LGDCode] {
			t.Errorf("%s: lgd %d", d.Name, d.LGDCode)
		}
		lv := d.ExpenditureByLevel
		if lv.District+lv.Block+lv.Gram+lv.Village != d.ExpenditureRs || len(d.ProjectList) != d.Projects {
			t.Errorf("%s does not add up", d.Name)
		}
		n += d.Projects
		area += d.AreaHa
		cost += d.CostLakh
		sp += d.ExpenditureRs
		pd += float64(d.PersonDays)
		farmers += float64(d.Farmers)
		if d.LGDCode == 733 { // Tenkasi: the portal files its one project under the old district's name
			if d.Projects != 1 || d.ProjectList[0].Name != "TUTICORIN-WDC - 8 /2025-26" || d.ExpenditureRs != 0 {
				t.Errorf("tenkasi %+v", d)
			}
		}
	}
	if n != st.Projects || area != st.AreaHa || !within(cost, st.CostLakh, 0.02) || pd != float64(st.PersonDays) || farmers != float64(st.Farmers) {
		t.Errorf("districts add up to %d projects, %.0f ha, %.2f lakh", n, area, cost)
	}
	if sp+st.StateLevelExpenditureRs != st.ExpenditureRs {
		t.Errorf("district spend %d + state level %d != %d", sp, st.StateLevelExpenditureRs, st.ExpenditureRs)
	}
	var exp float64
	for _, y := range w.Years {
		if y.ExpenditureLakh != nil {
			exp += *y.ExpenditureLakh
		}
	}
	if !within(exp*100000, float64(st.ExpenditureRs), 2000) {
		t.Errorf("years spend %.2f lakh, state total %d Rs", exp, st.ExpenditureRs)
	}
	if len(w.GoIReleases) != 16 {
		t.Errorf("%d release orders", len(w.GoIReleases))
	}
	var rel int64
	for _, r := range w.GoIReleases {
		rel += r.AmountRs
	}
	if rel != 107523000+428400000+805400000 {
		t.Errorf("release orders add up to %d", rel)
	}
	var out *WDCOutput
	for i := range st.Outputs {
		if st.Outputs[i].Code == "4" {
			out = &st.Outputs[i]
		}
	}
	if out == nil || out.Target != 6692 || out.Achieved != 4718 {
		t.Errorf("new water harvesting structures %+v", out)
	}
}

func TestSchemeDistrictsUnknownAndDepartments(t *testing.T) {
	if _, ok, err := SchemeDistrictsData("nope"); ok || err != nil {
		t.Fatalf("unknown scheme: %v %v", ok, err)
	}
	reg, err := DepartmentDocuments()
	if err != nil {
		t.Fatal(err)
	}
	known := map[string]bool{}
	for _, d := range reg.Departments {
		known[d.Slug] = true
	}
	for _, key := range []string{SchemeJJM, SchemeWDC} {
		s, _, _ := SchemeDistrictsData(key)
		for _, slug := range s.DepartmentSlugs {
			if !known[slug] {
				t.Errorf("%s: unknown department %q", key, slug)
			}
		}
	}
	for slug, want := range map[string][]string{"rural-development": {SchemeJJM}, "municipal-admin": {SchemeJJM}, "agriculture": {SchemeWDC}, "health": {}} {
		got, err := SchemeDistrictsFor(slug)
		if err != nil || got == nil || len(got) != len(want) {
			t.Errorf("%s: %v %v", slug, got, err)
			continue
		}
		for i, g := range got {
			if g.Scheme != want[i] {
				t.Errorf("%s: %s", slug, g.Scheme)
			}
		}
	}
}
