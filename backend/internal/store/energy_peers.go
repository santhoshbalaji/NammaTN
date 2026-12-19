package store

import (
	"context"
	"time"
)

// Annual comparisons of Tamil Nadu with the seven peer states, from official
// publications that come out once a year. Each value was read from the
// publication (page given) and checked again on 27 Nov 2026 before seeding.
// Different measures have different years: every measure carries its own
// period so the page never mixes them silently.

// Metric keys (annual peer measures).
const (
	MetricSupplyHoursRural = "supply_hours_rural"
	MetricSupplyHoursUrban = "supply_hours_urban"
	MetricPerCapitaKWh     = "per_capita_kwh"
	MetricRooftopSystems   = "rooftop_systems"
	MetricRooftopMW        = "rooftop_mw"
)

// Source keys (annual peer measures). AT&C losses for the peers come from the
// same PFC report as TNPDCL's (EnergySrcPFC).
const (
	EnergySrcSupplyHours = "mop-supply-hours-2023-24"
	EnergySrcPerCapita   = "cea-general-review-2025"
	EnergySrcRooftop     = "mnre-pm-surya-ghar"
	EnergySrcRating      = "pfc-integrated-rating-14"

	supplyHoursURL = "https://sansad.in/getFile/annex/267/AU1910_SeXJlL.pdf?source=pqars"
	perCapitaURL   = "https://cea.nic.in/api/dashboardReports/download-pdf/en/1a1de825-b4f6-42db-b876-fe91abbb280d"
	rooftopURL     = "https://sansad.in/getFile/lsapps/loksabhaquestions/annex/188/AU2806_bFn9By.pdf"
	ratingURL      = "https://cms.pfcindia.co.in/media/filer_public/8e/9e/8e9ee356-3def-4f5d-adf9-e64d27baa73c/14th_annual_integrated_rating_and_ranking_of_power_distribution_utilities_1.pdf"
)

// EnergyPeerCatalog describes the annual comparison sources.
var EnergyPeerCatalog = []EnergySourceInput{
	{Key: EnergySrcSupplyHours, Name: "Hours of power supply, rural and urban (2023-24)", Publisher: "Ministry of Power · Rajya Sabha unstarred question 1910 (17 Mar 2025)",
		URL: supplyHoursURL, Cadence: "annual (reviewed)",
		Methodology: "Average hours of supply per day in rural and urban areas of each state, as reported by the Ministry of Power (Annexure I). India = the national average in the same table."},
	{Key: EnergySrcPerCapita, Name: "Electricity use per person (2023-24)", Publisher: "Central Electricity Authority · General Review 2025",
		URL: perCapitaURL, Cadence: "annual (reviewed)",
		Methodology: "Gross electricity consumed in each state (utilities plus captive industry) divided by its mid-year population, in kWh per person per year (Table 9.9)."},
	{Key: EnergySrcRooftop, Name: "Rooftop solar systems installed under PM Surya Ghar", Publisher: "Ministry of New and Renewable Energy · Lok Sabha unstarred question 2806 (5 Aug 2026)",
		URL: rooftopURL, Cadence: "as published (reviewed)",
		Methodology: "Rooftop solar systems installed on homes under PM Surya Ghar: Muft Bijli Yojana since February 2024, and their capacity, as on 31 Jul 2026 (Annexure). A count, so larger states have more."},
	{Key: EnergySrcRating, Name: "14th Integrated Rating of power distribution utilities (2024-25)", Publisher: "Power Finance Corporation for the Ministry of Power",
		URL: ratingURL, Cadence: "annual (reviewed)",
		Methodology: "Each distribution utility is graded from A+ to D on finances, operations and governance; 54 state and private utilities were rated for 2024-25 (pp. 15–16). Only the state-owned utilities of the eight states are shown."},
}

// EnergyUtilityGrade is one state-owned distribution utility's annual rating.
type EnergyUtilityGrade struct {
	State   string  `json:"state"`
	Utility string  `json:"utility"`
	Grade   string  `json:"grade"`
	Score   float64 `json:"score"`
	Rank    int     `json:"rank"`
}

