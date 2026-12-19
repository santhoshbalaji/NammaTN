package store

import (
	"context"
	"testing"
)

// TestPortalEnableAndSeed covers the Phase-2 store logic: portal enable/disable
// gating (admin list / public enabled-list / SetPortalEnabled) and the sign-in
// home-constituency seed (seed-if-null, never overwrite). Gated on TEST_DATABASE_URL.
func TestPortalEnableAndSeed(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewConstituencyStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS districts (id SERIAL PRIMARY KEY, name TEXT NOT NULL, lgd_code INTEGER);
		CREATE TABLE IF NOT EXISTS issues (id SERIAL PRIMARY KEY, ac_id INTEGER, is_public BOOLEAN NOT NULL DEFAULT TRUE, fix_status TEXT NOT NULL DEFAULT 'none', title TEXT);`); err != nil {
		t.Fatalf("support schema: %v", err)
	}

	const acNum = 9301
	const acNum2 = 9302
	const slug = "zzq-portal-admin-fixture"
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM issues WHERE ac_id IN (SELECT id FROM assembly_constituencies WHERE ac_number IN ($1,$2))`, acNum, acNum2)
		_, _ = pool.Exec(ctx, `DELETE FROM assembly_constituencies WHERE ac_number IN ($1,$2)`, acNum, acNum2)
		_, _ = pool.Exec(ctx, `DELETE FROM districts WHERE name='ZZQ Portal Admin District'`)
	})

	var did int
	if err := pool.QueryRow(ctx, `INSERT INTO districts (name, lgd_code) VALUES ('ZZQ Portal Admin District', 993001) RETURNING id`).Scan(&did); err != nil {
		t.Fatalf("district: %v", err)
	}
	var acID, acID2 int
	if err := pool.QueryRow(ctx, `
		INSERT INTO assembly_constituencies (ac_number, name, district_id, reservation, slug, portal_enabled)
		VALUES ($1, 'ZZQ Portal Admin Seat', $2, 'GEN', $3, FALSE) RETURNING id`, acNum, did, slug).Scan(&acID); err != nil {
		t.Fatalf("ac: %v", err)
	}
	if err := pool.QueryRow(ctx, `
		INSERT INTO assembly_constituencies (ac_number, name, district_id, reservation)
		VALUES ($1, 'ZZQ Portal Admin Seat 2', $2, 'GEN') RETURNING id`, acNum2, did).Scan(&acID2); err != nil {
		t.Fatalf("ac2: %v", err)
	}

	// ── enable/disable gating ──
	inEnabled := func() bool {
		list, err := s.ListEnabledPortals(ctx)
		if err != nil {
			t.Fatalf("ListEnabledPortals: %v", err)
		}
		for _, p := range list {
			if p.ACNumber == acNum {
				return true
			}
		}
		return false
	}
	if inEnabled() {
		t.Error("seat should NOT be in the enabled list while portal_enabled=FALSE")
	}
	if err := s.SetPortalEnabled(ctx, acNum, true); err != nil {
		t.Fatalf("SetPortalEnabled(true): %v", err)
	}
	if !inEnabled() {
		t.Error("seat should be in the enabled list after enabling")
	}
	// admin list always includes it, with the current state.
	adminList, err := s.ListPortalsAdmin(ctx)
	if err != nil {
		t.Fatalf("ListPortalsAdmin: %v", err)
	}
	var found bool
	for _, p := range adminList {
		if p.ACNumber == acNum {
			found = true
			if !p.Enabled {
				t.Error("admin list should show enabled=true after enabling")
			}
		}
	}
	if !found {
		t.Error("admin list must include every seat")
	}
	// PortalBySlug returns identity + enabled (never 404 for a disabled real seat).
	if err := s.SetPortalEnabled(ctx, acNum, false); err != nil {
		t.Fatalf("SetPortalEnabled(false): %v", err)
	}
	p, err := s.PortalBySlug(ctx, slug)
	if err != nil || p == nil {
		t.Fatalf("PortalBySlug disabled: (%v,%v) — must still resolve for coming-soon", p, err)
	}
	if p.Enabled {
		t.Error("disabled seat must resolve with enabled=false")
	}

	// ── sign-in home-constituency seed ──
	us := NewUserStore(pool)
	mkUser := func(email string, ac *int) string {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name, assembly_constituency_id) VALUES ($1,'ZZQ',$2) RETURNING id`, email, ac).Scan(&id); err != nil {
			t.Fatalf("mk user: %v", err)
		}
		return id
	}
	homeAC := func(userID string) *int {
		var ac *int
		if err := pool.QueryRow(ctx, `SELECT assembly_constituency_id FROM users WHERE id=$1`, userID).Scan(&ac); err != nil {
			t.Fatalf("read home seat: %v", err)
		}
		return ac
	}

	// user with NO home seat → seeded.
	u1 := mkUser("zzq-portal-none@example.test", nil)
	if err := us.SeedHomeConstituency(ctx, u1, acID); err != nil {
		t.Fatalf("seed u1: %v", err)
	}
	if got := homeAC(u1); got == nil || *got != acID {
		t.Errorf("u1 home seat = %v, want %d (seeded)", got, acID)
	}
	// user who already has a DIFFERENT seat (acID2) → seeding acID must NOT overwrite.
	u2 := mkUser("zzq-portal-set@example.test", &acID2)
	if err := us.SeedHomeConstituency(ctx, u2, acID); err != nil {
		t.Fatalf("seed u2: %v", err)
	}
	if got := homeAC(u2); got == nil || *got != acID2 {
		t.Errorf("u2 home seat = %v, want %d (must NOT be overwritten)", got, acID2)
	}
	_, _ = pool.Exec(ctx, `DELETE FROM users WHERE id IN ($1,$2)`, u1, u2)
}
