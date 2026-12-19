package tngis

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"nammatn/backend/internal/store"
)

// TNGIS WFS layers we ingest (joined to our data by LGD or ECI code).
const (
	layerDistrictBoundary     = "admin_master:administrative_boundary_district"
	layerTalukBoundary        = "generic_viewer:taluk_boundary"
	layerTalukOffice          = "generic_viewer:taluk_office"
	layerRDOOffice            = "generic_viewer:revenue_divisional_office"
	layerRevenueVillages      = "generic_viewer:revenue_villages"
	layerAssemblyConstituency = "generic_viewer:assembly_constituency"
	// Fallback village geometry. revenue_villages is authoritative but its
	// village_lgd_code coverage is incomplete — ~950 of our villages have no code
	// there at all. This layer carries ~540 of them, so it fills holes only.
	layerCadastralVillages = "cadastral_analysis:revenue_village"
	// Urban local bodies. Our villages table holds ~700 municipality/town-panchayat
	// rows (LGD 8xxxxx); no revenue-village layer carries them, since they are not
	// revenue villages. One polygon per body — the generic_viewer twin of this layer
	// is ward-level (up to 200 polygons per body) and would need dissolving.
	layerULBBoundaries = "tnrd:urban_local_bodies"
	// Corporation ward polygons — dissolved per assembly constituency to build a
	// street-accurate boundary for urban seats (see ReconcileDetailedACBoundaries).
	// gcc_ward_boundary is Greater Chennai's 200 wards; corporation_ward_boundaries
	// is every TN corporation (Chennai included, so we drop its dupes there).
	layerGCCWard  = "generic_viewer:gcc_ward_boundary"
	layerCorpWard = "generic_viewer:corporation_ward_boundaries"

	villagePageSize = 1000
)

// villageGeomSource is one TNGIS layer we can pull village boundaries from. The
// property names differ per layer, so they travel with the layer rather than being
// hardcoded at the call site.
type villageGeomSource struct {
	layer string // WFS typeName
	// codeProp holds the value that joins to villages.lgd_code. Note the ULB layer
	// joins on census_code, NOT its own ulb_lgd_code: that is a different LGD entity
	// (252xxx) and matches nothing in our table.
	codeProp string
	// districtCQL is the CQL filter template — the district attribute is spelled
	// differently in each layer.
	districtCQL string
	// sortBy is a stable paging key. WFS startIndex is only deterministic under a
	// sort, and not every layer has object_id. See Client.GetFeaturesSorted.
	sortBy string
}

var (
	// Authoritative.
	villageSourceRevenue = villageGeomSource{layerRevenueVillages, "village_lgd_code", "district_lgd_code=%d", "object_id"}
	// Fill-only fallbacks, in order.
	villageSourceCadastral = villageGeomSource{layerCadastralVillages, "lgd_village_code", "lgd_district_code=%d", "object_id"}
	villageSourceULB       = villageGeomSource{layerULBBoundaries, "census_code", "district_lgd_code=%d", "id"}
)

// Syncer ingests authoritative GIS data from the public TNGIS GeoServer. Shared by
// the HTTP handler and the cmd/synctngis CLI so the logic lives in one place.
type Syncer struct {
	client  *Client
	spatial *store.SpatialStore
	offices *store.OfficeStore
}

func NewSyncer(spatial *store.SpatialStore, offices *store.OfficeStore) *Syncer {
	return &Syncer{client: NewClient(), spatial: spatial, offices: offices}
}

// VillageSyncResult is the per-district village outcome. Fetched/Matched cover the
// authoritative revenue_villages layer; Filled and UrbanFilled count villages whose
// boundary came from a fill-only fallback because that layer had no code for them.
type VillageSyncResult struct {
	Fetched         int
	Matched         int
	FallbackFetched int
	Filled          int // from the cadastral layer
	UrbanFilled     int // from the urban-local-body layer
}

