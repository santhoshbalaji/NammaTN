package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

//go:embed data/reference-2026-11-15.json
var novemberReferenceJSON []byte

// novemberReferenceSnapshot holds only the reviewed changes found on
// 15 November 2026 relative to the October snapshots (see
// docs/data-refresh/2026-11-change-list.md). Each change carries its old value
// and is applied as compare-and-set, so later administrator edits survive.
type novemberReferenceSnapshot struct {
	Version, CheckedOn string
	Baseline           []string
	Sources            []struct{ Key, URL, RetrievedOn, SHA256 string }
	Secretaries        []struct {
		Slug, Department, OldName, Name, Designation, SourceURL, Kind, IASIdentity string
	}
	IASPostings []struct {
		Name                                       string
		BatchYear                                  int
		OldPosting, Designation, CurrentPosting    string
		DepartmentSlug, SourceURL, CheckedOn, AsOf string
		ReviewStatus, Note                         string
	}
	IASSuperseded []struct {
		Name                                   string
		BatchYear                              int
		OldPosting, SourceURL, CheckedOn, Note string
	}
}

func loadNovemberReferenceSnapshot() (novemberReferenceSnapshot, error) {
	var s novemberReferenceSnapshot
	if err := json.Unmarshal(novemberReferenceJSON, &s); err != nil {
		return s, err
	}
	if s.Version != "reference-2026-11-15-v1" || s.CheckedOn != "2026-11-15" || len(s.Baseline) != 2 || len(s.Sources) < 13 {
		return s, fmt.Errorf("incomplete November reference snapshot")
	}
	for _, src := range s.Sources {
		if len(src.SHA256) != 64 || !strings.HasPrefix(src.URL, "https://") || src.RetrievedOn != s.CheckedOn {
			return s, fmt.Errorf("invalid source receipt %q", src.Key)
		}
	}
	for _, sec := range s.Secretaries {
		if sec.Slug == "" || sec.Name == "" || !strings.HasPrefix(sec.SourceURL, "https://www.tn.gov.in/") {
			return s, fmt.Errorf("invalid secretary change %q", sec.Slug)
		}
	}
	return s, nil
}

