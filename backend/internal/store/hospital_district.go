package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// District-scoped health officers sit between the statewide health_dept role and
// the per-hospital manager: an officer maintains every hospital in their assigned
// district. This mirrors hospital_manager assignment, keyed on district instead of
// a single hospital. The role granted is 'health_district'.

type HospitalDistrictOfficer struct {
	ID           int       `json:"id"`
	UserID       string    `json:"userId"`
	UserName     string    `json:"userName,omitempty"`
	UserEmail    string    `json:"userEmail,omitempty"`
	DistrictID   int       `json:"districtId"`
	DistrictName string    `json:"districtName,omitempty"`
	DisplayLabel string    `json:"displayLabel"`
	CreatedAt    time.Time `json:"createdAt"`
}

// AssignDistrictOfficer assigns a user to maintain a district's hospitals and grants
// the 'health_district' role (idempotent).
func (s *HospitalStore) AssignDistrictOfficer(ctx context.Context, districtID int, userID, label, createdBy string) (*HospitalDistrictOfficer, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	var createdByArg any
	if createdBy != "" {
		createdByArg = createdBy
	}

	var id int
	err = tx.QueryRow(ctx, `
		INSERT INTO hospital_district_assignments (district_id, user_id, display_label, created_by)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		districtID, userID, label, createdByArg).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "idx_hosp_dist_unique") || strings.Contains(err.Error(), "duplicate") {
			return nil, ErrManagerExists
		}
		if strings.Contains(err.Error(), "foreign key") || strings.Contains(err.Error(), "violates") {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = 'health_district'
		ON CONFLICT DO NOTHING`, userID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.getDistrictOfficer(ctx, id)
}

// RevokeDistrictOfficer deactivates an assignment and drops the 'health_district'
// role when the user no longer covers any district.
func (s *HospitalStore) RevokeDistrictOfficer(ctx context.Context, assignmentID int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
		UPDATE hospital_district_assignments SET active = FALSE, revoked_at = now()
		WHERE id = $1 AND active
		RETURNING user_id`, assignmentID).Scan(&userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrNotFound
		}
		return err
	}
	var remaining int
	if err := tx.QueryRow(ctx,
		`SELECT COUNT(*) FROM hospital_district_assignments WHERE user_id = $1 AND active`, userID).Scan(&remaining); err != nil {
		return err
	}
	if remaining == 0 {
		if _, err := tx.Exec(ctx, `
			DELETE FROM user_roles WHERE user_id = $1
			AND role_id = (SELECT id FROM roles WHERE name = 'health_district')`, userID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

const districtOfficerSelect = `
	SELECT a.id, a.user_id::text, COALESCE(u.display_name,''), COALESCE(u.email,''),
	       a.district_id, COALESCE(d.name,''), COALESCE(a.display_label,''), a.created_at
	FROM hospital_district_assignments a
	JOIN users u ON u.id = a.user_id
	LEFT JOIN districts d ON d.id = a.district_id`

func (s *HospitalStore) getDistrictOfficer(ctx context.Context, id int) (*HospitalDistrictOfficer, error) {
	var o HospitalDistrictOfficer
	err := s.pool.QueryRow(ctx, districtOfficerSelect+` WHERE a.id = $1`, id).Scan(
		&o.ID, &o.UserID, &o.UserName, &o.UserEmail, &o.DistrictID, &o.DistrictName, &o.DisplayLabel, &o.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &o, nil
}

// ListDistrictOfficers returns the active officers for one district.
func (s *HospitalStore) ListDistrictOfficers(ctx context.Context, districtID int) ([]HospitalDistrictOfficer, error) {
	rows, err := s.pool.Query(ctx, districtOfficerSelect+` WHERE a.active AND a.district_id = $1 ORDER BY a.created_at DESC`, districtID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HospitalDistrictOfficer{}
	for rows.Next() {
		var o HospitalDistrictOfficer
		if err := rows.Scan(&o.ID, &o.UserID, &o.UserName, &o.UserEmail, &o.DistrictID, &o.DistrictName, &o.DisplayLabel, &o.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, o)
	}
	return out, rows.Err()
}

// CanManageDistrict reports whether the user is an active officer for the district.
func (s *HospitalStore) CanManageDistrict(ctx context.Context, userID string, districtID int) (bool, error) {
	if userID == "" || districtID == 0 {
		return false, nil
	}
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM hospital_district_assignments
			WHERE district_id = $1 AND user_id = $2 AND active
		)`, districtID, userID).Scan(&ok)
	return ok, err
}

// ListHospitalsForDistrictOfficer returns the hospitals (cards) in every district
// the user is an active officer for.
func (s *HospitalStore) ListHospitalsForDistrictOfficer(ctx context.Context, userID string) ([]Hospital, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+hospitalCols+`
		FROM hospitals
		WHERE district_id IN (SELECT district_id FROM hospital_district_assignments WHERE user_id = $1 AND active)
		ORDER BY is_district_head DESC, name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Hospital{}
	for rows.Next() {
		h, err := scanHospital(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

// DistrictsForOfficer returns the districts a user is an active officer for.
// It reuses DistrictRef from spatial.go (same package).
func (s *HospitalStore) DistrictsForOfficer(ctx context.Context, userID string) ([]DistrictRef, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.name, COALESCE(d.lgd_code, 0)
		FROM hospital_district_assignments a
		JOIN districts d ON d.id = a.district_id
		WHERE a.user_id = $1 AND a.active
		ORDER BY d.name`, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []DistrictRef{}
	for rows.Next() {
		var dr DistrictRef
		if err := rows.Scan(&dr.ID, &dr.Name, &dr.LGD); err != nil {
			return nil, err
		}
		out = append(out, dr)
	}
	return out, rows.Err()
}

// HospitalDistrictID returns a hospital's district id (0 if none / not found) —
// used to authorize a district officer's edit.
func (s *HospitalStore) HospitalDistrictID(ctx context.Context, hospitalID int) (int, error) {
	var did *int
	err := s.pool.QueryRow(ctx, `SELECT district_id FROM hospitals WHERE id = $1`, hospitalID).Scan(&did)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return 0, nil
		}
		return 0, err
	}
	if did == nil {
		return 0, nil
	}
	return *did, nil
}
