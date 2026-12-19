package store

import (
	"context"
	"testing"
)

// TestUpsertAppleUser exercises the Apple upsert against a real database.
// Gated on TEST_DATABASE_URL (skips otherwise), like the other store tests.
func TestUpsertAppleUser(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewUserStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	if err := s.EnsureRoles(ctx); err != nil {
		t.Fatalf("ensure roles: %v", err)
	}

	const sub = "apple-test-sub-001"
	const email = "apple-test@privaterelay.appleid.com"
	clean := func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE apple_id = $1 OR email = $2`, sub, email) }
	clean()
	t.Cleanup(clean)

	// First authorization: Apple provides the full name.
	u1, err := s.UpsertAppleUser(ctx, sub, email, "Ada Lovelace")
	if err != nil {
		t.Fatalf("first upsert: %v", err)
	}
	if u1.DisplayName != "Ada Lovelace" {
		t.Fatalf("display name = %q, want Ada Lovelace", u1.DisplayName)
	}
	if u1.AuthProvider != "apple" {
		t.Fatalf("auth provider = %q, want apple", u1.AuthProvider)
	}
	if got := hasRole(u1.Roles, "user"); !got {
		t.Fatalf("expected 'user' role, got %v", u1.Roles)
	}

	// Repeat sign-in: Apple omits the name. It must NOT be wiped, and it must
	// resolve to the same account (keyed on the Apple sub).
	u2, err := s.UpsertAppleUser(ctx, sub, "", "")
	if err != nil {
		t.Fatalf("second upsert: %v", err)
	}
	if u2.ID != u1.ID {
		t.Fatalf("expected same user id, got %q vs %q", u2.ID, u1.ID)
	}
	if u2.DisplayName != "Ada Lovelace" {
		t.Fatalf("display name wiped on repeat sign-in: %q", u2.DisplayName)
	}
}

// TestUpsertAppleUserLinksByEmail verifies that signing in with Apple on an email
// that already has a Google account links to (not duplicates) that account.
func TestUpsertAppleUserLinksByEmail(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewUserStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	if err := s.EnsureRoles(ctx); err != nil {
		t.Fatalf("ensure roles: %v", err)
	}

	const email = "apple-link-test@example.com"
	const googleSub = "google-link-sub-001"
	const appleSub = "apple-link-sub-001"
	clean := func() {
		_, _ = pool.Exec(ctx, `DELETE FROM users WHERE email = $1 OR google_id = $2 OR apple_id = $3`, email, googleSub, appleSub)
	}
	clean()
	t.Cleanup(clean)

	gUser, err := s.UpsertGoogleUser(ctx, googleSub, email, "Grace Hopper", "")
	if err != nil {
		t.Fatalf("google upsert: %v", err)
	}

	aUser, err := s.UpsertAppleUser(ctx, appleSub, email, "")
	if err != nil {
		t.Fatalf("apple upsert: %v", err)
	}
	if aUser.ID != gUser.ID {
		t.Fatalf("apple sign-in created a new account (%q) instead of linking to %q", aUser.ID, gUser.ID)
	}
}

func hasRole(roles []string, want string) bool {
	for _, r := range roles {
		if r == want {
			return true
		}
	}
	return false
}
