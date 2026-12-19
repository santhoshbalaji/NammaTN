package handler

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/deptdata"
	"nammatn/backend/internal/store"
)

// GET /departments/{slug}/budget against a real database (TEST_DATABASE_URL):
// the schemas and official seeds are ensured first (all idempotent), then the
// composed page is checked against the demand rows it is built from.
func TestDepartmentBudgetPage(t *testing.T) {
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
	if err := schemes.EnsureSchemes(ctx); err != nil {
		t.Fatal(err)
	}

	notes := store.NewPolicyNoteStore(pool)
	if err := notes.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	h := NewDepartmentBudgetHandler(departments, budget, transparency, schemes, notes)
	r := chi.NewRouter()
	r.Get("/departments/{slug}/budget", h.Department)
	get := func(slug string) (int, DepartmentBudgetPage) {
		t.Helper()
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/departments/"+slug+"/budget", nil))
		var p DepartmentBudgetPage
		if rec.Code == http.StatusOK {
			if err := json.Unmarshal(rec.Body.Bytes(), &p); err != nil {
				t.Fatal(err)
			}
		}
		return rec.Code, p
	}
	ownNet := func(p DepartmentBudgetPage) (total float64) {
		for _, d := range p.Demands {
			if !d.StatewideCharge && d.NetRBE2026_27 != nil {
				total += *d.NetRBE2026_27
			}
		}
		return total
	}

	if code, _ := get("no-such-department"); code != http.StatusNotFound {
		t.Fatalf("unknown department: %d, want 404", code)
	}

	code, health := get("health")
	if code != http.StatusOK {
		t.Fatalf("health: %d", code)
	}
	if health.FiscalYear != "2026-27" || health.AsOf == "" || health.Department.Name == "" {
		t.Fatalf("health header: %+v", health.Department)
	}
	if len(health.Demands) != 1 || health.Demands[0].DemandNo != 19 {
		t.Fatalf("health demands: %+v", health.Demands)
	}
	if len(health.Demands[0].Units) == 0 || len(health.Demands[0].Heads) == 0 {
		t.Fatal("health demand has no units or major heads")
	}
	// Year-agnostic columns: stored figures equal the named 2026-27 fields.
	hd := health.Demands[0]
	if len(hd.Columns) != 4 || hd.Columns[3].Key != "rbe_2026_27" || hd.NetRBE2026_27 == nil ||
		hd.Values["rbe_2026_27"] != *hd.NetRBE2026_27 || hd.Values["accounts_2024_25"] != *hd.NetAccounts2024_25 {
		t.Fatalf("health columns %+v values %v", hd.Columns, hd.Values)
	}
	for _, mh := range hd.Heads {
		if mh.Values["accounts_2024_25"] != mh.Accounts || mh.Values["re_2025_26"] != mh.Revised ||
			mh.Values["ibe_2026_27"] != mh.Interim || mh.Values["rbe_2026_27"] != mh.RevisedBud {
			t.Fatalf("major head %s: values %v", mh.MajorHead, mh.Values)
		}
	}
	if health.Allocation == nil || math.Abs(health.Allocation.Allocated-ownNet(health)) > 0.01 {
		t.Fatalf("health allocation %+v != net RBE %.2f", health.Allocation, ownNet(health))
	}
	if health.StateDepartmentalTotal <= health.Allocation.Allocated {
		t.Fatalf("state total %.2f should exceed health %.2f", health.StateDepartmentalTotal, health.Allocation.Allocated)
	}
	if len(health.Documents.PolicyNotes) == 0 || len(health.Documents.DemandBooks) != 1 || len(health.Documents.CAGGrantNumbers) != 1 {
		t.Fatalf("health documents: %+v", health.Documents)
	}
	for i, rep := range health.Documents.AuditReports {
		if !strings.Contains(strings.Join(rep.DepartmentSlugs, ","), "health") {
			t.Errorf("audit report %s does not cover health", rep.ID)
		}
		if i > 0 && health.Documents.AuditReports[i-1].TabledDate < rep.TabledDate {
			t.Error("audit reports not newest first")
		}
	}

	// Finance administers the statewide charges (50, 56, 57); they are listed
	// but kept out of its allocation.
	code, finance := get("finance")
	if code != http.StatusOK {
		t.Fatalf("finance: %d", code)
	}
	statewide := 0
	for _, d := range finance.Demands {
		if d.StatewideCharge {
			statewide++
		}
	}
	if len(finance.Demands) != 4 || statewide != 3 {
		t.Fatalf("finance demands: %d (statewide %d)", len(finance.Demands), statewide)
	}
	if finance.Allocation == nil || math.Abs(finance.Allocation.Allocated-ownNet(finance)) > 0.01 {
		t.Fatalf("finance allocation %+v != own net %.2f", finance.Allocation, ownNet(finance))
	}

	// A department with no demand of its own still renders, with the note.
	code, reforms := get("social-reforms")
	if code != http.StatusOK {
		t.Fatalf("social-reforms: %d", code)
	}
	if len(reforms.Demands) != 0 || reforms.DemandMappingNote == "" {
		t.Fatalf("social-reforms: demands %d note %q", len(reforms.Demands), reforms.DemandMappingNote)
	}
	if reforms.Allocation != nil && reforms.Allocation.Allocated != 0 {
		t.Fatalf("social-reforms allocation: %+v", reforms.Allocation)
	}
	if reforms.Demands == nil || reforms.Announcements == nil || reforms.Schemes == nil || reforms.Documents.AuditReports == nil {
		t.Fatal("empty lists must serialise as [] not null")
	}
}
