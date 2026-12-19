package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// seedDeptIssue creates an issue directly routed to a specific department
// (optionally with a police station, for the police-scope case) and registers
// cleanup. Unlike seedIssue (which always routes through category "other"),
// this lets each reassign scenario start the issue in the exact department the
// test needs.
func seedDeptIssue(t *testing.T, pool *pgxpool.Pool, s *store.IssueStore, reporterID, deptSlug string, policeStationID int) int {
	t.Helper()
	ctx := context.Background()
	var districtID int
	if err := pool.QueryRow(ctx, `SELECT id FROM districts ORDER BY id LIMIT 1`).Scan(&districtID); err != nil {
		t.Fatalf("need a seeded district: %v", err)
	}
	id, err := s.Create(ctx, store.CreateIssueInput{
		Title:           "reassign test issue",
		CategorySlug:    "other",
		DistrictID:      districtID,
		ReporterID:      reporterID,
		ReporterName:    "Reassign Test",
		IsPublic:        true,
		DepartmentSlug:  deptSlug,
		PoliceStationID: policeStationID,
	})
	if err != nil {
		t.Fatalf("create issue (dept %s): %v", deptSlug, err)
	}
	t.Cleanup(func() { _ = s.Delete(context.Background(), id) })
	return id
}

// TestReassignAuthorization pins who may reroute an issue to a different
// department: the reporter and an admin (pre-existing behavior), plus — via
// ReassignAuthCheckers — an in-scope department official, police officer, or
// health-tier actor. An out-of-scope official and an unrelated stranger must
// still be denied. Reassignment target is unrestricted (any of the 43
// departments) once a caller is authorized at all.
func TestReassignAuthorization(t *testing.T) {
	pool := testPool(t)
	issues := store.NewIssueStore(pool)
	officials := store.NewOfficialStore(pool)
	if err := officials.EnsureSchema(context.Background()); err != nil {
		t.Fatalf("ensure officials schema: %v", err)
	}
	policeAssignments := store.NewPoliceAssignmentStore(pool)
	if err := policeAssignments.EnsureSchema(context.Background()); err != nil {
		t.Fatalf("ensure police_assignments schema: %v", err)
	}
	hospitals := store.NewHospitalStore(pool)
	if err := hospitals.EnsureSchema(context.Background()); err != nil {
		t.Fatalf("ensure hospitals schema: %v", err)
	}
	hospitalHandler := NewHospitalHandler(hospitals, nil, issues)

	ih := NewIssueHandler(issues, nil, nil)
	ih.SetReassignScopes(officials, policeAssignments, hospitalHandler)

	router := chi.NewRouter()
	router.Post("/issues/{id}/reassign", ih.Reassign)

	reporterID := seedUser(t, pool, "reassign-reporter@test.local")
	strangerID := seedUser(t, pool, "reassign-stranger@test.local")
	adminID := seedUser(t, pool, "reassign-admin@test.local")
	inScopeOfficialID := seedUser(t, pool, "reassign-official-inscope@test.local")
	outOfScopeOfficialID := seedUser(t, pool, "reassign-official-outscope@test.local")
	policeID := seedUser(t, pool, "reassign-police@test.local")
	healthID := seedUser(t, pool, "reassign-health@test.local")

	// In-scope official is assigned to "agriculture" (statewide, no district
	// narrowing); out-of-scope official is assigned to a different department
	// ("energy") than the issue they'll try to reassign.
	if _, err := officials.Assign(context.Background(), store.AssignOfficialInput{
		UserID: inScopeOfficialID, DepartmentSlug: "agriculture",
	}); err != nil {
		t.Fatalf("assign in-scope official: %v", err)
	}
	if _, err := officials.Assign(context.Background(), store.AssignOfficialInput{
		UserID: outOfScopeOfficialID, DepartmentSlug: "energy",
	}); err != nil {
		t.Fatalf("assign out-of-scope official: %v", err)
	}
	// Statewide police assignment — covers any issue with a police_station_id set.
	if _, err := policeAssignments.Assign(context.Background(), store.AssignPoliceInput{
		UserID: policeID, Scope: "state",
	}); err != nil {
		t.Fatalf("assign police: %v", err)
	}

	var policeStationID int
	if err := pool.QueryRow(context.Background(), `SELECT id FROM police_stations ORDER BY id LIMIT 1`).Scan(&policeStationID); err != nil {
		t.Fatalf("need a seeded police station: %v", err)
	}

	do := func(id int, deptSlug string, claims *auth.Claims) int {
		t.Helper()
		body := `{"departmentSlug":"` + deptSlug + `"}`
		req := httptest.NewRequest("POST", "/issues/"+strconv.Itoa(id)+"/reassign", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		if claims != nil {
			req = req.WithContext(auth.WithClaims(req.Context(), claims))
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	reporter := &auth.Claims{UserID: reporterID, Roles: []string{"citizen"}}
	stranger := &auth.Claims{UserID: strangerID, Roles: []string{"citizen"}}
	admin := &auth.Claims{UserID: adminID, Roles: []string{"admin"}}
	inScopeOfficial := &auth.Claims{UserID: inScopeOfficialID, Roles: []string{"official"}}
	outOfScopeOfficial := &auth.Claims{UserID: outOfScopeOfficialID, Roles: []string{"official"}}
	police := &auth.Claims{UserID: policeID, Roles: []string{"police"}}
	health := &auth.Claims{UserID: healthID, Roles: []string{"health_dept"}} // ministry tier: statewide

	cases := []struct {
		name     string
		deptSlug string // issue starts routed here
		target   string // reassign target department
		claims   *auth.Claims
		want     int
	}{
		{"reporter can reassign", "agriculture", "energy", reporter, http.StatusOK},
		{"admin can reassign", "agriculture", "energy", admin, http.StatusOK},
		{"stranger denied", "agriculture", "energy", stranger, http.StatusForbidden},
		{"in-scope official can reassign to a different dept", "agriculture", "energy", inScopeOfficial, http.StatusOK},
		{"out-of-scope official denied", "agriculture", "energy", outOfScopeOfficial, http.StatusForbidden},
		{"in-scope police can reassign", "home", "energy", police, http.StatusOK},
		{"in-scope health (ministry tier) can reassign", "health", "energy", health, http.StatusOK},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stationID := 0
			if c.claims == police {
				stationID = policeStationID
			}
			issueID := seedDeptIssue(t, pool, issues, reporterID, c.deptSlug, stationID)
			if got := do(issueID, c.target, c.claims); got != c.want {
				t.Errorf("reassign %q -> %q as %v = %d, want %d", c.deptSlug, c.target, c.claims, got, c.want)
			}
		})
	}
}
