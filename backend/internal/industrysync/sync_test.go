package industrysync

import (
	"context"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"nammatn/backend/internal/industrydata"
	"nammatn/backend/internal/store"
)

// The live report (captured 2026-11-26) has body rows with no opening <tr>.
func TestParseSIPCOTHTMLReadsLiveReport(t *testing.T) {
	raw, err := os.ReadFile("testdata/sipcot_landdetails_2026-11-26.html")
	if err != nil {
		t.Fatal(err)
	}
	rows, err := parseSIPCOTHTML(raw)
	if err != nil {
		t.Fatalf("parse live SIPCOT report: %v", err)
	}
	if len(rows) != 63 {
		t.Fatalf("rows = %d, want 63", len(rows))
	}
	var industrial, commercial float64
	byName := map[string]store.IndustrialSiteInput{}
	for _, r := range rows {
		if r.IndustrialAvailableAcres != nil {
			industrial += *r.IndustrialAvailableAcres
		}
		if r.CommercialAvailableAcres != nil {
			commercial += *r.CommercialAvailableAcres
		}
		byName[r.Name] = r
	}
	if math.Round(industrial*100) != 91663 || math.Round(commercial*100) != 14449 {
		t.Fatalf("available acres industrial=%.2f commercial=%.2f, want 916.63 and 144.49", industrial, commercial)
	}
	for name, lgd := range map[string]int{
		"Siruseri IT Park":                                       730, // SIPCOT prints Kancheepuram
		"Ranipet Industrial Park":                                731, // SIPCOT prints Vellore
		"SIPCOT Industrial Park, Panapakkam (MLFAC)":             731,
		"SIPCOT Industrial Park, Jayamkondam, Ariyalur District": 610, // dropped by the old parser
		"Aerospace Park-Vallam Vadagal":                          574,
	} {
		if got := byName[name]; got.LGDCode != lgd {
			t.Fatalf("%s LGD = %d, want %d (%+v)", name, got.LGDCode, lgd, got)
		}
	}
	if byName["Aerospace Park-Vallam Vadagal"].IndustrialAvailableAcres != nil {
		t.Fatal("a dash must stay unknown, not zero")
	}

	// The embedded snapshot is this same capture.
	seed, err := store.ParseSIPCOTLandCSV(industrydata.SIPCOTLandCSV)
	if err != nil {
		t.Fatal(err)
	}
	if len(seed) != len(rows) {
		t.Fatalf("embedded snapshot has %d rows, live capture %d", len(seed), len(rows))
	}
	for i := range seed {
		a, b := seed[i], rows[i]
		if a.Name != b.Name || a.LGDCode != b.LGDCode || !sameFloat(a.IndustrialAvailableAcres, b.IndustrialAvailableAcres) || !sameFloat(a.CommercialAvailableAcres, b.CommercialAvailableAcres) || !sameFloat(a.IndustrialCostLakhPerAcre, b.IndustrialCostLakhPerAcre) {
			t.Fatalf("snapshot row %d differs from capture: %+v vs %+v", i, a, b)
		}
	}
}

func sameFloat(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return math.Abs(*a-*b) < 1e-9
}

func syntheticSIPCOT(n int, district string) []byte {
	var html strings.Builder
	html.WriteString("<table class='data-table'><thead><tr><td>SL No.</td><td>Park</td><td>District</td><td>Category</td><td>Industrial acres</td><td>Industrial cost</td><td>Commercial acres</td><td>Commercial cost</td></tr></thead><tbody>")
	for i := 1; i <= n; i++ {
		industrialAcres := "12.5"
		if i == 2 {
			industrialAcres = "-"
		}
		fmt.Fprintf(&html, "<tr><td>%d</td><td><a data-complex-id=\"%d\"><strong>Park &amp; Cluster %d</strong></a></td><td>%s</td><td>A</td><td>%s</td><td>1,234.50</td><td>3.25</td><td>99</td></tr>", i, 900+i, i, district, industrialAcres)
	}
	html.WriteString("</tbody></table>")
	return []byte(html.String())
}

