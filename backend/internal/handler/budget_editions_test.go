package handler

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/budgetdata"
	"nammatn/backend/internal/budgetyear"
	"nammatn/backend/internal/deptdata"
	"nammatn/backend/internal/store"
)

// The fake 2027-28 edition in budgetdata/testdata (plan PR 3): two years of
// books coexist, ?year= selects one, and 2026-27 output is unchanged.
func useFake2027_28(t *testing.T) {
	t.Helper()
	t.Cleanup(budgetdata.AddEditionsForTest(os.DirFS("../budgetdata/testdata")))
}

func TestEditionsSelectByYear(t *testing.T) {
	useFake2027_28(t)

	// 2026-27 is byte-for-byte what it was, with the second year loaded.
	for _, g := range goldenCSV {
		if got := sha(goldenCSVBody(t, g.dataset, g.department)); got != g.sha {
			t.Errorf("%s: 2026-27 CSV changed with 2027-28 loaded", g.name)
		}
	}
	for _, g := range goldenJSON {
		path := g.path + "?year=2026-27"
		if strings.Contains(g.path, "?") {
			path = g.path + "&year=2026-27"
		}
		if got := sha(projectLegacy(t, goldenJSONBody(t, path))); got != g.sha {
			t.Errorf("%s: 2026-27 JSON changed with 2027-28 loaded", g.name)
		}
	}

	// ?year=2027-28 serves the new edition, with its own columns.
	var works WorksBooksPage
	if err := json.Unmarshal(goldenJSONBody(t, "/budget/works-books?year=2027-28&sort=re"), &works); err != nil {
		t.Fatal(err)
	}
	if works.FiscalYear != "2027-28" || works.Total != 3 || len(works.Columns) != 5 || works.Columns[4].Key != "be_2027_28" {
		t.Fatalf("2027-28 works page: %+v", works)
	}
	// sort=re is the revised estimate column (RE 2026-27): 12000, 4000, blank.
	if works.Items[0].ID != "P59-00001" || works.Items[2].ID != "P59-00003" {
		t.Fatalf("sort by RE: %s %s %s", works.Items[0].ID, works.Items[1].ID, works.Items[2].ID)
	}
	if v := works.Items[0].Values["be_2027_28"]; v == nil || *v != 1.5 || works.Items[0].RBE2026 != nil {
		t.Fatalf("2027-28 values %+v", works.Items[0].WorkAmountsCr)
	}
	if b := works.Books[0]; b.Values["be_2027_28"] != 4.525 || b.RBE2026 != 0 {
		t.Fatalf("2027-28 book totals %+v", b)
	}
	var cf budgetdata.CentralFunds
	if err := json.Unmarshal(goldenJSONBody(t, "/budget/central-funds?year=2027-28"), &cf); err != nil {
		t.Fatal(err)
	}
	if cf.Estimates.BudgetYear != "2027-28" || len(cf.Estimates.Columns) != 4 || *cf.Estimates.Grants.Budget != 30 {
		t.Fatalf("2027-28 central estimates %+v", cf.Estimates)
	}

	// The CSV headers follow the edition's columns.
	tb, err := csvDemandBooks(t.Context(), nil, "2027-28", "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(tb.header[4:8], ",") != "accounts_2025_26_cr,be_2026_27_cr,re_2026_27_cr,be_2027_28_cr" || len(tb.rows) != 3+2+3 || tb.edition != "BE 2027-28" {
		t.Fatalf("2027-28 demand CSV: %v, %d rows, %s", tb.header, len(tb.rows), tb.edition)
	}
	wt, err := csvWorks(t.Context(), nil, "2027-28", "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(wt.header[16:21], ",") != "estimate_thousand,spent_to_mar_2026_thousand,be_2026_27_thousand,re_2026_27_thousand,be_2027_28_thousand" ||
		len(wt.rows) != 3 || wt.edition != "BE 2027-28" {
		t.Fatalf("2027-28 works CSV: %v %d %s", wt.header, len(wt.rows), wt.edition)
	}
	et, err := csvCentralEstimates(t.Context(), nil, "2027-28", "")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Join(et.header[5:9], ",") != "accounts_2025_26_thousand,budget_2026_27_thousand,revised_2026_27_thousand,budget_2027_28_thousand" || len(et.rows) != 4 {
		t.Fatalf("2027-28 estimates CSV: %v %d", et.header, len(et.rows))
	}

	// A year with no edition: 404 for the JSON, an empty CSV.
	for _, p := range []string{"/budget/works-books?year=2030-31", "/budget/central-funds?year=2030-31", "/budget/works-books?year=bogus"} {
		h := NewBudgetTransparencyHandler(nil, nil)
		mux := http.NewServeMux()
		mux.HandleFunc("GET /budget/works-books", h.WorksBooks)
		mux.HandleFunc("GET /budget/central-funds", CentralFunds)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, p, nil))
		if rec.Code != http.StatusNotFound {
			t.Errorf("%s: %d, want 404", p, rec.Code)
		}
	}
	for _, key := range []string{"demand-books", "works", "central-estimates"} {
		tb, err := (&DepartmentBudgetHandler{}).builders()[key](t.Context(), nil, "2030-31", "")
		if err != nil || len(tb.rows) != 0 || len(tb.header) == 0 {
			t.Errorf("%s for a year with no edition: %d rows, %v", key, len(tb.rows), err)
		}
	}
}

