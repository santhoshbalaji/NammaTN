package budgetdata

import (
	"math"
	"strings"
	"testing"
)

// Placement in departments: every grant sub-head and every Appendix VI scheme
// is either mapped (with how) or listed as unmapped, and the two parts add up
// to the statewide totals.
func TestTransferMappingReconciles(t *testing.T) {
	ef, df, err := TransfersData()
	if err != nil {
		t.Fatal(err)
	}
	var mapped, unmapped [4]float64
	nMapped, nUnmapped := 0, 0
	for _, g := range ef.Grants {
		if g.Level != "sub_head" {
			continue
		}
		dst := &unmapped
		if len(g.DepartmentSlugs) > 0 {
			if (g.MappedBy != "demandNumber" && g.MappedBy != "schemeName") || g.DemandNo == 0 || g.Basis == "" {
				t.Errorf("%s mapped without a demand number or method: %+v", g.Code, g)
			}
			nMapped++
			dst = &mapped
		} else {
			nUnmapped++
		}
		for i, v := range g.Values {
			dst[i] += ptr(v)
		}
	}
	for i := range mapped {
		if mapped[i]+unmapped[i] != ef.GrantsDetailedTotal[i] {
			t.Errorf("pub 60 column %d: mapped %v + unmapped %v != %v", i, mapped[i], unmapped[i], ef.GrantsDetailedTotal[i])
		}
	}
	if nMapped != ef.Mapping.MappedRows || nUnmapped != ef.Mapping.UnmappedRows || nUnmapped != len(ef.Mapping.Unmapped) || nMapped+nUnmapped != 124 {
		t.Errorf("pub 60 counts %d+%d vs recorded %d+%d (%d listed)", nMapped, nUnmapped, ef.Mapping.MappedRows, ef.Mapping.UnmappedRows, len(ef.Mapping.Unmapped))
	}
	// Rows under a placed sub-head carry its placement.
	for _, g := range ef.Grants {
		if g.Level == "detailed_head" && g.DemandNo != 0 && len(g.DepartmentSlugs) == 0 {
			t.Errorf("%s has a demand number but no department", g.Code)
		}
	}

	var curM, curU, prevM, prevU float64
	dMapped, dUnmapped := 0, 0
	for _, r := range df.Rows {
		if len(r.DepartmentSlugs) > 0 {
			if (r.MappedBy != "agency" && r.MappedBy != "schemeName") || r.Basis == "" {
				t.Errorf("%s %d mapped without a method: %+v", r.Section, r.Sl, r)
			}
			dMapped++
			curM += ptr(r.AmountLakh)
			prevM += ptr(r.AmountPrevLakh)
		} else {
			dUnmapped++
			curU += ptr(r.AmountLakh)
			prevU += ptr(r.AmountPrevLakh)
		}
	}
	if math.Abs(curM+curU-df.TotalLakh[0]) > 0.005 || math.Abs(prevM+prevU-df.TotalLakh[1]) > 0.005 {
		t.Errorf("appendix vi: mapped %.2f + unmapped %.2f vs %.2f (2024-25); %.2f + %.2f vs %.2f (2023-24)",
			curM, curU, df.TotalLakh[0], prevM, prevU, df.TotalLakh[1])
	}
	if dMapped != df.Mapping.MappedRows || dUnmapped != df.Mapping.UnmappedRows || dUnmapped != len(df.Mapping.Unmapped) || dMapped+dUnmapped != 127 {
		t.Errorf("appendix vi counts %d+%d vs recorded %d+%d (%d listed)", dMapped, dUnmapped, df.Mapping.MappedRows, df.Mapping.UnmappedRows, len(df.Mapping.Unmapped))
	}
}

// Only the hand-checked exceptions (estimate_overrides.json) move a sub-head
// off its printed demand number: three scheme grants coded to Finance. The rows
// under each follow it, and Finance Commission grants stay on Finance.
func TestEstimateOverrides(t *testing.T) {
	ef, _, err := TransfersData()
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]string{
		"1601.06.101.FI": "school-education", // New India Literacy Programme
		"1601.06.101.FK": "cooperation-food", // computerisation of PACCS
		"1601.06.102.AF": "municipal-admin",  // Kovalam Basin storm water drains
	}
	moved := 0
	for _, g := range ef.Grants {
		if g.MappedBy != "schemeName" {
			if g.DemandNo == 16 && (len(g.DepartmentSlugs) != 1 || g.DepartmentSlugs[0] != "finance") {
				t.Errorf("%s: Demand 16 row placed %v without an override", g.Code, g.DepartmentSlugs)
			}
			continue
		}
		sub := strings.Join(strings.Split(g.Code, ".")[:4], ".")
		if g.DemandNo != 16 || len(g.DepartmentSlugs) != 1 || g.DepartmentSlugs[0] != want[sub] {
			t.Errorf("%s: Demand %d placed %v, want %q", g.Code, g.DemandNo, g.DepartmentSlugs, want[sub])
		}
		if g.Level == "sub_head" {
			moved++
		}
	}
	if moved != len(want) {
		t.Errorf("%d sub-heads moved, want %d", moved, len(want))
	}
}