// ApplyNovemberReferenceRefresh applies the 15 November 2026 reviewed changes
// once, after the October versions. One transaction: a failure rolls back
// everything including the version marker, so the next boot retries.
func ApplyNovemberReferenceRefresh(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	s, err := loadNovemberReferenceSnapshot()
	if err != nil {
		return false, err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if _, err = tx.Exec(ctx, `SELECT pg_advisory_xact_lock(20261013,1)`); err != nil {
		return false, err
	}
	if _, err = tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS reference_data_refreshes (version TEXT PRIMARY KEY, checked_on DATE NOT NULL, sources JSONB NOT NULL, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return false, err
	}
	var exists, baseline bool
	if err = tx.QueryRow(ctx, `SELECT EXISTS(SELECT 1 FROM reference_data_refreshes WHERE version=$1), (SELECT count(*)=2 FROM reference_data_refreshes WHERE version=ANY($2))`, s.Version, s.Baseline).Scan(&exists, &baseline); err != nil {
		return false, err
	}
	if exists {
		return false, tx.Commit(ctx)
	}
	// Old values are only meaningful on top of the October versions.
	if !baseline {
		return false, fmt.Errorf("October reference versions not applied; %s deferred", s.Version)
	}
	if err = applyNovemberReferenceSnapshot(ctx, tx, s); err != nil {
		return false, err
	}
	sources, _ := json.Marshal(s.Sources)
	if _, err = tx.Exec(ctx, `INSERT INTO reference_data_refreshes(version,checked_on,sources) VALUES($1,$2::date,$3)`, s.Version, s.CheckedOn, sources); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}

func applyNovemberReferenceSnapshot(ctx context.Context, tx pgx.Tx, s novemberReferenceSnapshot) error {
	exec := func(sql string, args ...any) error { _, err := tx.Exec(ctx, sql, args...); return err }
	// IAS identities, resolved exactly as the October refresh does.
	iasID := func(name string) (int, error) {
		key := referenceOfficerKey(name)
		rows, err := tx.Query(ctx, `SELECT id,name,COALESCE(batch_year,0),sort_order FROM ais_officers WHERE service='IAS'`)
		if err != nil {
			return 0, err
		}
		var matches []referenceIASIdentity
		for rows.Next() {
			var m referenceIASIdentity
			if err = rows.Scan(&m.ID, &m.Name, &m.BatchYear, &m.SortOrder); err != nil {
				rows.Close()
				return 0, err
			}
			if referenceOfficerKey(m.Name) == key {
				matches = append(matches, m)
			}
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return 0, err
		}
		ids := referenceIASIdentityIDs(key, matches)
		if len(ids) != 1 {
			return 0, fmt.Errorf("IAS identity %q matched %d records", name, len(ids))
		}
		return ids[0], nil
	}

	for _, sec := range s.Secretaries {
		var orgID int
		var current string
		err := tx.QueryRow(ctx, `SELECT om.id,om.name FROM org_members om JOIN departments d ON d.id=om.department_id WHERE d.slug=$1 AND om.level='Secretary' AND om.designation <> 'Chief Secretary to Government' ORDER BY om.position,om.id LIMIT 1`, sec.Slug).Scan(&orgID, &current)
		if err == pgx.ErrNoRows {
			continue // card removed by an administrator
		}
		if err != nil {
			return err
		}
		if current != sec.OldName {
			continue // edited since October: keep the administrator's value
		}
		if err = exec(`UPDATE org_members SET name=$1,designation=$2,email=NULL,phone=NULL WHERE id=$3`, sec.Name, sec.Designation, orgID); err != nil {
			return err
		}
		if sec.Kind == "spelling" {
			continue // same incumbent; keep the existing officer link
		}
		if err = exec(`DELETE FROM officer_assignments WHERE target_type='org_member' AND target_id=$1`, orgID); err != nil {
			return err
		}
		if sec.IASIdentity == "" {
			continue
		}
		id, err := iasID(sec.IASIdentity)
		if err != nil {
			return err
		}
		if err = exec(`INSERT INTO officer_assignments(officer_id,target_type,target_id) VALUES($1,'org_member',$2) ON CONFLICT(target_type,target_id) DO UPDATE SET officer_id=EXCLUDED.officer_id,updated_at=now()`, id, orgID); err != nil {
			return err
		}
	}
	for _, p := range s.IASPostings {
		id, err := iasID(p.Name)
		if err != nil {
			return err
		}
		// Only move a posting still at its reviewed old value.
		if err = exec(`UPDATE ais_officers SET designation=$2,current_posting=$3,department_slug=$4,status='Active',posting_source_url=$5,posting_checked_on=$6,posting_as_of=$7,posting_review_status=$8,posting_note=$9,updated_at=now() WHERE id=$1 AND current_posting=$10`,
			id, p.Designation, p.CurrentPosting, p.DepartmentSlug, p.SourceURL, p.CheckedOn, p.AsOf, p.ReviewStatus, p.Note, p.OldPosting); err != nil {
			return err
		}
	}
	for _, p := range s.IASSuperseded {
		id, err := iasID(p.Name)
		if err != nil {
			return err
		}
		// The next posting is not established; clear only the superseded one.
		if err = exec(`UPDATE ais_officers SET designation='',current_posting='',posting_source_url=$2,posting_checked_on=$3,posting_as_of='',posting_review_status='superseded',posting_note=$4,updated_at=now() WHERE id=$1 AND current_posting=$5`,
			id, p.SourceURL, p.CheckedOn, p.Note, p.OldPosting); err != nil {
			return err
		}
	}

	return nil
}
