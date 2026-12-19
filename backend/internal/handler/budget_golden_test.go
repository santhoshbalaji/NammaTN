package handler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// Golden test for the year-agnostic columns (docs/budget-rollover-plan.md
// PR 2): every 2026-27 CSV download must stay byte-identical, and every JSON
// response identical once the added year-agnostic fields (columns, values,
// byColumn) are removed. The hashes were taken from the responses of the
// server at main a3796193 / 942e1b4e (before the change), captured against a
// clone of a booted database; projectLegacy is applied to both sides.
//
// To re-derive them from a directory of captured responses (one file per
// golden name), run with BUDGET_GOLDEN_DIR set; the test then prints the
// hashes instead of checking them.

// goldenCSV are the raw bytes of GET /budget/downloads/<dataset>.csv.
var goldenCSV = []struct {
	name, dataset, department, sha string
}{
	{"_budget_downloads_demand-books.csv", "demand-books", "", "9b23b19740d634b8ca7ac8a1a252709610c456b5159ca0cb784c2b16d865d7c6"},
	{"_budget_downloads_demand-books.csv_department_highways", "demand-books", "highways", "1271a9eb11778a50cbf37c23b610bd3b414952b9a0e44aa05489c4ee7afb8b9f"},
	{"_budget_downloads_works.csv", "works", "", "5eac073223abd22d210c23d1883b6743186c2366a94bc288abb07cf22c68c0ac"},
	{"_budget_downloads_works.csv_department_water-resources", "works", "water-resources", "b493f053838098277ff1b02ba6fad18721a0fbcbb128b1a0fea030251b89f9d0"},
	{"_budget_downloads_central-estimates.csv", "central-estimates", "", "8e99270c13eec47ac61626de55e914121316f881a2011a94a9b0c7f7d961a585"},
	{"_budget_downloads_central-estimates.csv_department_school-education", "central-estimates", "school-education", "9ec629606f48ef18e67dd0a34fa4eb80d09c871b4b68ed124e022fb1d1e9ae32"},
}

// goldenJSON are embedded-data JSON endpoints, compared after projectLegacy.
var goldenJSON = []struct {
	name, path, sha string
}{
	{"_budget_works-books", "/budget/works-books", "ff076c0ccd31e2ef2e2536141cb4b7d848688b99829fb2e9bd9f87f0770faeca"},
	{"_budget_works-books_publication_59_sort_re_offset_25_limit_50", "/budget/works-books?publication=59&sort=re&offset=25&limit=50", "246afeed4c1530bbe87e98b8a33ba909c0ea311477b3afe1c8522be9e862513b"},
	{"_budget_works-books_district_chennai_sort_estimate", "/budget/works-books?district=chennai&sort=estimate", "283939e32b37c50fb57b243efb28d01469bdd2af33a5df13a0ba47722eaae634"},
	{"_budget_works-books_q_bridge_sort_spent", "/budget/works-books?q=bridge&sort=spent", "c303533fcdbcb41cc95f12ba54979401fa61af8c2452c48a2ddd3e44489d28f5"},
	{"_budget_works-books_sort_book_limit_100_offset_400", "/budget/works-books?sort=book&limit=100&offset=400", "62776e2d968d18b8b285dfa71264fdb679a0eeaef42017aab4706305d281b651"},
	{"_budget_central-funds", "/budget/central-funds", "79e0ef31d67fea3c2b801539bb664b3159f8a67a82e92ab2b149daa0236bd266"},
}

var columnKeyRe = regexp.MustCompile(`^(accounts|re|be|ibe|rbe)_\d{4}_\d{2}$|^estimate$|^spent_to_\d{4}_\d{2}$`)

// projectLegacy re-encodes a JSON body with the year-agnostic additions
// removed: "byColumn"; "columns" when it is a list of column descriptions;
// "values" when it is a map keyed only by column keys. Other "columns" and
// "values" fields (policy-note tables, Pub 60 scheme series) are kept.
func projectLegacy(t *testing.T, body []byte) []byte {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.UseNumber()
	var v any
	if err := dec.Decode(&v); err != nil {
		t.Fatalf("decode: %v", err)
	}
	var strip func(any) any
	strip = func(x any) any {
		switch o := x.(type) {
		case map[string]any:
			delete(o, "byColumn")
			if cols, ok := o["columns"].([]any); ok && len(cols) > 0 {
				all := true
				for _, c := range cols {
					m, ok := c.(map[string]any)
					_, hasKey := m["key"]
					_, hasStage := m["stage"]
					all = all && ok && hasKey && hasStage
				}
				if all {
					delete(o, "columns")
				}
			}
			if vals, ok := o["values"].(map[string]any); ok {
				all := true
				for k := range vals {
					all = all && columnKeyRe.MatchString(k)
				}
				if all {
					delete(o, "values")
				}
			}
			for k, e := range o {
				o[k] = strip(e)
			}
		case []any:
			for i, e := range o {
				o[i] = strip(e)
			}
		}
		return x
	}
	out, err := json.Marshal(strip(v))
	if err != nil {
		t.Fatal(err)
	}
	return out
}

func sha(b []byte) string {
	s := sha256.Sum256(b)
	return hex.EncodeToString(s[:])
}

func goldenCSVBody(t *testing.T, dataset, department string) []byte {
	t.Helper()
	build := (&DepartmentBudgetHandler{}).builders()[dataset]
	tbl, err := build(t.Context(), nil, "2026-27", department)
	if err != nil {
		t.Fatal(err)
	}
	body, err := writeCSV(tbl)
	if err != nil {
		t.Fatal(err)
	}
	return body
}

func goldenJSONBody(t *testing.T, path string) []byte {
	t.Helper()
	h := NewBudgetTransparencyHandler(nil, nil)
	mux := http.NewServeMux()
	mux.HandleFunc("GET /budget/works-books", h.WorksBooks)
	mux.HandleFunc("GET /budget/central-funds", CentralFunds)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("%s: status %d: %s", path, rec.Code, rec.Body.String())
	}
	return rec.Body.Bytes()
}

func TestBudget2026_27Golden(t *testing.T) {
	if dir := os.Getenv("BUDGET_GOLDEN_DIR"); dir != "" {
		for _, g := range goldenCSV {
			b, err := os.ReadFile(filepath.Join(dir, g.name))
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("csv  %s %s", g.name, sha(b))
		}
		for _, g := range goldenJSON {
			b, err := os.ReadFile(filepath.Join(dir, g.name))
			if err != nil {
				t.Fatal(err)
			}
			t.Logf("json %s %s", g.name, sha(projectLegacy(t, b)))
		}
		return
	}
	for _, g := range goldenCSV {
		if got := sha(goldenCSVBody(t, g.dataset, g.department)); got != g.sha {
			t.Errorf("%s: CSV changed for 2026-27: sha256 %s, want %s", g.name, got, g.sha)
		}
	}
	for _, g := range goldenJSON {
		if got := sha(projectLegacy(t, goldenJSONBody(t, g.path))); got != g.sha {
			t.Errorf("%s: 2026-27 JSON changed beyond the added fields: sha256 %s, want %s", g.name, got, g.sha)
		}
	}
}
