package store

import (
	"context"
	"fmt"
	"time"
)

// Official power statistics, kept as dated series so every figure on the
// public /energy page carries its own period, source and refresh status.
//
//   - energy_sources: one row per official publisher feed (CEA capacity,
//     Grid-India daily supply, MNRE renewables, PFC finances …) with its
//     cadence and last successful refresh.
//   - energy_series: one value per (source, metric, state, period). Feeds
//     upsert by that key; a later revision of the same period replaces the
//     value and keeps the change visible through updated_at.
//
// Automated feeds (internal/energysync) write here; reviewed annual figures
// are seeded from official publications with their page references.

// Canonical state names used as the `geo` key. India-level rows use AllIndia.
const (
	GeoTamilNadu = "Tamil Nadu"
	GeoAllIndia  = "All India"
)

// EnergyPeerStates are the comparison set shared with the Industries page.
var EnergyPeerStates = []string{GeoTamilNadu, "Maharashtra", "Gujarat", "Karnataka", "Uttar Pradesh", "Telangana", "Andhra Pradesh", "Kerala"}

// Metric keys.
const (
	// CEA/NPP location-wise installed capacity (MW), monthly.
	MetricCapCoal    = "cap_coal_mw"
	MetricCapLignite = "cap_lignite_mw"
	MetricCapGas     = "cap_gas_mw"
	MetricCapDiesel  = "cap_diesel_mw"
	MetricCapHydro   = "cap_hydro_mw"
	MetricCapRES     = "cap_res_mw"
	MetricCapNuclear = "cap_nuclear_mw"
	MetricCapTotal   = "cap_total_mw"
	MetricCapState   = "cap_state_sector_mw"
	MetricCapPrivate = "cap_private_sector_mw"
	MetricCapCentral = "cap_central_sector_mw"
	// Grid-India daily power supply position.
	MetricDemandMetMW      = "demand_met_mw"
	MetricPeakShortageMW   = "peak_shortage_mw"
	MetricEnergyMetMU      = "energy_met_mu"
	MetricEnergyShortageMU = "energy_shortage_mu"
	// MNRE renewable capacity by source (MW), monthly snapshot.
	MetricRESolarGround  = "re_solar_ground_mw"
	MetricRESolarRooftop = "re_solar_rooftop_mw"
	MetricRESolarOffgrid = "re_solar_offgrid_mw"
	MetricRESolar        = "re_solar_mw"
	MetricREWind         = "re_wind_mw"
	MetricREBio          = "re_bio_mw"
	MetricRESmallHydro   = "re_small_hydro_mw"
	MetricRELargeHydro   = "re_large_hydro_mw"
	MetricRETotal        = "re_total_mw"
	// PFC Performance of Power Utilities (TNPDCL), annual.
	MetricATCLoss       = "atc_loss_pct"
	MetricCollectionEff = "collection_efficiency_pct"
	MetricBillingEff    = "billing_efficiency_pct"
)

// Source keys.
const (
	EnergySrcCEACapacity = "cea-installed-capacity"
	EnergySrcGridDaily   = "gridindia-daily-psp"
	EnergySrcMNRE        = "mnre-re-capacity"
	EnergySrcPFC         = "pfc-performance-2024-25"

	pfcFY25URL = "https://cms.pfcindia.co.in/media/documents/Report%20on%20Performance%20of%20Power%20Utilities%202024-25.pdf"
)