// AllVillageSyncResult aggregates a statewide village sync.
type AllVillageSyncResult struct {
	Districts   int `json:"districts"`
	Fetched     int `json:"fetched"`
	Matched     int `json:"matched"`
	Filled      int `json:"filledFromCadastral"`
	UrbanFilled int `json:"filledFromUrbanLocalBodies"`
}

// SyncCore ingests district + taluk boundaries and Tahsildar/RDO office coordinates.
// Each step is best-effort: one source failing does not abort the others. The
// returned map summarises counts (and per-source errors, if any).
func (s *Syncer) SyncCore(ctx context.Context) map[string]any {
	summary := map[string]any{}
	record := func(key string, n int, err error) {
		if err != nil {
			summary[key+"Error"] = err.Error()
			return
		}
		summary[key] = n
	}
	n, err := s.syncDistrictBoundaries(ctx)
	record("districtBoundaries", n, err)
	n, err = s.syncTalukBoundaries(ctx)
	record("talukBoundaries", n, err)
	n, err = s.syncTalukOffices(ctx)
	record("talukOffices", n, err)
	n, err = s.syncRDOOffices(ctx)
	record("rdoOffices", n, err)
	n, err = s.syncAssemblyConstituencies(ctx)
	record("assemblyConstituencies", n, err)
	// Ward polygons + the street-accurate urban AC boundaries dissolved from them.
	// Must run AFTER the AC boundaries above (assignment reads the coarse geom).
	n, err = s.syncCorporationWards(ctx)
	record("corporationWards", n, err)
	n, err = s.spatial.ReconcileDetailedACBoundaries(ctx)
	record("detailedACBoundaries", n, err)
	if counts, err := s.spatial.GeomCounts(ctx); err == nil {
		summary["geomCounts"] = counts
	}
	return summary
}

// SyncDistrictVillages ingests revenue-village boundaries for one district (paged),
// matched by village LGD code.
func (s *Syncer) SyncDistrictVillages(ctx context.Context, districtID int) (VillageSyncResult, error) {
	lgd, err := s.spatial.DistrictLGD(ctx, districtID)
	if err != nil {
		return VillageSyncResult{}, err
	}
	return s.syncVillagesByLGD(ctx, lgd)
}

// fetchVillageGeoms page-walks one village-geometry source for a district,
// returning the usable (code, geometry) pairs.
func (s *Syncer) fetchVillageGeoms(ctx context.Context, src villageGeomSource, lgd int) ([]store.VillageGeom, error) {
	filter := fmt.Sprintf(src.districtCQL, lgd)
	var rows []store.VillageGeom
	for start := 0; ; start += villagePageSize {
		feats, err := s.client.GetFeaturesSorted(ctx, src.layer, filter, src.sortBy, villagePageSize, start)
		if err != nil {
			return nil, err
		}
		for _, f := range feats {
			code := f.Str(src.codeProp)
			// Skip blank/"0" codes: villages carrying lgd_code '0' are a non-unique
			// bucket, so matching on it would mass-overwrite unrelated villages.
			if code == "" || code == "0" || len(f.Geometry) == 0 {
				continue
			}
			rows = append(rows, store.VillageGeom{LGDCode: code, GeoJSON: string(f.Geometry)})
		}
		if len(feats) < villagePageSize {
			break
		}
	}
	return rows, nil
}

// fillFrom runs one fill-only fallback source. Best effort: a failure must not
// lose the passes that already succeeded, so it reports 0 rather than erroring.
func (s *Syncer) fillFrom(ctx context.Context, src villageGeomSource, lgd int) (fetched, filled int) {
	rows, err := s.fetchVillageGeoms(ctx, src, lgd)
	if err != nil {
		return 0, 0
	}
	n, err := s.spatial.FillVillageGeomBatch(ctx, rows)
	if err != nil {
		return len(rows), 0
	}
	return len(rows), n
}

