package store

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

type IndustrySourceInput struct {
	Key             string
	Name            string
	Publisher       string
	URL             string
	ResourceID      string
	Kind            string
	Cadence         string
	MethodologyNote string
	LicenceNote     string
	DataAsOf        *time.Time
}

type DistrictMetricInput struct {
	LGDCode     int
	SourceName  string
	MetricKey   string
	PeriodLabel string
	Value       float64
	Unit        string
	Provisional bool
	ObservedOn  *time.Time
}

type StateMetricInput struct {
	MetricKey   string
	PeriodLabel string
	Value       float64
	Unit        string
	Provisional bool
	ObservedOn  *time.Time
	// SourceNote cites where in the source the value sits (e.g. "PDF p.8").
	SourceNote string
}

type IndustrialSiteInput struct {
	SourceRef                 string
	Name                      string
	LGDCode                   int
	SourceDistrict            string
	DistrictCategory          string
	IndustrialAvailableAcres  *float64
	IndustrialCostLakhPerAcre *float64
	CommercialAvailableAcres  *float64
	CommercialCostLakhPerAcre *float64
}

type IndustryImportSummary struct {
	Source            string   `json:"source"`
	RunID             int64    `json:"runId"`
	Received          int      `json:"received"`
	Written           int      `json:"written"`
	DistrictUnmatched []string `json:"districtUnmatched"`
	Checksum          string   `json:"checksum"`
}

func (s *IndustryStore) UpsertSource(ctx context.Context, in IndustrySourceInput) (int64, error) {
	if !eventSlugPattern.MatchString(in.Key) {
		return 0, fmt.Errorf("source key must use lowercase letters, numbers and hyphens")
	}
	if strings.TrimSpace(in.Name) == "" || strings.TrimSpace(in.Publisher) == "" || strings.TrimSpace(in.MethodologyNote) == "" {
		return 0, fmt.Errorf("source name, publisher and methodology note are required")
	}
	kind := in.Kind
	if kind == "" {
		kind = "official"
	}
	if kind != "official" && kind != "operator" && kind != "derived" {
		return 0, fmt.Errorf("unsupported source kind %q", kind)
	}
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO industry_sources
		  (source_key,name,publisher,source_url,resource_id,source_kind,cadence,methodology_note,licence_note,data_as_of,updated_at)
		VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,now())
		ON CONFLICT (source_key) DO UPDATE SET
		  name=EXCLUDED.name, publisher=EXCLUDED.publisher, source_url=EXCLUDED.source_url,
		  resource_id=EXCLUDED.resource_id, source_kind=EXCLUDED.source_kind,
		  cadence=EXCLUDED.cadence, methodology_note=EXCLUDED.methodology_note,
		  licence_note=EXCLUDED.licence_note, data_as_of=COALESCE(EXCLUDED.data_as_of,industry_sources.data_as_of),
		  updated_at=now()
		RETURNING id`, in.Key, in.Name, in.Publisher, in.URL, in.ResourceID, kind,
		in.Cadence, in.MethodologyNote, in.LicenceNote, in.DataAsOf).Scan(&id)
	return id, err
}

func (s *IndustryStore) startSyncRun(ctx context.Context, sourceID int64, trigger, checksum string) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `INSERT INTO industry_sync_runs (source_id,trigger_kind,checksum)
		VALUES ($1,$2,$3) RETURNING id`, sourceID, trigger, checksum).Scan(&id)
	return id, err
}

func (s *IndustryStore) finishSyncRun(ctx context.Context, runID int64, status string, received, written int, errorText string) error {
	_, err := s.pool.Exec(ctx, `UPDATE industry_sync_runs SET status=$2, records_received=$3,
		records_written=$4, error_text=$5, finished_at=now() WHERE id=$1`, runID, status, received, written, errorText)
	return err
}

func dataChecksum(raw []byte) string {
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:])
}

func (s *IndustryStore) ImportDistrictMetrics(ctx context.Context, source IndustrySourceInput, inputs []DistrictMetricInput, trigger string, raw []byte) (*IndustryImportSummary, error) {
	sourceID, err := s.UpsertSource(ctx, source)
	if err != nil {
		return nil, err
	}
	checksum := dataChecksum(raw)
	runID, err := s.startSyncRun(ctx, sourceID, trigger, checksum)
	if err != nil {
		return nil, err
	}
	res := &IndustryImportSummary{Source: source.Key, RunID: runID, Received: len(inputs), Checksum: checksum}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		_ = s.finishSyncRun(ctx, runID, "failed", len(inputs), 0, err.Error())
		return nil, err
	}
	defer tx.Rollback(ctx)
	for _, in := range inputs {
		var districtID int
		err := tx.QueryRow(ctx, `SELECT id FROM districts WHERE lgd_code=$1`, in.LGDCode).Scan(&districtID)
		if err != nil {
			if err == pgx.ErrNoRows {
				res.DistrictUnmatched = append(res.DistrictUnmatched, fmt.Sprintf("%s (LGD %d)", in.SourceName, in.LGDCode))
				continue
			}
			_ = s.finishSyncRun(ctx, runID, "failed", len(inputs), res.Written, err.Error())
			return nil, err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO industry_district_metrics
			  (district_id,source_id,metric_key,period_label,value,unit,provisional,source_record_name,observed_on,updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,$9,now())
			ON CONFLICT (district_id,source_id,metric_key,period_label) DO UPDATE SET
			  value=EXCLUDED.value, unit=EXCLUDED.unit, provisional=EXCLUDED.provisional,
			  source_record_name=EXCLUDED.source_record_name, observed_on=EXCLUDED.observed_on, updated_at=now()`,
			districtID, sourceID, in.MetricKey, in.PeriodLabel, in.Value, in.Unit, in.Provisional, in.SourceName, in.ObservedOn)
		if err != nil {
			_ = s.finishSyncRun(ctx, runID, "failed", len(inputs), res.Written, err.Error())
			return nil, err
		}
		res.Written++
	}
	if err := tx.Commit(ctx); err != nil {
		_ = s.finishSyncRun(ctx, runID, "failed", len(inputs), res.Written, err.Error())
		return nil, err
	}
	status := "succeeded"
	if len(res.DistrictUnmatched) > 0 {
		status = "needs_review"
	}
	if err := s.finishSyncRun(ctx, runID, status, len(inputs), res.Written, ""); err != nil {
		return nil, err
	}
	if trigger != "seed" {
		_, _ = s.pool.Exec(ctx, `UPDATE industry_sources SET last_success_at=now(), updated_at=now() WHERE id=$1`, sourceID)
	}
	return res, nil
}

