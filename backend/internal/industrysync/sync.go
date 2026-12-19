// Package industrysync fetches public industry datasets and normalizes them for
// IndustryStore. It never publishes narrative/event claims directly: live MoU
// extraction enters the candidate review queue instead.
package industrysync

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"nammatn/backend/internal/store"
)

const (
	udyamTotalID           = "f8cd85a1-f9b8-4ff1-b195-9f75c10eb338"
	udyamManufacturingID   = "ae789703-638a-4942-b79e-17868103dec8"
	udyamServicesID        = "c3dfe7e6-0cfd-4ddb-8f79-9cb3695d9866"
	udyamTotalPage         = "https://www.data.gov.in/resource/district-wise-total-msme-registered-enterprises-under-udyam-registration-till-last-date"
	udyamManufacturingPage = "https://ap.data.gov.in/resource/district-level-manufacturing-msme-registered-enterprises-under-udyam-registration-till"
	udyamServicesPage      = "https://www.data.gov.in/resource/district-wise-services-msme-registered-enterprises-under-udyam-registration-till-last-date"
	sipcotLandURL          = "https://sipcot.tn.gov.in/portal/reports/landdetails"
	sipcotAccept           = "text/html"
)

var client = &http.Client{Timeout: 60 * time.Second}

type Result struct {
	UDYAM  []*store.IndustryImportSummary `json:"udyam,omitempty"`
	SIPCOT *store.IndustryImportSummary   `json:"sipcot,omitempty"`
}

type dataGovResponse struct {
	Records     []map[string]json.RawMessage `json:"records"`
	UpdatedDate string                       `json:"updated_date"`
	Updated     json.Number                  `json:"updated"`
}

// updatedOn is the publisher's own last-update date for a data.gov.in
// resource, or today when the payload omits it.
func (r dataGovResponse) updatedOn() time.Time {
	for _, layout := range []string{time.RFC3339, "2006-01-02T15:04:05", "2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.Parse(layout, strings.TrimSpace(r.UpdatedDate)); err == nil {
			return t.UTC().Truncate(24 * time.Hour)
		}
	}
	if n, err := r.Updated.Int64(); err == nil && n > 0 {
		return time.Unix(n, 0).UTC().Truncate(24 * time.Hour)
	}
	return time.Now().UTC().Truncate(24 * time.Hour)
}

func rawString(v json.RawMessage) string {
	var s string
	if json.Unmarshal(v, &s) == nil {
		return strings.TrimSpace(s)
	}
	var n json.Number
	if json.Unmarshal(v, &n) == nil {
		return n.String()
	}
	return strings.Trim(strings.TrimSpace(string(v)), `"`)
}

func rawInt(v json.RawMessage) (int, error) {
	s := strings.ReplaceAll(rawString(v), ",", "")
	if s == "" {
		return 0, nil
	}
	f, err := strconv.ParseFloat(s, 64)
	return int(f), err
}

// fetch GETs endpoint asking for the given media type. SIPCOT's land report
// negotiates on Accept: it returns its JSON feed, not the HTML table we parse,
// when JSON is acceptable, so each caller names exactly what it parses.
func fetch(ctx context.Context, endpoint, accept string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", accept)
	req.Header.Set("User-Agent", "NammaTN-Industries-Observatory/1.0")
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("upstream returned %s", resp.Status)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 8<<20))
}

type udyamSnapshot struct {
	raw       []byte
	rows      []store.DistrictMetricInput
	updatedOn time.Time
}

func fetchUDYAM(ctx context.Context, apiKey, resourceID string) (*udyamSnapshot, error) {
	if strings.TrimSpace(apiKey) == "" {
		return nil, errors.New("DATA_GOV_IN_API_KEY is required for live UDYAM sync")
	}
	q := url.Values{}
	q.Set("api-key", apiKey)
	q.Set("format", "json")
	q.Set("limit", "100")
	q.Set("filters[state_name]", "TAMIL NADU")
	raw, err := fetch(ctx, "https://api.data.gov.in/resource/"+resourceID+"?"+q.Encode(), "application/json")
	if err != nil {
		// The request URL carries the key; never surface it in an error.
		return nil, errors.New(strings.ReplaceAll(err.Error(), apiKey, "***"))
	}
	var body dataGovResponse
	if err := json.Unmarshal(raw, &body); err != nil {
		return nil, fmt.Errorf("decode data.gov.in: %w", err)
	}
	if len(body.Records) < 38 {
		return nil, fmt.Errorf("data.gov.in returned %d Tamil Nadu district records, expected 38", len(body.Records))
	}
	updated := body.updatedOn()
	out := make([]store.DistrictMetricInput, 0, len(body.Records)*4)
	for _, r := range body.Records {
		lgd, err := rawInt(r["lg_dt_code"])
		if err != nil {
			return nil, err
		}
		name := rawString(r["district_name"])
		for _, key := range []string{"micro", "small", "medium", "total"} {
			v, err := rawInt(r[key])
			if err != nil {
				return nil, err
			}
			out = append(out, store.DistrictMetricInput{LGDCode: lgd, SourceName: name, MetricKey: "udyam_" + key, PeriodLabel: "latest source snapshot", Value: float64(v), Unit: "registrations", ObservedOn: &updated})
		}
	}
	return &udyamSnapshot{raw: raw, rows: out, updatedOn: updated}, nil
}

