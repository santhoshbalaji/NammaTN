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

// TestGrantRoleEndpointAuthz covers the generic role grant/revoke endpoints
// (POST/DELETE /users/{id}/roles/{role}). Two properties are asserted:
//
//  1. Non-admins cannot reach the endpoints at all (401 anonymous / 403 citizen).
//  2. Even an admin cannot assign a role outside the allowlist — crucially
//     'admin' itself — so this generic path can never be used for privilege
//     escalation.
//
// The store is nil on purpose: every case under test is rejected by the auth
// middleware or the allowlist check *before* any DB access, which is exactly
// the property being verified.
func TestGrantRoleEndpointAuthz(t *testing.T) {
	tokens := auth.NewTokenService("test-secret", time.Hour)
	h := NewUsersHandler(store.NewUserStore(nil))

	router := chi.NewRouter()
	router.Group(func(r chi.Router) {
		r.Use(auth.Authenticate(tokens))
		r.Use(auth.RequireRoles("admin"))
		r.Post("/users/{id}/roles/{role}", h.GrantRole)
		r.Delete("/users/{id}/roles/{role}", h.RevokeRole)
	})

	citizenToken, _, err := tokens.CreateAccessToken("user-1", "citizen@example.com", []string{"citizen"})
	if err != nil {
		t.Fatalf("citizen token: %v", err)
	}
	adminToken, _, err := tokens.CreateAccessToken("user-2", "admin@example.com", []string{"admin"})
	if err != nil {
		t.Fatalf("admin token: %v", err)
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

	// (1) Middleware gate — only admins may reach these endpoints.
	for _, method := range []string{"POST", "DELETE"} {
		path := "/users/some-user/roles/crime_insights"
		if code := do(method, path, ""); code != http.StatusUnauthorized {
			t.Errorf("%s anonymous = %d, want 401", method, code)
		}
		if code := do(method, path, citizenToken); code != http.StatusForbidden {
			t.Errorf("%s citizen = %d, want 403", method, code)
		}
	}

	// (2) Allowlist gate — an admin that passes the middleware still cannot
	// assign a non-allowlisted role. 'admin' must be refused (no escalation).
	for _, role := range []string{"admin", "official", "representative", "user", "bogus"} {
		path := "/users/some-user/roles/" + role
		if code := do("POST", path, adminToken); code != http.StatusBadRequest {
			t.Errorf("admin grant role=%q = %d, want 400 (allowlist refusal)", role, code)
		}
		if code := do("DELETE", path, adminToken); code != http.StatusBadRequest {
			t.Errorf("admin revoke role=%q = %d, want 400 (allowlist refusal)", role, code)
		}
	}
}