func (s *IndustryStore) ImportStateMetrics(ctx context.Context, source IndustrySourceInput, inputs []StateMetricInput, triggers ...string) error {
	sourceID, err := s.UpsertSource(ctx, source)
	if err != nil {
		return err
	}
	for _, in := range inputs {
		_, err := s.pool.Exec(ctx, `INSERT INTO industry_state_metrics
			(source_id,metric_key,period_label,value,unit,provisional,observed_on,source_note,updated_at)
			VALUES ($1,$2,$3,$4,$5,$6,$7,$8,now())
			ON CONFLICT (source_id,metric_key,period_label) DO UPDATE SET
			value=EXCLUDED.value,unit=EXCLUDED.unit,provisional=EXCLUDED.provisional,
			observed_on=EXCLUDED.observed_on,source_note=EXCLUDED.source_note,updated_at=now()`, sourceID, in.MetricKey, in.PeriodLabel, in.Value, in.Unit, in.Provisional, in.ObservedOn, in.SourceNote)
		if err != nil {
			return err
		}
	}
	trigger := "manual"
	if len(triggers) > 0 {
		trigger = triggers[0]
	}
	if trigger == "seed" {
		return nil
	}
	_, err = s.pool.Exec(ctx, `UPDATE industry_sources SET last_success_at=now(), updated_at=now() WHERE id=$1`, sourceID)
	return err
}

