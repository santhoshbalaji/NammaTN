package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

// TestNearPulseHandler exercises the full feed-hero endpoint against a real DB:
// it resolves the signed-in user's saved district, counts public issues, and
// returns the client-shaped JSON. Also pins the 401 for anonymous callers.
// Gated on TEST_DATABASE_URL.
func TestNearPulseHandler(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	issues := store.NewIssueStore(pool)
	users := store.NewUserStore(pool)
	if err := users.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	if err := users.EnsureRoles(ctx); err != nil {
		t.Fatalf("ensure roles: %v", err)
	}
	h := NewIssueHandler(issues, users, nil)

	var districtID int
	var districtName string
	if err := pool.QueryRow(ctx, `SELECT id, name FROM districts ORDER BY id LIMIT 1`).Scan(&districtID, &districtName); err != nil {
		t.Fatalf("need a seeded district: %v", err)
	}

	const appleSub = "nearpulse-handler-sub"
	const email = "nearpulse-handler@example.com"
	clean := func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE apple_id = $1 OR email = $2`, appleSub, email) }
	clean()
	t.Cleanup(clean)
	u, err := users.UpsertAppleUser(ctx, appleSub, email, "Pulse User")
	if err != nil {
		t.Fatalf("create user: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE users SET district_id = $1 WHERE id = $2`, districtID, u.ID); err != nil {
		t.Fatalf("pin district: %v", err)
	}

	wantTotal, wantNear, err := issues.NearCounts(ctx, districtID)
	if err != nil {
		t.Fatalf("nearcounts: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/issues/near-pulse", nil)
	req = req.WithContext(auth.WithClaims(req.Context(), &auth.Claims{UserID: u.ID, Roles: []string{"user"}}))
	w := httptest.NewRecorder()
	h.NearPulse(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", w.Code, w.Body.String())
	}
	var resp nearPulseResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v (body: %s)", err, w.Body.String())
	}
	if resp.Total != wantTotal {
		t.Errorf("total = %d, want %d", resp.Total, wantTotal)
	}
	if resp.NearCount != wantNear {
		t.Errorf("nearCount = %d, want %d", resp.NearCount, wantNear)
	}
	if resp.LocationLabel != districtName {
		t.Errorf("locationLabel = %q, want %q", resp.LocationLabel, districtName)
	}

	// Anonymous caller → 401.
	w2 := httptest.NewRecorder()
	h.NearPulse(w2, httptest.NewRequest(http.MethodGet, "/issues/near-pulse", nil))
	if w2.Code != http.StatusUnauthorized {
		t.Errorf("anonymous status = %d, want 401", w2.Code)
	}
}
