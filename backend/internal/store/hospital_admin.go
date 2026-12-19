package store

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// ---- Types ----------------------------------------------------------------

// HospitalManager is a user assigned (by an admin) to maintain one hospital's
// record — its details, beds, facilities and staff. Mirrors OfficialAssignment.
type HospitalManager struct {
	ID           int       `json:"id"`
	UserID       string    `json:"userId"`
	UserName     string    `json:"userName,omitempty"`
	UserEmail    string    `json:"userEmail,omitempty"`
	HospitalID   int       `json:"hospitalId"`
	HospitalName string    `json:"hospitalName,omitempty"`
	DisplayLabel string    `json:"displayLabel"`
	CreatedAt    time.Time `json:"createdAt"`
}

// HospitalUpdateInput is the set of operational fields a hospital manager (or an
// admin) may edit. Identity fields — name, type, district — are intentionally
// excluded; those are admin-controlled and rarely change.
type HospitalUpdateInput struct {
	Phone         string
	Website       string
	Address       string
	TalukName     string
	BedsTotal     int
	BedsAvailable *int
	Is24h         bool
	IsEmergency   bool
	Specialties   []string
	Accreditation []string
	Facilities    []HospitalFacilityGroup
	Staff         []HospitalStaff
	// Richer operational profile (esp. district-HQ hospitals).
	BedWards      []HospitalBedWard
	Treatments    []string
	OpdHours      string
	VisitingHours string
}

// ErrManagerExists is returned when the user already manages the hospital.
var ErrManagerExists = errors.New("user already manages this hospital")

// ---- Manager assignment ---------------------------------------------------