func (s *EnergyStore) EnsureStatsSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS energy_sources (
			key             TEXT PRIMARY KEY,
			name            TEXT NOT NULL,
			publisher       TEXT NOT NULL,
			url             TEXT NOT NULL DEFAULT '',
			cadence         TEXT NOT NULL DEFAULT '',
			methodology     TEXT NOT NULL DEFAULT '',
			data_as_of      DATE,
			last_attempt_at TIMESTAMPTZ,
			last_success_at TIMESTAMPTZ,
			last_error      TEXT NOT NULL DEFAULT '',
			updated_at      TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE TABLE IF NOT EXISTS energy_series (
			id           BIGSERIAL PRIMARY KEY,
			source_key   TEXT NOT NULL REFERENCES energy_sources (key) ON DELETE CASCADE,
			metric       TEXT NOT NULL,
			geo          TEXT NOT NULL,
			period       DATE NOT NULL,
			period_label TEXT NOT NULL DEFAULT '',
			value        DOUBLE PRECISION NOT NULL,
			unit         TEXT NOT NULL,
			source_url   TEXT NOT NULL DEFAULT '',
			source_page  TEXT NOT NULL DEFAULT '',
			provisional  BOOLEAN NOT NULL DEFAULT false,
			updated_at   TIMESTAMPTZ NOT NULL DEFAULT now(),
			UNIQUE (source_key, metric, geo, period)
		);
		CREATE INDEX IF NOT EXISTS idx_energy_series_lookup ON energy_series (metric, geo, period DESC);`)
	return err
}

// EnergySourceInput describes one official feed.
type EnergySourceInput struct {
	Key, Name, Publisher, URL, Cadence, Methodology string
}

// EnergyPoint is one value to store.
type EnergyPoint struct {
	Metric, Geo, PeriodLabel, Unit, SourceURL, SourcePage string
	Period                                                time.Time
	Value                                                 float64
	Provisional                                           bool
}

// UpsertEnergySource registers (or refreshes the description of) a feed.
func (s *EnergyStore) UpsertEnergySource(ctx context.Context, in EnergySourceInput) error {
	_, err := s.pool.Exec(ctx, `INSERT INTO energy_sources (key, name, publisher, url, cadence, methodology)
		VALUES ($1,$2,$3,$4,$5,$6)
		ON CONFLICT (key) DO UPDATE SET name=EXCLUDED.name, publisher=EXCLUDED.publisher, url=EXCLUDED.url,
		cadence=EXCLUDED.cadence, methodology=EXCLUDED.methodology, updated_at=now()`,
		in.Key, in.Name, in.Publisher, in.URL, in.Cadence, in.Methodology)
	return err
}

// UpsertEnergyPoints writes a batch for one source in one transaction and
// advances the source's data_as_of to the newest period written. Returns the
// number of rows inserted or whose value changed.
func (s *EnergyStore) UpsertEnergyPoints(ctx context.Context, sourceKey string, pts []EnergyPoint) (int, error) {
	if len(pts) == 0 {
		return 0, nil
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	changed := 0
	var newest time.Time
	for _, p := range pts {
		tag, err := tx.Exec(ctx, `INSERT INTO energy_series
			(source_key, metric, geo, period, period_label, value, unit, source_url, source_page, provisional)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10)
			ON CONFLICT (source_key, metric, geo, period) DO UPDATE SET value=EXCLUDED.value,
			  period_label=EXCLUDED.period_label, unit=EXCLUDED.unit, source_url=EXCLUDED.source_url,
			  source_page=EXCLUDED.source_page, provisional=EXCLUDED.provisional, updated_at=now()
			WHERE energy_series.value IS DISTINCT FROM EXCLUDED.value
			   OR energy_series.source_url IS DISTINCT FROM EXCLUDED.source_url`,
			sourceKey, p.Metric, p.Geo, p.Period, p.PeriodLabel, p.Value, p.Unit, p.SourceURL, p.SourcePage, p.Provisional)
		if err != nil {
			return 0, fmt.Errorf("upsert %s/%s/%s: %w", p.Metric, p.Geo, p.Period.Format("2006-01-02"), err)
		}
		changed += int(tag.RowsAffected())
		if p.Period.After(newest) {
			newest = p.Period
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE energy_sources SET data_as_of = GREATEST(COALESCE(data_as_of, $2), $2), updated_at=now() WHERE key=$1`,
		sourceKey, newest); err != nil {
		return 0, err
	}
	return changed, tx.Commit(ctx)
}

// MarkEnergySync records the outcome of a feed refresh attempt.
func (s *EnergyStore) MarkEnergySync(ctx context.Context, sourceKey string, syncErr error) error {
	if syncErr != nil {
		_, err := s.pool.Exec(ctx, `UPDATE energy_sources SET last_attempt_at=now(), last_error=$2, updated_at=now() WHERE key=$1`,
			sourceKey, truncate(syncErr.Error(), 500))
		return err
	}
	_, err := s.pool.Exec(ctx, `UPDATE energy_sources SET last_attempt_at=now(), last_success_at=now(), last_error='', updated_at=now() WHERE key=$1`, sourceKey)
	return err
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n]
}