func sourceForUDYAM(key, name, resourceID string, asOf time.Time) store.IndustrySourceInput {
	page := map[string]string{udyamTotalID: udyamTotalPage, udyamManufacturingID: udyamManufacturingPage, udyamServicesID: udyamServicesPage}[resourceID]
	return store.IndustrySourceInput{Key: key, Name: name, Publisher: "Ministry of Micro, Small and Medium Enterprises / data.gov.in", URL: page, ResourceID: resourceID, Kind: "official", Cadence: "daily (publisher)", DataAsOf: &asOf, MethodologyNote: "District-wise UDYAM registration count. Activity snapshots are independent and must not be added together.", LicenceNote: "Government Open Data License - India; re-verify at source."}
}

// activityRows keeps only each district's activity total, renamed to key.
func activityRows(rows []store.DistrictMetricInput, key string) []store.DistrictMetricInput {
	out := []store.DistrictMetricInput{}
	for _, r := range rows {
		if r.MetricKey == "udyam_total" {
			r.MetricKey = key
			out = append(out, r)
		}
	}
	return out
}

// SyncUDYAM refreshes total, manufacturing-activity and services-activity
// district snapshots. All three are fetched and validated before anything is
// written, so a failure never leaves a mixed-date set. Rows carry the
// publisher's update date. A registered data.gov.in API key is supplied by
// configuration rather than embedded in source control.
func SyncUDYAM(ctx context.Context, industries *store.IndustryStore, apiKey, trigger string) ([]*store.IndustryImportSummary, error) {
	total, err := fetchUDYAM(ctx, apiKey, udyamTotalID)
	if err != nil {
		return nil, err
	}
	manufacturing, err := fetchUDYAM(ctx, apiKey, udyamManufacturingID)
	if err != nil {
		return nil, err
	}
	services, err := fetchUDYAM(ctx, apiKey, udyamServicesID)
	if err != nil {
		return nil, err
	}
	totalSource := sourceForUDYAM("udyam-district-total", "UDYAM district registrations", udyamTotalID, total.updatedOn)
	resTotal, err := industries.ImportDistrictMetrics(ctx, totalSource, total.rows, trigger, total.raw)
	if err != nil {
		return nil, err
	}
	state := map[string]float64{}
	for _, m := range total.rows {
		state[m.MetricKey] += m.Value
	}
	stateRows := []store.StateMetricInput{}
	for _, k := range []string{"udyam_total", "udyam_micro", "udyam_small", "udyam_medium"} {
		stateRows = append(stateRows, store.StateMetricInput{MetricKey: k, PeriodLabel: "latest source snapshot", Value: state[k], Unit: "registrations", ObservedOn: &total.updatedOn, SourceNote: "Sum of the district rows"})
	}
	if err := industries.ImportStateMetrics(ctx, totalSource, stateRows, trigger); err != nil {
		return nil, err
	}
	resM, err := industries.ImportDistrictMetrics(ctx, sourceForUDYAM("udyam-district-manufacturing", "UDYAM manufacturing activity registrations", udyamManufacturingID, manufacturing.updatedOn), activityRows(manufacturing.rows, "udyam_manufacturing"), trigger, manufacturing.raw)
	if err != nil {
		return nil, err
	}
	resS, err := industries.ImportDistrictMetrics(ctx, sourceForUDYAM("udyam-district-services", "UDYAM services activity registrations", udyamServicesID, services.updatedOn), activityRows(services.rows, "udyam_services"), trigger, services.raw)
	if err != nil {
		return nil, err
	}
	return []*store.IndustryImportSummary{resTotal, resM, resS}, nil
}

var (
	cellRE  = regexp.MustCompile(`(?is)<t[dh][^>]*>(.*?)</t[dh]>`)
	tagRE   = regexp.MustCompile(`(?is)<[^>]+>`)
	spaceRE = regexp.MustCompile(`\s+`)
)

func cleanCell(v string) string {
	v = tagRE.ReplaceAllString(v, " ")
	v = html.UnescapeString(v)
	return strings.TrimSpace(spaceRE.ReplaceAllString(v, " "))
}

func parseFloatCell(v string) *float64 {
	v = strings.TrimSpace(v)
	if v == "" || v == "-" {
		return nil
	}
	n, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", ""), 64)
	if err != nil {
		return nil
	}
	return &n
}

// SyncSIPCOT refreshes the SIPCOT land-availability register. trigger is
// "manual" (admin) or "scheduled" (daily refresher). A result that would drop
// more than a fifth of the currently listed parks is refused as a probable
// partial page, keeping the last good register.
func SyncSIPCOT(ctx context.Context, industries *store.IndustryStore, trigger string) (*store.IndustryImportSummary, error) {
	raw, err := fetch(ctx, sipcotLandURL, sipcotAccept)
	if err != nil {
		return nil, err
	}
	rows, err := parseSIPCOTHTML(raw)
	if err != nil {
		return nil, err
	}
	active, err := industries.ActiveSiteCount(ctx, store.SIPCOTLandSourceKey)
	if err != nil {
		return nil, err
	}
	if len(rows)*5 < active*4 {
		return nil, fmt.Errorf("SIPCOT returned %d parks against %d listed now; refusing a probable partial page", len(rows), active)
	}
	now := time.Now().UTC().Truncate(24 * time.Hour)
	source := store.SIPCOTLandSource(now)
	return industries.ImportIndustrialSites(ctx, source, rows, trigger, raw)
}
