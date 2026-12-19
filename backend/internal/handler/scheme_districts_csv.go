package handler

// CSV downloads of the district snapshots (budget_sources.go lists them): one
// row per district and one per year for each scheme. Units are in the column
// names. Each row carries the portal link it was read from and the date it was
// read.

import (
	"context"
	"math"
	"strconv"
	"strings"

	"nammatn/backend/internal/budgetdata"
)

const publisherUnionMIS = "union-mis"

// schemeFor returns the snapshot when slug is empty or one of its departments.
func schemeFor(key, slug string) (budgetdata.SchemeDistricts, bool, error) {
	s, _, err := budgetdata.SchemeDistrictsData(key)
	if err != nil {
		return s, false, err
	}
	return s, slug == "" || containsString(s.DepartmentSlugs, slug), nil
}

func joinSlugs(s budgetdata.SchemeDistricts) string { return strings.Join(s.DepartmentSlugs, ";") }

func headerWithYears(base []string, years []string, cols func(fy string) []string) []string {
	h := append([]string{}, base...)
	for _, fy := range years {
		h = append(h, cols(csvYear(fy))...)
	}
	return h
}

// pct is part/whole as a percentage to two decimals ("" when there is no whole).
func pct(part, whole int) string {
	if whole == 0 {
		return ""
	}
	return num(math.Round(float64(part)*10000/float64(whole)) / 100)
}

// csvJJMDistricts: tap coverage and scheme-tagged spend per rural district.
func csvJJMDistricts(_ context.Context, _ *DepartmentBudgetHandler, _, slug string) (*csvTable, error) {
	s, ok, err := schemeFor(budgetdata.SchemeJJM, slug)
	if err != nil {
		return nil, err
	}
	j := s.JJM
	var years []string
	for _, y := range j.Years {
		years = append(years, y.FY)
	}
	t := &csvTable{edition: "as read " + s.AsOf, unit: "as printed", publisher: publisherUnionMIS, source: j.Source.Coverage,
		header: headerWithYears([]string{"department_slugs", "lgd_code", "district", "source_district", "households", "with_tap",
			"with_tap_pct", "with_tap_2019_04_01", "villages", "villages_100pct", "villages_certified", "district_certified"}, years,
			func(fy string) []string {
				return []string{"schemes_" + fy, "central_expenditure_" + fy + "_lakh", "state_expenditure_" + fy + "_lakh"}
			})}
	t.header = append(t.header, "as_of", "source_url")
	if !ok {
		return t, nil
	}
	for _, d := range j.Districts {
		row := []string{joinSlugs(s), strconv.Itoa(d.LGDCode), d.Name, d.SourceName, strconv.Itoa(d.Households), strconv.Itoa(d.WithTap),
			pct(d.WithTap, d.Households), strconv.Itoa(d.WithTapAtStart), strconv.Itoa(d.Villages), strconv.Itoa(d.VillagesFull),
			strconv.Itoa(d.VillagesCertified), boolCell(d.Certified)}
		for _, sp := range d.Spend {
			row = append(row, num(float64(sp.Schemes)), num(sp.CentralLakh), num(sp.StateLakh))
		}
		t.rows = append(t.rows, append(row, s.AsOf, j.Source.DistrictSpend))
	}
	return t, nil
}

// csvJJMYears: the mission's State account by year (₹ crore) and the scheme-tagged spend (₹ lakh).
func csvJJMYears(_ context.Context, _ *DepartmentBudgetHandler, _, slug string) (*csvTable, error) {
	s, ok, err := schemeFor(budgetdata.SchemeJJM, slug)
	if err != nil {
		return nil, err
	}
	j := s.JJM
	t := &csvTable{edition: "as read " + s.AsOf, unit: "as printed", publisher: publisherUnionMIS, source: j.Source.StateFinance,
		header: []string{"department_slugs", "year", "opening_balance_cr", "central_allocation_cr", "central_release_cr", "state_release_cr",
			"central_expenditure_cr", "state_expenditure_cr", "total_expenditure_cr", "bank_interest_cr", "other_deposits_cr", "closing_balance_cr",
			"scheme_tagged_schemes", "scheme_tagged_spend_lakh", "as_of", "source_url"}}
	if !ok {
		return t, nil
	}
	for _, y := range j.Years {
		t.rows = append(t.rows, []string{joinSlugs(s), y.FY, num(y.OpeningCr), num(y.AllocationCr), num(y.CentralReleaseCr), numPtr(y.StateReleaseCr),
			num(y.ExpCentralCr), num(y.ExpStateCr), num(y.ExpTotalCr), num(y.InterestCr), num(y.OtherDepositsCr), num(y.ClosingCr),
			num(float64(y.Schemes)), num(y.SchemeSpendLakh), s.AsOf, j.Source.StateFinance})
	}
	return t, nil
}

