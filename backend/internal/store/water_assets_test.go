package store

import (
	"context"
	"fmt"
	"testing"
)

// polyAround builds a small GeoJSON square (~0.01° across) centered on a point,
// so upserts exercise the centroid + area derivation like real TNGIS polygons.
func polyAround(lat, lng float64) string {
	d := 0.005
	return fmt.Sprintf(`{"type":"Polygon","coordinates":[[[%f,%f],[%f,%f],[%f,%f],[%f,%f],[%f,%f]]]}`,
		lng-d, lat-d, lng+d, lat-d, lng+d, lat+d, lng-d, lat+d, lng-d, lat-d)
}

func TestWaterAssetsUpsertAndLifecycle(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewWaterAssetStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM water_assets WHERE source = 'test'`)
	})

	inputs := []WaterAssetInput{
		{SourceRef: "t:1", Name: "Test Ery One", AssetType: "tank", GeomJSON: polyAround(12.95, 80.20), Source: "test"},
		{SourceRef: "t:2", Name: "Test Reservoir", AssetType: "reservoir", BasinName: "Test Basin", GeomJSON: polyAround(10.10, 77.50), Source: "test"},
		{SourceRef: "", Name: "no ref — skipped", AssetType: "tank", GeomJSON: polyAround(11, 78), Source: "test"},
		{SourceRef: "t:3", Name: "", AssetType: "tank", GeomJSON: polyAround(11, 78), Source: "test"}, // no name — skipped
	}
	n, err := s.UpsertAssets(ctx, inputs)
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}
	if n != 2 {
		t.Fatalf("upserted %d, want 2 (blank name/ref skipped)", n)
	}

	// Idempotent: same refs again — no duplicates, names refresh.
	inputs[0].Name = "Test Ery One Renamed"
	if _, err := s.UpsertAssets(ctx, inputs[:2]); err != nil {
		t.Fatalf("re-upsert: %v", err)
	}
	var count int
	var name string
	if err := pool.QueryRow(ctx,
		`SELECT count(*) FROM water_assets WHERE source = 'test'`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("count after re-upsert = %d, want 2", count)
	}
	if err := pool.QueryRow(ctx,
		`SELECT name FROM water_assets WHERE source = 'test' AND source_ref = 't:1'`).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != "Test Ery One Renamed" {
		t.Fatalf("name not refreshed: %q", name)
	}

	// Centroid + area derived.
	var areaHa float64
	var hasGeom bool
	if err := pool.QueryRow(ctx, `
		SELECT COALESCE(area_ha, 0), geom IS NOT NULL FROM water_assets
		WHERE source = 'test' AND source_ref = 't:2'`).Scan(&areaHa, &hasGeom); err != nil {
		t.Fatal(err)
	}
	if !hasGeom || areaHa <= 0 {
		t.Fatalf("geom/area not derived: geom=%v area=%f", hasGeom, areaHa)
	}

	// A later sync that no longer carries t:2 deactivates it; a fresh upsert
	// revives it. The cutoff is DB time (see DBNow) — app-clock cutoffs break
	// under container clock skew.
	start, err := s.DBNow(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertAssets(ctx, inputs[:1]); err != nil {
		t.Fatal(err)
	}
	deact, err := s.MarkMissingInactive(ctx, "test", start)
	if err != nil {
		t.Fatalf("deactivate: %v", err)
	}
	if deact != 1 {
		t.Fatalf("deactivated %d, want 1 (only t:2)", deact)
	}
	if _, err := s.UpsertAssets(ctx, inputs[1:2]); err != nil {
		t.Fatal(err)
	}
	var active bool
	if err := pool.QueryRow(ctx,
		`SELECT active FROM water_assets WHERE source = 'test' AND source_ref = 't:2'`).Scan(&active); err != nil {
		t.Fatal(err)
	}
	if !active {
		t.Fatal("re-upsert did not reactivate the asset")
	}
}

func TestNearestWaterAssetTagging(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	ws := NewWaterAssetStore(pool)
	if err := ws.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM issues WHERE title LIKE 'water-tag test%'`)
		_, _ = pool.Exec(ctx, `DELETE FROM water_assets WHERE source = 'test'`)
	})
	// A tank at a fixed spot far from plausible seeded assets (off-coast point
	// keeps real synced tanks out of the 2 km radius).
	lat, lng := 9.100, 79.900
	if _, err := ws.UpsertAssets(ctx, []WaterAssetInput{
		{SourceRef: "near:1", Name: "Tagging Test Tank", AssetType: "tank", GeomJSON: polyAround(lat, lng), Source: "test"},
	}); err != nil {
		t.Fatal(err)
	}
	var assetID int
	if err := pool.QueryRow(ctx,
		`SELECT id FROM water_assets WHERE source = 'test' AND source_ref = 'near:1'`).Scan(&assetID); err != nil {
		t.Fatal(err)
	}

	is := NewIssueStore(pool)
	var acID int
	if err := pool.QueryRow(ctx, `SELECT id FROM assembly_constituencies ORDER BY id LIMIT 1`).Scan(&acID); err != nil {
		t.Skipf("no seeded ACs: %v", err)
	}

	// In range (~300 m) → tagged.
	id, err := is.Create(ctx, CreateIssueInput{
		Title: "water-tag test in range", CategorySlug: "water-bodies", AcID: acID,
		Latitude: lat + 0.003, Longitude: lng, IsPublic: true,
		Attributes: map[string]any{"waterbodyType": "Tank / ery", "issueType": "Encroachment"},
	})
	if err != nil {
		t.Fatalf("create in-range: %v", err)
	}
	var tagged *int
	if err := pool.QueryRow(ctx, `SELECT water_asset_id FROM issues WHERE id = $1`, id).Scan(&tagged); err != nil {
		t.Fatal(err)
	}
	if tagged == nil || *tagged != assetID {
		t.Fatalf("in-range issue tagged %v, want %d", tagged, assetID)
	}

	// Out of range (~11 km) → untagged.
	id2, err := is.Create(ctx, CreateIssueInput{
		Title: "water-tag test out of range", CategorySlug: "water-bodies", AcID: acID,
		Latitude: lat + 0.1, Longitude: lng, IsPublic: true,
		Attributes: map[string]any{"waterbodyType": "Tank / ery", "issueType": "Encroachment"},
	})
	if err != nil {
		t.Fatalf("create out-of-range: %v", err)
	}
	tagged = nil
	if err := pool.QueryRow(ctx, `SELECT water_asset_id FROM issues WHERE id = $1`, id2).Scan(&tagged); err != nil {
		t.Fatal(err)
	}
	if tagged != nil {
		t.Fatalf("out-of-range issue unexpectedly tagged %d", *tagged)
	}

	// Wrong category with same coordinates → untagged.
	id3, err := is.Create(ctx, CreateIssueInput{
		Title: "water-tag test wrong category", CategorySlug: "other", AcID: acID,
		Latitude: lat + 0.003, Longitude: lng, IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create wrong-category: %v", err)
	}
	tagged = nil
	if err := pool.QueryRow(ctx, `SELECT water_asset_id FROM issues WHERE id = $1`, id3).Scan(&tagged); err != nil {
		t.Fatal(err)
	}
	if tagged != nil {
		t.Fatalf("non-water issue unexpectedly tagged %d", *tagged)
	}
}

