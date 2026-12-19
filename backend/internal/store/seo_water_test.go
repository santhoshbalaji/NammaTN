package store

import (
	"context"
	"testing"
)

// The thin-page rule counts public reports only: no report and a hidden report
// both leave the water body unindexed.
func TestSEOWaterAssetHasPublicIssues(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	ws := NewWaterAssetStore(pool)
	if err := ws.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	cleanup := func() {
		_, _ = pool.Exec(ctx, `DELETE FROM issues WHERE title LIKE 'seo-water test%'`)
		_, _ = pool.Exec(ctx, `DELETE FROM water_assets WHERE source = 'test'`)
	}
	cleanup()
	t.Cleanup(cleanup)
	if _, err := ws.UpsertAssets(ctx, []WaterAssetInput{
		{SourceRef: "seo:1", Name: "SEO Test Tank", AssetType: "tank", GeomJSON: polyAround(9.3, 79.9), Source: "test"},
	}); err != nil {
		t.Fatal(err)
	}
	var assetID, acID int
	if err := pool.QueryRow(ctx,
		`SELECT id FROM water_assets WHERE source = 'test' AND source_ref = 'seo:1'`).Scan(&assetID); err != nil {
		t.Fatal(err)
	}
	if err := pool.QueryRow(ctx, `SELECT id FROM assembly_constituencies ORDER BY id LIMIT 1`).Scan(&acID); err != nil {
		t.Skipf("no seeded ACs: %v", err)
	}

	seo := NewSEOStore(pool)
	check := func(step string, want bool) {
		t.Helper()
		w, err := seo.WaterAsset(ctx, assetID)
		if err != nil || w == nil {
			t.Fatalf("%s: water asset %d: %v %v", step, assetID, w, err)
		}
		if w.HasPublicIssues != want {
			t.Errorf("%s: HasPublicIssues = %v, want %v", step, w.HasPublicIssues, want)
		}
	}
	check("no reports", false)

	id, err := NewIssueStore(pool).Create(ctx, CreateIssueInput{
		Title: "seo-water test report", CategorySlug: "other", AcID: acID, IsPublic: false,
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if _, err := pool.Exec(ctx, `UPDATE issues SET water_asset_id = $1, is_public = FALSE WHERE id = $2`, assetID, id); err != nil {
		t.Fatal(err)
	}
	check("hidden report only", false)

	if _, err := pool.Exec(ctx, `UPDATE issues SET is_public = TRUE WHERE id = $1`, id); err != nil {
		t.Fatal(err)
	}
	check("public report", true)
}
