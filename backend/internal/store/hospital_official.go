package store

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
)

// Hospitals come ONLY from official government sources: the TNGIS
// all_health_facilities layer (Government of Tamil Nadu; national facility
// IDs), applied from the reviewed spatial snapshot; the Directorate of
// Medical Education's list (ImportDME); and records the Health Department's
// own staff create or edit in the Health Portal. A Google Maps
// import once added ~800 facilities, every phone number and most addresses;
// it is gone, and ApplyOfficialSourcesOnce removes what it left behind.

// OfficialHospitalsVersion records the one-time clean-up.
const OfficialHospitalsVersion = "hospitals-official-sources-only-2026-11-25"

// officialHospitalSourceURL is the TNGIS layer the facilities come from.
const officialHospitalSourceURL = "https://tngis.tn.gov.in/tngismaps/wfs?service=WFS&version=1.0.0&request=GetFeature&typeName=generic_viewer%3Aall_health_facilities"

// OfficialHospitalsResult reports ApplyOfficialSourcesOnce.
type OfficialHospitalsResult struct {
	Removed         int      `json:"removed"`
	IssuesUnlinked  int      `json:"issuesUnlinked"`
	DetailsCleared  int      `json:"detailsCleared"`
	DistrictHeads   int      `json:"districtHeads"`
	KeptForManagers []string `json:"keptForManagers,omitempty"`
}

// ApplyOfficialSourcesOnce, in one transaction and once per database:
//   - deletes every hospital that no official source lists (not linked to a
//     TNGIS facility, not from DME, not created by Health Department staff), unlinking any
//     citizen issue from it first; a facility with an active hospital manager
//     is kept and reported instead;
//   - clears the phone numbers and addresses the Google import wrote on
//     official facilities that no staff member has edited;
//   - re-picks each district's headquarters hospital from the official
//     records (a medical college hospital, else the district hospital).
//
// It returns nil when already applied, and refuses to run before the
// official facilities are in the database.
func (s *HospitalStore) ApplyOfficialSourcesOnce(ctx context.Context) (*OfficialHospitalsResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS reference_data_refreshes (version TEXT PRIMARY KEY, checked_on DATE NOT NULL, sources JSONB NOT NULL, applied_at TIMESTAMPTZ NOT NULL DEFAULT now());
		CREATE TABLE IF NOT EXISTS hospital_source_links (source_key TEXT PRIMARY KEY, hospital_id INTEGER NOT NULL REFERENCES hospitals(id) ON DELETE CASCADE)`); err != nil {
		return nil, err
	}
	var done bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reference_data_refreshes WHERE version = $1)`, OfficialHospitalsVersion).Scan(&done); err != nil || done {
		return nil, err
	}
	var official int
	if err := tx.QueryRow(ctx, `SELECT count(DISTINCT hospital_id) FROM hospital_source_links WHERE source_key LIKE 'tngis:%'`).Scan(&official); err != nil {
		return nil, err
	}
	if official == 0 {
		return nil, fmt.Errorf("the official TNGIS health facilities are not in the database yet")
	}

	res := &OfficialHospitalsResult{}
	rows, err := tx.Query(ctx, `
		SELECT h.id, h.name,
		       EXISTS (SELECT 1 FROM hospital_manager_assignments m WHERE m.hospital_id = h.id AND m.active)
		FROM hospitals h
		WHERE NOT EXISTS (SELECT 1 FROM hospital_source_links l WHERE l.hospital_id = h.id AND l.source_key LIKE 'tngis:%')
		  AND COALESCE(h.source, '') NOT IN ('Health Dept', 'TN DME')
		ORDER BY h.id`)
	if err != nil {
		return nil, err
	}
	var remove []int
	for rows.Next() {
		var id int
		var name string
		var managed bool
		if err := rows.Scan(&id, &name, &managed); err != nil {
			rows.Close()
			return nil, err
		}
		if managed {
			res.KeptForManagers = append(res.KeptForManagers, name)
			continue
		}
		remove = append(remove, id)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(remove) > 0 {
		ct, err := tx.Exec(ctx, `UPDATE issues SET hospital_id = NULL WHERE hospital_id = ANY($1::int[])`, remove)
		if err != nil {
			return nil, err
		}
		res.IssuesUnlinked = int(ct.RowsAffected())
		if ct, err = tx.Exec(ctx, `DELETE FROM hospitals WHERE id = ANY($1::int[])`, remove); err != nil {
			return nil, err
		}
		res.Removed = int(ct.RowsAffected())
	}

	ct, err := tx.Exec(ctx, `
		UPDATE hospitals SET phone = '', address = '', updated_at = now()
		WHERE (phone <> '' OR address <> '')
		  AND updated_by_name = '' AND beds_updated_at IS NULL
		  AND COALESCE(source, '') <> 'Health Dept'`)
	if err != nil {
		return nil, err
	}
	res.DetailsCleared = int(ct.RowsAffected())

	if res.DistrictHeads, err = pickDistrictHeads(ctx, tx); err != nil {
		return nil, err
	}

	sources, _ := json.Marshal([]map[string]string{{"url": officialHospitalSourceURL}})
	if _, err := tx.Exec(ctx, `INSERT INTO reference_data_refreshes (version, checked_on, sources) VALUES ($1, CURRENT_DATE, $2) ON CONFLICT (version) DO NOTHING`, OfficialHospitalsVersion, sources); err != nil {
		return nil, err
	}
	return res, tx.Commit(ctx)
}

