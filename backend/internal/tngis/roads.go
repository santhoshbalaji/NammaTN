package tngis

import (
	"context"
	"fmt"

	"nammatn/backend/internal/store"
)

// TNGIS layer for the H&MP division jurisdictions (verified live 2026-07):
// generic_viewer:highways_division_gis — 45 MultiPolygons with division_name +
// circle_name. Centroids become the division points; the polygons themselves
// can become a boundary overlay later without re-ingesting.
const layerHighwaysDivisions = "generic_viewer:highways_division_gis"

// RoadSyncResult reports one road-asset sync run.
type RoadSyncResult struct {
	Divisions   int `json:"divisions"`
	Deactivated int `json:"deactivated"`
}

// RoadSyncer ingests the TNGIS highways-division layer into the road_assets
// registry. Minor ports are a manual seed (SeedMinorPorts), not synced.
type RoadSyncer struct {
	client *Client
	assets *store.RoadAssetStore
}

func NewRoadSyncer(assets *store.RoadAssetStore) *RoadSyncer {
	return &RoadSyncer{client: NewClient(), assets: assets}
}

// SyncRoadAssets pulls the H&MP divisions and upserts them keyed by
// (source, source_ref). Divisions gone upstream are deactivated; the manual
// port seed is a different source and is never touched by this cutoff.
func (s *RoadSyncer) SyncRoadAssets(ctx context.Context) (RoadSyncResult, error) {
	var res RoadSyncResult
	start, err := s.assets.DBNow(ctx)
	if err != nil {
		return res, fmt.Errorf("read db clock: %w", err)
	}

	feats, err := s.client.GetFeatures(ctx, layerHighwaysDivisions, "", 0, 0)
	if err != nil {
		return res, fmt.Errorf("highways divisions: %w", err)
	}
	var inputs []store.RoadAssetInput
	for _, f := range feats {
		name := f.Str("division_name")
		if name == "" || len(f.Geometry) == 0 {
			continue
		}
		inputs = append(inputs, store.RoadAssetInput{
			SourceRef:  fmt.Sprintf("division:%d", f.Int("object_id")),
			Name:       name + " Division",
			AssetType:  "division",
			CircleName: f.Str("circle_name"),
			GeomJSON:   string(f.Geometry),
			Source:     "tngis",
		})
	}
	n, err := s.assets.UpsertAssets(ctx, inputs)
	if err != nil {
		return res, fmt.Errorf("upsert divisions: %w", err)
	}
	res.Divisions = n

	deact, err := s.assets.MarkMissingInactive(ctx, "tngis", start)
	if err != nil {
		return res, fmt.Errorf("deactivate missing: %w", err)
	}
	res.Deactivated = deact

	if _, err := s.assets.ResolveRoadAssetJurisdiction(ctx); err != nil {
		return res, fmt.Errorf("resolve jurisdiction: %w", err)
	}
	return res, nil
}