// Per-department sums, pinned: what the 2026-27 budget expects (₹ crore, from
// the sub-heads' placement) and what the Union paid directly (2024-25).
func TestDepartmentTransfers(t *testing.T) {
	type want struct {
		estimates   int
		budget      float64
		direct      int
		directTotal float64
	}
	for slug, w := range map[string]want{
		"rural-development": {15, 12561.56, 5, 6020.87},
		"health":            {8, 2001.55, 8, 613.07},
		"school-education":  {5, 5764.04, 0, 0},
		"cooperation-food":  {2, 213.04, 4, 6094.96},
		"municipal-admin":   {9, 1875.60, 1, 731.71},
		"finance":           {9, 4009.50, 0, 0}, // 12 sub-heads print Demand 16; 3 moved
		"water-resources":   {6, 161.00, 1, 11.68},
		"hr-management":     {0, 0, 0, 0},       // Anna Institute of Management training: ".." both years, left unmapped
		"adi-dravidar":      {12, 247.21, 0, 0}, // keeps Demand 4 with Social Justice
		"social-justice":    {12, 247.21, 0, 0},
	} {
		est, dir, err := DepartmentTransfers(slug)
		if err != nil {
			t.Fatal(err)
		}
		if len(est.Schemes) != w.estimates || ptr(est.Total.Budget) != w.budget {
			t.Errorf("%s estimates: %d schemes, ₹%.2f cr; want %d, ₹%.2f cr", slug, len(est.Schemes), ptr(est.Total.Budget), w.estimates, w.budget)
		}
		if len(dir.Schemes) != w.direct || dir.Total.Year != w.directTotal {
			t.Errorf("%s direct: %d schemes, ₹%.2f cr; want %d, ₹%.2f cr", slug, len(dir.Schemes), dir.Total.Year, w.direct, w.directTotal)
		}
		for _, s := range est.Schemes {
			if !hasSlug(s.DepartmentSlugs, slug) || (s.MappedBy != "demandNumber" && s.MappedBy != "schemeName") {
				t.Errorf("%s: estimate %q placed %v by %q", slug, s.Name, s.DepartmentSlugs, s.MappedBy)
			}
		}
	}
	_, dir, _ := DepartmentTransfers("water-resources")
	if len(dir.Schemes) != 1 || dir.Schemes[0].Scheme != "National Hydrology Project" {
		t.Errorf("water-resources direct: %+v", dir.Schemes)
	}
	if _, df, _ := TransfersData(); df.Mapping.MappedRows != 51 || math.Abs(df.Mapping.MappedLakh[0]-1506663.39) > 0.005 {
		t.Errorf("appendix vi mapped: %d schemes, %.2f lakh", df.Mapping.MappedRows, df.Mapping.MappedLakh[0])
	}
	// A department with nothing placed gets empty (not null) lists.
	est, dir, _ := DepartmentTransfers("tourism-culture")
	if est.Schemes == nil || dir.Schemes == nil || len(est.Schemes)+len(dir.Schemes) != 0 {
		t.Errorf("tourism-culture should have none: %d %d", len(est.Schemes), len(dir.Schemes))
	}
	rd, _, _ := DepartmentTransfers("rural-development")
	found := false
	for _, s := range rd.Schemes {
		if strings.HasPrefix(s.Name, "Mahatma Gandhi National Rural Employment Guarantee") && s.DemandNo == 42 {
			found = true
		}
	}
	if !found {
		t.Error("MGNREGS missing from rural-development, Demand 42")
	}
}

// Every placed department exists in the registry.
func TestTransferDepartmentsExist(t *testing.T) {
	ef, df, _ := TransfersData()
	reg, err := DepartmentDocuments()
	if err != nil {
		t.Fatal(err)
	}
	for _, g := range ef.Grants {
		for _, s := range g.DepartmentSlugs {
			if _, ok := reg.Department(s); !ok {
				t.Errorf("%s: unknown department %s", g.Code, s)
			}
		}
	}
	for _, r := range df.Rows {
		for _, s := range r.DepartmentSlugs {
			if _, ok := reg.Department(s); !ok {
				t.Errorf("%s %d: unknown department %s", r.Section, r.Sl, s)
			}
		}
	}
}