// energyUtilityGrades: PFC 14th Integrated Rating (FY 2024-25), state and
// private utilities table, pp. 15–16. Rank is out of 54.
var energyUtilityGrades = []EnergyUtilityGrade{
	{GeoTamilNadu, "TNPDCL", "B-", 43.92, 39},
	{"Maharashtra", "MSEDCL", "C", 16.63, 49},
	{"Gujarat", "UGVCL", "A+", 98.94, 4},
	{"Gujarat", "MGVCL", "A+", 98.60, 5},
	{"Gujarat", "DGVCL", "A+", 97.85, 6},
	{"Gujarat", "PGVCL", "A+", 95.74, 8},
	{"Karnataka", "MESCOM", "B", 56.44, 26},
	{"Karnataka", "CHESCOM", "B-", 36.85, 44},
	{"Karnataka", "HESCOM", "C", 27.15, 47},
	{"Karnataka", "GESCOM", "C", 18.45, 48},
	{"Karnataka", "BESCOM", "C-", 12.44, 51},
	{"Uttar Pradesh", "PVVNL", "A+", 86.57, 12},
	{"Uttar Pradesh", "DVVNL", "B-", 45.04, 38},
	{"Uttar Pradesh", "KESCO", "B-", 42.52, 40},
	{"Uttar Pradesh", "MVVNL", "B-", 38.82, 41},
	{"Uttar Pradesh", "PuVVNL", "C", 29.38, 45},
	{"Telangana", "TGSPDCL", "C-", 11.84, 52},
	{"Telangana", "TGNPDCL", "C-", 8.48, 54},
	{"Andhra Pradesh", "APCPDCL", "B", 67.53, 23},
	{"Andhra Pradesh", "APSPDCL", "B", 54.24, 27},
	{"Andhra Pradesh", "APEPDCL", "B", 50.46, 31},
	{"Kerala", "KSEBL", "B", 63.25, 24},
}

// EnergyPeerValue is one state's value of an annual measure.
type EnergyPeerValue struct {
	State string  `json:"state"`
	Value float64 `json:"value"`
}

// EnergyPeerMeasure is one annual measure across the peer states.
type EnergyPeerMeasure struct {
	Key         string            `json:"key"`
	Unit        string            `json:"unit"`
	PeriodLabel string            `json:"periodLabel"`
	SourceURL   string            `json:"sourceUrl"`
	SourcePage  string            `json:"sourcePage,omitempty"`
	Values      []EnergyPeerValue `json:"values"`
	India       *float64          `json:"india,omitempty"`
}

// EnergyAnnualPeers is the annual comparison block of /energy/stats.
type EnergyAnnualPeers struct {
	Measures    []EnergyPeerMeasure  `json:"measures"`
	Grades      []EnergyUtilityGrade `json:"grades"`
	GradesOf    int                  `json:"gradesOf"`
	GradesYear  string               `json:"gradesYear"`
	GradesURL   string               `json:"gradesUrl"`
	GradesPages string               `json:"gradesPages"`
}

// peerMeasureDefs maps each public measure key to its stored series.
var peerMeasureDefs = []struct{ key, source, metric string }{
	{"atc", EnergySrcPFC, MetricATCLoss},
	{"hoursRural", EnergySrcSupplyHours, MetricSupplyHoursRural},
	{"hoursUrban", EnergySrcSupplyHours, MetricSupplyHoursUrban},
	{"perCapita", EnergySrcPerCapita, MetricPerCapitaKWh},
	{"rooftop", EnergySrcRooftop, MetricRooftopSystems},
}

// annualPeers reads each measure's newest period for Tamil Nadu and the peers'
// values for that same period.
func (s *EnergyStore) annualPeers(ctx context.Context) (*EnergyAnnualPeers, error) {
	out := &EnergyAnnualPeers{Measures: []EnergyPeerMeasure{}, Grades: energyUtilityGrades, GradesOf: 54,
		GradesYear: "2024-25", GradesURL: ratingURL, GradesPages: "pp. 15–16"}
	for _, d := range peerMeasureDefs {
		p, err := s.latestPeriod(ctx, d.source, d.metric, GeoTamilNadu)
		if err != nil {
			return nil, err
		}
		if p == nil {
			continue
		}
		rows, err := s.pool.Query(ctx, `SELECT geo, value, unit, period_label, source_url, source_page FROM energy_series
			WHERE source_key=$1 AND metric=$2 AND period=$3`, d.source, d.metric, *p)
		if err != nil {
			return nil, err
		}
		m := EnergyPeerMeasure{Key: d.key, Values: []EnergyPeerValue{}}
		byGeo := map[string]float64{}
		for rows.Next() {
			var geo string
			var v float64
			if err := rows.Scan(&geo, &v, &m.Unit, &m.PeriodLabel, &m.SourceURL, &m.SourcePage); err != nil {
				rows.Close()
				return nil, err
			}
			byGeo[geo] = v
		}
		rows.Close()
		if err := rows.Err(); err != nil {
			return nil, err
		}
		for _, geo := range EnergyPeerStates {
			if v, ok := byGeo[geo]; ok {
				m.Values = append(m.Values, EnergyPeerValue{State: geo, Value: v})
			}
		}
		if v, ok := byGeo[GeoAllIndia]; ok {
			m.India = &v
		}
		out.Measures = append(out.Measures, m)
	}
	return out, nil
}