// HasEnergyPeriod reports whether a source already holds a period for a geo.
func (s *EnergyStore) HasEnergyPeriod(ctx context.Context, sourceKey, metric, geo string, period time.Time) (bool, error) {
	var ok bool
	err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM energy_series WHERE source_key=$1 AND metric=$2 AND geo=$3 AND period=$4)`,
		sourceKey, metric, geo, period).Scan(&ok)
	return ok, err
}

// ── Public read model ────────────────────────────────────────────────────────

// EnergyStatValue is one dated figure.
type EnergyStatValue struct {
	Value       float64   `json:"value"`
	Unit        string    `json:"unit"`
	Period      time.Time `json:"period"`
	PeriodLabel string    `json:"periodLabel,omitempty"`
	SourceURL   string    `json:"sourceUrl,omitempty"`
	SourcePage  string    `json:"sourcePage,omitempty"`
	Provisional bool      `json:"provisional"`
}

// EnergyStateCapacity is one state's installed capacity by fuel (MW).
type EnergyStateCapacity struct {
	State             string  `json:"state"`
	CoalMW            float64 `json:"coalMw"`
	LigniteMW         float64 `json:"ligniteMw"`
	GasMW             float64 `json:"gasMw"`
	DieselMW          float64 `json:"dieselMw"`
	HydroMW           float64 `json:"hydroMw"`
	RESMW             float64 `json:"resMw"`
	NuclearMW         float64 `json:"nuclearMw"`
	TotalMW           float64 `json:"totalMw"`
	RenewableSharePct float64 `json:"renewableSharePct"`
}

// EnergyCapacityStats is the latest CEA capacity month.
type EnergyCapacityStats struct {
	AsOf      time.Time             `json:"asOf"`
	SourceURL string                `json:"sourceUrl"`
	States    []EnergyStateCapacity `json:"states"`
	// Tamil Nadu by owner (MW).
	StateSectorMW   float64 `json:"stateSectorMw"`
	PrivateSectorMW float64 `json:"privateSectorMw"`
	CentralSectorMW float64 `json:"centralSectorMw"`
}

// EnergyRenewables is Tamil Nadu's renewable capacity by source (MNRE).
type EnergyRenewables struct {
	AsOf          time.Time `json:"asOf"`
	SourceURL     string    `json:"sourceUrl"`
	SolarGroundMW float64   `json:"solarGroundMw"`
	SolarRoofMW   float64   `json:"solarRooftopMw"`
	SolarOffMW    float64   `json:"solarOffgridMw"`
	SolarMW       float64   `json:"solarMw"`
	WindMW        float64   `json:"windMw"`
	BioMW         float64   `json:"bioMw"`
	SmallHydroMW  float64   `json:"smallHydroMw"`
	LargeHydroMW  float64   `json:"largeHydroMw"`
	TotalMW       float64   `json:"totalMw"`
}

// EnergyDailyPoint is one day of Tamil Nadu's supply position.
type EnergyDailyPoint struct {
	Date             time.Time `json:"date"`
	DemandMetMW      float64   `json:"demandMetMw"`
	PeakShortageMW   float64   `json:"peakShortageMw"`
	EnergyMetMU      float64   `json:"energyMetMu"`
	EnergyShortageMU float64   `json:"energyShortageMu"`
}

// EnergyStatePeak is one state's latest daily maximum demand met.
type EnergyStatePeak struct {
	State       string    `json:"state"`
	Date        time.Time `json:"date"`
	DemandMetMW float64   `json:"demandMetMw"`
	EnergyMetMU float64   `json:"energyMetMu"`
}

// EnergyDailyStats is the recent daily series plus the peers' latest day.
type EnergyDailyStats struct {
	SourceURL string             `json:"sourceUrl"`
	Points    []EnergyDailyPoint `json:"points"`
	Peers     []EnergyStatePeak  `json:"peers"`
}

// EnergyUtilityStats is TNPDCL's latest annual performance (PFC).
type EnergyUtilityStats struct {
	Year                    string   `json:"year"`
	Utility                 string   `json:"utility"`
	ATCLossPct              *float64 `json:"atcLossPct,omitempty"`
	CollectionEfficiencyPct *float64 `json:"collectionEfficiencyPct,omitempty"`
	BillingEfficiencyPct    *float64 `json:"billingEfficiencyPct,omitempty"`
	SourceURL               string   `json:"sourceUrl"`
	SourcePage              string   `json:"sourcePage,omitempty"`
}

// EnergySourceStatus is a feed's provenance and freshness.
type EnergySourceStatus struct {
	Key           string     `json:"key"`
	Name          string     `json:"name"`
	Publisher     string     `json:"publisher"`
	URL           string     `json:"url"`
	Cadence       string     `json:"cadence"`
	Methodology   string     `json:"methodology,omitempty"`
	DataAsOf      *time.Time `json:"dataAsOf,omitempty"`
	LastSuccessAt *time.Time `json:"lastSuccessAt,omitempty"`
}

// EnergyStats is the /energy/stats payload.
type EnergyStats struct {
	Capacity   *EnergyCapacityStats `json:"capacity,omitempty"`
	Renewables *EnergyRenewables    `json:"renewables,omitempty"`
	Daily      EnergyDailyStats     `json:"daily"`
	Utility    *EnergyUtilityStats  `json:"utility,omitempty"`
	// Annual comparisons with the peer states (AT&C, supply hours, use per
	// person, rooftop solar, utility ratings), each with its own year.
	Annual  *EnergyAnnualPeers   `json:"annual,omitempty"`
	Sources []EnergySourceStatus `json:"sources"`
}

// latestPeriod returns a source's newest period for a metric (any geo).
func (s *EnergyStore) latestPeriod(ctx context.Context, sourceKey, metric, geo string) (*time.Time, error) {
	var p *time.Time
	err := s.pool.QueryRow(ctx, `SELECT max(period) FROM energy_series WHERE source_key=$1 AND metric=$2 AND geo=$3`,
		sourceKey, metric, geo).Scan(&p)
	return p, err
}

// valuesAt returns metric → value (and the source URL) for one source/geo/period.
func (s *EnergyStore) valuesAt(ctx context.Context, sourceKey, geo string, period time.Time) (map[string]float64, string, string, error) {
	rows, err := s.pool.Query(ctx, `SELECT metric, value, source_url, source_page FROM energy_series
		WHERE source_key=$1 AND geo=$2 AND period=$3`, sourceKey, geo, period)
	if err != nil {
		return nil, "", "", err
	}
	defer rows.Close()
	out := map[string]float64{}
	var url, page string
	for rows.Next() {
		var m, u, pg string
		var v float64
		if err := rows.Scan(&m, &v, &u, &pg); err != nil {
			return nil, "", "", err
		}
		out[m] = v
		if url == "" {
			url, page = u, pg
		}
	}
	return out, url, page, rows.Err()
}

// Stats assembles the public statistics payload from the stored series.
func (s *EnergyStore) Stats(ctx context.Context) (*EnergyStats, error) {
	out := &EnergyStats{Daily: EnergyDailyStats{Points: []EnergyDailyPoint{}, Peers: []EnergyStatePeak{}}, Sources: []EnergySourceStatus{}}

	// Capacity: newest CEA month that has Tamil Nadu.
	if p, err := s.latestPeriod(ctx, EnergySrcCEACapacity, MetricCapTotal, GeoTamilNadu); err != nil {
		return nil, err
	} else if p != nil {
		capStats := &EnergyCapacityStats{AsOf: *p, States: []EnergyStateCapacity{}}
		for _, geo := range append(append([]string{}, EnergyPeerStates...), GeoAllIndia) {
			v, url, _, err := s.valuesAt(ctx, EnergySrcCEACapacity, geo, *p)
			if err != nil {
				return nil, err
			}
			if v[MetricCapTotal] <= 0 {
				continue
			}
			if capStats.SourceURL == "" && geo == GeoTamilNadu {
				capStats.SourceURL = url
			}
			sc := EnergyStateCapacity{State: geo, CoalMW: v[MetricCapCoal], LigniteMW: v[MetricCapLignite], GasMW: v[MetricCapGas],
				DieselMW: v[MetricCapDiesel], HydroMW: v[MetricCapHydro], RESMW: v[MetricCapRES], NuclearMW: v[MetricCapNuclear], TotalMW: v[MetricCapTotal]}
			sc.RenewableSharePct = (sc.HydroMW + sc.RESMW) * 100 / sc.TotalMW
			capStats.States = append(capStats.States, sc)
			if geo == GeoTamilNadu {
				capStats.StateSectorMW, capStats.PrivateSectorMW, capStats.CentralSectorMW = v[MetricCapState], v[MetricCapPrivate], v[MetricCapCentral]
			}
		}
		out.Capacity = capStats
	}

	// Renewables by source: newest MNRE month.
	if p, err := s.latestPeriod(ctx, EnergySrcMNRE, MetricRETotal, GeoTamilNadu); err != nil {
		return nil, err
	} else if p != nil {
		v, url, _, err := s.valuesAt(ctx, EnergySrcMNRE, GeoTamilNadu, *p)
		if err != nil {
			return nil, err
		}
		out.Renewables = &EnergyRenewables{AsOf: *p, SourceURL: url, SolarGroundMW: v[MetricRESolarGround], SolarRoofMW: v[MetricRESolarRooftop],
			SolarOffMW: v[MetricRESolarOffgrid], SolarMW: v[MetricRESolar], WindMW: v[MetricREWind], BioMW: v[MetricREBio],
			SmallHydroMW: v[MetricRESmallHydro], LargeHydroMW: v[MetricRELargeHydro], TotalMW: v[MetricRETotal]}
	}

	// Daily supply: the last 60 days for Tamil Nadu.
	rows, err := s.pool.Query(ctx, `SELECT period,
			max(value) FILTER (WHERE metric=$2), max(value) FILTER (WHERE metric=$3),
			max(value) FILTER (WHERE metric=$4), max(value) FILTER (WHERE metric=$5), max(source_url)
		FROM energy_series WHERE source_key=$1 AND geo=$6 AND period >= CURRENT_DATE - 60
		GROUP BY period ORDER BY period`,
		EnergySrcGridDaily, MetricDemandMetMW, MetricPeakShortageMW, MetricEnergyMetMU, MetricEnergyShortageMU, GeoTamilNadu)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var d EnergyDailyPoint
		var dm, ps, em, es *float64
		var url *string
		if err := rows.Scan(&d.Date, &dm, &ps, &em, &es, &url); err != nil {
			rows.Close()
			return nil, err
		}
		if dm == nil {
			continue
		}
		d.DemandMetMW = *dm
		d.PeakShortageMW, d.EnergyMetMU, d.EnergyShortageMU = deref(ps), deref(em), deref(es)
		out.Daily.Points = append(out.Daily.Points, d)
		if url != nil {
			out.Daily.SourceURL = *url
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if n := len(out.Daily.Points); n > 0 {
		last := out.Daily.Points[n-1].Date
		for _, geo := range EnergyPeerStates {
			v, _, _, err := s.valuesAt(ctx, EnergySrcGridDaily, geo, last)
			if err != nil {
				return nil, err
			}
			if v[MetricDemandMetMW] > 0 {
				out.Daily.Peers = append(out.Daily.Peers, EnergyStatePeak{State: geo, Date: last, DemandMetMW: v[MetricDemandMetMW], EnergyMetMU: v[MetricEnergyMetMU]})
			}
		}
	}

	// TNPDCL annual performance (PFC).
	if p, err := s.latestPeriod(ctx, EnergySrcPFC, MetricATCLoss, GeoTamilNadu); err != nil {
		return nil, err
	} else if p != nil {
		v, url, page, err := s.valuesAt(ctx, EnergySrcPFC, GeoTamilNadu, *p)
		if err != nil {
			return nil, err
		}
		u := &EnergyUtilityStats{Year: fmt.Sprintf("%d-%02d", p.Year()-1, p.Year()%100), Utility: "TNPDCL", SourceURL: url, SourcePage: page}
		if x, ok := v[MetricATCLoss]; ok {
			u.ATCLossPct = &x
		}
		if x, ok := v[MetricCollectionEff]; ok {
			u.CollectionEfficiencyPct = &x
		}
		if x, ok := v[MetricBillingEff]; ok {
			u.BillingEfficiencyPct = &x
		}
		out.Utility = u
	}

	annual, err := s.annualPeers(ctx)
	if err != nil {
		return nil, err
	}
	out.Annual = annual

	srcRows, err := s.pool.Query(ctx, `SELECT key, name, publisher, url, cadence, methodology, data_as_of, last_success_at
		FROM energy_sources ORDER BY key`)
	if err != nil {
		return nil, err
	}
	defer srcRows.Close()
	for srcRows.Next() {
		var st EnergySourceStatus
		if err := srcRows.Scan(&st.Key, &st.Name, &st.Publisher, &st.URL, &st.Cadence, &st.Methodology, &st.DataAsOf, &st.LastSuccessAt); err != nil {
			return nil, err
		}
		out.Sources = append(out.Sources, st)
	}
	return out, srcRows.Err()
}

func deref(p *float64) float64 {
	if p == nil {
		return 0
	}
	return *p
}

// ── Reviewed official snapshots (seeded every boot, idempotent) ──────────────

// EnergySourceCatalog describes every feed the page shows.
var EnergySourceCatalog = []EnergySourceInput{
	{Key: EnergySrcCEACapacity, Name: "Installed capacity by state and fuel (location-wise)", Publisher: "Central Electricity Authority · National Power Portal",
		URL: "https://npp.gov.in/publishedReports", Cadence: "monthly",
		Methodology: "Physically located capacity in each state on the last day of the month, by fuel (coal, lignite, gas, diesel, hydro, other renewables, nuclear) and owner (state, private, central). Renewable share = (hydro + other renewables) ÷ total."},
	{Key: EnergySrcGridDaily, Name: "Daily power supply position", Publisher: "Grid Controller of India (Grid-India) · NLDC",
		URL: "https://grid-india.in/en/reports/daily-psp-report", Cadence: "daily",
		Methodology: "Each state's maximum demand met during the day (MW), shortage at that maximum (MW), energy met (MU = million kWh) and energy shortage (MU), from the national daily report for the previous day."},
	{Key: EnergySrcMNRE, Name: "State-wise installed renewable capacity", Publisher: "Ministry of New and Renewable Energy",
		URL: "https://mnre.gov.in/documents/guidelines/physical-achievements-kzN2kTMtQWa?pageTitle=Physical-Achievements-2", Cadence: "monthly (reviewed)",
		Methodology: "Location-based renewable capacity by source: solar (ground-mounted, rooftop, off-grid/KUSUM), wind, bio-power, small and large hydro. MNRE's total differs slightly from CEA's because of rounding and an unallocated national row."},
	{Key: EnergySrcPFC, Name: "Report on Performance of Power Utilities 2024-25", Publisher: "Power Finance Corporation",
		URL: pfcFY25URL, Cadence: "annual",
		Methodology: "TNPDCL (distribution only, after the 2024 restructuring): AT&C loss — the share of electricity input that is lost or not paid for; billing and collection efficiency (Annexure 1.8). For the comparison, each state's state-owned utilities together; India = the state-sector total (15.40%)."},
}

func fixedDay(s string) time.Time {
	t, _ := time.Parse("2006-01-02", s)
	return t
}

// SeedEnergyStats registers the sources and seeds the reviewed official
// snapshots (verified 26 Nov 2026). Feed refreshes overwrite or extend them;
// an unreachable publisher therefore never leaves the page empty.
func (s *EnergyStore) SeedEnergyStats(ctx context.Context) error {
	for _, src := range EnergySourceCatalog {
		if err := s.UpsertEnergySource(ctx, src); err != nil {
			return err
		}
	}
	// TANGEDCO's distribution business is TNPDCL since 27 Jun 2024 (TNERC
	// Order 6/2025 §1.1.10); relabel substations imported before the rename.
	if _, err := s.pool.Exec(ctx, `UPDATE power_substations SET utility='TNPDCL', updated_at=now() WHERE utility='TANGEDCO'`); err != nil {
		return err
	}
	// CEA/NPP capacity, 31 Oct 2026 (capacity2-{Southern,Western,Northern}-2026-10.pdf, capacity1-2026-10.pdf).
	oct := fixedDay("2026-10-31")
	capURL := "https://npp.gov.in/public-reports/cea/monthly/installcap/2026/OCT/capacity2-Southern-2026-10.pdf"
	type capRow struct {
		geo, url                                               string
		coal, lignite, gas, diesel, hydro, res, nuclear, total float64
	}
	caps := []capRow{
		{GeoTamilNadu, capURL, 12202.50, 3640.00, 724.58, 0, 2203.20, 28247.12, 2440.00, 49457.40},
	}
	if has, err := s.HasEnergyPeriod(ctx, EnergySrcCEACapacity, MetricCapTotal, GeoTamilNadu, oct); err != nil {
		return err
	} else if !has {
		var pts []EnergyPoint
		for _, c := range caps {
			for m, v := range map[string]float64{MetricCapCoal: c.coal, MetricCapLignite: c.lignite, MetricCapGas: c.gas, MetricCapDiesel: c.diesel,
				MetricCapHydro: c.hydro, MetricCapRES: c.res, MetricCapNuclear: c.nuclear, MetricCapTotal: c.total} {
				pts = append(pts, EnergyPoint{Metric: m, Geo: c.geo, Period: oct, PeriodLabel: "31 Oct 2026", Value: v, Unit: "MW", SourceURL: c.url})
			}
		}
		for m, v := range map[string]float64{MetricCapState: 8652.43, MetricCapPrivate: 32094.41, MetricCapCentral: 8710.56} {
			pts = append(pts, EnergyPoint{Metric: m, Geo: GeoTamilNadu, Period: oct, PeriodLabel: "31 Oct 2026", Value: v, Unit: "MW", SourceURL: capURL})
		}
		if _, err := s.UpsertEnergyPoints(ctx, EnergySrcCEACapacity, pts); err != nil {
			return err
		}
	}
	// MNRE, 31 Oct 2026 (state-wise location-based RE capacity, row 25).
	mnreURL := "https://mnre.gov.in/static/uploads/2026/11/4519bf2a3faca1ef18d71b8a267812a6.pdf"
	var mnre []EnergyPoint
	for m, v := range map[string]float64{MetricRESolarGround: 12927.72, MetricRESolarRooftop: 1676.98, MetricRESolarOffgrid: 75.91, MetricRESolar: 14680.62,
		MetricREWind: 12339.02, MetricREBio: 1055.12, MetricRESmallHydro: 123.05, MetricRELargeHydro: 2203.20, MetricRETotal: 30401.01} {
		mnre = append(mnre, EnergyPoint{Metric: m, Geo: GeoTamilNadu, Period: oct, PeriodLabel: "31 Oct 2026", Value: v, Unit: "MW", SourceURL: mnreURL, SourcePage: "Table row 25"})
	}
	if _, err := s.UpsertEnergyPoints(ctx, EnergySrcMNRE, mnre); err != nil {
		return err
	}
	// PFC FY 2024-25, Annexure 1.8 (TNPDCL).
	fy25 := fixedDay("2025-03-31")
	var pfc []EnergyPoint
	for m, v := range map[string]float64{MetricATCLoss: 10.96, MetricCollectionEff: 98.58, MetricBillingEff: 90.32} {
		pfc = append(pfc, EnergyPoint{Metric: m, Geo: GeoTamilNadu, Period: fy25, PeriodLabel: "2024-25", Value: v, Unit: "percent",
			SourceURL: pfcFY25URL, SourcePage: "Annexure 1.8"})
	}
	if _, err := s.UpsertEnergyPoints(ctx, EnergySrcPFC, pfc); err != nil {
		return err
	}
	return s.seedEnergyPeers(ctx)
}

// applyOfficialStats replaces the overview's station-sum mix and the manual
// KPI snapshot with the official series when they exist: the mix and total
// from CEA's installed capacity (renewables split by MNRE), the headline grid
// figures from Grid-India's daily report, the renewable share of capacity from
// CEA, and AT&C / collection from PFC. Each figure keeps its own date in the
// source line. Without official series the overview is left unchanged.
func (s *EnergyStore) applyOfficialStats(ctx context.Context, o *EnergyOverview) error {
	st, err := s.Stats(ctx)
	if err != nil {
		return err
	}
	var tn *EnergyStateCapacity
	if st.Capacity != nil {
		for i := range st.Capacity.States {
			if st.Capacity.States[i].State == GeoTamilNadu {
				tn = &st.Capacity.States[i]
			}
		}
	}
	if tn != nil {
		mix := []GenerationMixSlice{
			{FuelType: "thermal", InstalledMW: tn.CoalMW + tn.DieselMW},
			{FuelType: "lignite", InstalledMW: tn.LigniteMW},
			{FuelType: "gas", InstalledMW: tn.GasMW},
			{FuelType: "nuclear", InstalledMW: tn.NuclearMW},
			{FuelType: "hydro", InstalledMW: tn.HydroMW},
		}
		res := tn.RESMW
		if r := st.Renewables; r != nil && r.WindMW+r.SolarMW+r.BioMW <= res {
			mix = append(mix,
				GenerationMixSlice{FuelType: "wind", InstalledMW: r.WindMW},
				GenerationMixSlice{FuelType: "solar", InstalledMW: r.SolarMW},
				GenerationMixSlice{FuelType: "biomass", InstalledMW: r.BioMW})
			res -= r.WindMW + r.SolarMW + r.BioMW
			mix = append(mix, GenerationMixSlice{FuelType: "other_re", InstalledMW: res})
		} else {
			mix = append(mix, GenerationMixSlice{FuelType: "renewables", InstalledMW: res})
		}
		kept := mix[:0]
		for _, m := range mix {
			if m.InstalledMW > 0.005 {
				kept = append(kept, m)
			}
		}
		sortMix(kept)
		o.GenerationMix = kept
		o.TotalInstalledMW = tn.TotalMW
	}

	var parts []string
	k := &EnergyKPIs{}
	if o.KPIs != nil {
		cp := *o.KPIs
		k = &cp
		k.Source, k.Note = "", ""
	}
	official := false
	if n := len(st.Daily.Points); n > 0 {
		d := st.Daily.Points[n-1]
		met, demand := d.DemandMetMW, d.DemandMetMW+d.PeakShortageMW
		k.AsOf, k.PeakDemandMetMW, k.PeakDemandMW = d.Date, &met, &demand
		if d.EnergyMetMU+d.EnergyShortageMU > 0 {
			sf := d.EnergyShortageMU * 100 / (d.EnergyMetMU + d.EnergyShortageMU)
			k.EnergyShortfallPct = &sf
		}
		parts = append(parts, "Grid-India daily power supply position, "+d.Date.Format("2 Jan 2006")+" (peak met, shortfall)")
		official = true
	} else if o.KPIs != nil && o.KPIs.Source != "" {
		parts = append(parts, o.KPIs.Source)
	}
	if tn != nil {
		share := tn.RenewableSharePct
		k.RenewableSharePct = &share
		parts = append(parts, "CEA installed capacity, "+st.Capacity.AsOf.Format("2 Jan 2006")+" (renewable share of capacity)")
		official = true
	}
	if u := st.Utility; u != nil {
		k.ATCLossesPct, k.CollectionEfficiencyPct = u.ATCLossPct, u.CollectionEfficiencyPct
		parts = append(parts, "PFC Performance of Power Utilities "+u.Year+", TNPDCL (AT&C, collection)")
		official = true
	}
	if official {
		if k.AsOf.IsZero() && st.Capacity != nil {
			k.AsOf = st.Capacity.AsOf
		}
		k.Source = joinSources(parts)
		o.KPIs = k
	}
	return nil
}

func sortMix(m []GenerationMixSlice) {
	for i := 1; i < len(m); i++ {
		for j := i; j > 0 && m[j].InstalledMW > m[j-1].InstalledMW; j-- {
			m[j], m[j-1] = m[j-1], m[j]
		}
	}
}

func joinSources(p []string) string {
	out := ""
	for i, s := range p {
		if i > 0 {
			out += "; "
		}
		out += s
	}
	return out
}

// CapacityRowWithURL is one state's CEA capacity row and the table it came from.
type CapacityRowWithURL struct {
	URL                                                    string
	Coal, Lignite, Gas, Diesel, Hydro, RES, Nuclear, Total float64
	StateSector, PrivateSector, CentralSector              float64
}

// StoreCapacityMonth writes one month of CEA capacity for every state given.
func (s *EnergyStore) StoreCapacityMonth(ctx context.Context, period time.Time, rows map[string]CapacityRowWithURL) (int, error) {
	label := period.Format("2 Jan 2006")
	var pts []EnergyPoint
	for geo, r := range rows {
		vals := map[string]float64{MetricCapCoal: r.Coal, MetricCapLignite: r.Lignite, MetricCapGas: r.Gas, MetricCapDiesel: r.Diesel,
			MetricCapHydro: r.Hydro, MetricCapRES: r.RES, MetricCapNuclear: r.Nuclear, MetricCapTotal: r.Total}
		if r.StateSector+r.PrivateSector+r.CentralSector > 0 {
			vals[MetricCapState], vals[MetricCapPrivate], vals[MetricCapCentral] = r.StateSector, r.PrivateSector, r.CentralSector
		}
		for m, v := range vals {
			pts = append(pts, EnergyPoint{Metric: m, Geo: geo, Period: period, PeriodLabel: label, Value: v, Unit: "MW", SourceURL: r.URL})
		}
	}
	return s.UpsertEnergyPoints(ctx, EnergySrcCEACapacity, pts)
}

// DailyPSPRow is one state's daily supply position.
type DailyPSPRow struct {
	DemandMetMW, PeakShortageMW, EnergyMetMU, EnergyShortMU float64
}

// StoreDailyPSP writes one day of the Grid-India report for the states given.
func (s *EnergyStore) StoreDailyPSP(ctx context.Context, day time.Time, url string, rows map[string]DailyPSPRow) (int, error) {
	label := day.Format("2 Jan 2006")
	var pts []EnergyPoint
	for geo, r := range rows {
		for m, v := range map[string]float64{MetricDemandMetMW: r.DemandMetMW, MetricPeakShortageMW: r.PeakShortageMW} {
			pts = append(pts, EnergyPoint{Metric: m, Geo: geo, Period: day, PeriodLabel: label, Value: v, Unit: "MW", SourceURL: url})
		}
		for m, v := range map[string]float64{MetricEnergyMetMU: r.EnergyMetMU, MetricEnergyShortageMU: r.EnergyShortMU} {
			pts = append(pts, EnergyPoint{Metric: m, Geo: geo, Period: day, PeriodLabel: label, Value: v, Unit: "MU", SourceURL: url})
		}
	}
	return s.UpsertEnergyPoints(ctx, EnergySrcGridDaily, pts)
}
