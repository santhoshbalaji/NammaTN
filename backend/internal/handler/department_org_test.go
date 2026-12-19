package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// TestDepartmentOrgAuthorizeStructure pins the fine-grained write guard
// (docs/nrd-hrm-departmental-portals.md §6.2): admin always passes; an active
// LEAD assignment to the SAME department passes; a STAFF (non-lead)
// assignment to the same department fails; an active hr-management
// assignment (any level) passes for ANY department, since HRM's mandate
// spans every department's org structure; and an official with an unrelated
// department assignment fails.
func TestDepartmentOrgAuthorizeStructure(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	officials := store.NewOfficialStore(pool)
	if err := officials.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure officials schema: %v", err)
	}
	departments := store.NewDepartmentStore(pool)
	if err := departments.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure departments schema: %v", err)
	}

	slug := "test-authz-dept"
	if _, err := pool.Exec(ctx, `
		INSERT INTO departments (slug, name, category)
		VALUES ($1, 'Test Authz Dept', 'Test')
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`, slug); err != nil {
		t.Fatalf("seed department: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM departments WHERE slug = $1`, slug) })
	otherSlug := "test-authz-dept-other"
	if _, err := pool.Exec(ctx, `
		INSERT INTO departments (slug, name, category)
		VALUES ($1, 'Test Authz Other Dept', 'Test')
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`, otherSlug); err != nil {
		t.Fatalf("seed other department: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM departments WHERE slug = $1`, otherSlug) })

	leadID := seedUser(t, pool, "org-lead@test.local")
	if _, err := officials.Assign(ctx, store.AssignOfficialInput{UserID: leadID, DepartmentSlug: slug, RoleLevel: "lead"}); err != nil {
		t.Fatalf("assign lead: %v", err)
	}
	staffID := seedUser(t, pool, "org-staff@test.local")
	if _, err := officials.Assign(ctx, store.AssignOfficialInput{UserID: staffID, DepartmentSlug: slug, RoleLevel: "staff"}); err != nil {
		t.Fatalf("assign staff: %v", err)
	}
	hrmID := seedUser(t, pool, "org-hrm@test.local")
	if _, err := officials.Assign(ctx, store.AssignOfficialInput{UserID: hrmID, DepartmentSlug: "hr-management", RoleLevel: "staff"}); err != nil {
		t.Fatalf("assign hr-management: %v", err)
	}
	unrelatedID := seedUser(t, pool, "org-unrelated@test.local")
	if _, err := officials.Assign(ctx, store.AssignOfficialInput{UserID: unrelatedID, DepartmentSlug: otherSlug, RoleLevel: "lead"}); err != nil {
		t.Fatalf("assign unrelated lead: %v", err)
	}

	h := NewDepartmentOrgHandler(departments, officials)
	withClaims := func(claims *auth.Claims) *http.Request {
		req := httptest.NewRequest("POST", "/departments/"+slug+"/org-members", nil)
		return req.WithContext(auth.WithClaims(req.Context(), claims))
	}

	cases := []struct {
		name   string
		claims *auth.Claims
		want   bool
	}{
		{"admin", &auth.Claims{UserID: "admin-1", Roles: []string{"admin"}}, true},
		{"lead of this department", &auth.Claims{UserID: leadID, Roles: []string{"official"}}, true},
		{"staff (non-lead) of this department", &auth.Claims{UserID: staffID, Roles: []string{"official"}}, false},
		{"hr-management assignment", &auth.Claims{UserID: hrmID, Roles: []string{"official"}}, true},
		{"lead of an unrelated department", &auth.Claims{UserID: unrelatedID, Roles: []string{"official"}}, false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := h.authorizeStructure(withClaims(c.claims), slug); got != c.want {
				t.Errorf("authorizeStructure(%s, %s) = %v, want %v", c.name, slug, got, c.want)
			}
		})
	}

	// No claims in context at all (anonymous) must never pass.
	anonReq := httptest.NewRequest("POST", "/departments/"+slug+"/org-members", nil)
	if h.authorizeStructure(anonReq, slug) {
		t.Error("anonymous request must not authorize")
	}
}

// orgHandlerTestRouter mounts DepartmentOrgHandler exactly as main.go does.
func orgHandlerTestRouter(h *DepartmentOrgHandler) *chi.Mux {
	router := chi.NewRouter()
	router.Post("/departments/{slug}/org-members", h.Add)
	router.Put("/org-members/{id}", h.Update)
	router.Delete("/org-members/{id}", h.Delete)
	router.Put("/org-members/{id}/parent", h.Reparent)
	return router
}

// TestDepartmentOrgHandlerHTTP exercises the full HTTP surface end to end —
// add / edit / delete / reparent — through chi, proving the 403/404/400/200
// status contract and the reparent cycle guard at the handler layer. (The
// 401-anonymous case is the route-level auth middleware in main.go, proved
// live by the curl verification against the running server.)
func TestDepartmentOrgHandlerHTTP(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	officials := store.NewOfficialStore(pool)
	if err := officials.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure officials schema: %v", err)
	}
	departments := store.NewDepartmentStore(pool)
	if err := departments.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure departments schema: %v", err)
	}

	slug := "test-org-http-dept"
	if _, err := pool.Exec(ctx, `
		INSERT INTO departments (slug, name, category)
		VALUES ($1, 'Test Org HTTP Dept', 'Test')
		ON CONFLICT (slug) DO UPDATE SET name = EXCLUDED.name`, slug); err != nil {
		t.Fatalf("seed department: %v", err)
	}
	t.Cleanup(func() { _, _ = pool.Exec(context.Background(), `DELETE FROM departments WHERE slug = $1`, slug) })

	leadID := seedUser(t, pool, "org-http-lead@test.local")
	if _, err := officials.Assign(ctx, store.AssignOfficialInput{UserID: leadID, DepartmentSlug: slug, RoleLevel: "lead"}); err != nil {
		t.Fatalf("assign lead: %v", err)
	}
	staffID := seedUser(t, pool, "org-http-staff@test.local")
	if _, err := officials.Assign(ctx, store.AssignOfficialInput{UserID: staffID, DepartmentSlug: slug, RoleLevel: "staff"}); err != nil {
		t.Fatalf("assign staff: %v", err)
	}

	h := NewDepartmentOrgHandler(departments, officials)
	router := orgHandlerTestRouter(h)
	lead := &auth.Claims{UserID: leadID, Roles: []string{"official"}}
	staff := &auth.Claims{UserID: staffID, Roles: []string{"official"}}

	do := func(method, path, body string, claims *auth.Claims) *httptest.ResponseRecorder {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if claims != nil {
			req = req.WithContext(auth.WithClaims(req.Context(), claims))
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec
	}
	decodeMember := func(t *testing.T, body []byte) store.OrgMember {
		t.Helper()
		var m store.OrgMember
		if err := json.Unmarshal(body, &m); err != nil {
			t.Fatalf("decode org member: %v (%s)", err, body)
		}
		return m
	}

	// Anonymous (no claims at all) is rejected by the handler's own guard —
	// the route-level 401 is proved separately by the running-server curl check.
	if rec := do("POST", "/departments/"+slug+"/org-members", `{"designation":"X","level":"HOD"}`, nil); rec.Code != http.StatusForbidden {
		t.Fatalf("anonymous add = %d, want 403", rec.Code)
	}
	// A non-lead staff official of the department cannot add either.
	if rec := do("POST", "/departments/"+slug+"/org-members", `{"designation":"X","level":"HOD"}`, staff); rec.Code != http.StatusForbidden {
		t.Fatalf("staff add = %d, want 403", rec.Code)
	}
	// An unrecognised level is rejected with 400.
	if rec := do("POST", "/departments/"+slug+"/org-members", `{"designation":"X","level":"NotALevel"}`, lead); rec.Code != http.StatusBadRequest {
		t.Fatalf("bad level add = %d, want 400", rec.Code)
	}

	// The department-lead adds a root post, then a child under it.
	rec := do("POST", "/departments/"+slug+"/org-members", `{"designation":"Root Post","level":"Secretary"}`, lead)
	if rec.Code != http.StatusCreated {
		t.Fatalf("lead add root = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	root := decodeMember(t, rec.Body.Bytes())

	rec = do("POST", "/departments/"+slug+"/org-members", `{"designation":"Child Post","level":"HOD","parentId":`+strconv.Itoa(root.ID)+`}`, lead)
	if rec.Code != http.StatusCreated {
		t.Fatalf("lead add child = %d, want 201: %s", rec.Code, rec.Body.String())
	}
	child := decodeMember(t, rec.Body.Bytes())

	// Edit the child.
	rec = do("PUT", "/org-members/"+strconv.Itoa(child.ID), `{"designation":"Child Post (edited)","level":"HOD"}`, lead)
	if rec.Code != http.StatusOK {
		t.Fatalf("edit child = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	edited := decodeMember(t, rec.Body.Bytes())
	if edited.Designation != "Child Post (edited)" {
		t.Fatalf("edited designation = %q", edited.Designation)
	}

	// A non-lead staff official cannot edit or delete either.
	if rec := do("PUT", "/org-members/"+strconv.Itoa(child.ID), `{"designation":"Hijacked","level":"HOD"}`, staff); rec.Code != http.StatusForbidden {
		t.Fatalf("staff edit = %d, want 403", rec.Code)
	}
	if rec := do("DELETE", "/org-members/"+strconv.Itoa(child.ID), ``, staff); rec.Code != http.StatusForbidden {
		t.Fatalf("staff delete = %d, want 403", rec.Code)
	}

	// Reparent cycle guard at the HTTP layer: root cannot move under its own child.
	rec = do("PUT", "/org-members/"+strconv.Itoa(root.ID)+"/parent", `{"parentId":`+strconv.Itoa(child.ID)+`}`, lead)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("reparent into own child = %d, want 400: %s", rec.Code, rec.Body.String())
	}

	// Unknown post ids 404 for edit.
	if rec := do("PUT", "/org-members/99999999", `{"designation":"X","level":"HOD"}`, lead); rec.Code != http.StatusNotFound {
		t.Fatalf("edit unknown = %d, want 404", rec.Code)
	}

	// Finally, delete the child, then the root — both succeed for the lead.
	rec = do("DELETE", "/org-members/"+strconv.Itoa(child.ID), ``, lead)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete child = %d, want 200: %s", rec.Code, rec.Body.String())
	}
	rec = do("DELETE", "/org-members/"+strconv.Itoa(root.ID), ``, lead)
	if rec.Code != http.StatusOK {
		t.Fatalf("delete root = %d, want 200: %s", rec.Code, rec.Body.String())
	}
}
