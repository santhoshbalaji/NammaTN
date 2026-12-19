package tngis

import (
	"context"
	"fmt"
	"strings"

	"nammatn/backend/internal/store"
)

// Candidate TNGIS WFS layers for urban local-body boundaries, probed in order —
// the first that returns polygon features wins.
//
// The first two are VERIFIED against the live GeoServer: tnrd:urban_local_bodies
// is one polygon per body (649 features), while generic_viewer:urban_local_bodies
// is ward-level (3,271 features, up to 200 per body) and so only approximates a
// body boundary — hence the order. The rest are the original guesses, kept as a
// fallback; every one of them 400s today.
var localBodyLayerCandidates = []string{
	"tnrd:urban_local_bodies",
	"generic_viewer:urban_local_bodies",
	"generic_viewer:urban_local_body",
	"generic_viewer:town_boundary",
	"generic_viewer:municipality",
	"admin_master:urban_local_body",
	"generic_viewer:ulb_boundary",
}

// Attribute keys the layers are known/likely to carry for the body name, its
// governance type and LGD code. Probed per feature in order.
var (
	localBodyNameKeys  = []string{"ulb_name", "urban_local_bodies_name", "town_name", "name", "lb_name", "local_body_name"}
	localBodyKindKeys  = []string{"ulb_type", "lb_type", "type", "category"}
	localBodyLGDKeys   = []string{"lgd_code", "ulb_lgd_code", "urban_local_bodies_lgd_code", "lb_lgd_code", "town_lgd_code"}
	localBodyTamilKeys = []string{"ulb_tamil_name", "town_tamil_name", "tamil_name", "name_ta"}
)

// LocalBodySyncResult reports one urban-local-body sync run.
type LocalBodySyncResult struct {
	Layer    string `json:"layer"`
	Fetched  int    `json:"fetched"`
	Matched  int    `json:"matched"`  // boundaries attached to a seeded corporation
	Inserted int    `json:"inserted"` // new municipalities / town panchayats
}

// LocalBodySyncer ingests the TNGIS urban-local-body boundary layer: it backfills
// polygons onto the seeded corporations and discovers municipalities / town
// panchayats not in the seed.
type LocalBodySyncer struct {
	client *Client
	bodies *store.LocalBodyStore
}

func NewLocalBodySyncer(bodies *store.LocalBodyStore) *LocalBodySyncer {
	return &LocalBodySyncer{client: NewClient(), bodies: bodies}
}

// SyncLocalBodies fetches ULB boundaries and upserts them, then resolves each
// body's district by spatial join. progress may be nil. Returns an error only if
// no candidate layer yielded features (so a firewalled/renamed layer is a clear,
// actionable failure rather than a silent no-op).
func (s *LocalBodySyncer) SyncLocalBodies(ctx context.Context, progress func(msg string)) (LocalBodySyncResult, error) {
	say := func(format string, args ...any) {
		if progress != nil {
			progress(fmt.Sprintf(format, args...))
		}
	}
	var res LocalBodySyncResult
	var feats []Feature
	var lastErr error
	for _, layer := range localBodyLayerCandidates {
		got, err := s.client.GetFeatures(ctx, layer, "", 0, 0)
		if err != nil {
			lastErr = err
			say("layer %s: %v", layer, err)
			continue
		}
		if len(got) > 0 {
			feats, res.Layer = got, layer
			say("layer %s: %d features", layer, len(got))
			break
		}
	}
	if len(feats) == 0 {
		if lastErr != nil {
			return res, fmt.Errorf("no urban-local-body layer reachable: %w", lastErr)
		}
		return res, fmt.Errorf("no urban-local-body layer returned features (tried %d candidates)", len(localBodyLayerCandidates))
	}

	var inputs []store.LocalBodyInput
	for _, f := range feats {
		name := cleanAssetName(firstProp(f, localBodyNameKeys))
		if name == "" || len(f.Geometry) == 0 {
			continue
		}
		lgd := firstInt(f, localBodyLGDKeys)
		ref := fmt.Sprintf("ulb:%d", lgd)
		if lgd == 0 {
			ref = "ulb:" + store.NormalizeLocalBodyName(name)
		}
		inputs = append(inputs, store.LocalBodyInput{
			SourceRef: ref,
			Name:      name,
			NameLocal: cleanAssetName(firstProp(f, localBodyTamilKeys)),
			Kind:      classifyLocalBodyKind(firstProp(f, localBodyKindKeys)),
			LGDCode:   lgd,
			GeomJSON:  string(f.Geometry),
		})
	}
	res.Fetched = len(inputs)

	matched, inserted, err := s.bodies.UpsertLocalBodies(ctx, inputs)
	if err != nil {
		return res, fmt.Errorf("upsert local bodies: %w", err)
	}
	res.Matched, res.Inserted = matched, inserted
	say("upserted: %d boundaries matched to corporations, %d new bodies", matched, inserted)

	if _, err := s.bodies.ResolveLocalBodyJurisdiction(ctx); err != nil {
		return res, fmt.Errorf("resolve jurisdiction: %w", err)
	}
	say("done: %d fetched, %d matched, %d inserted (layer %s)", res.Fetched, res.Matched, res.Inserted, res.Layer)
	return res, nil
}

// classifyLocalBodyKind maps a TNGIS type label to our kind constant, defaulting
// to municipality when the label is missing or unrecognised. "town" is checked
// before the generic "panchayat" so "town panchayat" is not misread as a village
// panchayat.
func classifyLocalBodyKind(raw string) string {
	r := strings.ToLower(raw)
	switch {
	case strings.Contains(r, "corp"):
		return store.LocalBodyCorporation
	case strings.Contains(r, "ward"):
		return store.LocalBodyWard
	case strings.Contains(r, "town"):
		return store.LocalBodyTownPanch
	case strings.Contains(r, "union") || strings.Contains(r, "block"):
		return store.LocalBodyPanchayatUnion
	case strings.Contains(r, "village") || strings.Contains(r, "panchayat"):
		return store.LocalBodyVillagePanchayat
	case strings.Contains(r, "municipal"):
		return store.LocalBodyMunicipality
	default:
		return store.LocalBodyMunicipality
	}
}

// firstProp returns the first non-empty string property among keys.
func firstProp(f Feature, keys []string) string {
	for _, k := range keys {
		if v := f.Str(k); v != "" {
			return v
		}
	}
	return ""
}

// firstInt returns the first non-zero int property among keys.
func firstInt(f Feature, keys []string) int {
	for _, k := range keys {
		if v := f.Int(k); v != 0 {
			return v
		}
	}
	return 0
}
