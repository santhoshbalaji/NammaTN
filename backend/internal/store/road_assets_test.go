package store

import (
	"context"
	"encoding/json"
	"testing"
)

// TestMinorPortSeedIntegrity pins the hand-curated government-port seed: exactly
// the 6 TN Maritime Board ports, each named (EN+TA), uniquely keyed, and carrying
// a plausible Tamil Nadu coastal coordinate.
func TestMinorPortSeedIntegrity(t *testing.T) {
	if len(minorPorts) != 6 {
		t.Fatalf("minor port seed has %d entries, want 6 (TNMB government ports)", len(minorPorts))
	}
	refs := map[string]bool{}
	for _, p := range minorPorts {
		if p.AssetType != "minor_port" || p.Source != "manual" {
			t.Errorf("%s: type/source = %s/%s", p.SourceRef, p.AssetType, p.Source)
		}
		if p.Name == "" || p.NameLocal == "" {
			t.Errorf("%s: missing name or Tamil name", p.SourceRef)
		}
		if refs[p.SourceRef] {
			t.Errorf("duplicate source_ref %s", p.SourceRef)
		}
		refs[p.SourceRef] = true
		var g struct {
			Type   string    `json:"type"`
			Coords []float64 `json:"coordinates"`
		}
		if err := json.Unmarshal([]byte(p.GeomJSON), &g); err != nil || g.Type != "Point" || len(g.Coords) != 2 {
			t.Errorf("%s: bad geometry %q", p.SourceRef, p.GeomJSON)
			continue
		}
		lng, lat := g.Coords[0], g.Coords[1]
		// TN coastline bounding box — ports must be on the coast, not inland typos.
		if lat < 8.0 || lat > 13.6 || lng < 77.0 || lng > 80.4 {
			t.Errorf("%s: coordinate (%f,%f) outside Tamil Nadu", p.SourceRef, lat, lng)
		}
	}
}

func TestRoadAssetsSeedAndLink(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	s := NewRoadAssetStore(pool)
	if err := s.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(ctx, `DELETE FROM issues WHERE title LIKE 'road-link test%'`)
	})

	// Seed is idempotent: run twice, still 6 active ports.
	for i := 0; i < 2; i++ {
		if _, err := s.SeedMinorPorts(ctx); err != nil {
			t.Fatalf("seed run %d: %v", i, err)
		}
	}
	pts, err := s.ListPoints(ctx, "minor_port")
	if err != nil {
		t.Fatal(err)
	}
	if len(pts) != 6 {
		t.Fatalf("minor_port points = %d, want 6", len(pts))
	}

	// Explicit-id linking: a port-facilities report carries the port through to
	// the issue row and the per-asset filter.
	var acID int
	if err := pool.QueryRow(ctx, `SELECT id FROM assembly_constituencies ORDER BY id LIMIT 1`).Scan(&acID); err != nil {
		t.Skipf("no seeded ACs: %v", err)
	}
	is := NewIssueStore(pool)
	id, err := is.Create(ctx, CreateIssueInput{
		Title: "road-link test jetty planks", CategorySlug: "port-facilities", AcID: acID,
		RoadAssetID: pts[0].ID, IsPublic: true,
		Attributes: map[string]any{"facilityType": "Jetty / wharf"},
	})
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	linked, _, _, err := is.List(ctx, IssueFilter{RoadAssetID: pts[0].ID}, "")
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, i := range linked {
		if i.ID == id {
			found = true
			if i.RoadAssetName == "" {
				t.Errorf("issue %d missing joined road asset name", id)
			}
		}
	}
	if !found {
		t.Fatalf("issue %d not returned by RoadAssetID filter", id)
	}

	// No auto-tag: a roads-potholes report near a port stays unlinked.
	detail, err := s.AssetByID(ctx, pts[0].ID)
	if err != nil || detail == nil {
		t.Fatalf("asset detail: %v %v", detail, err)
	}
	id2, err := is.Create(ctx, CreateIssueInput{
		Title: "road-link test pothole near port", CategorySlug: "roads-potholes", AcID: acID,
		Latitude: *detail.Latitude, Longitude: *detail.Longitude, IsPublic: true,
	})
	if err != nil {
		t.Fatalf("create pothole: %v", err)
	}
	var tagged *int
	if err := pool.QueryRow(ctx, `SELECT road_asset_id FROM issues WHERE id = $1`, id2).Scan(&tagged); err != nil {
		t.Fatal(err)
	}
	if tagged != nil {
		t.Fatalf("pothole report unexpectedly linked to road asset %d", *tagged)
	}
}
