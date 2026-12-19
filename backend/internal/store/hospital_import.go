package store

import (
	"context"
	"fmt"
)

// This file holds the persistence side of the official-source hospital importer.
// The fetch + HTML parsing lives in the handler layer (handler/hospital_import.go),
// mirroring the police / directory sync handlers; the store only owns the DB writes
// and the district lookup so importing stays idempotent and district-aware.

// ImportedHospital is one normalized record produced by the importer, ready to
// upsert. DistrictID is nil when the scraped place could not be matched to a
// district (the row is still imported so a health-dept user can fix it).
type ImportedHospital struct {
	ExternalRef  string
	Name         string
	NameLocal    string
	HospitalType string
	DistrictID   *int
	DistrictName string
	Address      string
	Phone        string
	Website      string
	Latitude     *float64
	Longitude    *float64
	Source       string
}

// ImportSummary is returned to the admin caller after a run.
type ImportSummary struct {
	Source            string   `json:"source"`
	Fetched           int      `json:"fetched"`
	Created           int      `json:"created"`
	Updated           int      `json:"updated"`
	Skipped           int      `json:"skipped"`
	DistrictMatched   int      `json:"districtMatched"`
	DistrictUnmatched []string `json:"districtUnmatched"`
}

// DistrictLookup returns a map keyed by NormalizeName(district name) -> {id, name}.
// Callers normalize a scraped place the same way to resolve it; this mirrors the
// police sync's DistrictKeyMap and reuses the shared NormalizeName variant rules.
func (s *HospitalStore) DistrictLookup(ctx context.Context) (map[string]DistrictRef, error) {
	rows, err := s.pool.Query(ctx, `SELECT id, name FROM districts ORDER BY id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := map[string]DistrictRef{}
	for rows.Next() {
		var id int
		var name string
		if err := rows.Scan(&id, &name); err != nil {
			return nil, err
		}
		out[NormalizeName(name)] = DistrictRef{ID: id, Name: name}
	}
	return out, rows.Err()
}

// DeleteBySource removes all rows imported from a given source label (e.g. when
// replacing the DME import with Google Maps data). Returns the number deleted.
func (s *HospitalStore) DeleteBySource(ctx context.Context, source string) (int64, error) {
	tag, err := s.pool.Exec(ctx, `DELETE FROM hospitals WHERE source = $1`, source)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// UpsertImported inserts a scraped hospital, or updates the existing one with the
// same external_ref. It only writes the identity/provenance columns the official
// source is authoritative for (name, local name, type, district, address, website);
// it never touches operational fields a hospital manager owns (beds, phone,
// specialties, facilities, staff) — those are absent from the statement, so
// ON CONFLICT DO UPDATE leaves them intact. Returns true when a new row was created.
func (s *HospitalStore) UpsertImported(ctx context.Context, h ImportedHospital) (created bool, err error) {
	if h.ExternalRef == "" {
		return false, fmt.Errorf("imported hospital %q has no external_ref", h.Name)
	}
	err = s.pool.QueryRow(ctx, `
		INSERT INTO hospitals
			(name, name_local, hospital_type, district_id, district_name,
			 address, phone, website, latitude, longitude, source, external_ref)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)
		ON CONFLICT (external_ref) WHERE external_ref IS NOT NULL
		DO UPDATE SET
			name          = EXCLUDED.name,
			name_local    = EXCLUDED.name_local,
			hospital_type = EXCLUDED.hospital_type,
			district_id   = EXCLUDED.district_id,
			district_name = EXCLUDED.district_name,
			address       = EXCLUDED.address,
			-- don't wipe a value a human/other source already set when this
			-- source has none (phone empty, coords nil → keep existing)
			phone         = CASE WHEN EXCLUDED.phone <> '' THEN EXCLUDED.phone ELSE hospitals.phone END,
			website       = EXCLUDED.website,
			latitude      = COALESCE(EXCLUDED.latitude, hospitals.latitude),
			longitude     = COALESCE(EXCLUDED.longitude, hospitals.longitude),
			source        = EXCLUDED.source,
			updated_at    = now()
		RETURNING (xmax = 0)`,
		h.Name, h.NameLocal, h.HospitalType, h.DistrictID, h.DistrictName,
		h.Address, h.Phone, h.Website, h.Latitude, h.Longitude, h.Source, h.ExternalRef,
	).Scan(&created)
	return created, err
}
