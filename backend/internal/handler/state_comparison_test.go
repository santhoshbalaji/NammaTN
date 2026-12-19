package handler

import (
	"context"
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nammatn/backend/internal/budgetdata"
)

// GET /budget/state-comparison serves the embedded RBI snapshot.
func TestStateComparisonHandler(t *testing.T) {
	rec := httptest.NewRecorder()
	StateComparison(rec, httptest.NewRequest(http.MethodGet, "/api/v1/budget/state-comparison", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d: %s", rec.Code, rec.Body.String())
	}
	var got budgetdata.StateFinances
	if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got.Edition != "2025-26" || len(got.States) != 31 || len(got.Indicators) != 5 || got.AllStates.Denominator != "GDP" {
		t.Fatalf("edition %q, %d rows, %d indicators, denominator %q", got.Edition, len(got.States), len(got.Indicators), got.AllStates.Denominator)
	}
	var tn *budgetdata.StateFinancesRow
	for i := range got.States {
		if got.States[i].Code == "TN" {
			tn = &got.States[i]
		}
	}
	if tn == nil || math.Abs(tn.Raw.GrossFiscalDeficit[0]-90430.1) > 0.05 || tn.Values.LiabGsdp[0] != 31.0 {
		t.Fatalf("Tamil Nadu row: %+v", tn)
	}
	if !strings.Contains(rec.Header().Get("Cache-Control"), "max-age") {
		t.Errorf("Cache-Control %q", rec.Header().Get("Cache-Control"))
	}
}

// The CSV holds every state, UT and the all-states line for all three years,
// each row with its source link, and is statewide only.
func TestStateComparisonCSV(t *testing.T) {
	tab, err := csvStateComparison(context.Background(), nil, "2026-27", "")
	if err != nil {
		t.Fatal(err)
	}
	if len(tab.rows) != 32*3 || tab.publisher != "rbi" || tab.edition != "2025-26" {
		t.Fatalf("%d rows, publisher %q, edition %q", len(tab.rows), tab.publisher, tab.edition)
	}
	for _, r := range tab.rows {
		if len(r) != len(tab.header) || !strings.HasPrefix(r[len(r)-1], "https://www.rbi.org.in/") {
			t.Fatalf("row %v", r)
		}
	}
	if !statewideOnly["state-comparison"] {
		t.Fatal("the state comparison has no department rows")
	}
	var tn []string
	for _, r := range tab.rows {
		if r[0] == "TN" && r[3] == "2023-24" {
			tn = r
		}
	}
	if tn == nil || tn[8] != "90430.1" || tn[7] != "45121.1" || tn[16] != "31" {
		t.Fatalf("Tamil Nadu 2023-24 row: %v", tn)
	}
}
