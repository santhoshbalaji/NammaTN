package tngis

import (
	"context"
	"fmt"
	"strings"

	"nammatn/backend/internal/store"
)

// TNGIS layers for the PWD / WRD water-asset registry (verified live 2026-07):
//   - generic_viewer:reservoir  — ~90 MultiPolygons: reservoir_name, district_name, basin_name
//   - generic_viewer:all_tanks  — ~70k tank polygons, ~20.5k carry tank_name; the
//     unnamed rest are unusable as citizen-facing assets and are skipped via CQL.
//
// The layers' own taluk/district LGD attributes are unreliable (frequently 0), so
// jurisdiction is resolved by our own PostGIS spatial join afterwards.
const (
	layerReservoirs = "generic_viewer:reservoir"
	layerAllTanks   = "generic_viewer:all_tanks"

	tankPageSize = 2000
)

// WaterSyncResult reports one water-asset sync run.
type WaterSyncResult struct {
	Reservoirs  int `json:"reservoirs"`
	Tanks       int `json:"tanks"`
	Upserted    int `json:"upserted"`
	Deactivated int `json:"deactivated"`
}

// WaterSyncer ingests the TNGIS waterbody layers into the water_assets registry.
type WaterSyncer struct {
	client *Client
	assets *store.WaterAssetStore
}

func NewWaterSyncer(assets *store.WaterAssetStore) *WaterSyncer {
	return &WaterSyncer{client: NewClient(), assets: assets}
}

// SyncWaterAssets pulls reservoirs and named tanks and upserts them keyed by
// (source, source_ref). Assets missing from this run are marked inactive rather
// than deleted so issue links survive upstream churn. progress may be nil.
func (s *WaterSyncer) SyncWaterAssets(ctx context.Context, progress func(msg string)) (WaterSyncResult, error) {
	say := func(format string, args ...any) {
		if progress != nil {
			progress(fmt.Sprintf(format, args...))
		}
	}
	var res WaterSyncResult
	// The freshness cutoff comes from the DB clock — updated_at is stamped with
	// now() in the upserts, and the two clocks are not guaranteed to agree.
	start, err := s.assets.DBNow(ctx)
	if err != nil {
		return res, fmt.Errorf("read db clock: %w", err)
	}

	// Reservoirs — one small fetch.
	feats, err := s.client.GetFeatures(ctx, layerReservoirs, "", 0, 0)
	if err != nil {
		return res, fmt.Errorf("reservoirs: %w", err)
	}
	var inputs []store.WaterAssetInput
	for _, f := range feats {
		name := cleanAssetName(f.Str("reservoir_name"))
		if name == "" || len(f.Geometry) == 0 {
			continue
		}
		inputs = append(inputs, store.WaterAssetInput{
			SourceRef: fmt.Sprintf("reservoir:%d", f.Int("object_id")),
			Name:      name,
			AssetType: "reservoir",
			BasinName: f.Str("basin_name"),
			Custodian: "WRD",
			GeomJSON:  string(f.Geometry),
			Source:    "tngis",
		})
	}
	n, err := s.assets.UpsertAssets(ctx, inputs)
	if err != nil {
		return res, fmt.Errorf("upsert reservoirs: %w", err)
	}
	res.Reservoirs = n
	res.Upserted += n
	say("reservoirs: %d upserted", n)

	// Named tanks — paged; ~20.5k features. Sorted paging keeps pages stable.
	const cql = "tank_name IS NOT NULL AND tank_name <> ''"
	for offset := 0; ; offset += tankPageSize {
		page, err := s.client.GetFeaturesSorted(ctx, layerAllTanks, cql, "object_id", tankPageSize, offset)
		if err != nil {
			return res, fmt.Errorf("tanks page @%d: %w", offset, err)
		}
		inputs = inputs[:0]
		for _, f := range page {
			name := cleanAssetName(f.Str("tank_name"))
			if name == "" || len(f.Geometry) == 0 {
				continue
			}
			inputs = append(inputs, store.WaterAssetInput{
				SourceRef: fmt.Sprintf("tank:%d", f.Int("object_id")),
				Name:      name,
				AssetType: "tank",
				Custodian: f.Str("department"),
				GeomJSON:  string(f.Geometry),
				Source:    "tngis",
			})
		}
		n, err := s.assets.UpsertAssets(ctx, inputs)
		if err != nil {
			return res, fmt.Errorf("upsert tanks @%d: %w", offset, err)
		}
		res.Tanks += n
		res.Upserted += n
		say("tanks: +%d (total %d)", n, res.Tanks)
		if len(page) < tankPageSize {
			break
		}
	}

	// Anything of ours the sync did not touch has vanished upstream.
	deact, err := s.assets.MarkMissingInactive(ctx, "tngis", start)
	if err != nil {
		return res, fmt.Errorf("deactivate missing: %w", err)
	}
	res.Deactivated = deact

	// Jurisdiction backfill (needs boundary geometry; self-healing on reruns).
	if _, err := s.assets.ResolveWaterAssetJurisdiction(ctx); err != nil {
		return res, fmt.Errorf("resolve jurisdiction: %w", err)
	}
	say("done: %d reservoirs, %d tanks, %d deactivated", res.Reservoirs, res.Tanks, res.Deactivated)
	return res, nil
}

// cleanAssetName trims source artifacts: surrounding whitespace and the
// truncated trailing fragments some TNGIS names carry (e.g. "Solappanaicken k").
func cleanAssetName(name string) string {
	name = strings.Join(strings.Fields(name), " ")
	return strings.TrimSpace(name)
}
