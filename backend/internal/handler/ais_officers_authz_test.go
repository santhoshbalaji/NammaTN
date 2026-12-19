package handler

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// TestAISOfficerWritesRequireHRManagementOrAdmin verifies the AIS-officer
// roster and officer↔post mapping writes — moved in H2 (docs/nrd-hrm-
// departmental-portals.md §6.2, G10) from an admin-only route group into the
// shared /portal group — still reject everyone who isn't admin or an
// hr-management official. The route-level RequireRoles gate is coarse (any of
// official/police/health_dept/health_district/hospital_manager/admin passes
// it); AISOfficerHandler.canManage is the fine-grained gate under test here.
// The officers store is nil and AttachOfficials is never called, so requests
// that pass the gate must be rejected by input validation (400) before any DB
// access — exactly the property under test alongside the 401/403 cases.
func TestAISOfficerWritesRequireHRManagementOrAdmin(t *testing.T) {
	tokens := auth.NewTokenService("test-secret", time.Hour)
	h := NewAISOfficerHandler(store.NewAISOfficerStore(nil))
	// AttachOfficials deliberately NOT called: canManage must treat a nil
	// officials store as "no hr-management assignment", never crash, and let
	// only admins through — the same fallback MineralAssetHandler/HRMHandler use.

	router := chi.NewRouter()
	router.Group(func(r chi.Router) {
		r.Use(auth.Authenticate(tokens))
		r.Use(auth.RequireRoles("official", "police", "health_dept", "health_district", "hospital_manager", "admin"))
		r.Post("/ais-officers", h.Create)
		r.Put("/ais-officers/{id}", h.Update)
		r.Delete("/ais-officers/{id}", h.Delete)
		r.Put("/officer-assignments", h.SetAssignment)
		r.Delete("/officer-assignments", h.ClearAssignment)
	})

	citizenToken, _, err := tokens.CreateAccessToken("user-1", "citizen@example.com", []string{"citizen"})
	if err != nil {
		t.Fatalf("citizen token: %v", err)
	}
	// An 'official' with no hr-management assignment: passes the coarse route
	// gate, must still be rejected by the handler's canManage guard.
	officialToken, _, err := tokens.CreateAccessToken("user-3", "official@example.com", []string{"official"})
	if err != nil {
		t.Fatalf("official token: %v", err)
	}
	adminToken, _, err := tokens.CreateAccessToken("user-2", "admin@example.com", []string{"admin"})
	if err != nil {
		t.Fatalf("admin token: %v", err)
	}

	// Each request carries deliberately invalid input (empty JSON body, bad id,
	// missing query params) so an admin that passes the gate gets a 400 from
	// validation instead of reaching the nil store.
	routes := []struct{ method, path string }{
		{"POST", "/ais-officers"},
		{"PUT", "/ais-officers/123"},
		{"DELETE", "/ais-officers/not-a-number"},
		{"PUT", "/officer-assignments"},
		{"DELETE", "/officer-assignments"},
	}

	do := func(method, path, token string) int {
		t.Helper()
		req := httptest.NewRequest(method, path, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		if token != "" {
			req.Header.Set("Authorization", "Bearer "+token)
		}
		rec := httptest.NewRecorder()
		router.ServeHTTP(rec, req)
		return rec.Code
	}

	for _, rt := range routes {
		t.Run(rt.method+" "+rt.path, func(t *testing.T) {
			if code := do(rt.method, rt.path, ""); code != http.StatusUnauthorized {
				t.Errorf("anonymous = %d, want 401", code)
			}
			if code := do(rt.method, rt.path, citizenToken); code != http.StatusForbidden {
				t.Errorf("citizen = %d, want 403 (route-level RequireRoles)", code)
			}
			if code := do(rt.method, rt.path, officialToken); code != http.StatusForbidden {
				t.Errorf("official without hr-management assignment = %d, want 403 (handler-level canManage)", code)
			}
			if code := do(rt.method, rt.path, adminToken); code != http.StatusBadRequest {
				t.Errorf("admin with invalid input = %d, want 400 (past the gate, into validation)", code)
			}
		})
	}
}
