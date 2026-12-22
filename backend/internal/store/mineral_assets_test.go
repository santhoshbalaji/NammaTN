package store

import (
	"context"
	"testing"
	"time"
)

// TestValidManualMineralAsset pins the enum + bounds validation every write
// path (CreateManualAsset, UpdateAsset, SetStatus) relies on: kind is
// required and closed, mineral/status are optional-but-closed, and
// coordinates must fall within Tamil Nadu.
func TestValidManualMineralAsset(t *testing.T) {
	base := ManualMineralAssetInput{Name: "Test quarry", Kind: "quarry", Latitude: 11.0, Longitude: 78.0}

	if msg := validManualMineralAsset(base); msg != "" {
		t.Fatalf("valid input rejected: %s", msg)
	}

	noName := base
	noName.Name = "  "
	if msg := validManualMineralAsset(noName); msg == "" {
		t.Error("blank name accepted")
	}

	badKind := base
	badKind.Kind = "mine"
	if msg := validManualMineralAsset(badKind); msg == "" {
		t.Error("invalid kind accepted")
	}
	for k := range validMineralKinds {
		c := base
		c.Kind = k
		if msg := validManualMineralAsset(c); msg != "" {
			t.Errorf("valid kind %q rejected: %s", k, msg)
		}
	}

	badMineral := base
	badMineral.Mineral = "gold"
	if msg := validManualMineralAsset(badMineral); msg == "" {
		t.Error("invalid mineral accepted")
	}
	for m := range validMinerals {
		c := base
		c.Mineral = m
		if msg := validManualMineralAsset(c); msg != "" {
			t.Errorf("valid mineral %q rejected: %s", m, msg)
		}
	}

	badStatus := base
	badStatus.Status = "cancelled"
	if msg := validManualMineralAsset(badStatus); msg == "" {
		t.Error("invalid status accepted")
	}
	for st := range validMineralStatuses {
		c := base
		c.Status = st
		if msg := validManualMineralAsset(c); msg != "" {
			t.Errorf("valid status %q rejected: %s", st, msg)
		}
	}

	outside := base
	outside.Latitude, outside.Longitude = 28.6, 77.2 // Delhi, not TN
	if msg := validManualMineralAsset(outside); msg == "" {
		t.Error("out-of-state coordinates accepted")
	}
}

// TestMineralAssetOwnerSlugIsRealDepartment confirms the canonical owner
// (natural-resources) is a real, seeded department — the interlink layer
// must never point at a department that doesn't exist.
func TestMineralAssetOwnerSlugIsRealDepartment(t *testing.T) {
	if !deptSlugSet()["natural-resources"] {
		t.Error(`mineralAssetOwnerSlug "natural-resources" is not a department in deptdata.All()`)
	}
}

