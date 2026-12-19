package store

import (
	"context"
	"fmt"
	"testing"
	"time"
)

func TestSeedAdminPreservesExistingPassword(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	users := NewUserStore(pool)
	if err := users.EnsureRoles(ctx); err != nil {
		t.Fatalf("ensure roles: %v", err)
	}

	email := fmt.Sprintf("existing-admin-%d@test.local", time.Now().UnixNano())
	cleanup := func() { _, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = $1`, email) }
	cleanup()
	t.Cleanup(cleanup)

	const chosenHash = "chosen-password-hash"
	created, err := users.CreateUser(ctx, email, chosenHash, "Existing Admin", []string{"admin", "user"})
	if err != nil {
		t.Fatalf("create existing admin: %v", err)
	}
	if err := users.SeedAdmin(ctx, email, "bootstrap-password-hash", "Administrator"); err != nil {
		t.Fatalf("seed existing admin: %v", err)
	}

	var storedHash string
	if err := pool.QueryRow(ctx, `SELECT password_hash FROM users WHERE id = $1`, created.ID).Scan(&storedHash); err != nil {
		t.Fatalf("read existing admin password: %v", err)
	}
	if storedHash != chosenHash {
		t.Fatalf("existing password was overwritten: got %q", storedHash)
	}
}

func TestSeedAdminCreatesMissingBootstrapAccount(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	users := NewUserStore(pool)
	if err := users.EnsureRoles(ctx); err != nil {
		t.Fatalf("ensure roles: %v", err)
	}

	email := fmt.Sprintf("bootstrap-admin-%d@test.local", time.Now().UnixNano())
	cleanup := func() { _, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE email = $1`, email) }
	cleanup()
	t.Cleanup(cleanup)

	const bootstrapHash = "bootstrap-password-hash"
	if err := users.SeedAdmin(ctx, email, bootstrapHash, "Bootstrap Admin"); err != nil {
		t.Fatalf("seed missing admin: %v", err)
	}

	created, storedHash, err := users.GetByEmail(ctx, email)
	if err != nil {
		t.Fatalf("load bootstrap admin: %v", err)
	}
	if storedHash != bootstrapHash {
		t.Fatalf("bootstrap password hash = %q, want configured hash", storedHash)
	}
	if !hasRole(created.Roles, "admin") || !hasRole(created.Roles, "user") {
		t.Fatalf("bootstrap roles = %v, want admin and user", created.Roles)
	}
}
