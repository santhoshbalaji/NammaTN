package store

import (
	"context"
	"testing"
)

// TestConstituencyPortalSlugsAndResolve exercises BackfillSlugs (deterministic
// slugs + collision disambiguation) and PortalBySlug (identity + KPIs) against a
// real Postgres. Gated on TEST_DATABASE_URL.
//
// Self-contained: it inserts its own fixtures with out-of-range ac_numbers and
// obviously-fake names/districts, asserts only on those, and cleans them up — so
// it runs safely against a fresh DB OR a fully-seeded one without disturbing
// real rows.
func TestConstituencyPortalSlugsAndResolve(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewConstituencyStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	// districts + issues may or may not exist / carry geom depending on the target
	// DB; make the minimum we read available without disturbing existing schema.
	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS districts (id SERIAL PRIMARY KEY, name TEXT NOT NULL, lgd_code INTEGER);
		CREATE TABLE IF NOT EXISTS issues (id SERIAL PRIMARY KEY, ac_id INTEGER, is_public BOOLEAN NOT NULL DEFAULT TRUE, fix_status TEXT NOT NULL DEFAULT 'none', title TEXT);
		ALTER TABLE assembly_constituencies ADD COLUMN IF NOT EXISTS geom geometry(MultiPolygon, 4326);`); err != nil {
		t.Fatalf("support schema: %v", err)
	}

	// Fixtures: out-of-range ac_numbers (9001-9003) and fake names so nothing
	// collides with the 234 real seats.
	const (
		acUnique = 9001
		acDupA   = 9002
		acDupB   = 9003
		nmUnique = "Zzq Portal Fixture Seat"
		nmDup    = "Zzq Portal Fixture Dup"
	)
	// Registered before any insert so a partial failure still cleans up.
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM issues WHERE ac_id IN (SELECT id FROM assembly_constituencies WHERE ac_number IN ($1,$2,$3))`, acUnique, acDupA, acDupB)
		_, _ = pool.Exec(ctx, `DELETE FROM assembly_constituencies WHERE ac_number IN ($1,$2,$3)`, acUnique, acDupA, acDupB)
		_, _ = pool.Exec(ctx, `DELETE FROM districts WHERE name LIKE 'Zzq Portal Test District %'`)
	})
	var dA, dB int
	if err := pool.QueryRow(ctx, `INSERT INTO districts (name, lgd_code) VALUES ('Zzq Portal Test District A', 990001) RETURNING id`).Scan(&dA); err != nil {
		t.Fatalf("district A: %v", err)
	}
	if err := pool.QueryRow(ctx, `INSERT INTO districts (name, lgd_code) VALUES ('Zzq Portal Test District B', 990002) RETURNING id`).Scan(&dB); err != nil {
		t.Fatalf("district B: %v", err)
	}
	var acUniqueID int
	if err := pool.QueryRow(ctx, `
		INSERT INTO assembly_constituencies (ac_number, name, district_id, reservation, mla_name, mla_party)
		VALUES ($1, $2, $3, 'GEN', 'Fixture MLA', 'TVK') RETURNING id`, acUnique, nmUnique, dA).Scan(&acUniqueID); err != nil {
		t.Fatalf("unique AC: %v", err)
	}
	// Same name in two districts → must be disambiguated by district slug.
	if _, err := pool.Exec(ctx, `
		INSERT INTO assembly_constituencies (ac_number, name, district_id, reservation) VALUES
			($1, $3, $4, 'GEN'), ($2, $3, $5, 'GEN')`, acDupA, acDupB, nmDup, dA, dB); err != nil {
		t.Fatalf("dup ACs: %v", err)
	}
	// KPIs for the unique fixture: 3 public issues, 1 resolved, + a hidden one.
	if _, err := pool.Exec(ctx, `
		INSERT INTO issues (ac_id, is_public, fix_status, title) VALUES
			($1, TRUE, 'none', 'fixture'), ($1, TRUE, 'pending', 'fixture'), ($1, TRUE, 'verified', 'fixture'), ($1, FALSE, 'none', 'fixture')`, acUniqueID); err != nil {
		t.Fatalf("issues: %v", err)
	}

	// ── BackfillSlugs (operates on the whole table; idempotent) ──
	if _, err := s.BackfillSlugs(ctx); err != nil {
		t.Fatalf("backfill slugs: %v", err)
	}

	slugOf := func(acNumber int) string {
		t.Helper()
		var slug string
		if err := pool.QueryRow(ctx, `SELECT COALESCE(slug,'') FROM assembly_constituencies WHERE ac_number = $1`, acNumber).Scan(&slug); err != nil {
			t.Fatalf("read slug for %d: %v", acNumber, err)
		}
		return slug
	}

	if got := slugOf(acUnique); got != "zzq-portal-fixture-seat" {
		t.Errorf("unique slug = %q, want %q", got, "zzq-portal-fixture-seat")
	}
	// The two same-named fixtures must be disambiguated by district.
	gA, gB := slugOf(acDupA), slugOf(acDupB)
	if gA == gB {
		t.Errorf("collision not disambiguated: both = %q", gA)
	}
	if gA != "zzq-portal-fixture-dup-zzq-portal-test-district-a" || gB != "zzq-portal-fixture-dup-zzq-portal-test-district-b" {
		t.Errorf("disambiguated slugs = %q / %q, want …-district-a / …-district-b", gA, gB)
	}

	// Idempotent: a second run changes nothing (0 rows).
	if n, err := s.BackfillSlugs(ctx); err != nil {
		t.Fatalf("second backfill: %v", err)
	} else if n != 0 {
		t.Errorf("second BackfillSlugs changed %d rows, want 0 (idempotent)", n)
	}

	// ── PortalBySlug ──
	p, err := s.PortalBySlug(ctx, "zzq-portal-fixture-seat")
	if err != nil {
		t.Fatalf("PortalBySlug: %v", err)
	}
	if p == nil {
		t.Fatal("PortalBySlug(unique) = nil, want a portal")
	}
	if p.ID != acUniqueID || p.ACNumber != acUnique || p.Name != nmUnique {
		t.Errorf("identity = {id:%d ac:%d name:%q}, want {id:%d ac:%d name:%q}", p.ID, p.ACNumber, p.Name, acUniqueID, acUnique, nmUnique)
	}
	if p.District != "Zzq Portal Test District A" || p.MLA.Name != "Fixture MLA" || p.MLA.Party != "TVK" {
		t.Errorf("branding = {district:%q mla:%q party:%q}", p.District, p.MLA.Name, p.MLA.Party)
	}
	if p.Stats.Total != 3 || p.Stats.Resolved != 1 || p.Stats.Open != 2 {
		t.Errorf("stats = {total:%d open:%d resolved:%d}, want {3 2 1} (hidden issue excluded)", p.Stats.Total, p.Stats.Open, p.Stats.Resolved)
	}

	// Unknown slug → (nil, nil) so the handler 404s.
	if got, err := s.PortalBySlug(ctx, "zzq-no-such-portal-slug"); err != nil || got != nil {
		t.Errorf("PortalBySlug(unknown) = (%v, %v), want (nil, nil)", got, err)
	}
}
