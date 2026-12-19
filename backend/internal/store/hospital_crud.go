package store

import "context"

// This file holds full master-list CRUD for the hospitals directory, used by the
// statewide health-department workspace (role health_dept) to curate records the
// importer produced: fix the type/district, merge duplicates by deleting strays,
// add bed counts, or add a facility by hand. Unlike the per-hospital manager
// Update (operational fields only), this writes identity fields too (name, type,
// district, district-head flag).

// HospitalWriteInput is the full editable record for create / full-update.
type HospitalWriteInput struct {
	Name           string
	NameLocal      string
	HospitalType   string
	DistrictID     *int
	TalukName      string
	Address        string
	Phone          string
	Website        string
	BedsTotal      int
	BedsAvailable  *int
	Is24h          bool
	IsEmergency    bool
	Specialties    []string
	Accreditation  []string
	Latitude       *float64
	Longitude      *float64
	IsDistrictHead bool
}

// Create inserts a new, human-authored hospital (source "Health Dept") and returns
// the full record. district_name is derived from district_id.
func (s *HospitalStore) Create(ctx context.Context, in HospitalWriteInput, editorUserID string) (*HospitalDetail, error) {
	var id int
	err := s.pool.QueryRow(ctx, `
		INSERT INTO hospitals
			(name, name_local, hospital_type, district_id, district_name, taluk_name,
			 address, phone, website, beds_total, beds_available, is_24h, is_emergency,
			 accreditation, specialties, latitude, longitude, is_district_head,
			 source, updated_by_name)
		VALUES ($1, $2, $3, $4, COALESCE((SELECT name FROM districts WHERE id = $4), ''), $5,
			 $6, $7, $8, $9, $10, $11, $12,
			 $13, $14, $15, $16, $17,
			 'Health Dept', COALESCE((SELECT display_name FROM users WHERE id = $18::uuid), ''))
		RETURNING id`,
		in.Name, in.NameLocal, in.HospitalType, in.DistrictID, in.TalukName,
		in.Address, in.Phone, in.Website, in.BedsTotal, in.BedsAvailable, in.Is24h, in.IsEmergency,
		nonNilStrings(in.Accreditation), nonNilStrings(in.Specialties), in.Latitude, in.Longitude, in.IsDistrictHead,
		editorUserID).Scan(&id)
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, id)
}

// UpdateFull rewrites every editable field of a hospital (identity + operational),
// re-deriving district_name from district_id. Returns nil,nil if no such hospital.
func (s *HospitalStore) UpdateFull(ctx context.Context, id int, in HospitalWriteInput, editorUserID string) (*HospitalDetail, error) {
	tag, err := s.pool.Exec(ctx, `
		UPDATE hospitals SET
			name = $2, name_local = $3, hospital_type = $4, district_id = $5,
			district_name = COALESCE((SELECT name FROM districts WHERE id = $5), ''),
			taluk_name = $6, address = $7, phone = $8, website = $9,
			beds_total = $10, beds_available = $11, is_24h = $12, is_emergency = $13,
			accreditation = $14, specialties = $15, latitude = $16, longitude = $17,
			is_district_head = $18, updated_at = now(),
			updated_by_name = COALESCE((SELECT display_name FROM users WHERE id = $19::uuid), updated_by_name)
		WHERE id = $1`,
		id, in.Name, in.NameLocal, in.HospitalType, in.DistrictID, in.TalukName,
		in.Address, in.Phone, in.Website, in.BedsTotal, in.BedsAvailable, in.Is24h, in.IsEmergency,
		nonNilStrings(in.Accreditation), nonNilStrings(in.Specialties), in.Latitude, in.Longitude,
		in.IsDistrictHead, editorUserID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, nil
	}
	return s.Get(ctx, id)
}

// Delete removes a hospital. issues.hospital_id has no FK constraint, so we null
// any references first to avoid dangling links, then delete. Returns false if the
// hospital did not exist.
func (s *HospitalStore) Delete(ctx context.Context, id int) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)

	if _, err := tx.Exec(ctx, `UPDATE issues SET hospital_id = NULL WHERE hospital_id = $1`, id); err != nil {
		return false, err
	}
	tag, err := tx.Exec(ctx, `DELETE FROM hospitals WHERE id = $1`, id)
	if err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return tag.RowsAffected() > 0, nil
}
