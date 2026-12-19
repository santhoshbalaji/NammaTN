package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/budgetdata"
)

func schemeDistrictsRequest(scheme string) *httptest.ResponseRecorder {
	rctx := chi.NewRouteContext()
	rctx.URLParams.Add("scheme", scheme)
	req := httptest.NewRequest(http.MethodGet, "/api/v1/budget/scheme-districts/"+scheme, nil)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rctx))
	rec := httptest.NewRecorder()
	SchemeDistricts(rec, req)
	return rec
}

func TestSchemeDistrictsEndpoint(t *testing.T) {
	for scheme, check := range map[string]func(budgetdata.SchemeDistricts) bool{
		"jjm": func(s budgetdata.SchemeDistricts) bool {
			return s.JJM != nil && s.WDC == nil && len(s.JJM.Districts) == 37
		},
		"wdc-pmksy": func(s budgetdata.SchemeDistricts) bool {
			return s.WDC != nil && s.JJM == nil && len(s.WDC.Districts) == 8
		},
	} {
		rec := schemeDistrictsRequest(scheme)
		if rec.Code != http.StatusOK {
			t.Fatalf("%s: status %d: %s", scheme, rec.Code, rec.Body)
		}
		var s budgetdata.SchemeDistricts
		if err := json.Unmarshal(rec.Body.Bytes(), &s); err != nil {
			t.Fatal(err)
		}
		if s.Scheme != scheme || s.AsOf == "" || len(s.DepartmentSlugs) == 0 || !check(s) {
			t.Errorf("%s: unexpected body %.200s", scheme, rec.Body)
		}
	}
	for _, bad := range []string{"nope", "wdc", "JJM", "../jjm"} {
		if rec := schemeDistrictsRequest(bad); rec.Code != http.StatusNotFound {
			t.Errorf("%q: status %d, want 404", bad, rec.Code)
		}
	}
}

func TestSchemeDistrictsCSV(t *testing.T) {
	ctx := context.Background()
	builders := map[string]datasetBuilder{
		"jjm-districts": csvJJMDistricts, "jjm-years": csvJJMYears,
		"wdc-pmksy-districts": csvWDCDistricts, "wdc-pmksy-years": csvWDCYears,
	}
	want := map[string]int{"jjm-districts": 37, "jjm-years": 7, "wdc-pmksy-districts": 8, "wdc-pmksy-years": 5}
	for key, build := range builders {
		all, err := build(ctx, nil, "2026-27", "")
		if err != nil {
			t.Fatalf("%s: %v", key, err)
		}
		if len(all.rows) != want[key] {
			t.Errorf("%s: %d rows, want %d", key, len(all.rows), want[key])
		}
		src := -1
		for i, h := range all.header {
			if strings.HasSuffix(h, "url") {
				src = i
			}
		}
		for _, r := range all.rows {
			if len(r) != len(all.header) || src < 0 || !strings.HasPrefix(r[src], "https://") {
				t.Fatalf("%s: row %q", key, r)
			}
		}
		// A department filter returns rows only for the scheme's own departments.
		other, _ := build(ctx, nil, "2026-27", "health")
		if len(other.rows) != 0 {
			t.Errorf("%s: %d rows for health", key, len(other.rows))
		}
	}
	rd, _ := csvJJMDistricts(ctx, nil, "", "rural-development")
	ag, _ := csvJJMDistricts(ctx, nil, "", "agriculture")
	if len(rd.rows) != 37 || len(ag.rows) != 0 {
		t.Errorf("jjm filter: rural-development %d, agriculture %d", len(rd.rows), len(ag.rows))
	}
}