// seedEnergyPeers writes the reviewed annual peer values (idempotent).
func (s *EnergyStore) seedEnergyPeers(ctx context.Context) error {
	for _, src := range EnergyPeerCatalog {
		if err := s.UpsertEnergySource(ctx, src); err != nil {
			return err
		}
	}
	type row struct {
		geo string
		v   []float64
	}
	put := func(source, label, unit, url, page string, period time.Time, metrics []string, rows []row) error {
		var pts []EnergyPoint
		for _, r := range rows {
			for i, m := range metrics {
				pts = append(pts, EnergyPoint{Metric: m, Geo: r.geo, Period: period, PeriodLabel: label, Value: r.v[i], Unit: unit, SourceURL: url, SourcePage: page})
			}
		}
		_, err := s.UpsertEnergyPoints(ctx, source, pts)
		return err
	}

	// PFC Performance of Power Utilities 2024-25, Annexure 1.8: AT&C loss of
	// each state's state-owned utilities together; India = the state-sector total.
	if err := put(EnergySrcPFC, "2024-25", "percent", pfcFY25URL, "Annexure 1.8 (state totals)", fixedDay("2025-03-31"),
		[]string{MetricATCLoss}, []row{
			{"Maharashtra", []float64{17.69}}, {"Gujarat", []float64{8.25}}, {"Karnataka", []float64{11.92}},
			{"Uttar Pradesh", []float64{19.54}}, {"Telangana", []float64{19.84}}, {"Andhra Pradesh", []float64{7.87}},
			{"Kerala", []float64{6.61}}, {GeoAllIndia, []float64{15.40}},
		}); err != nil {
		return err
	}
	// MoP, Rajya Sabha UQ 1910 Annexure I: hours of supply per day, 2023-24.
	if err := put(EnergySrcSupplyHours, "2023-24", "hours/day", supplyHoursURL, "Annexure I", fixedDay("2024-03-31"),
		[]string{MetricSupplyHoursRural, MetricSupplyHoursUrban}, []row{
			{GeoTamilNadu, []float64{23.5, 24}}, {"Maharashtra", []float64{23.8, 23.9}}, {"Gujarat", []float64{23.7, 23.9}},
			{"Karnataka", []float64{21.4, 23.7}}, {"Uttar Pradesh", []float64{18.1, 23.4}}, {"Telangana", []float64{21.9, 24}},
			{"Andhra Pradesh", []float64{23.6, 23.9}}, {"Kerala", []float64{22.4, 24}}, {GeoAllIndia, []float64{21.9, 23.4}},
		}); err != nil {
		return err
	}
	// CEA General Review 2025, Table 9.9: per-capita consumption, 2023-24.
	if err := put(EnergySrcPerCapita, "2023-24", "kWh/person", perCapitaURL, "Table 9.9", fixedDay("2024-03-31"),
		[]string{MetricPerCapitaKWh}, []row{
			{GeoTamilNadu, []float64{1935}}, {"Maharashtra", []float64{1772}}, {"Gujarat", []float64{2473}},
			{"Karnataka", []float64{1680}}, {"Uttar Pradesh", []float64{750}}, {"Telangana", []float64{2508}},
			{"Andhra Pradesh", []float64{1784}}, {"Kerala", []float64{996}}, {GeoAllIndia, []float64{1400}},
		}); err != nil {
		return err
	}
	// MNRE, Lok Sabha UQ 2806 Annexure: PM Surya Ghar systems and MW, 31 Jul 2026.
	rooftop := []row{
		{GeoTamilNadu, []float64{87039, 315.97}}, {"Maharashtra", []float64{702461, 2576.93}}, {"Gujarat", []float64{773369, 2897.64}},
		{"Karnataka", []float64{23185, 94.68}}, {"Uttar Pradesh", []float64{715951, 2411.90}}, {"Telangana", []float64{55596, 204.90}},
		{"Andhra Pradesh", []float64{266417, 814.09}}, {"Kerala", []float64{310544, 1203.02}}, {GeoAllIndia, []float64{4119791, 14653.23}},
	}
	systems, mw := make([]row, len(rooftop)), make([]row, len(rooftop))
	for i, r := range rooftop {
		systems[i], mw[i] = row{r.geo, r.v[:1]}, row{r.geo, r.v[1:]}
	}
	jul := fixedDay("2026-07-31")
	if err := put(EnergySrcRooftop, "31 Jul 2026", "systems", rooftopURL, "Annexure", jul, []string{MetricRooftopSystems}, systems); err != nil {
		return err
	}
	return put(EnergySrcRooftop, "31 Jul 2026", "MW", rooftopURL, "Annexure", jul, []string{MetricRooftopMW}, mw)
}