func TestWaterAssetManagementAndStorage(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewWaterAssetStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM water_assets WHERE source IN ('test','manual') AND name LIKE 'Mgmt Test%'`)
	})

	// Manual create: validated, curated, jurisdiction-resolvable.
	cap0 := 120.0
	id, msg, err := s.CreateManualAsset(ctx, ManualWaterAssetInput{
		Name: "Mgmt Test Check Dam", AssetType: "reservoir", Custodian: "WRD",
		CapacityMcft: &cap0, Latitude: 10.5, Longitude: 78.5,
	})
	if err != nil || msg != "" {
		t.Fatalf("create: id=%d msg=%q err=%v", id, msg, err)
	}
	if _, msg, _ := s.CreateManualAsset(ctx, ManualWaterAssetInput{Name: "x", AssetType: "reservoir", Latitude: 20, Longitude: 78.5}); msg == "" {
		t.Fatal("out-of-TN coordinate accepted")
	}

	// Update marks curated and changes only provided fields.
	newName := "Mgmt Test Check Dam Renamed"
	if ok, err := s.UpdateAsset(ctx, id, &newName, nil, nil, nil, nil, nil); err != nil || !ok {
		t.Fatalf("update: ok=%v err=%v", ok, err)
	}
	var name string
	var curated bool
	if err := pool.QueryRow(ctx, `SELECT name, curated FROM water_assets WHERE id = $1`, id).Scan(&name, &curated); err != nil {
		t.Fatal(err)
	}
	if name != newName || !curated {
		t.Fatalf("after update: name=%q curated=%v", name, curated)
	}

	// Curated survives a resync-style upsert on a TNGIS row.
	if _, err := s.UpsertAssets(ctx, []WaterAssetInput{{SourceRef: "cur:1", Name: "Mgmt Test Tank", AssetType: "tank", GeomJSON: polyAround(10.6, 78.6), Source: "test"}}); err != nil {
		t.Fatal(err)
	}
	var tid int
	if err := pool.QueryRow(ctx, `SELECT id FROM water_assets WHERE source='test' AND source_ref='cur:1'`).Scan(&tid); err != nil {
		t.Fatal(err)
	}
	fixed := "Mgmt Test Tank Corrected"
	if _, err := s.UpdateAsset(ctx, tid, &fixed, nil, nil, nil, nil, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := s.UpsertAssets(ctx, []WaterAssetInput{{SourceRef: "cur:1", Name: "Upstream Overwrite", AssetType: "tank", GeomJSON: polyAround(10.6, 78.6), Source: "test"}}); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT name FROM water_assets WHERE id = $1`, tid).Scan(&name); err != nil {
		t.Fatal(err)
	}
	if name != fixed {
		t.Fatalf("resync clobbered curated name: %q", name)
	}

	// Storage: level + history + percent on detail.
	total := 100.0
	if ok, err := s.UpdateStorage(ctx, id, 42.0, &total, "tester"); err != nil || !ok {
		t.Fatalf("storage: ok=%v err=%v", ok, err)
	}
	if ok, _ := s.UpdateStorage(ctx, id, 55.0, nil, "tester"); !ok {
		t.Fatal("second reading failed")
	}
	if _, err := s.UpdateStorage(ctx, id, -1, nil, "tester"); err == nil {
		t.Fatal("negative level accepted")
	}
	d, err := s.AssetByID(ctx, id)
	if err != nil || d == nil {
		t.Fatalf("detail: %v", err)
	}
	if d.CurrentStorageMcft == nil || *d.CurrentStorageMcft != 55.0 {
		t.Fatalf("current storage = %v", d.CurrentStorageMcft)
	}
	if d.StoragePercent == nil || *d.StoragePercent != 55.0 {
		t.Fatalf("storage percent = %v (want 55, total corrected to 100)", d.StoragePercent)
	}
	hist, err := s.StorageHistory(ctx, id, 10)
	if err != nil || len(hist) != 2 {
		t.Fatalf("history: n=%d err=%v", len(hist), err)
	}
	if hist[0].CurrentMcft != 55.0 {
		t.Fatalf("history not newest-first: %v", hist[0])
	}
}