func (s *IndustryStore) ImportIndustrialSites(ctx context.Context, source IndustrySourceInput, inputs []IndustrialSiteInput, trigger string, raw []byte) (*IndustryImportSummary, error) {
	sourceID, err := s.UpsertSource(ctx, source)
	if err != nil {
		return nil, err
	}
	checksum := dataChecksum(raw)
	runID, err := s.startSyncRun(ctx, sourceID, trigger, checksum)
	if err != nil {
		return nil, err
	}
	res := &IndustryImportSummary{Source: source.Key, RunID: runID, Received: len(inputs), Checksum: checksum}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		_ = s.finishSyncRun(ctx, runID, "failed", len(inputs), 0, err.Error())
		return nil, err
	}
	defer tx.Rollback(ctx)
	for _, in := range inputs {
		var districtID *int
		var id int
		err := tx.QueryRow(ctx, `SELECT id FROM districts WHERE lgd_code=$1`, in.LGDCode).Scan(&id)
		if err == nil {
			districtID = &id
		} else if err == pgx.ErrNoRows {
			res.DistrictUnmatched = append(res.DistrictUnmatched, fmt.Sprintf("%s (LGD %d)", in.SourceDistrict, in.LGDCode))
		} else {
			return nil, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO industrial_sites
			(source_id,source_ref,name,district_id,source_district,district_category,
			 industrial_available_acres,industrial_cost_lakh_per_acre,commercial_available_acres,
			 commercial_cost_lakh_per_acre,active,last_seen_at,updated_at)
			VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$10,true,now(),now())
			ON CONFLICT(source_id,source_ref) DO UPDATE SET name=EXCLUDED.name,
			 district_id=COALESCE(EXCLUDED.district_id,industrial_sites.district_id),
			 source_district=EXCLUDED.source_district,district_category=EXCLUDED.district_category,
			 industrial_available_acres=EXCLUDED.industrial_available_acres,
			 industrial_cost_lakh_per_acre=EXCLUDED.industrial_cost_lakh_per_acre,
			 commercial_available_acres=EXCLUDED.commercial_available_acres,
			 commercial_cost_lakh_per_acre=EXCLUDED.commercial_cost_lakh_per_acre,
			 active=true,last_seen_at=now(),updated_at=now()`, sourceID, in.SourceRef, in.Name, districtID,
			in.SourceDistrict, in.DistrictCategory, in.IndustrialAvailableAcres, in.IndustrialCostLakhPerAcre,
			in.CommercialAvailableAcres, in.CommercialCostLakhPerAcre)
		if err != nil {
			return nil, err
		}
		res.Written++
	}
	if _, err = tx.Exec(ctx, `UPDATE industrial_sites SET active=false,updated_at=now()
		WHERE source_id=$1 AND last_seen_at < (SELECT started_at FROM industry_sync_runs WHERE id=$2)`, sourceID, runID); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	status := "succeeded"
	if len(res.DistrictUnmatched) > 0 {
		status = "needs_review"
	}
	if err = s.finishSyncRun(ctx, runID, status, len(inputs), res.Written, ""); err != nil {
		return nil, err
	}
	if trigger != "seed" {
		_, _ = s.pool.Exec(ctx, `UPDATE industry_sources SET last_success_at=now(),updated_at=now() WHERE id=$1`, sourceID)
	}
	return res, nil
}

func ParseUDYAMCSV(raw []byte, period string) ([]DistrictMetricInput, error) {
	r := csv.NewReader(bytes.NewReader(raw))
	r.TrimLeadingSpace = true
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	cols := headerMap(head)
	required := []string{"lgd_code", "source_district", "micro", "small", "medium", "total"}
	if err := requireColumns(cols, "udyam csv", required...); err != nil {
		return nil, err
	}
	out := []DistrictMetricInput{}
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		lgd, err := strconv.Atoi(strings.TrimSpace(row[cols["lgd_code"]]))
		if err != nil {
			return nil, err
		}
		name := strings.TrimSpace(row[cols["source_district"]])
		for _, key := range []string{"micro", "small", "medium", "total"} {
			v, err := strconv.ParseFloat(strings.TrimSpace(row[cols[key]]), 64)
			if err != nil {
				return nil, err
			}
			out = append(out, DistrictMetricInput{LGDCode: lgd, SourceName: name, MetricKey: "udyam_" + key, PeriodLabel: period, Value: v, Unit: "registrations"})
		}
	}
	return out, nil
}

func ParseUDYAMActivityCSV(raw []byte, period, metricKey string) ([]DistrictMetricInput, error) {
	r := csv.NewReader(bytes.NewReader(raw))
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	cols := headerMap(head)
	if err := requireColumns(cols, "udyam activity csv", "lgd_code", "source_district", "total"); err != nil {
		return nil, err
	}
	if strings.TrimSpace(metricKey) == "" {
		return nil, fmt.Errorf("udyam activity metric key is required")
	}
	out := []DistrictMetricInput{}
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		lgd, e := strconv.Atoi(strings.TrimSpace(row[cols["lgd_code"]]))
		if e != nil {
			return nil, e
		}
		v, e := strconv.ParseFloat(strings.TrimSpace(row[cols["total"]]), 64)
		if e != nil {
			return nil, e
		}
		out = append(out, DistrictMetricInput{LGDCode: lgd, SourceName: strings.TrimSpace(row[cols["source_district"]]), MetricKey: metricKey, PeriodLabel: period, Value: v, Unit: "registrations"})
	}
	return out, nil
}

func ParseDistrictIncomeCSV(raw []byte) ([]DistrictMetricInput, error) {
	r := csv.NewReader(bytes.NewReader(raw))
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	cols := headerMap(head)
	if err := requireColumns(cols, "district income csv", "lgd_code", "source_district", "gddp_current_lakh", "manufacturing_gva_lakh", "per_capita_income_rupees"); err != nil {
		return nil, err
	}
	out := []DistrictMetricInput{}
	keys := []struct{ column, key, unit string }{{"gddp_current_lakh", "gddp_current_lakh", "rupees_lakh"}, {"manufacturing_gva_lakh", "manufacturing_gva_current_lakh", "rupees_lakh"}, {"per_capita_income_rupees", "per_capita_income_rupees", "rupees"}}
	for {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		lgd, e := strconv.Atoi(strings.TrimSpace(row[cols["lgd_code"]]))
		if e != nil {
			return nil, e
		}
		name := strings.TrimSpace(row[cols["source_district"]])
		for _, k := range keys {
			v, e := strconv.ParseFloat(strings.TrimSpace(row[cols[k.column]]), 64)
			if e != nil {
				return nil, e
			}
			out = append(out, DistrictMetricInput{LGDCode: lgd, SourceName: name, MetricKey: k.key, PeriodLabel: "2023-24 (P)", Value: v, Unit: k.unit, Provisional: true})
		}
	}
	return out, nil
}

func ParseSIPCOTLandCSV(raw []byte) ([]IndustrialSiteInput, error) {
	r := csv.NewReader(bytes.NewReader(raw))
	head, err := r.Read()
	if err != nil {
		return nil, err
	}
	cols := headerMap(head)
	if err := requireColumns(cols, "sipcot land csv", "name", "source_district", "lgd_code", "district_category", "industrial_available_acres", "industrial_cost_lakh_per_acre", "commercial_available_acres", "commercial_cost_lakh_per_acre"); err != nil {
		return nil, err
	}
	out := []IndustrialSiteInput{}
	for line := 2; ; line++ {
		row, err := r.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		lgd, e := strconv.Atoi(strings.TrimSpace(row[cols["lgd_code"]]))
		if e != nil {
			return nil, e
		}
		name := strings.TrimSpace(row[cols["name"]])
		if name == "" {
			return nil, fmt.Errorf("sipcot land csv line %d: name is required", line)
		}
		industrialAcres, err := parseOptionalFloat(row[cols["industrial_available_acres"]])
		if err != nil {
			return nil, fmt.Errorf("sipcot land csv line %d: industrial_available_acres: %w", line, err)
		}
		industrialCost, err := parseOptionalFloat(row[cols["industrial_cost_lakh_per_acre"]])
		if err != nil {
			return nil, fmt.Errorf("sipcot land csv line %d: industrial_cost_lakh_per_acre: %w", line, err)
		}
		commercialAcres, err := parseOptionalFloat(row[cols["commercial_available_acres"]])
		if err != nil {
			return nil, fmt.Errorf("sipcot land csv line %d: commercial_available_acres: %w", line, err)
		}
		commercialCost, err := parseOptionalFloat(row[cols["commercial_cost_lakh_per_acre"]])
		if err != nil {
			return nil, fmt.Errorf("sipcot land csv line %d: commercial_cost_lakh_per_acre: %w", line, err)
		}
		out = append(out, IndustrialSiteInput{SourceRef: strings.ToLower(strings.Join(strings.Fields(name), "-")), Name: name, LGDCode: lgd, SourceDistrict: strings.TrimSpace(row[cols["source_district"]]), DistrictCategory: strings.TrimSpace(row[cols["district_category"]]), IndustrialAvailableAcres: industrialAcres, IndustrialCostLakhPerAcre: industrialCost, CommercialAvailableAcres: commercialAcres, CommercialCostLakhPerAcre: commercialCost})
	}
	return out, nil
}

func headerMap(header []string) map[string]int {
	m := map[string]int{}
	for i, v := range header {
		m[strings.ToLower(strings.TrimSpace(v))] = i
	}
	return m
}

func requireColumns(columns map[string]int, label string, names ...string) error {
	for _, name := range names {
		if _, ok := columns[name]; !ok {
			return fmt.Errorf("%s missing %s", label, name)
		}
	}
	return nil
}

func parseOptionalFloat(v string) (*float64, error) {
	v = strings.TrimSpace(v)
	if v == "" || v == "-" {
		return nil, nil
	}
	n, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", ""), 64)
	if err != nil {
		return nil, err
	}
	return &n, nil
}

type IndustryCandidate struct {
	ID           int64           `json:"id"`
	SourceKey    string          `json:"sourceKey,omitempty"`
	SourceName   string          `json:"sourceName,omitempty"`
	EntityType   string          `json:"entityType"`
	ExternalRef  string          `json:"externalRef,omitempty"`
	DedupeKey    string          `json:"dedupeKey"`
	Payload      json.RawMessage `json:"payload"`
	Confidence   *float64        `json:"confidence,omitempty"`
	ReviewStatus string          `json:"reviewStatus"`
	ReviewNote   string          `json:"reviewNote,omitempty"`
	CreatedAt    time.Time       `json:"createdAt"`
}

type CandidateInput struct {
	SourceKey   string          `json:"sourceKey"`
	EntityType  string          `json:"entityType"`
	ExternalRef string          `json:"externalRef,omitempty"`
	DedupeKey   string          `json:"dedupeKey"`
	Payload     json.RawMessage `json:"payload"`
	Confidence  *float64        `json:"confidence,omitempty"`
}

func (s *IndustryStore) CreateCandidates(ctx context.Context, inputs []CandidateInput, actorID string) (int, error) {
	count := 0
	for _, in := range inputs {
		if in.EntityType != "mou" && in.EntityType != "milestone" && in.EntityType != "constraint" && in.EntityType != "event" {
			return count, fmt.Errorf("unsupported candidate entityType %q", in.EntityType)
		}
		if strings.TrimSpace(in.DedupeKey) == "" {
			return count, fmt.Errorf("candidate dedupeKey is required")
		}
		if len(in.Payload) == 0 || !json.Valid(in.Payload) {
			return count, fmt.Errorf("candidate %q has invalid payload", in.DedupeKey)
		}
		var sourceID *int64
		if in.SourceKey != "" {
			id, err := s.SourceID(ctx, in.SourceKey)
			if err != nil {
				return count, err
			}
			sourceID = &id
		}
		var actor any
		if actorID != "" {
			actor = actorID
		}
		tag, err := s.pool.Exec(ctx, `INSERT INTO industry_ingestion_candidates
			(source_id,entity_type,external_ref,dedupe_key,payload,confidence,created_by,updated_at)
			VALUES($1,$2,$3,$4,$5::jsonb,$6,$7::uuid,now())
			ON CONFLICT(dedupe_key) DO UPDATE SET payload=EXCLUDED.payload,confidence=EXCLUDED.confidence,
			 updated_at=now() WHERE industry_ingestion_candidates.review_status='pending'`, sourceID, in.EntityType, in.ExternalRef, in.DedupeKey, []byte(in.Payload), in.Confidence, actor)
		if err != nil {
			return count, err
		}
		if tag.RowsAffected() > 0 {
			count++
		}
	}
	return count, nil
}

func (s *IndustryStore) ListCandidates(ctx context.Context, status string) ([]IndustryCandidate, error) {
	if status == "" {
		status = "pending"
	}
	rows, err := s.pool.Query(ctx, `SELECT c.id,COALESCE(src.source_key,''),COALESCE(src.name,''),c.entity_type,
		c.external_ref,c.dedupe_key,c.payload,c.confidence,c.review_status,c.review_note,c.created_at
		FROM industry_ingestion_candidates c LEFT JOIN industry_sources src ON src.id=c.source_id
		WHERE ($1='all' OR c.review_status=$1) ORDER BY c.created_at DESC,c.id DESC LIMIT 500`, status)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []IndustryCandidate{}
	for rows.Next() {
		var x IndustryCandidate
		var payload []byte
		if err := rows.Scan(&x.ID, &x.SourceKey, &x.SourceName, &x.EntityType, &x.ExternalRef, &x.DedupeKey, &payload, &x.Confidence, &x.ReviewStatus, &x.ReviewNote, &x.CreatedAt); err != nil {
			return nil, err
		}
		x.Payload = json.RawMessage(payload)
		out = append(out, x)
	}
	return out, rows.Err()
}

type MOUPayload struct {
	Title                    string   `json:"title"`
	Sector                   string   `json:"sector"`
	EventSlug                string   `json:"eventSlug"`
	SignedOn                 string   `json:"signedOn"`
	AgreementStatus          string   `json:"agreementStatus"`
	ProjectStage             string   `json:"projectStage"`
	CommittedInvestmentCrore *float64 `json:"committedInvestmentCrore"`
	CommittedJobs            *int     `json:"committedJobs"`
	CompanyNames             []string `json:"companyNames"`
	DistrictLGDCodes         []int    `json:"districtLgdCodes"`
	SourceURL                string   `json:"sourceUrl"`
	EvidenceNote             string   `json:"evidenceNote"`
	StatusAsOf               string   `json:"statusAsOf"`
}

func parseDate(v string) (*time.Time, error) {
	if strings.TrimSpace(v) == "" {
		return nil, nil
	}
	t, err := time.Parse("2006-01-02", v)
	return &t, err
}

func (s *IndustryStore) ReviewCandidate(ctx context.Context, id int64, accept bool, note, actorID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	var entityType, externalRef string
	var payload []byte
	var sourceID *int64
	err = tx.QueryRow(ctx, `SELECT entity_type,external_ref,payload,source_id FROM industry_ingestion_candidates WHERE id=$1 AND review_status='pending' FOR UPDATE`, id).Scan(&entityType, &externalRef, &payload, &sourceID)
	if err != nil {
		return err
	}
	var reviewer any
	if actorID != "" {
		reviewer = actorID
	}
	if !accept {
		_, err = tx.Exec(ctx, `UPDATE industry_ingestion_candidates SET review_status='rejected',review_note=$2,reviewed_by=$3::uuid,reviewed_at=now(),updated_at=now() WHERE id=$1`, id, note, reviewer)
		if err != nil {
			return err
		}
		return tx.Commit(ctx)
	}
	if entityType != "mou" {
		return fmt.Errorf("acceptance for %s candidates is not implemented yet", entityType)
	}
	var p MOUPayload
	if err = json.Unmarshal(payload, &p); err != nil {
		return err
	}
	if strings.TrimSpace(p.Title) == "" {
		return fmt.Errorf("mou candidate title is required")
	}
	if strings.TrimSpace(externalRef) == "" {
		return fmt.Errorf("mou candidate externalRef is required")
	}
	if len(p.CompanyNames) == 0 {
		return fmt.Errorf("mou candidate requires at least one company")
	}
	if sourceID == nil {
		return fmt.Errorf("publishing an MoU requires a registered official or operator source")
	}
	var sourceKind string
	if err = tx.QueryRow(ctx, `SELECT source_kind FROM industry_sources WHERE id=$1`, *sourceID).Scan(&sourceKind); err != nil {
		return err
	}
	if !isPublishableIndustrySourceKind(sourceKind) {
		return fmt.Errorf("%s sources may create review candidates but cannot publish an MoU; attach an official or operator source", sourceKind)
	}
	if strings.TrimSpace(p.EvidenceNote) == "" {
		return fmt.Errorf("mou candidate evidenceNote is required")
	}
	if p.AgreementStatus == "" {
		p.AgreementStatus = "signed"
	}
	if p.ProjectStage == "" {
		p.ProjectStage = "status_not_published"
	}
	signedOn, err := parseDate(p.SignedOn)
	if err != nil {
		return fmt.Errorf("signedOn: %w", err)
	}
	statusAsOf, err := parseDate(p.StatusAsOf)
	if err != nil {
		return fmt.Errorf("statusAsOf: %w", err)
	}
	var eventID *int64
	if p.EventSlug != "" {
		var e int64
		if err := tx.QueryRow(ctx, `SELECT id FROM investment_events WHERE slug=$1`, p.EventSlug).Scan(&e); err != nil {
			return err
		}
		eventID = &e
	}
	var mouID int64
	err = tx.QueryRow(ctx, `INSERT INTO investment_mous(external_ref,event_id,title,sector,signed_on,agreement_status,project_stage,
		verification_state,committed_investment_crore,committed_jobs,source_id,source_url,evidence_note,status_as_of,public,reviewed_by,reviewed_at,updated_at)
		VALUES(NULLIF($1,''),$2,$3,$4,$5,$6,$7,'verified',$8,$9,$10,$11,$12,$13,true,$14::uuid,now(),now())
		ON CONFLICT(external_ref) DO UPDATE SET event_id=EXCLUDED.event_id,title=EXCLUDED.title,sector=EXCLUDED.sector,
		signed_on=EXCLUDED.signed_on,agreement_status=EXCLUDED.agreement_status,project_stage=EXCLUDED.project_stage,
		verification_state='verified',committed_investment_crore=EXCLUDED.committed_investment_crore,
		committed_jobs=EXCLUDED.committed_jobs,source_id=EXCLUDED.source_id,source_url=EXCLUDED.source_url,
		evidence_note=EXCLUDED.evidence_note,status_as_of=EXCLUDED.status_as_of,public=true,
		reviewed_by=EXCLUDED.reviewed_by,reviewed_at=now(),updated_at=now() RETURNING id`, externalRef, eventID, p.Title, p.Sector, signedOn, p.AgreementStatus, p.ProjectStage, p.CommittedInvestmentCrore, p.CommittedJobs, sourceID, p.SourceURL, p.EvidenceNote, statusAsOf, reviewer).Scan(&mouID)
	if err != nil {
		return err
	}
	for i, name := range p.CompanyNames {
		if strings.TrimSpace(name) == "" {
			continue
		}
		_, err = tx.Exec(ctx, `INSERT INTO investment_mou_parties(mou_id,name,party_role,is_primary) VALUES($1,$2,'company',$3) ON CONFLICT DO NOTHING`, mouID, strings.TrimSpace(name), i == 0)
		if err != nil {
			return err
		}
	}
	for _, lgd := range p.DistrictLGDCodes {
		_, err = tx.Exec(ctx, `INSERT INTO investment_mou_districts(mou_id,district_id) SELECT $1,id FROM districts WHERE lgd_code=$2 ON CONFLICT DO NOTHING`, mouID, lgd)
		if err != nil {
			return err
		}
	}
	_, err = tx.Exec(ctx, `UPDATE industry_ingestion_candidates SET review_status='accepted',review_note=$2,reviewed_by=$3::uuid,reviewed_at=now(),updated_at=now() WHERE id=$1`, id, note, reviewer)
	if err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ActiveSiteCount is how many sites a source currently lists, so a sync can
// refuse a result that would silently drop most of them.
func (s *IndustryStore) ActiveSiteCount(ctx context.Context, sourceKey string) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx, `SELECT count(*) FROM industrial_sites si
		JOIN industry_sources src ON src.id=si.source_id
		WHERE src.source_key=$1 AND si.active`, sourceKey).Scan(&n)
	return n, err
}