// csvWDCDistricts: projects, spending and outputs for each district with a WDC-PMKSY 2.0 project.
func csvWDCDistricts(_ context.Context, _ *DepartmentBudgetHandler, _, slug string) (*csvTable, error) {
	s, ok, err := schemeFor(budgetdata.SchemeWDC, slug)
	if err != nil {
		return nil, err
	}
	w := s.WDC
	header := []string{"department_slugs", "lgd_code", "district", "source_district", "projects", "area_ha", "cost_lakh", "central_share_lakh",
		"state_share_lakh", "expenditure_rs", "expenditure_district_level_rs", "expenditure_block_level_rs", "expenditure_gram_level_rs",
		"expenditure_village_level_rs", "person_days", "farmers_benefitted", "farmers_women"}
	for _, o := range w.State.Outputs {
		header = append(header, "output_"+o.Code+"_target", "output_"+o.Code+"_achieved")
	}
	header = append(header, "projects_named", "as_of", "source_url")
	t := &csvTable{edition: "as read " + s.AsOf, unit: "as printed", publisher: publisherUnionMIS, source: w.Source.Portal, header: header}
	if !ok {
		return t, nil
	}
	for _, d := range w.Districts {
		lv := d.ExpenditureByLevel
		row := []string{joinSlugs(s), strconv.Itoa(d.LGDCode), d.Name, d.SourceName, strconv.Itoa(d.Projects), num(d.AreaHa), num(d.CostLakh),
			num(d.CentralLakh), num(d.StateLakh), num(float64(d.ExpenditureRs)), num(float64(lv.District)), num(float64(lv.Block)),
			num(float64(lv.Gram)), num(float64(lv.Village)), num(float64(d.PersonDays)), num(float64(d.Farmers)), num(float64(d.FarmersWomen))}
		for _, o := range w.State.Outputs {
			tgt, ach := "", ""
			for _, x := range d.Outputs {
				if x.Code == o.Code {
					tgt, ach = num(x.Target), num(x.Achieved)
				}
			}
			row = append(row, tgt, ach)
		}
		var names []string
		for _, p := range d.ProjectList {
			names = append(names, p.Name)
		}
		t.rows = append(t.rows, append(row, strings.Join(names, "; "), s.AsOf, w.Source.Portal))
	}
	return t, nil
}

// csvWDCYears: Union release orders, treasury receipts passed to the nodal agency, and expenditure by year.
func csvWDCYears(_ context.Context, _ *DepartmentBudgetHandler, _, slug string) (*csvTable, error) {
	s, ok, err := schemeFor(budgetdata.SchemeWDC, slug)
	if err != nil {
		return nil, err
	}
	w := s.WDC
	t := &csvTable{edition: "as read " + s.AsOf, unit: "as printed", publisher: publisherUnionMIS, source: w.Source.Portal,
		header: []string{"department_slugs", "year", "union_release_orders_rs", "treasury_to_slna_central_rs", "treasury_to_slna_state_rs",
			"expenditure_lakh", "as_of", "source_url"}}
	if !ok {
		return t, nil
	}
	for _, y := range w.Years {
		t.rows = append(t.rows, []string{joinSlugs(s), y.FY, num(float64(y.GoIReleaseRs)), num(float64(y.CentralToSlnaRs)),
			num(float64(y.StateToSlnaRs)), numPtr(y.ExpenditureLakh), s.AsOf, w.Source.Portal})
	}
	return t, nil
}
