package tngis

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"nammatn/backend/internal/store"
)

//go:embed substation_snapshot.json
var substationSnapshot []byte

// TNGIS layer for the Energy Department's substation registry (verified live
// 2026-07: ~1,872 Point features). generic_viewer:tn_substation carries
// sub_station (name), volt_ratio (e.g. "110/22" kV), total_capacity (MVA),
// sub_station_type (GRID = transmission → TANTRANSCO, else distribution →
// TNPDCL, formerly TANGEDCO), circle_name and object_id. A couple of fallbacks are kept in case
// the primary is renamed; the first that returns features wins.
var substationLayerCandidates = []string{
	"generic_viewer:tn_substation",
	"tngis:sub_station",
	"generic_viewer:substation",
}

// Smaller pages keep each WFS request light so a slow/loaded TNGIS server is
// less likely to exceed the HTTP client timeout mid-body (~1,872 features →
// ~4 pages).
const substationPageSize = 500

// Property-key candidates for each field, tried in order (attribute names differ
// across fallback layers). The first non-empty value wins.
var (
	substationNameKeys    = []string{"sub_station", "substation_name", "ss_name", "name", "station_name"}
	substationVoltageKeys = []string{"volt_ratio", "voltage_kv", "voltage", "kv"}
	substationCircleKeys  = []string{"circle_name", "circle", "region", "zone"}
)

// EnergySyncResult reports one substation sync run.
type EnergySyncResult struct {
	Layer       string `json:"layer,omitempty"`
	Substations int    `json:"substations"`
	Upserted    int    `json:"upserted"`
	Deactivated int    `json:"deactivated"`
	Note        string `json:"note,omitempty"`
}

// EnergySyncer ingests a TNGIS power-substation layer into the power_substations
// registry.
type EnergySyncer struct {
	client *Client
	energy *store.EnergyStore
}

func NewEnergySyncer(energy *store.EnergyStore) *EnergySyncer {
	return &EnergySyncer{client: NewClient(), energy: energy}
}

// SyncSubstations resolves the substation layer, page-walks it into the registry
// keyed by (source, source_ref), deactivates substations missing from the run,
// and backfills jurisdiction. A missing layer is a no-op success (the note
// explains — the registry is then maintained via manual entry). progress may be nil.
func (s *EnergySyncer) SyncSubstations(ctx context.Context, progress func(msg string)) (EnergySyncResult, error) {
	say := func(format string, args ...any) {
		if progress != nil {
			progress(fmt.Sprintf(format, args...))
		}
	}
	var res EnergySyncResult
	start, err := s.energy.DBNow(ctx)
	if err != nil {
		return res, fmt.Errorf("read db clock: %w", err)
	}

	// Resolve the working layer with a 1-feature probe.
	for _, layer := range substationLayerCandidates {
		got, ferr := s.client.GetFeaturesSorted(ctx, layer, "", "object_id", 1, 0)
		if ferr != nil {
			say("layer %s unavailable (%v)", layer, ferr)
			continue
		}
		if len(got) > 0 {
			res.Layer = layer
			say("matched layer %s", layer)
			break
		}
	}
	if res.Layer == "" {
		res.Note = "no TNGIS substation layer resolved; registry is maintained via manual entry"
		say("%s", res.Note)
		return res, nil
	}

	// Page-walk the layer (sorted for stable paging) and upsert each page.
	for offset := 0; ; offset += substationPageSize {
		page, err := s.client.GetFeaturesSorted(ctx, res.Layer, "", "object_id", substationPageSize, offset)
		if err != nil {
			return res, fmt.Errorf("substations page @%d: %w", offset, err)
		}
		inputs := make([]store.SubstationInput, 0, len(page))
		for _, ft := range page {
			if in, ok := mapSubstation(ft); ok {
				inputs = append(inputs, in)
			}
		}
		n, err := s.energy.UpsertSubstations(ctx, inputs)
		if err != nil {
			return res, fmt.Errorf("upsert substations @%d: %w", offset, err)
		}
		res.Substations += n
		res.Upserted += n
		say("substations: +%d (total %d)", n, res.Substations)
		if len(page) < substationPageSize {
			break
		}
	}

	deact, err := s.energy.MarkMissingSubstationsInactive(ctx, "tngis", start)
	if err != nil {
		return res, fmt.Errorf("deactivate missing: %w", err)
	}
	res.Deactivated = deact

	if _, err := s.energy.ResolveSubstationJurisdiction(ctx); err != nil {
		return res, fmt.Errorf("resolve jurisdiction: %w", err)
	}
	say("done: %d substations, %d deactivated", res.Substations, res.Deactivated)
	return res, nil
}

