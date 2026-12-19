package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed data/remaining-reference-2026-10-13.json
var remainingReferenceJSON []byte

type reviewedPosting struct {
	Name, Service, Designation, CurrentPosting, DepartmentSlug string
	BatchYear                                                  int
	SourceURL, CheckedOn, AsOf, ReviewStatus, Note             string
}

type remainingReferenceSnapshot struct {
	Version, CheckedOn string
	Sources            []referenceSource
	Parliament         []struct {
		PCNumber                             int
		Constituency, Name, Party, SourceURL string
	}
	CivilIdentities []reviewedPosting
	Officers        []reviewedPosting
}

func loadRemainingReferenceSnapshot() (remainingReferenceSnapshot, error) {
	var s remainingReferenceSnapshot
	err := json.Unmarshal(remainingReferenceJSON, &s)
	if err != nil {
		return s, err
	}
	seen := map[int]bool{}
	for _, m := range s.Parliament {
		if m.PCNumber < 1 || m.PCNumber > 39 || seen[m.PCNumber] || m.Name == "" || m.Party == "" {
			return s, fmt.Errorf("invalid Parliament snapshot")
		}
		seen[m.PCNumber] = true
	}
	if len(seen) != 39 || len(s.Officers) < 12 || s.CheckedOn != "2026-10-13" {
		return s, fmt.Errorf("incomplete remaining reference snapshot")
	}
	return s, nil
}

// This migration is independent of v1, so installations that already applied
// that version receive the second review exactly once as well.
func ApplyRemainingReferenceRefresh(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	s, err := loadRemainingReferenceSnapshot()
	if err != nil {
		return false, err
	}
	return applyRemainingReferenceRefresh(ctx, pool, s)
}

func applyRemainingReferenceRefresh(ctx context.Context, pool *pgxpool.Pool, s remainingReferenceSnapshot) (bool, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(20261013,1)`); err != nil {
		return false, err
	}
	var exists bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reference_data_refreshes WHERE version=$1)`, s.Version).Scan(&exists); err != nil {
		return false, err
	}
	if exists {
		return false, tx.Commit(ctx)
	}
	if err = applyRemainingReferenceSnapshot(ctx, tx, s); err != nil {
		return false, err
	}
	data, _ := json.Marshal(s.Sources)
	if _, err = tx.Exec(ctx, `INSERT INTO reference_data_refreshes(version,checked_on,sources) VALUES($1,$2::date,$3)`, s.Version, s.CheckedOn, data); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

