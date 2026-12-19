package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

func patchRow(h *BudgetHandler, body string, claims *auth.Claims) *httptest.ResponseRecorder {
	r := chi.NewRouter()
	r.Patch("/admin/budget/departments/{slug}", h.AdminSaveDepartmentRow)
	req := httptest.NewRequest(http.MethodPatch, "/admin/budget/departments/test-row-save?year=2026-27", strings.NewReader(body))
	if claims != nil {
		req = req.WithContext(auth.WithClaims(req.Context(), claims))
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

// Requests that fail validation are rejected before the store is touched.
func TestAdminSaveDepartmentRowValidation(t *testing.T) {
	h := &BudgetHandler{bc: newBudgetBroadcaster()} // no store: none of these may reach it
	finance := &auth.Claims{UserID: "00000000-0000-0000-0000-0000000000f2", Roles: []string{"finance"}}
	for _, c := range []struct {
		body, want string
	}{
		{`{}`, "nothing to save"},
		{`{"allocation":null,"actuals":null,"openingDebt":null}`, "nothing to save"},
		{`not json`, "invalid request body"},
		{`{"allocation":{"allocatedRevenue":-1,"allocatedCapital":0}}`, "allocations must be non-negative"},
		{`{"actuals":{"spentToDate":-5}}`, "amounts must be non-negative"},
		{`{"actuals":{"spentToDate":5,"sourceUrl":"javascript:alert(1)"}}`, "the source must be an http(s) link"},
		{`{"actuals":{"spentToDate":5,"asOfDate":"2026-13"}}`, "the as-of date must be YYYY-MM or YYYY-MM-DD"},
		{`{"actuals":{"spentToDate":5,"asOfDate":"2026-02-31"}}`, "the as-of date is not a real date"},
		{`{"actuals":{"spentToDate":5,"asOfDate":"2027-02-29"}}`, "the as-of date is not a real date"},
		{`{"allocation":{"allocatedRevenue":1,"allocatedCapital":1},"openingDebt":-1}`, "opening debt must be non-negative"},
	} {
		w := patchRow(h, c.body, finance)
		if w.Code != http.StatusBadRequest || !strings.Contains(w.Body.String(), c.want) {
			t.Errorf("%s → %d %s, want 400 %q", c.body, w.Code, w.Body.String(), c.want)
		}
	}
	if w := patchRow(h, `{"openingDebt":1}`, nil); w.Code != http.StatusUnauthorized {
		t.Errorf("no claims → %d, want 401", w.Code)
	}
}

// Against a real database (TEST_DATABASE_URL): a good save returns the
// updated line and ticks the live stream once; a failing one returns an
// error, changes nothing and does not tick.
func TestAdminSaveDepartmentRow(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	for _, q := range []string{
		`CREATE TABLE IF NOT EXISTS departments (slug TEXT PRIMARY KEY, name TEXT NOT NULL)`,
		// The booted schema makes departments.category and users.email NOT NULL; a bare test DB lacks both.
		`ALTER TABLE departments ADD COLUMN IF NOT EXISTS category TEXT`,
		`INSERT INTO departments (slug,name,category) VALUES ('test-row-save','Row Save Test','test') ON CONFLICT DO NOTHING`,
		`CREATE TABLE IF NOT EXISTS users (id UUID PRIMARY KEY, display_name TEXT NOT NULL DEFAULT '')`,
		`ALTER TABLE users ADD COLUMN IF NOT EXISTS email TEXT`,
		`INSERT INTO users (id, display_name, email) VALUES ('00000000-0000-0000-0000-0000000000f2','Row Saver','00000000-0000-0000-0000-0000000000f2@test.invalid') ON CONFLICT DO NOTHING`,
	} {
		if _, err := pool.Exec(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	budget := store.NewBudgetStore(pool)
	if err := budget.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	clean := func() {
		if _, err := pool.Exec(ctx, `DELETE FROM budget_departments WHERE department_slug = 'test-row-save'`); err != nil {
			t.Fatal(err)
		}
	}
	clean()
	t.Cleanup(clean)

	h := NewBudgetHandler(budget, nil)
	ticks := h.bc.subscribe()
	defer h.bc.unsubscribe(ticks)
	finance := &auth.Claims{UserID: "00000000-0000-0000-0000-0000000000f2", Roles: []string{"finance"}}

	w := patchRow(h, `{"allocation":{"demandNo":19,"allocatedRevenue":100,"allocatedCapital":20},
		"actuals":{"spentToDate":40,"asOfDate":"2026-09","sourceUrl":"https://financedept.tn.gov.in/q2.pdf"},
		"openingDebt":7}`, finance)
	if w.Code != http.StatusOK {
		t.Fatalf("save → %d %s", w.Code, w.Body.String())
	}
	var d store.DepartmentBudget
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.Allocated != 120 || d.SpentToDate != 40 || d.OpeningDebt != 7 || d.ActualsSourceURL == "" {
		t.Fatalf("saved line = %+v", d)
	}
	select {
	case <-ticks:
	default:
		t.Fatal("a save should tick the budget stream")
	}

	// A save the database rejects part-way (a temporary constraint on this
	// test row's spend; impossible dates are now caught by validation): the
	// allocation written before it must roll back too.
	const failSpend = `ALTER TABLE budget_departments ADD CONSTRAINT test_row_save_fail
		CHECK (department_slug <> 'test-row-save' OR spent_to_date < 1000) NOT VALID`
	if _, err := pool.Exec(ctx, failSpend); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := pool.Exec(ctx, `ALTER TABLE budget_departments DROP CONSTRAINT IF EXISTS test_row_save_fail`); err != nil {
			t.Error(err)
		}
	})
	w = patchRow(h, `{"allocation":{"demandNo":19,"allocatedRevenue":500,"allocatedCapital":20},
		"actuals":{"spentToDate":5000,"asOfDate":"2026-10"}}`, finance)
	if w.Code != http.StatusInternalServerError {
		t.Fatalf("failing save → %d %s", w.Code, w.Body.String())
	}
	select {
	case <-ticks:
		t.Fatal("a failed save must not tick the budget stream")
	default:
	}
	after, err := budget.GetDepartment(ctx, "2026-27", "test-row-save")
	if err != nil || after == nil || after.Allocated != 120 || after.SpentToDate != 40 {
		t.Fatalf("failed save left the row half-saved: %+v %v", after, err)
	}
}
