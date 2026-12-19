package store

import (
	"context"
	"time"
)

// OfficialAggregate is a government-reported total — investment commitments
// over a period, or how many earlier MoUs have reached production — published
// without a company-wise list. It is deliberately separate from the verified
// per-company MoU ledger: the two are never added together.
type OfficialAggregate struct {
	Slug                string     `json:"slug"`
	Kind                string     `json:"kind"`
	Title               string     `json:"title"`
	ScopeNote           string     `json:"scopeNote,omitempty"`
	PeriodLabel         string     `json:"periodLabel"`
	PeriodStart         *time.Time `json:"periodStart,omitempty"`
	AsOf                *time.Time `json:"asOf,omitempty"`
	EventSlug           string     `json:"eventSlug,omitempty"`
	MOUCount            *int       `json:"mouCount,omitempty"`
	InvestmentCrore     *float64   `json:"investmentCrore,omitempty"`
	Jobs                *int       `json:"jobs,omitempty"`
	JobsBasis           string     `json:"jobsBasis,omitempty"`
	BaseMOUCount        *int       `json:"baseMouCount,omitempty"`
	BaseInvestmentCrore *float64   `json:"baseInvestmentCrore,omitempty"`
	BaseJobs            *int       `json:"baseJobs,omitempty"`
	NamedParties        []string   `json:"namedParties"`
	Headline            bool       `json:"headline"`
	EvidenceNote        string     `json:"evidenceNote,omitempty"`
	SourceName          string     `json:"sourceName"`
	SourceURL           string     `json:"sourceUrl"`
	SourcePage          string     `json:"sourcePage,omitempty"`
}

// ParkRegisterEntry is one park in the official SIPCOT register.
type ParkRegisterEntry struct {
	SlNo              int      `json:"slNo"`
	Name              string   `json:"name"`
	DistrictLGD       *int     `json:"districtLgd,omitempty"`
	DistrictName      string   `json:"districtName,omitempty"`
	DistrictNameLocal string   `json:"districtNameLocal,omitempty"`
	SourceDistrict    string   `json:"sourceDistrict"`
	TotalExtentAcres  float64  `json:"totalExtentAcres"`
	SEZAcres          *float64 `json:"sezAcres,omitempty"`
}

// ParkRegister is the official SIPCOT park list with its reconciled totals.
type ParkRegister struct {
	Parks            []ParkRegisterEntry `json:"parks"`
	ParkCount        int                 `json:"parkCount"`
	SEZCount         int                 `json:"sezCount"`
	DistrictCount    int                 `json:"districtCount"`
	TotalExtentAcres float64             `json:"totalExtentAcres"`
	SEZAcres         float64             `json:"sezAcres"`
	SourceName       string              `json:"sourceName"`
	SourceURL        string              `json:"sourceUrl"`
	SourcePage       string              `json:"sourcePage,omitempty"`
}

// StateMetric is one statewide figure with its own period and citation, so the
// UI can label each value with the year it belongs to (ASI 2024-25 factories
// alongside ASI 2023-24 workers) instead of one page-wide as-of.
type StateMetric struct {
	Key         string     `json:"key"`
	PeriodLabel string     `json:"periodLabel"`
	Value       float64    `json:"value"`
	Unit        string     `json:"unit"`
	Provisional bool       `json:"provisional"`
	ObservedOn  *time.Time `json:"observedOn,omitempty"`
	SourceKey   string     `json:"sourceKey"`
	SourceName  string     `json:"sourceName"`
	SourceURL   string     `json:"sourceUrl"`
	SourceNote  string     `json:"sourceNote,omitempty"`
}