func applyRemainingReferenceSnapshot(ctx context.Context, tx pgx.Tx, s remainingReferenceSnapshot) error {
	// Add evidence to postings populated by the first review. These labels
	// describe the source's claim, not a blanket verification of the full cadre.
	if _, err := tx.Exec(ctx, `UPDATE ais_officers a SET posting_source_url=CASE WHEN c.district='Theni' THEN 'https://theni.nic.in/whos-who/' ELSE 'https://www.tn.gov.in/district_collector.php' END,posting_checked_on=$1,posting_review_status='directory-reported',posting_note='District collector directory reviewed; appointment date not supplied.' FROM district_collectors c WHERE c.officer_id=a.id AND a.current_posting LIKE '%' || c.district || '%'`, s.CheckedOn); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE ais_officers a SET posting_source_url='https://www.tn.gov.in/secret_to_govt.php',posting_checked_on=$1,posting_review_status='directory-reported',posting_note='Secretariat directory reviewed; some entries lag recent transfers.' FROM officer_assignments oa JOIN org_members om ON oa.target_type='org_member' AND oa.target_id=om.id WHERE oa.officer_id=a.id AND om.level='Secretary' AND a.designation LIKE '%' || om.designation || '%' AND a.posting_source_url=''`, s.CheckedOn); err != nil {
		return err
	}
	for _, m := range s.Parliament {
		tag, err := tx.Exec(ctx, `UPDATE parliamentary_constituencies SET mp_name=$2,mp_party=$3,mp_source=$4,updated_at=now() WHERE pc_number=$1`, m.PCNumber, m.Name, m.Party, m.SourceURL)
		if err != nil {
			return err
		}
		if tag.RowsAffected() != 1 {
			return fmt.Errorf("missing parliamentary constituency %d", m.PCNumber)
		}
	}
	identities := map[string][]int{}
	rows, err := tx.Query(ctx, `SELECT id,name,service FROM ais_officers`)
	if err != nil {
		return err
	}
	for rows.Next() {
		var id int
		var name, service string
		if err = rows.Scan(&id, &name, &service); err != nil {
			rows.Close()
			return err
		}
		k := service + ":" + referenceOfficerKey(name)
		identities[k] = append(identities[k], id)
	}
	err = rows.Err()
	rows.Close()
	if err != nil {
		return err
	}
	// The January civil lists establish identity and batch only. They are not
	// evidence of October postings or active-service status; insert no new people.
	civilKeys := map[string]int{}
	for _, o := range s.CivilIdentities {
		civilKeys[o.Service+":"+referenceOfficerKey(o.Name)]++
	}
	for _, o := range s.CivilIdentities {
		if civilKeys[o.Service+":"+referenceOfficerKey(o.Name)] != 1 {
			continue
		}
		ids := identities[o.Service+":"+referenceOfficerKey(o.Name)]
		if len(ids) == 1 {
			if _, err = tx.Exec(ctx, `UPDATE ais_officers SET batch_year=$2 WHERE id=$1`, ids[0], o.BatchYear); err != nil {
				return err
			}
		}
	}
	for _, o := range s.Officers {
		ids := identities[o.Service+":"+referenceOfficerKey(o.Name)]
		if len(ids) > 1 {
			return fmt.Errorf("ambiguous %s officer %s", o.Service, o.Name)
		}
		var id int
		if len(ids) == 1 {
			id = ids[0]
		} else {
			if err = tx.QueryRow(ctx, `INSERT INTO ais_officers(name,service,batch_year,status) VALUES($1,$2,NULLIF($3,0),'Active') RETURNING id`, o.Name, o.Service, o.BatchYear).Scan(&id); err != nil {
				return err
			}
		}
		if _, err = tx.Exec(ctx, `UPDATE ais_officers SET designation=$2,current_posting=$3,department_slug=$4,level='',batch_year=COALESCE(NULLIF($5,0),batch_year),posting_source_url=$6,posting_checked_on=$7,posting_as_of=$8,posting_review_status=$9,posting_note=$10,updated_at=now() WHERE id=$1`, id, o.Designation, o.CurrentPosting, o.DepartmentSlug, o.BatchYear, o.SourceURL, o.CheckedOn, o.AsOf, o.ReviewStatus, o.Note); err != nil {
			return err
		}
		// Populate the corresponding department head card as well as the AIS
		// directory. The source identifies these exact offices, not all HODs.
		pattern := ""
		if o.Service == "IPS" && referenceOfficerKey(o.Name) == referenceOfficerKey("Mahesh Kumar Aggarwal") {
			pattern = "%Head of Police Force%"
		}
		if o.Service == "IFS" && referenceOfficerKey(o.Name) == referenceOfficerKey("A. Udhayan") {
			pattern = "%Head of Forest Force%"
		}
		if pattern != "" {
			rows, err := tx.Query(ctx, `UPDATE org_members SET name=$1 WHERE department_id=(SELECT id FROM departments WHERE slug=$2) AND level='HOD' AND designation ILIKE $3 RETURNING id`, o.Name, o.DepartmentSlug, pattern)
			if err != nil {
				return err
			}
			var targets []int
			for rows.Next() {
				var target int
				if err = rows.Scan(&target); err != nil {
					rows.Close()
					return err
				}
				targets = append(targets, target)
			}
			err = rows.Err()
			rows.Close()
			if err != nil {
				return err
			}
			for _, target := range targets {
				if _, err = tx.Exec(ctx, `INSERT INTO officer_assignments(officer_id,target_type,target_id) VALUES($1,'org_member',$2) ON CONFLICT(target_type,target_id) DO UPDATE SET officer_id=EXCLUDED.officer_id,updated_at=now()`, id, target); err != nil {
					return err
				}
			}
		}
	}
	// The current police homepage names Mahesh Kumar Aggarwal as HoPF.
	if _, err = tx.Exec(ctx, `UPDATE ais_officers SET designation='',current_posting='',posting_source_url='https://www.police.tn.gov.in/digigov/infoServices/getDGPDtls',posting_checked_on=$1,posting_as_of='2026-10-12',posting_review_status='superseded',posting_note='The official police profile names Mahesh Kumar Aggarwal as Head of Police Force. This officer’s current posting remains unverified.' WHERE service='IPS' AND posting_source_url='' AND current_posting ILIKE '%head of police force%'`, s.CheckedOn); err != nil {
		return err
	}
	// Newer dated evidence supersedes earlier HoFF and Chief Wildlife Warden
	// titles. It does not establish the former holders' next jobs or retirement.
	if _, err = tx.Exec(ctx, `UPDATE ais_officers SET designation='',current_posting='',posting_source_url='https://cms.tn.gov.in/cms_migrated/document/press_release/pr091026_e_816.pdf',posting_checked_on=$1,posting_as_of='2026-10-08',posting_review_status='superseded',posting_note='The 8 October government release names A. Udhayan as Head of Forest Force and Rakesh Kumar Dogra as Chief Wildlife Warden. This officer’s current posting remains unverified.' WHERE service='IFS' AND posting_source_url='' AND (designation ILIKE '%head of forest%' OR designation ILIKE '%HoFF%' OR current_posting ILIKE '%head of forest%' OR current_posting ILIKE '%HoFF%' OR designation ILIKE '%chief wildlife warden%' OR current_posting ILIKE '%chief wildlife warden%')`, s.CheckedOn); err != nil {
		return err
	}
	return nil
}
