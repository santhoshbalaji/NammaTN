package store

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LocationResult is the resolved jurisdiction for a lat/lon point.
// Revenue fields (district/taluk/village) and the election AC field are
// populated independently — a point always falls in exactly one AC and at most
// one revenue-village boundary polygon (which implies its taluk and district).
type LocationResult struct {
	DistrictID               *int   `json:"districtId"`
	DistrictName             string `json:"districtName"`
	TalukID                  *int   `json:"talukId"`
	TalukName                string `json:"talukName"`
	VillageID                *int   `json:"villageId"`
	VillageName              string `json:"villageName"`
	AssemblyConstituencyID   *int   `json:"assemblyConstituencyId"`
	AssemblyConstituencyName string `json:"assemblyConstituencyName"`
	// Urban local-body hierarchy: the ULB containing the point and, where the
	// TNGIS ward layers map it, the exact ward within it. Both nil/empty for
	// rural points — the revenue village above is the finest unit there.
	WardID        *int   `json:"wardId"`
	WardName      string `json:"wardName"` // "Ward 52"
	WardZone      string `json:"wardZone"` // corporation zone, e.g. "Central Zone-III"
	LocalBodyID   *int   `json:"localBodyId"`
	LocalBodyName string `json:"localBodyName"`
	LocalBodyKind string `json:"localBodyKind"` // corporation | municipality | town_panchayat
}

type LocationStore struct {
	pool *pgxpool.Pool
}

func NewLocationStore(pool *pgxpool.Pool) *LocationStore {
	return &LocationStore{pool: pool}
}

// ResolveLocation performs PostGIS point-in-polygon lookups against the geometry
// columns populated by the TNGIS WFS sync. Two independent hierarchies are queried:
//
//   - Revenue: village (most precise) → taluk → district fallback
//   - Election: assembly constituency (independent of revenue boundaries)
//
// Both run for every call; a point can resolve fully in one hierarchy and not at all
// in the other (e.g. before villages are synced). Returns an empty (non-nil) result
// when no geometry matches — the caller shows a friendly fallback.
//
// Coordinates follow the PostGIS convention: longitude = x, latitude = y.
func (s *LocationStore) ResolveLocation(ctx context.Context, lat, lon float64) (*LocationResult, error) {
	var r LocationResult

	// Revenue hierarchy: village → taluk → district.
	if err := s.resolveRevenue(ctx, lat, lon, &r); err != nil {
		return nil, err
	}

	// Assembly constituency (election boundary, independent of revenue hierarchy).
	var acID int
	if err := s.pool.QueryRow(ctx, `
		SELECT id, name FROM assembly_constituencies
		WHERE geom IS NOT NULL
		  AND ST_Within(ST_SetSRID(ST_MakePoint($1, $2), 4326), geom)
		LIMIT 1`, lon, lat).Scan(&acID, &r.AssemblyConstituencyName); err == nil {
		r.AssemblyConstituencyID = &acID
	} else if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}

	// Urban local-body hierarchy: ward (finest, where mapped) → containing ULB.
	if err := s.resolveLocalBody(ctx, lat, lon, &r); err != nil {
		return nil, err
	}

	return &r, nil
}

// resolveLocalBody fills the ward + ULB fields from the local_bodies registry
// (populated by the TNGIS ward snapshot / ULB sync). A ward hit implies its
// parent ULB; a point outside every mapped ward may still fall inside a ULB
// outline (a town whose wards TNGIS doesn't carry). Rural points match nothing.
func (s *LocationStore) resolveLocalBody(ctx context.Context, lat, lon float64, r *LocationResult) error {
	var wardID, lbID int
	var lbName, lbKind string
	err := s.pool.QueryRow(ctx, `
		SELECT w.id, w.name, COALESCE(w.zone_label, ''), COALESCE(p.id, 0), COALESCE(p.name, ''), COALESCE(p.kind, '')
		FROM local_bodies w
		LEFT JOIN local_bodies p ON p.id = w.parent_id
		WHERE w.kind = 'ward' AND w.active AND w.geom IS NOT NULL
		  AND ST_Within(ST_SetSRID(ST_MakePoint($1, $2), 4326), w.geom)
		LIMIT 1`, lon, lat).Scan(&wardID, &r.WardName, &r.WardZone, &lbID, &lbName, &lbKind)
	if err == nil {
		r.WardID = &wardID
		if lbID > 0 {
			r.LocalBodyID, r.LocalBodyName, r.LocalBodyKind = &lbID, lbName, lbKind
		}
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	err = s.pool.QueryRow(ctx, `
		SELECT id, name, kind FROM local_bodies
		WHERE kind <> 'ward' AND active AND geom IS NOT NULL
		  AND ST_Within(ST_SetSRID(ST_MakePoint($1, $2), 4326), geom)
		ORDER BY id LIMIT 1`, lon, lat).Scan(&lbID, &lbName, &lbKind)
	if err == nil {
		r.LocalBodyID, r.LocalBodyName, r.LocalBodyKind = &lbID, lbName, lbKind
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	return nil
}

func (s *LocationStore) resolveRevenue(ctx context.Context, lat, lon float64, r *LocationResult) error {
	// Village-level (most precise).
	err := s.pool.QueryRow(ctx, `
		SELECT v.id, v.name, t.id, t.name, d.id, d.name
		FROM villages v
		JOIN taluks   t ON t.id = v.taluk_id
		JOIN districts d ON d.id = v.district_id
		WHERE v.geom IS NOT NULL
		  AND ST_Within(ST_SetSRID(ST_MakePoint($1, $2), 4326), v.geom)
		LIMIT 1`, lon, lat).Scan(
		&r.VillageID, &r.VillageName,
		&r.TalukID, &r.TalukName,
		&r.DistrictID, &r.DistrictName)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	// Taluk-level fallback.
	err = s.pool.QueryRow(ctx, `
		SELECT t.id, t.name, d.id, d.name
		FROM taluks   t
		JOIN districts d ON d.id = t.district_id
		WHERE t.geom IS NOT NULL
		  AND ST_Within(ST_SetSRID(ST_MakePoint($1, $2), 4326), t.geom)
		LIMIT 1`, lon, lat).Scan(
		&r.TalukID, &r.TalukName,
		&r.DistrictID, &r.DistrictName)
	if err == nil {
		return nil
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return err
	}

	// District-level fallback.
	err = s.pool.QueryRow(ctx, `
		SELECT d.id, d.name
		FROM districts d
		WHERE d.geom IS NOT NULL
		  AND ST_Within(ST_SetSRID(ST_MakePoint($1, $2), 4326), d.geom)
		LIMIT 1`, lon, lat).Scan(
		&r.DistrictID, &r.DistrictName)
	if err == nil || errors.Is(err, pgx.ErrNoRows) {
		return nil
	}
	return err
}