// Against a real database (TEST_DATABASE_URL): a draft 2027-28 stays hidden
// from every public read until it is published; 2026-27 never changes.
func TestDraftEditionHidden(t *testing.T) {
	pool := testPool(t)
	ctx := t.Context()

	departments := store.NewDepartmentStore(pool)
	if err := departments.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := departments.EnsureDepartments(ctx, deptdata.All()); err != nil {
		t.Fatal(err)
	}
	transparency := store.NewBudgetTransparencyStore(pool)
	if err := transparency.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if err := transparency.Seed(ctx); err != nil {
		t.Fatal(err)
	}
	budget := store.NewBudgetStore(pool)
	if err := budget.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := budget.EnsureBudgetAllocations(ctx); err != nil {
		t.Fatal(err)
	}
	schemes := store.NewSchemeStore(pool)
	if err := schemes.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	notes := store.NewPolicyNoteStore(pool)
	if err := notes.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}

	th := NewBudgetTransparencyHandler(transparency, budget)
	dh := NewDepartmentBudgetHandler(departments, budget, transparency, schemes, notes)
	r := chi.NewRouter()
	r.Get("/budget/demands", th.Demands)
	r.Get("/budget/demands/{demandNo}", th.Demand)
	r.Get("/budget/works-books", th.WorksBooks)
	r.Get("/budget/central-funds", th.CentralFunds)
	r.Get("/budget/downloads/{file}", dh.Download)
	r.Get("/departments/{slug}/budget", dh.Department)
	get := func(path string) (int, []byte) {
		t.Helper()
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, path, nil))
		return rec.Code, rec.Body.Bytes()
	}

	// 2026-27 before the second edition exists.
	paths26 := []string{"/budget/demands?year=2026-27", "/budget/demands/19?year=2026-27",
		"/departments/health/budget?year=2026-27", "/budget/downloads/demand-books.csv?year=2026-27"}
	before := map[string][]byte{}
	for _, p := range paths26 {
		code, body := get(p)
		if code != http.StatusOK {
			t.Fatalf("%s: %d", p, code)
		}
		before[p] = body
	}

	useFake2027_28(t)
	t.Cleanup(func() {
		for _, q := range []string{
			`DELETE FROM budget_demands WHERE fiscal_year = '2027-28'`,
			`DELETE FROM budget_demand_units WHERE fiscal_year = '2027-28'`,
			`DELETE FROM budget_demand_heads WHERE fiscal_year = '2027-28'`,
			`DELETE FROM budget_demand_columns WHERE fiscal_year = '2027-28'`,
			`DELETE FROM budget_state WHERE fiscal_year = '2027-28'`,
		} {
			// t.Context() is already cancelled when cleanups run.
			if _, err := pool.Exec(context.Background(), q); err != nil {
				t.Error(err)
			}
		}
	})
	if _, err := pool.Exec(ctx, `INSERT INTO budget_state (fiscal_year, publication_status) VALUES ('2027-28', 'draft')
		ON CONFLICT (fiscal_year) DO UPDATE SET publication_status = 'draft'`); err != nil {
		t.Fatal(err)
	}
	if err := transparency.Seed(ctx); err != nil { // writes the 2027-28 books
		t.Fatal(err)
	}
	var seeded int
	if err := pool.QueryRow(ctx, `SELECT count(*) FROM budget_demands WHERE fiscal_year = '2027-28' AND version = 'BE'`).Scan(&seeded); err != nil || seeded != 3 {
		t.Fatalf("2027-28 demand rows: %d %v", seeded, err)
	}

	// Draft: hidden everywhere.
	if code, body := get("/budget/demands?year=2027-28"); code != http.StatusOK || strings.TrimSpace(string(body)) != "[]" {
		t.Fatalf("draft demands: %d %s", code, body)
	}
	for _, p := range []string{"/budget/demands/19?year=2027-28", "/budget/works-books?year=2027-28",
		"/budget/central-funds?year=2027-28", "/budget/downloads/demand-books.csv?year=2027-28"} {
		if code, _ := get(p); code != http.StatusNotFound {
			t.Errorf("draft %s: %d, want 404", p, code)
		}
	}
	code, body := get("/departments/health/budget?year=2027-28")
	var page DepartmentBudgetPage
	if code != http.StatusOK || json.Unmarshal(body, &page) != nil {
		t.Fatalf("draft department page: %d", code)
	}
	if len(page.Demands) != 0 || page.Works != nil || page.CentralFunds.Estimates.BudgetYear != "2026-27" {
		t.Fatalf("draft department page shows 2027-28 books: demands %d, estimates %s", len(page.Demands), page.CentralFunds.Estimates.BudgetYear)
	}
	// The default stays 2026-27 while 2027-28 is unpublished.
	if code, body := get("/budget/works-books"); code != http.StatusOK || !bytes.Contains(body, []byte(`"fiscalYear":"2026-27"`)) {
		t.Fatalf("default works books during a draft: %d", code)
	}

	// Published: served by ?year=, with the edition's columns.
	if _, err := pool.Exec(ctx, `UPDATE budget_state SET publication_status = 'published' WHERE fiscal_year = '2027-28'`); err != nil {
		t.Fatal(err)
	}
	var demands []store.BudgetDemand
	if code, body := get("/budget/demands?year=2027-28"); code != http.StatusOK || json.Unmarshal(body, &demands) != nil {
		t.Fatalf("published demands: %d", code)
	}
	if len(demands) != 3 || demands[0].DemandNo != 19 || demands[0].Version != "BE" || demands[0].DepartmentSlug != "health" ||
		len(demands[0].Columns) != 4 || demands[0].Columns[3].Key != "be_2027_28" || demands[0].Values["be_2027_28"] != 120 ||
		demands[0].NetRBE2026_27 != nil || demands[2].AllocationScope != "statewide" {
		t.Fatalf("published 2027-28 demands: %+v", demands)
	}
	var detail store.BudgetDemandDetail
	if code, body := get("/budget/demands/19?year=2027-28"); code != http.StatusOK || json.Unmarshal(body, &detail) != nil {
		t.Fatalf("published demand 19: %d", code)
	}
	if len(detail.Units) != 2 || len(detail.Heads) != 2 || detail.Heads[0].Values["be_2027_28"] != 101 {
		t.Fatalf("published demand 19 detail: %+v", detail)
	}
	for _, p := range []string{"/budget/works-books?year=2027-28", "/budget/central-funds?year=2027-28"} {
		if code, body := get(p); code != http.StatusOK || !bytes.Contains(body, []byte("2027-28")) {
			t.Errorf("published %s: %d", p, code)
		}
	}
	if code, body := get("/budget/downloads/demand-books.csv?year=2027-28"); code != http.StatusOK || !bytes.Contains(body, []byte("be_2027_28_cr")) {
		t.Errorf("published demand-book CSV: %d", code)
	}
	code, body = get("/departments/health/budget?year=2027-28")
	page = DepartmentBudgetPage{}
	if code != http.StatusOK || json.Unmarshal(body, &page) != nil || len(page.Demands) != 1 || page.CentralFunds.Estimates.BudgetYear != "2027-28" {
		t.Fatalf("published department page: %d, demands %d", code, len(page.Demands))
	}
	// Before 1 April 2027 the default year is still 2026-27 (budgetyear).
	if budgetyear.Current(time.Now(), []string{"2026-27", "2027-28"}) == "2026-27" {
		if code, body := get("/budget/works-books"); code != http.StatusOK || !bytes.Contains(body, []byte(`"fiscalYear":"2026-27"`)) {
			t.Fatalf("default works books before 2027-28 starts: %d", code)
		}
	}

	// 2026-27 is unchanged throughout.
	for _, p := range paths26 {
		if _, body := get(p); !bytes.Equal(body, before[p]) {
			t.Errorf("%s changed after 2027-28 was added", p)
		}
	}
}
