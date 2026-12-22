package store

import (
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"

	"github.com/jackc/pgx/v5/pgxpool"
)

// The reviewed table of department posts and the exact official row that names
// each holder: an organisation page + title of the tn.gov.in HOD directory, or
// a block + designation of the police.tn.gov.in contact pages. `unmatched`
// lists the posts whose earlier, guessed names were withdrawn because no
// official row names a holder, or two rows disagree.
//
//go:embed data/department-posts-2026-12-22.json
var departmentPostsJSON []byte

type departmentPost struct {
	Department   string `json:"department"`
	Post         string `json:"post"`
	Organisation string `json:"organisation,omitempty"`
	PoliceBlock  string `json:"policeBlock,omitempty"`
	Title        string `json:"title,omitempty"`
	Name         string `json:"name,omitempty"` // holder on checkedOn
}

type departmentPostTable struct {
	Version   string           `json:"version"`
	CheckedOn string           `json:"checkedOn"`
	Source    string           `json:"source"`
	Posts     []departmentPost `json:"posts"`
	Heads     []departmentPost `json:"heads"` // the "Head of department" card
	Unmatched []departmentPost `json:"unmatched"`
}

var departmentPosts = sync.OnceValues(func() (departmentPostTable, error) {
	var t departmentPostTable
	if err := json.Unmarshal(departmentPostsJSON, &t); err != nil {
		return t, fmt.Errorf("department posts: %w", err)
	}
	return t, nil
})

const policeOrgPrefix = "police.tn.gov.in: "

const setPostHolderSQL = `
	UPDATE org_members SET name = NULLIF($1,''), phone = NULL, email = NULL
	WHERE department_id = (SELECT id FROM departments WHERE slug = $2)
	  AND designation = $3 AND level IN ('HOD','Senior')`

func postKey(org, title string) string { return NormalizeName(org) + "|" + NormalizeName(title) }

func (p departmentPost) key() string {
	if p.PoliceBlock != "" {
		return postKey(policeOrgPrefix+p.PoliceBlock, p.Title)
	}
	return postKey(p.Organisation, p.Title)
}

// officersByPost indexes officer rows by organisation + title. A post listed
// with two different people maps to "".
func officersByPost(officers []OfficerInput) map[string]string {
	out := map[string]string{}
	for _, o := range officers {
		if strings.TrimSpace(o.Name) == "" {
			continue
		}
		k := postKey(o.SourceOrg, o.Designation)
		if prev, ok := out[k]; ok && NormalizeName(prev) != NormalizeName(o.Name) {
			out[k] = ""
			continue
		}
		out[k] = o.Name
	}
	return out
}

// OfficerOrganisations are the HOD-directory pages the post table reads.
func OfficerOrganisations() (map[string]bool, error) {
	t, err := departmentPosts()
	if err != nil {
		return nil, err
	}
	out := map[string]bool{}
	for _, list := range [][]departmentPost{t.Posts, t.Heads} {
		for _, p := range list {
			if p.Organisation != "" {
				out[NormalizeName(p.Organisation)] = true
			}
		}
	}
	return out, nil
}