// ListOfficialAggregates returns the public official aggregates, headline first.
func (s *IndustryStore) ListOfficialAggregates(ctx context.Context) ([]OfficialAggregate, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT a.slug, a.kind, a.title, a.scope_note, a.period_label, a.period_start, a.as_of,
		       COALESCE(ev.slug,''), a.mou_count, a.investment_crore::double precision, a.jobs,
		       a.jobs_basis, a.base_mou_count, a.base_investment_crore::double precision, a.base_jobs,
		       a.named_parties, a.headline, a.evidence_note, src.name,
		       COALESCE(NULLIF(a.source_url,''),src.source_url), a.source_page
		FROM investment_official_aggregates a
		JOIN industry_sources src ON src.id=a.source_id AND src.source_kind='official'
		LEFT JOIN investment_events ev ON ev.id=a.event_id
		WHERE a.public
		ORDER BY a.headline DESC, a.sort_order, a.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []OfficialAggregate{}
	for rows.Next() {
		var x OfficialAggregate
		if err := rows.Scan(&x.Slug, &x.Kind, &x.Title, &x.ScopeNote, &x.PeriodLabel, &x.PeriodStart,
			&x.AsOf, &x.EventSlug, &x.MOUCount, &x.InvestmentCrore, &x.Jobs, &x.JobsBasis,
			&x.BaseMOUCount, &x.BaseInvestmentCrore, &x.BaseJobs, &x.NamedParties, &x.Headline,
			&x.EvidenceNote, &x.SourceName, &x.SourceURL, &x.SourcePage); err != nil {
			return nil, err
		}
		if x.NamedParties == nil {
			x.NamedParties = []string{}
		}
		out = append(out, x)
	}
	return out, rows.Err()
}

// ParkRegister returns the official SIPCOT park register, or nil when none is
// loaded. Totals are computed from the rows so they always reconcile.
func (s *IndustryStore) ParkRegister(ctx context.Context) (*ParkRegister, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT r.sl_no, r.name, d.lgd_code, COALESCE(d.name,''), COALESCE(d.name_local,''),
		       r.source_district, r.total_extent_acres::double precision, r.sez_acres::double precision,
		       src.name, src.source_url, r.source_page
		FROM industrial_park_register r
		JOIN industry_sources src ON src.id=r.source_id AND src.source_kind='official'
		LEFT JOIN districts d ON d.id=r.district_id
		ORDER BY r.sl_no`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	reg := &ParkRegister{Parks: []ParkRegisterEntry{}}
	districts := map[string]bool{}
	pages := ""
	for rows.Next() {
		var p ParkRegisterEntry
		var page string
		if err := rows.Scan(&p.SlNo, &p.Name, &p.DistrictLGD, &p.DistrictName, &p.DistrictNameLocal,
			&p.SourceDistrict, &p.TotalExtentAcres, &p.SEZAcres, &reg.SourceName, &reg.SourceURL, &page); err != nil {
			return nil, err
		}
		if pages == "" {
			pages = page
		}
		reg.Parks = append(reg.Parks, p)
		reg.TotalExtentAcres += p.TotalExtentAcres
		if p.SEZAcres != nil {
			reg.SEZCount++
			reg.SEZAcres += *p.SEZAcres
		}
		districts[p.SourceDistrict] = true
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(reg.Parks) == 0 {
		return nil, nil
	}
	reg.ParkCount = len(reg.Parks)
	reg.DistrictCount = len(districts)
	reg.SourcePage = pages
	// Round away float drift from summing two-decimal acreages.
	reg.TotalExtentAcres = float64(int64(reg.TotalExtentAcres*100+0.5)) / 100
	reg.SEZAcres = float64(int64(reg.SEZAcres*100+0.5)) / 100
	return reg, nil
}

// ListStateMetrics returns every statewide metric from a publishable source,
// newest observation first within each key, so callers can show history.
func (s *IndustryStore) ListStateMetrics(ctx context.Context) ([]StateMetric, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ism.metric_key, ism.period_label, ism.value::double precision, ism.unit, ism.provisional,
		       ism.observed_on, src.source_key, src.name, src.source_url, ism.source_note
		FROM industry_state_metrics ism
		JOIN industry_sources src ON src.id=ism.source_id AND src.source_kind IN ('official','operator')
		ORDER BY ism.metric_key, ism.observed_on DESC NULLS LAST, ism.id DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []StateMetric{}
	for rows.Next() {
		var m StateMetric
		if err := rows.Scan(&m.Key, &m.PeriodLabel, &m.Value, &m.Unit, &m.Provisional, &m.ObservedOn,
			&m.SourceKey, &m.SourceName, &m.SourceURL, &m.SourceNote); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