func TestParseSIPCOTHTMLNormalizesWellFormedRows(t *testing.T) {
	rows, err := parseSIPCOTHTML(syntheticSIPCOT(40, "Thoothukudi"))
	if err != nil {
		t.Fatalf("parse SIPCOT HTML: %v", err)
	}
	if len(rows) != 40 || rows[0].Name != "Park & Cluster 1" || rows[0].LGDCode != 594 {
		t.Fatalf("HTML normalization failed: %d rows, %+v", len(rows), rows[0])
	}
	if rows[0].IndustrialCostLakhPerAcre == nil || *rows[0].IndustrialCostLakhPerAcre != 1234.5 {
		t.Fatalf("formatted numeric cell not parsed: %+v", rows[0].IndustrialCostLakhPerAcre)
	}
	if rows[1].IndustrialAvailableAcres != nil {
		t.Fatalf("dash must remain unknown, got %v", *rows[1].IndustrialAvailableAcres)
	}
}

func TestParseSIPCOTHTMLFailsClosed(t *testing.T) {
	for name, tc := range map[string]struct {
		raw  []byte
		want string
	}{
		"too few rows":     {syntheticSIPCOT(3, "Kancheepuram"), "upstream layout may have changed"},
		"no table":         {[]byte("<p>maintenance</p>"), "table not found"},
		"unknown district": {syntheticSIPCOT(45, "Atlantis"), "unknown district label(s) Atlantis"},
	} {
		if _, err := parseSIPCOTHTML(tc.raw); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Fatalf("%s: error = %v, want %q", name, err, tc.want)
		}
	}
}

func TestSIPCOTDistrictCrosswalkCoversAllDistricts(t *testing.T) {
	want := map[int]bool{}
	for _, lgd := range []int{568, 569, 570, 571, 572, 573, 574, 575, 576, 577, 578, 579, 580, 581, 582, 583, 584, 585, 586, 587, 588, 589, 590, 591, 592, 593, 594, 595, 596, 597, 610, 634, 729, 730, 731, 732, 733, 735} {
		want[lgd] = true
	}
	for _, lgd := range sipcotDistrictLGD {
		delete(want, lgd)
	}
	if len(want) != 0 {
		t.Fatalf("districts with no SIPCOT label: %v", want)
	}
	if got := SIPCOTDistrictLGD("", "Dharapadavedu Industrial Park", "Vellore"); got != 595 {
		t.Fatalf("a true Vellore park must stay in Vellore, got %d", got)
	}
}

func TestUDYAMValueNormalizationAndActivityRows(t *testing.T) {
	got, err := rawInt(json.RawMessage(`"4,155,776"`))
	if err != nil || got != 4155776 {
		t.Fatalf("rawInt = %d, %v", got, err)
	}
	rows := activityRows([]store.DistrictMetricInput{
		{MetricKey: "udyam_micro", Value: 4},
		{MetricKey: "udyam_total", Value: 10},
		{MetricKey: "udyam_total", Value: 12},
	}, "udyam_services")
	if len(rows) != 2 || rows[0].MetricKey != "udyam_services" || rows[1].Value != 12 {
		t.Fatalf("activity rows = %+v", rows)
	}
}

func TestDataGovUpdatedDate(t *testing.T) {
	var r dataGovResponse
	if err := json.Unmarshal([]byte(`{"updated_date":"2026-11-25T18:04:11Z","records":[]}`), &r); err != nil {
		t.Fatal(err)
	}
	if got := r.updatedOn(); !got.Equal(time.Date(2026, 11, 25, 0, 0, 0, 0, time.UTC)) {
		t.Fatalf("updatedOn = %v", got)
	}
	if err := json.Unmarshal([]byte(`{"updated":1795651200,"records":[]}`), &r); err != nil {
		t.Fatal(err)
	}
	r.UpdatedDate = ""
	if got := r.updatedOn(); got.Year() != 2026 {
		t.Fatalf("epoch updatedOn = %v", got)
	}
}

// SIPCOT negotiates on Accept and answers with its JSON feed (no HTML table)
// whenever JSON is acceptable, which broke the first live run on 2026-11-26.
func TestFetchSendsCallersAccept(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.Header.Get("Accept"), "json") {
			_, _ = w.Write([]byte(`{"IndustrialComplexSorted":[]}`))
			return
		}
		_, _ = w.Write(syntheticSIPCOT(45, "Chennai"))
	}))
	defer srv.Close()
	raw, err := fetch(context.Background(), srv.URL, sipcotAccept)
	if err != nil {
		t.Fatal(err)
	}
	if rows, err := parseSIPCOTHTML(raw); err != nil || len(rows) != 45 {
		t.Fatalf("SIPCOT fetch must get the HTML report: %d rows, %v", len(rows), err)
	}
}