func (s *Syncer) syncVillagesByLGD(ctx context.Context, lgd int) (VillageSyncResult, error) {
	rows, err := s.fetchVillageGeoms(ctx, villageSourceRevenue, lgd)
	if err != nil {
		return VillageSyncResult{}, err
	}
	matched, err := s.spatial.UpdateVillageGeomBatch(ctx, rows)
	if err != nil {
		return VillageSyncResult{}, err
	}
	res := VillageSyncResult{Fetched: len(rows), Matched: matched}

	// Fill-only fallbacks for what the authoritative layer has no code for:
	// cadastral covers revenue villages it misses, the ULB layer covers the
	// municipality / town-panchayat rows that no revenue-village layer carries.
	res.FallbackFetched, res.Filled = s.fillFrom(ctx, villageSourceCadastral, lgd)
	_, res.UrbanFilled = s.fillFrom(ctx, villageSourceULB, lgd)
	return res, nil
}

// SyncAllVillages ingests revenue-village boundaries for every district. progress
// (optional) is called after each district with its name and result.
func (s *Syncer) SyncAllVillages(ctx context.Context, progress func(d store.DistrictRef, res VillageSyncResult, err error)) (AllVillageSyncResult, error) {
	districts, err := s.spatial.ListDistrictsForSync(ctx)
	if err != nil {
		return AllVillageSyncResult{}, err
	}
	var agg AllVillageSyncResult
	for _, d := range districts {
		if err := ctx.Err(); err != nil {
			return agg, err
		}
		res, derr := s.syncVillagesByLGD(ctx, d.LGD)
		if progress != nil {
			progress(d, res, derr)
		}
		if derr != nil {
			continue // best-effort: skip a failing district, keep going
		}
		agg.Districts++
		agg.Fetched += res.Fetched
		agg.Matched += res.Matched
		agg.Filled += res.Filled
		agg.UrbanFilled += res.UrbanFilled
	}
	return agg, nil
}

// ---- per-source steps ----

func (s *Syncer) syncDistrictBoundaries(ctx context.Context) (int, error) {
	feats, err := s.client.GetFeatures(ctx, layerDistrictBoundary, "", 0, 0)
	if err != nil {
		return 0, err
	}
	matched := 0
	for _, f := range feats {
		lgd := f.Int("district_lgd_code")
		if lgd == 0 || len(f.Geometry) == 0 {
			continue
		}
		n, err := s.spatial.UpdateDistrictGeom(ctx, lgd, string(f.Geometry), f.Str("district_tamil_name"))
		if err != nil {
			return matched, err
		}
		matched += int(n)
	}
	return matched, nil
}

func (s *Syncer) syncTalukBoundaries(ctx context.Context) (int, error) {
	feats, err := s.client.GetFeatures(ctx, layerTalukBoundary, "", 0, 0)
	if err != nil {
		return 0, err
	}
	matched := 0
	for _, f := range feats {
		lgd := f.Int("lgd_taluk_code")
		if lgd == 0 || len(f.Geometry) == 0 {
			continue
		}
		n, err := s.spatial.UpdateTalukGeom(ctx, lgd, string(f.Geometry), f.Str("taluk_tamil_name"))
		if err != nil {
			return matched, err
		}
		matched += int(n)
	}
	return matched, nil
}

func (s *Syncer) syncTalukOffices(ctx context.Context) (int, error) {
	lookup, err := s.offices.TalukLookup(ctx)
	if err != nil {
		return 0, err
	}
	feats, err := s.client.GetFeatures(ctx, layerTalukOffice, "", 0, 0)
	if err != nil {
		return 0, err
	}
	var coords []store.TalukOfficeCoord
	for _, f := range feats {
		lng, lat, ok := pointLngLat(f.Geometry)
		if !ok {
			continue
		}
		key := store.NormalizeName(f.Str("district_name")) + "|" + store.NormalizeName(f.Str("name"))
		talukID, found := lookup[key]
		if !found {
			continue
		}
		coords = append(coords, store.TalukOfficeCoord{TalukID: talukID, Latitude: lat, Longitude: lng})
	}
	return s.offices.SetTalukOfficeCoords(ctx, coords)
}

