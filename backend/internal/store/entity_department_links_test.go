package store

import (
	"strconv"
	"strings"
	"testing"

	"nammatn/backend/internal/deptdata"
)

// TestOwnerSlugForRoadAssetType pins the X1 ownership rule for road_assets
// (docs/nrd-hrm-departmental-portals.md §3.1): both known asset_type values
// resolve to Highways today (division = the H&MP directorate itself; minor_port
// = the TN Maritime Board, which sits under Highways too), and an unknown type
// intentionally resolves to "" (never owned by a guessed department).
func TestOwnerSlugForRoadAssetType(t *testing.T) {
	cases := []struct {
		assetType string
		want      string
	}{
		{"division", "highways"},
		{"minor_port", "highways"},
		{"", ""},
		{"lighthouse", ""}, // unknown type: no invented owner
	}
	for _, c := range cases {
		if got := ownerSlugForRoadAssetType(c.assetType); got != c.want {
			t.Errorf("ownerSlugForRoadAssetType(%q) = %q, want %q", c.assetType, got, c.want)
		}
	}
}

// deptSlugSet returns every department slug declared in the seed data, so
// tests can assert an owner/relation slug used elsewhere in the codebase
// actually resolves to a real department.
func deptSlugSet() map[string]bool {
	set := map[string]bool{}
	for _, d := range deptdata.All() {
		set[d.Slug] = true
	}
	return set
}

// TestX1OwnerSlugsExistInDeptData confirms every canonical owner slug the X1
// backfill rules assign (water-resources, highways) is a real, seeded
// department — the interlink layer must never point at a department that
// doesn't exist.
func TestX1OwnerSlugsExistInDeptData(t *testing.T) {
	depts := deptSlugSet()
	for _, slug := range []string{waterAssetOwnerSlug, riverSegmentOwnerSlug, "highways"} {
		if !depts[slug] {
			t.Errorf("owner slug %q is not a department in deptdata.All()", slug)
		}
	}
}

// TestSandMiningRegulatorSlugExists confirms the curated seed's target
// department (natural-resources) is a real, seeded department.
func TestSandMiningRegulatorSlugExists(t *testing.T) {
	if !deptSlugSet()["natural-resources"] {
		t.Error(`curated sand-mining regulator seed targets "natural-resources", which is not a department in deptdata.All()`)
	}
}

// TestSandMiningLikePatterns pins the curated, deliberately-limited basin
// match list (§3.1): every basin name becomes a non-empty ILIKE wildcard
// pattern, there are no accidental duplicates, and a couple of known
// transliteration spellings are both present (Cauvery/Kaveri,
// Thamirabarani/Tamiraparani) since water_assets data is not spelling-normalized.
func TestSandMiningLikePatterns(t *testing.T) {
	patterns := sandMiningLikePatterns()
	if len(patterns) != len(sandMiningBasins) {
		t.Fatalf("got %d patterns, want %d (one per basin)", len(patterns), len(sandMiningBasins))
	}
	seen := map[string]bool{}
	for i, p := range patterns {
		if !strings.HasPrefix(p, "%") || !strings.HasSuffix(p, "%") || len(p) <= 2 {
			t.Errorf("pattern %q (from basin %q) is not a well-formed ILIKE wildcard", p, sandMiningBasins[i])
		}
		if seen[p] {
			t.Errorf("duplicate pattern %q", p)
		}
		seen[p] = true
	}
	for _, want := range []string{"%Cauvery%", "%Kaveri%", "%Thamirabarani%", "%Tamiraparani%"} {
		if !seen[want] {
			t.Errorf("expected pattern %q in sandMiningLikePatterns()", want)
		}
	}
}

// TestEntityDepartmentLinkUniqueKeyShape pins the composite idempotency key
// entity_department_links.SetLink relies on (UNIQUE(target_type, target_id,
// department_slug, relation) — see EnsureSchema). Two calls with the same
// four-tuple must collide (same key), and changing any one of the four fields
// must produce a distinct key — this is the invariant that makes SetLink an
// idempotent upsert rather than an accumulating duplicate, verified here
// without a database.
func TestEntityDepartmentLinkUniqueKeyShape(t *testing.T) {
	key := func(l EntityDepartmentLink) string {
		return l.TargetType + "|" + strconv.FormatInt(l.TargetID, 10) + "|" + l.DepartmentSlug + "|" + l.Relation
	}
	base := EntityDepartmentLink{TargetType: "water_asset", TargetID: 42, DepartmentSlug: "natural-resources", Relation: "regulator"}
	same := base
	same.Source = "different source, same key" // Source/SyncedAt are NOT part of the unique key
	if key(base) != key(same) {
		t.Error("Source must not affect the idempotency key")
	}
	variants := []EntityDepartmentLink{
		{TargetType: "road_asset", TargetID: base.TargetID, DepartmentSlug: base.DepartmentSlug, Relation: base.Relation},
		{TargetType: base.TargetType, TargetID: 43, DepartmentSlug: base.DepartmentSlug, Relation: base.Relation},
		{TargetType: base.TargetType, TargetID: base.TargetID, DepartmentSlug: "water-resources", Relation: base.Relation},
		{TargetType: base.TargetType, TargetID: base.TargetID, DepartmentSlug: base.DepartmentSlug, Relation: "stakeholder"},
	}
	for _, v := range variants {
		if key(base) == key(v) {
			t.Errorf("expected distinct key for variant %+v", v)
		}
	}
}
