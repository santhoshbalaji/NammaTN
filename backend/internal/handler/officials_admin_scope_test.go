package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// newOfficialScopeTestRouter wires a bare OfficialHandler behind the same three
// routes the /official/* group registers in main.go, for the acting-as-admin
// scope tests below.
func newOfficialScopeTestRouter(h *OfficialHandler) *chi.Mux {
	r := chi.NewRouter()
	r.Get("/official/me", h.Me)
	r.Get("/official/queue", h.Queue)
	r.Get("/official/summary", h.Summary)
	return r
}

func doOfficialRequest(router *chi.Mux, claims *auth.Claims, target string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, target, nil)
	if claims != nil {
		req = req.WithContext(auth.WithClaims(req.Context(), claims))
	}
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}

// TestOfficialAdminActingScope is the fail-closed safety proof for Phase 1 of the
// admin department-portal work: a pure admin (role "admin", no official_
// assignments row) must never see every department's issues through /official/*,
// only the one department they explicitly opt into via ?department=<slug> — and
// a real official's own scope must never be affected by that query param.
func TestOfficialAdminActingScope(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	issues := store.NewIssueStore(pool)
	officials := store.NewOfficialStore(pool)
	departments := store.NewDepartmentStore(pool)
	if err := officials.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure officials schema: %v", err)
	}

	h := NewOfficialHandler(officials, issues, departments)
	router := newOfficialScopeTestRouter(h)

	reporter := seedUser(t, pool, "admin-scope-reporter@test.local")
	adminID := seedUser(t, pool, "admin-scope-admin@test.local")
	officialID := seedUser(t, pool, "admin-scope-official@test.local")

	// One issue routed to municipal-admin (streetlights category).
	issueID, err := issues.Create(ctx, store.CreateIssueInput{
		Title: "admin-scope probe", CategorySlug: "streetlights",
		ReporterID: reporter, ReporterName: "Reporter", IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create issue: %v", err)
	}
	t.Cleanup(func() { _ = issues.Delete(ctx, issueID) })

	admin := &auth.Claims{UserID: adminID, Roles: []string{"admin"}}

	t.Run("admin without department gets empty scope, not statewide", func(t *testing.T) {
		rec := doOfficialRequest(router, admin, "/official/queue")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		var items []store.Issue
		if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(items) != 0 {
			t.Fatalf("expected empty queue for admin with no ?department, got %d items (fail-closed violated)", len(items))
		}

		recSummary := doOfficialRequest(router, admin, "/official/summary")
		var summary store.IssueSummary
		if err := json.Unmarshal(recSummary.Body.Bytes(), &summary); err != nil {
			t.Fatalf("decode summary: %v", err)
		}
		if summary.Total != 0 {
			t.Fatalf("expected zero total for admin with no ?department, got %d", summary.Total)
		}

		recMe := doOfficialRequest(router, admin, "/official/me")
		var me struct {
			Assignments []store.OfficialAssignment `json:"assignments"`
		}
		if err := json.Unmarshal(recMe.Body.Bytes(), &me); err != nil {
			t.Fatalf("decode me: %v", err)
		}
		if len(me.Assignments) != 0 {
			t.Fatalf("expected empty assignments for admin with no ?department, got %v", me.Assignments)
		}
	})

	t.Run("admin with valid department is scoped to it", func(t *testing.T) {
		rec := doOfficialRequest(router, admin, "/official/queue?department=municipal-admin")
		if rec.Code != http.StatusOK {
			t.Fatalf("status = %d, body = %s", rec.Code, rec.Body.String())
		}
		var items []store.Issue
		if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
			t.Fatalf("decode: %v", err)
		}
		found := false
		for _, it := range items {
			if it.ID == issueID {
				found = true
			}
		}
		if !found {
			t.Fatalf("expected acting-as municipal-admin queue to include issue %d, got %v", issueID, items)
		}

		recMe := doOfficialRequest(router, admin, "/official/me?department=municipal-admin")
		var me struct {
			Assignments []store.OfficialAssignment `json:"assignments"`
		}
		if err := json.Unmarshal(recMe.Body.Bytes(), &me); err != nil {
			t.Fatalf("decode me: %v", err)
		}
		if len(me.Assignments) != 1 {
			t.Fatalf("expected exactly one synthetic assignment, got %v", me.Assignments)
		}
		a := me.Assignments[0]
		if !a.Synthetic {
			t.Fatalf("expected Synthetic=true, got %+v", a)
		}
		if a.DepartmentSlug != "municipal-admin" || a.RoleLevel != "lead" {
			t.Fatalf("unexpected synthesized assignment: %+v", a)
		}
	})

	t.Run("admin with unknown department slug still fails closed", func(t *testing.T) {
		rec := doOfficialRequest(router, admin, "/official/queue?department=not-a-real-department")
		var items []store.Issue
		if err := json.Unmarshal(rec.Body.Bytes(), &items); err != nil {
			t.Fatalf("decode: %v", err)
		}
		if len(items) != 0 {
			t.Fatalf("expected empty queue for an unknown department slug, got %d items", len(items))
		}
	})

	// A real official assignment must never be narrowed (or widened) by the
	// ?department= param — it is admin-only, ignored whenever "official" is
	// among the caller's roles.
	if _, err := officials.Assign(ctx, store.AssignOfficialInput{
		UserID: officialID, DepartmentSlug: "municipal-admin", DisplayLabel: "Test Official",
	}); err != nil {
		t.Fatalf("assign official: %v", err)
	}
	official := &auth.Claims{UserID: officialID, Roles: []string{"official"}}

	t.Run("real official ignores a foreign department param", func(t *testing.T) {
		withoutParam := doOfficialRequest(router, official, "/official/queue")
		withParam := doOfficialRequest(router, official, "/official/queue?department=agriculture")

		var without, with []store.Issue
		if err := json.Unmarshal(withoutParam.Body.Bytes(), &without); err != nil {
			t.Fatalf("decode without: %v", err)
		}
		if err := json.Unmarshal(withParam.Body.Bytes(), &with); err != nil {
			t.Fatalf("decode with: %v", err)
		}
		if len(without) == 0 {
			t.Fatalf("expected the official's own municipal-admin scope to include the seeded issue")
		}
		if len(without) != len(with) {
			t.Fatalf("official's queue changed when a foreign ?department was supplied: without=%d with=%d", len(without), len(with))
		}
	})
}