// pickDistrictHeads marks one headquarters hospital per district from the
// official records: a medical college hospital, else the district hospital.
// Among several, an ESI hospital (central insurance, not the state's apex)
// comes last, and one named after the district or a General Hospital
// (Chennai's Rajiv Gandhi GGH) comes first.
func pickDistrictHeads(ctx context.Context, tx pgx.Tx) (int, error) {
	if _, err := tx.Exec(ctx, `UPDATE hospitals SET is_district_head = FALSE WHERE is_district_head`); err != nil {
		return 0, err
	}
	ct, err := tx.Exec(ctx, `
		WITH ranked AS (
			SELECT h.id, ROW_NUMBER() OVER (
				PARTITION BY h.district_id
				ORDER BY CASE h.hospital_type WHEN 'Medical College' THEN 0 ELSE 1 END,
				         CASE WHEN upper(h.name) ~ '\mESI\M' THEN 1 ELSE 0 END,
				         CASE WHEN regexp_replace(upper(h.name), '[^A-Z]', '', 'g') LIKE '%' || regexp_replace(upper(d.name), '[^A-Z]', '', 'g') || '%'
				                OR upper(h.name) LIKE '%GENERAL HOSPITAL%' THEN 0 ELSE 1 END,
				         h.id
			) AS rn
			FROM hospitals h JOIN districts d ON d.id = h.district_id
			WHERE h.hospital_type IN ('Medical College', 'District')
		)
		UPDATE hospitals h SET is_district_head = TRUE FROM ranked r WHERE h.id = r.id AND r.rn = 1`)
	if err != nil {
		return 0, err
	}
	return int(ct.RowsAffected()), nil
}

// OfficialHospitalsRestoreVersion records the one-time repair after the
// clean-up above.
const OfficialHospitalsRestoreVersion = "hospitals-official-restore-2026-11-25"

// OfficialRestoreResult reports RestoreOfficialFacilitiesOnce.
type OfficialRestoreResult struct {
	Restored      []string `json:"restored"`
	DistrictHeads int      `json:"districtHeads"`
}

// RestoreOfficialFacilitiesOnce re-adds, once per database, the official
// TNGIS facilities whose source link had been lost (Coimbatore, Tirunelveli
// and Kilpauk Medical College Hospitals: the snapshot had matched them to
// Google rows that the Google import later merged away), so the clean-up
// removed them. It then re-picks the headquarters hospitals. Once only, so a
// facility an admin later deletes stays deleted and a headquarters an admin
// sets stays set.
func (s *HospitalStore) RestoreOfficialFacilitiesOnce(ctx context.Context) (*OfficialRestoreResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS reference_data_refreshes (version TEXT PRIMARY KEY, checked_on DATE NOT NULL, sources JSONB NOT NULL, applied_at TIMESTAMPTZ NOT NULL DEFAULT now());
		CREATE TABLE IF NOT EXISTS hospital_source_links (source_key TEXT PRIMARY KEY, hospital_id INTEGER NOT NULL REFERENCES hospitals(id) ON DELETE CASCADE)`); err != nil {
		return nil, err
	}
	var done bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reference_data_refreshes WHERE version = $1)`, OfficialHospitalsRestoreVersion).Scan(&done); err != nil || done {
		return nil, err
	}
	linked := map[string]bool{}
	rows, err := tx.Query(ctx, `SELECT source_key FROM hospital_source_links WHERE source_key LIKE 'tngis:%'`)
	if err != nil {
		return nil, err
	}
	for rows.Next() {
		var k string
		if err := rows.Scan(&k); err != nil {
			rows.Close()
			return nil, err
		}
		linked[k] = true
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	if len(linked) == 0 {
		return nil, fmt.Errorf("the official TNGIS health facilities are not in the database yet")
	}
	snap, err := loadReferenceSpatialSnapshot()
	if err != nil {
		return nil, err
	}
	res := &OfficialRestoreResult{Restored: []string{}}
	var missing []ImportedHospital
	for _, h := range snap.Hospitals {
		if !linked[h.ExternalRef] {
			h.Name = NormalizeFacilityName(h.Name) // as the boot clean-up spells it
			missing = append(missing, h)
			res.Restored = append(res.Restored, h.Name)
		}
	}
	if err := applyReviewedHospitals(ctx, tx, missing); err != nil {
		return nil, err
	}
	if res.DistrictHeads, err = pickDistrictHeads(ctx, tx); err != nil {
		return nil, err
	}
	sources, _ := json.Marshal([]map[string]string{{"url": officialHospitalSourceURL}})
	if _, err := tx.Exec(ctx, `INSERT INTO reference_data_refreshes (version, checked_on, sources) VALUES ($1, CURRENT_DATE, $2) ON CONFLICT (version) DO NOTHING`, OfficialHospitalsRestoreVersion, sources); err != nil {
		return nil, err
	}
	return res, tx.Commit(ctx)
}