// policeOfficerInputs reads the special-unit officers already synced from the
// public police contact pages.
func (s *DepartmentStore) policeOfficerInputs(ctx context.Context) ([]OfficerInput, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT u.name, po.designation, po.name FROM police_officers po JOIN police_units u ON u.id = po.unit_id
		WHERE u.unit_type = 'Special Unit' AND u.public_section_code IS NOT NULL AND u.duplicate_of IS NULL`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []OfficerInput
	for rows.Next() {
		var o OfficerInput
		if err := rows.Scan(&o.SourceOrg, &o.Designation, &o.Name); err != nil {
			return nil, err
		}
		if isPlaceholderOfficer(o.Name) {
			continue
		}
		o.SourceOrg = policeOrgPrefix + o.SourceOrg
		o.Name += ", IPS"
		out = append(out, o)
	}
	return out, rows.Err()
}

// SyncHODs refreshes the "Head of department" cards from the same exact table.
func (s *DirectoryStore) SyncHODs(ctx context.Context, officers []OfficerInput) (int, error) {
	t, err := departmentPosts()
	if err != nil {
		return 0, err
	}
	listed := officersByPost(officers)
	n := 0
	for _, h := range t.Heads {
		if name := listed[h.key()]; name != "" {
			tag, err := s.pool.Exec(ctx, upsertHeadSQL, h.Department, h.Organisation, name, h.Title)
			if err != nil {
				return n, err
			}
			n += int(tag.RowsAffected())
		}
	}
	return n, nil
}

const upsertHeadSQL = `
	INSERT INTO department_hods (department_id, organisation, name, designation)
	SELECT id, $2, $3, $4 FROM departments WHERE slug = $1
	ON CONFLICT (department_id) DO UPDATE SET organisation = EXCLUDED.organisation, name = EXCLUDED.name,
		designation = EXCLUDED.designation, phone = NULL, updated_at = now()`

// ApplyDepartmentPosts applies the reviewed table once: right holders in, names
// that only the old fuzzy match had put there out, along with the officer-roster
// postings and links derived from them. All or nothing.
func ApplyDepartmentPosts(ctx context.Context, pool *pgxpool.Pool) (bool, error) {
	t, err := departmentPosts()
	if err != nil {
		return false, err
	}
	tx, err := pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer tx.Rollback(ctx)
	if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS reference_data_refreshes (version TEXT PRIMARY KEY, checked_on DATE NOT NULL, sources JSONB NOT NULL, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return false, err
	}
	var done bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reference_data_refreshes WHERE version = $1)`, t.Version).Scan(&done); err != nil || done {
		return false, err
	}
	for _, p := range append(append([]departmentPost{}, t.Posts...), t.Unmatched...) {
		// Withdraw the roster posting of a holder who is about to be replaced:
		// it was copied from this post, not from a record about the officer.
		if _, err := tx.Exec(ctx, `
			UPDATE ais_officers a SET designation = '', current_posting = '', updated_at = now()
			FROM officer_assignments oa JOIN org_members om ON om.id = oa.target_id JOIN departments d ON d.id = om.department_id
			WHERE oa.target_type = 'org_member' AND oa.officer_id = a.id AND d.slug = $1 AND om.designation = $2
			  AND om.level IN ('HOD','Senior') AND a.designation = om.designation AND a.current_posting = d.name
			  AND COALESCE(om.name,'') <> $3`, p.Department, p.Post, p.Name); err != nil {
			return false, err
		}
		if _, err := tx.Exec(ctx, `
			DELETE FROM officer_assignments oa USING org_members om, departments d
			WHERE oa.target_type = 'org_member' AND oa.target_id = om.id AND d.id = om.department_id AND d.slug = $1
			  AND om.designation = $2 AND om.level IN ('HOD','Senior') AND COALESCE(om.name,'') <> $3`, p.Department, p.Post, p.Name); err != nil {
			return false, err
		}
		if _, err := tx.Exec(ctx, setPostHolderSQL, p.Name, p.Department, p.Post); err != nil {
			return false, err
		}
	}
	if _, err := tx.Exec(ctx, `DELETE FROM department_hods`); err != nil {
		return false, err
	}
	for _, h := range t.Heads {
		if _, err := tx.Exec(ctx, upsertHeadSQL, h.Department, h.Organisation, h.Name, h.Title); err != nil {
			return false, err
		}
	}
	src, _ := json.Marshal([]map[string]string{{"URL": t.Source, "RetrievedOn": t.CheckedOn}, {"URL": "https://www.police.tn.gov.in/citizenportal/contact-us/hq", "RetrievedOn": t.CheckedOn}})
	if _, err := tx.Exec(ctx, `INSERT INTO reference_data_refreshes (version, checked_on, sources) VALUES ($1, $2::date, $3)`, t.Version, t.CheckedOn, src); err != nil {
		return false, err
	}
	return true, tx.Commit(ctx)
}