// AssignManager assigns a user to steward a hospital and grants the
// 'hospital_manager' role (idempotent). Runs in a transaction.
func (s *HospitalStore) AssignManager(ctx context.Context, hospitalID int, userID, label, createdBy string) (*HospitalManager, error) {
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
		INSERT INTO hospital_manager_assignments (hospital_id, user_id, display_label, created_by)
		VALUES ($1, $2, $3, $4)
		RETURNING id`,
		hospitalID, userID, label, createdByArg).Scan(&id)
	if err != nil {
		if strings.Contains(err.Error(), "idx_hosp_mgr_unique") || strings.Contains(err.Error(), "duplicate") {
			return nil, ErrManagerExists
		}
		if strings.Contains(err.Error(), "foreign key") || strings.Contains(err.Error(), "violates") {
			return nil, ErrNotFound
		}
		return nil, err
	}

	if _, err := tx.Exec(ctx, `
		INSERT INTO user_roles (user_id, role_id)
		SELECT $1, id FROM roles WHERE name = 'hospital_manager'
		ON CONFLICT DO NOTHING`, userID); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.getManager(ctx, id)
}

// RevokeManager deactivates an assignment and drops the 'hospital_manager' role
// when the user no longer stewards any hospital.
func (s *HospitalStore) RevokeManager(ctx context.Context, assignmentID int) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	var userID string
	err = tx.QueryRow(ctx, `
		UPDATE hospital_manager_assignments SET active = FALSE, revoked_at = now()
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
		`SELECT COUNT(*) FROM hospital_manager_assignments WHERE user_id = $1 AND active`, userID).Scan(&remaining); err != nil {
		return err
	}
	if remaining == 0 {
		if _, err := tx.Exec(ctx, `
			DELETE FROM user_roles WHERE user_id = $1
			AND role_id = (SELECT id FROM roles WHERE name = 'hospital_manager')`, userID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

const managerSelect = `
	SELECT m.id, m.user_id::text, COALESCE(u.display_name,''), COALESCE(u.email,''),
	       m.hospital_id, COALESCE(h.name,''), COALESCE(m.display_label,''), m.created_at
	FROM hospital_manager_assignments m
	JOIN users u ON u.id = m.user_id
	LEFT JOIN hospitals h ON h.id = m.hospital_id`

func (s *HospitalStore) getManager(ctx context.Context, id int) (*HospitalManager, error) {
	var m HospitalManager
	err := s.pool.QueryRow(ctx, managerSelect+` WHERE m.id = $1`, id).Scan(
		&m.ID, &m.UserID, &m.UserName, &m.UserEmail, &m.HospitalID, &m.HospitalName, &m.DisplayLabel, &m.CreatedAt)
	if err != nil {
		return nil, err
	}
	return &m, nil
}

// ListManagers returns the active stewards of one hospital.
func (s *HospitalStore) ListManagers(ctx context.Context, hospitalID int) ([]HospitalManager, error) {
	rows, err := s.pool.Query(ctx, managerSelect+` WHERE m.active AND m.hospital_id = $1 ORDER BY m.created_at DESC`, hospitalID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []HospitalManager{}
	for rows.Next() {
		var m HospitalManager
		if err := rows.Scan(&m.ID, &m.UserID, &m.UserName, &m.UserEmail, &m.HospitalID, &m.HospitalName, &m.DisplayLabel, &m.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// ListManagedByUser returns the hospitals (as cards) a user actively stewards.
func (s *HospitalStore) ListManagedByUser(ctx context.Context, userID string) ([]Hospital, error) {
	rows, err := s.pool.Query(ctx, `SELECT `+hospitalCols+`
		FROM hospitals
		WHERE id IN (SELECT hospital_id FROM hospital_manager_assignments WHERE user_id = $1 AND active)
		ORDER BY name`, userID)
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

// ManagerAssignmentDistrict returns the district id of the hospital a manager
// assignment belongs to (0 if not found / no district) — used to scope a district
// officer's right to revoke managers in their district.
func (s *HospitalStore) ManagerAssignmentDistrict(ctx context.Context, assignmentID int) (int, error) {
	var did *int
	err := s.pool.QueryRow(ctx, `
		SELECT h.district_id FROM hospital_manager_assignments m
		JOIN hospitals h ON h.id = m.hospital_id
		WHERE m.id = $1`, assignmentID).Scan(&did)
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

// CanManage reports whether the user actively stewards the given hospital.
func (s *HospitalStore) CanManage(ctx context.Context, hospitalID int, userID string) (bool, error) {
	if userID == "" {
		return false, nil
	}
	var ok bool
	err := s.pool.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM hospital_manager_assignments
			WHERE hospital_id = $1 AND user_id = $2 AND active
		)`, hospitalID, userID).Scan(&ok)
	return ok, err
}

// ---- Update ---------------------------------------------------------------

// Update writes the editable operational fields of a hospital, stamps updated_at,
// and records the editor's display name. Returns the refreshed detail (nil if the
// hospital does not exist). Authorization is enforced by the caller.
func (s *HospitalStore) Update(ctx context.Context, hospitalID int, in HospitalUpdateInput, editorUserID string) (*HospitalDetail, error) {
	facilitiesJSON, err := json.Marshal(nonNilFacilities(in.Facilities))
	if err != nil {
		return nil, err
	}
	staffJSON, err := json.Marshal(nonNilStaff(in.Staff))
	if err != nil {
		return nil, err
	}
	bedWardsJSON, err := json.Marshal(nonNilWards(in.BedWards))
	if err != nil {
		return nil, err
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE hospitals SET
			phone = $2, website = $3, address = $4, taluk_name = $5,
			beds_total = $6, beds_available = $7, is_24h = $8, is_emergency = $9,
			specialties = $10, accreditation = $11,
			facilities = $12::jsonb, staff = $13::jsonb,
			bed_wards = $14::jsonb, treatments = $15, opd_hours = $16, visiting_hours = $17,
			updated_at = now(),
			-- Stamp the bed-freshness clock whenever availability is (re)reported.
			beds_updated_at = CASE WHEN $7::int IS NOT NULL THEN now() ELSE beds_updated_at END,
			updated_by_name = COALESCE((SELECT display_name FROM users WHERE id = $18::uuid), updated_by_name)
		WHERE id = $1`,
		hospitalID, in.Phone, in.Website, in.Address, in.TalukName,
		in.BedsTotal, in.BedsAvailable, in.Is24h, in.IsEmergency,
		nonNilStrings(in.Specialties), nonNilStrings(in.Accreditation),
		string(facilitiesJSON), string(staffJSON),
		string(bedWardsJSON), nonNilStrings(in.Treatments), in.OpdHours, in.VisitingHours,
		editorUserID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, nil
	}
	return s.Get(ctx, hospitalID)
}

// ReportBedStatus is the lightweight operational check-in: a hospital manager
// (or a covering district/ministry user) reports the current number of
// available beds. It stamps beds_updated_at so the cockpit can show how fresh
// the figure is, without going through the full record-edit form. available is
// clamped to [0, beds_total]. Returns the refreshed detail, or (nil,nil) if the
// hospital does not exist.
func (s *HospitalStore) ReportBedStatus(ctx context.Context, hospitalID, available int, editorUserID string) (*HospitalDetail, error) {
	if available < 0 {
		available = 0
	}
	tag, err := s.pool.Exec(ctx, `
		UPDATE hospitals SET
			beds_available  = LEAST($2, beds_total),
			beds_updated_at = now(),
			updated_at      = now(),
			updated_by_name = COALESCE((SELECT display_name FROM users WHERE id = $3::uuid), updated_by_name)
		WHERE id = $1`,
		hospitalID, available, editorUserID)
	if err != nil {
		return nil, err
	}
	if tag.RowsAffected() == 0 {
		return nil, nil
	}
	return s.Get(ctx, hospitalID)
}

func nonNilStrings(v []string) []string {
	if v == nil {
		return []string{}
	}
	return v
}
func nonNilFacilities(v []HospitalFacilityGroup) []HospitalFacilityGroup {
	if v == nil {
		return []HospitalFacilityGroup{}
	}
	return v
}
func nonNilStaff(v []HospitalStaff) []HospitalStaff {
	if v == nil {
		return []HospitalStaff{}
	}
	return v
}
func nonNilWards(v []HospitalBedWard) []HospitalBedWard {
	if v == nil {
		return []HospitalBedWard{}
	}
	return v
}