// ImportSubstationSnapshot ingests the bundled TNGIS substation snapshot into
// the registry using the same mapping and (source, source_ref) keys as the live
// sync — so the two are interchangeable and a later live sync updates the same
// rows. This is how a deployment that cannot reach the TNGIS GeoServer (e.g. a
// VPS the government server firewalls) still gets the ~1,900 substations. The
// snapshot is a trimmed GeoJSON FeatureCollection captured from a host that can
// reach TNGIS; regenerate it with cmd/gensubsnapshot.
func (s *EnergySyncer) ImportSubstationSnapshot(ctx context.Context) (EnergySyncResult, error) {
	res := EnergySyncResult{Layer: "snapshot"}
	start, err := s.energy.DBNow(ctx)
	if err != nil {
		return res, fmt.Errorf("read db clock: %w", err)
	}
	var fc featureCollection
	if err := json.Unmarshal(substationSnapshot, &fc); err != nil {
		return res, fmt.Errorf("parse substation snapshot: %w", err)
	}
	inputs := make([]store.SubstationInput, 0, len(fc.Features))
	for _, ft := range fc.Features {
		if in, ok := mapSubstation(ft); ok {
			inputs = append(inputs, in)
		}
	}
	if len(inputs) == 0 {
		return res, fmt.Errorf("substation snapshot is empty")
	}
	n, err := s.energy.UpsertSubstations(ctx, inputs)
	if err != nil {
		return res, fmt.Errorf("upsert substations from snapshot: %w", err)
	}
	res.Substations, res.Upserted = n, n
	deact, err := s.energy.MarkMissingSubstationsInactive(ctx, "tngis", start)
	if err != nil {
		return res, fmt.Errorf("deactivate missing: %w", err)
	}
	res.Deactivated = deact
	if _, err := s.energy.ResolveSubstationJurisdiction(ctx); err != nil {
		return res, fmt.Errorf("resolve jurisdiction: %w", err)
	}
	// No res.Note on success — the admin console renders `note` as a warning.
	return res, nil
}

// mapSubstation converts one TNGIS feature (live WFS page or bundled snapshot)
// into a substation upsert input. ok=false when the feature has no usable name
// or geometry.
func mapSubstation(ft Feature) (store.SubstationInput, bool) {
	name := cleanAssetName(firstNonEmpty(ft, substationNameKeys))
	if name == "" || len(ft.Geometry) == 0 {
		return store.SubstationInput{}, false
	}
	in := store.SubstationInput{
		SourceRef:  fmt.Sprintf("substation:%d", ft.Int("object_id")),
		Name:       name,
		CircleName: firstNonEmpty(ft, substationCircleKeys),
		Utility:    utilityFromType(ft.Str("sub_station_type")),
		GeomJSON:   string(ft.Geometry),
		Source:     "tngis",
	}
	if kv := parseLeadingKV(firstNonEmpty(ft, substationVoltageKeys)); kv > 0 {
		in.VoltageKV = &kv
	}
	if mva := ft.Float("total_capacity"); mva > 0 {
		in.CapacityMVA = &mva
	}
	// Operational attributes (nullable — absent on fallback layers).
	if md := ft.Float("max_d_mva"); md > 0 {
		in.MaxDemandMVA = &md
	}
	if tr := ft.Int("no_pr_tr"); tr > 0 {
		in.TransformerCount = &tr
	}
	if inf := ft.Int("number_of_in_feeder"); inf > 0 {
		in.InFeederCount = &inf
	}
	if outf := ft.Int("number_of_out_feeder"); outf > 0 {
		in.OutFeederCount = &outf
	}
	in.InFeeders = cleanFeeders(ft.Str("in_feeder"), ft.Str("in_feeder_one"), ft.Str("in_feeder_two"))
	return in, true
}

// utilityFromType maps a TNGIS sub_station_type to the operating utility: GRID
// substations are transmission (TANTRANSCO), the rest distribution (TNPDCL —
// TANGEDCO was renamed Tamil Nadu Power Distribution Corporation in June 2024).
// "NON GRID"/"NON-GRID" must be checked first since they contain "GRID".
func utilityFromType(t string) string {
	u := strings.ToUpper(strings.TrimSpace(t))
	switch {
	case u == "":
		return ""
	case strings.Contains(u, "NON"):
		return "TNPDCL"
	case strings.Contains(u, "GRID"):
		return "TANTRANSCO"
	default:
		return "TNPDCL"
	}
}

// parseLeadingKV reads the primary (highest) voltage from a volt_ratio string
// like "110/22", "33/11" or "110/33-22-11" — the leading run of digits.
func parseLeadingKV(s string) int {
	n := 0
	for _, r := range strings.TrimSpace(s) {
		if r < '0' || r > '9' {
			break
		}
		n = n*10 + int(r-'0')
		if n > 100000 { // guard against absurd input
			return 0
		}
	}
	return n
}

// cleanFeeders collects the incoming-feeder names, dropping blanks and the
// source's null placeholders ("NA"/"None"), trimming/normalising whitespace and
// de-duplicating. Returns nil (→ SQL NULL, keeps any existing value) when none.
func cleanFeeders(vals ...string) []string {
	var out []string
	seen := map[string]bool{}
	for _, v := range vals {
		v = cleanAssetName(v) // trims + collapses whitespace
		if v == "" {
			continue
		}
		if u := strings.ToUpper(v); u == "NA" || u == "N/A" || u == "NONE" || u == "NIL" || u == "-" {
			continue
		}
		if seen[v] {
			continue
		}
		seen[v] = true
		out = append(out, v)
	}
	return out
}

// firstNonEmpty returns the first non-empty string property among keys.
func firstNonEmpty(f Feature, keys []string) string {
	for _, k := range keys {
		if v := f.Str(k); v != "" {
			return v
		}
	}
	return ""
}