func (s *Syncer) syncRDOOffices(ctx context.Context) (int, error) {
	districts, err := s.offices.DistrictLookup(ctx)
	if err != nil {
		return 0, err
	}
	feats, err := s.client.GetFeatures(ctx, layerRDOOffice, "", 0, 0)
	if err != nil {
		return 0, err
	}
	var in []store.RDOInput
	for _, f := range feats {
		lng, lat, ok := pointLngLat(f.Geometry)
		if !ok {
			continue
		}
		name := f.Str("name")
		if name == "" {
			name = "Revenue Divisional Office"
		}
		city := f.Str("revenue_village_name")
		if city == "" {
			city = f.Str("taluk_name")
		}
		in = append(in, store.RDOInput{
			Name:        name,
			Designation: "Revenue Divisional Officer",
			City:        city,
			DistrictID:  districts[store.NormalizeName(f.Str("district_name"))],
			Latitude:    lat,
			Longitude:   lng,
			Source:      "TNGIS revenue_divisional_office",
		})
	}
	return s.offices.ReplaceRDOOffices(ctx, in)
}

func (s *Syncer) syncAssemblyConstituencies(ctx context.Context) (int, error) {
	// 234 features, no paging needed.
	feats, err := s.client.GetFeatures(ctx, layerAssemblyConstituency, "", 0, 0)
	if err != nil {
		return 0, err
	}
	var rows []store.ACGeom
	for _, f := range feats {
		code := f.Int("assembly_constituency_code")
		if code == 0 || len(f.Geometry) == 0 {
			continue
		}
		rows = append(rows, store.ACGeom{ACNumber: code, GeoJSON: string(f.Geometry)})
	}
	return s.spatial.UpdateACGeomBatch(ctx, rows)
}

// syncCorporationWards ingests corporation ward polygons (Greater Chennai's 200
// wards plus every other TN corporation's wards) — the raw material for the
// street-accurate urban AC boundaries built by ReconcileDetailedACBoundaries.
// Chennai rows from the all-corporation layer are dropped to avoid duplicating
// the dedicated GCC layer. Best-effort per layer: one layer failing doesn't sink
// the other.
func (s *Syncer) syncCorporationWards(ctx context.Context) (int, error) {
	var rows []store.WardGeom
	var firstErr error

	if feats, err := s.client.GetFeatures(ctx, layerGCCWard, "", 0, 0); err != nil {
		firstErr = err
	} else {
		for _, f := range feats {
			if len(f.Geometry) == 0 {
				continue
			}
			rows = append(rows, store.WardGeom{Source: "gcc", Corporation: "Chennai", WardNo: f.Str("ward"), GeoJSON: string(f.Geometry)})
		}
	}

	if feats, err := s.client.GetFeatures(ctx, layerCorpWard, "", 0, 0); err != nil {
		if firstErr == nil {
			firstErr = err
		}
	} else {
		for _, f := range feats {
			if len(f.Geometry) == 0 {
				continue
			}
			name := f.Str("corporation_name")
			if strings.Contains(strings.ToLower(name), "chennai") {
				continue // covered in higher fidelity by the GCC layer above
			}
			rows = append(rows, store.WardGeom{Source: "corp", Corporation: name, WardNo: f.Str("ward_no"), GeoJSON: string(f.Geometry)})
		}
	}

	if len(rows) == 0 {
		return 0, firstErr
	}
	return s.spatial.UpsertWardsBatch(ctx, rows)
}

// pointLngLat extracts [lng, lat] from a GeoJSON Point geometry.
func pointLngLat(raw json.RawMessage) (float64, float64, bool) {
	var g struct {
		Type        string    `json:"type"`
		Coordinates []float64 `json:"coordinates"`
	}
	if err := json.Unmarshal(raw, &g); err != nil || len(g.Coordinates) < 2 {
		return 0, 0, false
	}
	return g.Coordinates[0], g.Coordinates[1], true
}
