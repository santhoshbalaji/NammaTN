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

// TestDelegatedDepartmentProvisioning pins the delegated (state-lead) district
// staff provisioning: a state-level department lead may add DISTRICT-scoped
// staff (by email) for their OWN department, but not statewide, not for a
// department they don't lead, and not for an unknown user; and a plain (non-lead)
// official may not provision at all. The provisioned officer then appears in the
// lead's roster.
func TestDelegatedDepartmentProvisioning(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	officials := store.NewOfficialStore(pool)
	if err := officials.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure officials schema: %v", err)
	}
	users := store.NewUserStore(pool)

	h := NewDepartmentPortalHandler(officials, users)
	router := chi.NewRouter()
	router.Post("/department/officers", h.ProvisionDistrictOfficer)
	router.Get("/department/officers", h.ListDepartmentOfficers)
	router.Delete("/department/officers/{id}", h.RevokeDistrictOfficer)

	// State-lead for "agriculture" (state scope = no district, role_level=lead).
	leadID := seedUser(t, pool, "dept-lead@test.local")
	if _, err := officials.Assign(ctx, store.AssignOfficialInput{
		UserID: leadID, DepartmentSlug: "agriculture", RoleLevel: "lead",
	}); err != nil {
		t.Fatalf("assign state-lead: %v", err)
	}
	// Plain (non-lead) official for the same department — must NOT provision.
	staffID := seedUser(t, pool, "dept-staff@test.local")
	if _, err := officials.Assign(ctx, store.AssignOfficialInput{
		UserID: staffID, DepartmentSlug: "agriculture", RoleLevel: "staff",
	}); err != nil {
		t.Fatalf("assign staff: %v", err)
	}
	// Target user to be provisioned — must pre-exist for the email lookup.
	seedUser(t, pool, "dept-target@test.local")

	var districtID int
	if err := pool.QueryRow(ctx, `SELECT id FROM districts ORDER BY id LIMIT 1`).Scan(&districtID); err != nil {
		t.Fatalf("need a seeded district: %v", err)
	}
	dStr := strconv.Itoa(districtID)

	lead := &auth.Claims{UserID: leadID, Roles: []string{"official"}}
	staff := &auth.Claims{UserID: staffID, Roles: []string{"official"}}

	post := func(claims *auth.Claims, body string) int {
		req := httptest.NewRequest("POST", "/department/officers", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if claims != nil {
			req = req.WithContext(auth.WithClaims(req.Context(), claims))
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	cases := []struct {
		name   string
		claims *auth.Claims
		body   string
		want   int
	}{
		{"state-lead provisions own dept district staff", lead,
			`{"email":"dept-target@test.local","departmentSlug":"agriculture","districtId":` + dStr + `}`, http.StatusCreated},
		{"statewide attempt rejected (district required)", lead,
			`{"email":"dept-target@test.local","departmentSlug":"agriculture","districtId":0}`, http.StatusBadRequest},
		{"cannot provision a department not led", lead,
			`{"email":"dept-target@test.local","departmentSlug":"energy","districtId":` + dStr + `}`, http.StatusForbidden},
		{"unknown email rejected", lead,
			`{"email":"nobody@test.local","departmentSlug":"agriculture","districtId":` + dStr + `}`, http.StatusNotFound},
		{"non-lead official cannot provision", staff,
			`{"email":"dept-target@test.local","departmentSlug":"agriculture","districtId":` + dStr + `}`, http.StatusForbidden},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := post(c.claims, c.body); got != c.want {
				t.Errorf("%s = %d, want %d", c.name, got, c.want)
			}
		})
	}

	// The provisioned district officer appears in the lead's roster.
	req := httptest.NewRequest("GET", "/department/officers", nil)
	req = req.WithContext(auth.WithClaims(req.Context(), lead))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("list as lead = %d, want 200", rec.Code)
	}
	var listResp struct {
		Assignments []store.OfficialAssignment `json:"assignments"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &listResp); err != nil {
		t.Fatalf("decode list: %v", err)
	}
	found := false
	for _, a := range listResp.Assignments {
		if a.DepartmentSlug == "agriculture" && a.DistrictID == districtID && a.RoleLevel == "staff" {
			found = true
		}
	}
	if !found {
		t.Errorf("provisioned district staff not found in lead roster (%d assignments)", len(listResp.Assignments))
	}
}