// TestMineralAssetsLifecycleAndInterlink exercises the store end-to-end
// against a real database: sample rows hidden, manual create/update/status
// transitions, jurisdiction resolution, and that a mineral asset surfaces as
// an OWNED asset from GET /departments/natural-resources/assets (X1 interlink,
// docs/nrd-hrm-departmental-portals.md §3.1).
func TestMineralAssetsLifecycleAndInterlink(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewMineralAssetStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM mineral_assets WHERE source IN ('manual', $1) AND name LIKE 'mineral-asset test%'`, sampleMineralAssetSource)
	})

	// A sample row left by an older build is hidden everywhere, but kept.
	var sampleID int
	if err := pool.QueryRow(ctx, `
		INSERT INTO mineral_assets (name, kind, mineral, source, source_ref, geom, curated)
		VALUES ('mineral-asset test sample', 'quarry', 'gravel', $1, 'test:'||gen_random_uuid()::text,
		        ST_SetSRID(ST_MakePoint(78.1, 11.2), 4326), TRUE)
		RETURNING id`, sampleMineralAssetSource).Scan(&sampleID); err != nil {
		t.Fatalf("insert sample: %v", err)
	}
	if n, err := s.RetireSampleMineralAssets(ctx); err != nil || n < 1 {
		t.Fatalf("retire samples: n=%d err=%v", n, err)
	}
	if n, err := s.RetireSampleMineralAssets(ctx); err != nil || n != 0 {
		t.Fatalf("second retire: n=%d err=%v, want 0 (idempotent)", n, err)
	}
	if d, err := s.AssetByID(ctx, sampleID); err != nil || d != nil {
		t.Errorf("hidden sample still served by id: %+v %v", d, err)
	}
	samplePts, err := s.ListPoints(ctx, MineralAssetPointFilter{})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range samplePts {
		if p.ID == sampleID {
			t.Error("hidden sample still on the map")
		}
	}

	// Manual create + lifecycle.
	id, msg, err := s.CreateManualAsset(ctx, ManualMineralAssetInput{
		Name: "mineral-asset test quarry", Kind: "quarry", Mineral: "granite",
		Latitude: 11.5, Longitude: 78.5,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if msg != "" {
		t.Fatalf("create rejected: %s", msg)
	}
	// Hiding samples never touches a row an official entered.
	if n, err := s.RetireSampleMineralAssets(ctx); err != nil || n != 0 {
		t.Fatalf("retire after manual create: n=%d err=%v, want 0", n, err)
	}
	detail, err := s.AssetByID(ctx, id)
	if err != nil || detail == nil {
		t.Fatalf("asset detail: %v %v", detail, err)
	}
	if detail.Status != "active" {
		t.Errorf("default status = %q, want active", detail.Status)
	}
	if detail.OwnerDepartmentSlug != "natural-resources" {
		t.Errorf("owner = %q, want natural-resources", detail.OwnerDepartmentSlug)
	}

	newName := "mineral-asset test quarry renamed"
	ok, err := s.UpdateAsset(ctx, id, &newName, nil, nil, nil, nil, nil, nil, false, false)
	if err != nil || !ok {
		t.Fatalf("update: ok=%v err=%v", ok, err)
	}
	detail, err = s.AssetByID(ctx, id)
	if err != nil || detail == nil || detail.Name != newName {
		t.Fatalf("update did not apply: %+v %v", detail, err)
	}

	// Validity + expiry (G12): a past valid_to on an active lease must compute
	// leaseExpired=true; clearing that date (present-nil, the three-state path)
	// must remove it and flip the flag back to false.
	past := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	if ok, err := s.UpdateAsset(ctx, id, nil, nil, nil, nil, nil, nil, &past, false, true); err != nil || !ok {
		t.Fatalf("set valid_to: ok=%v err=%v", ok, err)
	}
	detail, err = s.AssetByID(ctx, id)
	if err != nil || detail == nil {
		t.Fatalf("detail after set valid_to: %v", err)
	}
	if detail.ValidTo == nil {
		t.Error("valid_to not persisted")
	}
	if !detail.LeaseExpired {
		t.Error("leaseExpired = false, want true for a past valid_to on an active lease")
	}
	if ok, err := s.UpdateAsset(ctx, id, nil, nil, nil, nil, nil, nil, nil, false, true); err != nil || !ok {
		t.Fatalf("clear valid_to: ok=%v err=%v", ok, err)
	}
	detail, err = s.AssetByID(ctx, id)
	if err != nil || detail == nil {
		t.Fatalf("detail after clear valid_to: %v", err)
	}
	if detail.ValidTo != nil {
		t.Errorf("valid_to = %v, want nil after clear", detail.ValidTo)
	}
	if detail.LeaseExpired {
		t.Error("leaseExpired = true after clearing valid_to, want false")
	}

	ok, err = s.SetStatus(ctx, id, "suspended", "enforcement: over-extraction", "")
	if err != nil || !ok {
		t.Fatalf("set status: ok=%v err=%v", ok, err)
	}
	detail, err = s.AssetByID(ctx, id)
	if err != nil || detail == nil || detail.Status != "suspended" {
		t.Fatalf("status did not apply: %+v %v", detail, err)
	}
	// The transition must be recorded in the enforcement trace (G6), newest first,
	// carrying the reason but never an officer identity.
	if len(detail.StatusHistory) != 1 {
		t.Fatalf("status history len = %d, want 1", len(detail.StatusHistory))
	}
	if h := detail.StatusHistory[0]; h.OldStatus != "active" || h.NewStatus != "suspended" || h.Reason != "enforcement: over-extraction" {
		t.Errorf("status history entry = %+v, want active→suspended with reason", h)
	}
	// A no-op transition (same status) must not manufacture a spurious trace row.
	if ok, err := s.SetStatus(ctx, id, "suspended", "", ""); err != nil || !ok {
		t.Fatalf("no-op status: ok=%v err=%v", ok, err)
	}
	detail, err = s.AssetByID(ctx, id)
	if err != nil || detail == nil || len(detail.StatusHistory) != 1 {
		t.Fatalf("no-op status must not add history: %+v %v", detail, err)
	}
	if _, err := s.SetStatus(ctx, id, "cancelled", "", ""); err == nil {
		t.Error("invalid status accepted by SetStatus")
	}

	// Points filter round-trips kind/status.
	pts, err := s.ListPoints(ctx, MineralAssetPointFilter{Status: "suspended"})
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, p := range pts {
		if p.ID == id {
			found = true
		}
	}
	if !found {
		t.Error("suspended test asset missing from status-filtered points")
	}

	// X1 interlink: the asset surfaces as an OWNED asset of natural-resources.
	links := NewEntityDepartmentLinkStore(pool)
	assets, err := links.DepartmentAssets(ctx, "natural-resources")
	if err != nil {
		t.Fatalf("department assets: %v", err)
	}
	ownedFound := false
	for _, a := range assets {
		if a.AssetType == "mineral_asset" && a.ID == int64(id) {
			ownedFound = true
			if a.Relation != "owner" {
				t.Errorf("relation = %q, want owner", a.Relation)
			}
		}
	}
	if !ownedFound {
		t.Error("mineral asset missing from GET /departments/natural-resources/assets")
	}
}
