package store

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// LiveContactRefStore resolves our record identifiers to the keys the official
// contact sources use (DigiGov org id, district name, department name, HOD
// organisation). It never reads or writes contact details — those are fetched
// live (see internal/livecontacts).
type LiveContactRefStore struct {
	pool *pgxpool.Pool
}

func NewLiveContactRefStore(pool *pgxpool.Pool) *LiveContactRefStore {
	return &LiveContactRefStore{pool: pool}
}

// PoliceUnitName returns a police unit's name (as the DigiGov roster spells
// it), used to find its public contact page.
func (s *LiveContactRefStore) PoliceUnitName(ctx context.Context, unitID int) (string, error) {
	var name string
	err := s.pool.QueryRow(ctx, `SELECT name FROM police_units WHERE id = $1`, unitID).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return name, err
}

// DistrictName returns a revenue district's name.
func (s *LiveContactRefStore) DistrictName(ctx context.Context, districtID int) (string, error) {
	var name string
	err := s.pool.QueryRow(ctx, `SELECT name FROM districts WHERE id = $1`, districtID).Scan(&name)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", ErrNotFound
	}
	return name, err
}

// DepartmentRef is a department's identity for source matching.
type DepartmentRef struct {
	ID         int
	Slug, Name string
	// HODOrganisation is the tn.gov.in HOD-directory organisation last matched
	// to this department by the admin sync ("" when none).
	HODOrganisation string
	tokens          map[string]bool
	posts           []map[string]bool
}

// DepartmentRefs loads every department with its HOD organisation and the
// subject tokens of its HOD/Senior posts (used to pick relevant directorates).
func (s *LiveContactRefStore) DepartmentRefs(ctx context.Context) ([]DepartmentRef, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.slug, d.name, COALESCE(h.organisation,'')
		FROM departments d LEFT JOIN department_hods h ON h.department_id = d.id
		ORDER BY d.id`)
	if err != nil {
		return nil, err
	}
	var out []DepartmentRef
	idx := map[int]int{}
	for rows.Next() {
		var d DepartmentRef
		if err := rows.Scan(&d.ID, &d.Slug, &d.Name, &d.HODOrganisation); err != nil {
			rows.Close()
			return nil, err
		}
		d.tokens = deptTokens(d.Name)
		idx[d.ID] = len(out)
		out = append(out, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}
	prow, err := s.pool.Query(ctx, `SELECT department_id, designation FROM org_members WHERE level IN ('HOD','Senior')`)
	if err != nil {
		return nil, err
	}
	defer prow.Close()
	for prow.Next() {
		var deptID int
		var desig string
		if err := prow.Scan(&deptID, &desig); err != nil {
			return nil, err
		}
		if i, ok := idx[deptID]; ok {
			if subj := subjectTokens(desig); len(subj) > 0 {
				out[i].posts = append(out[i].posts, subj)
			}
		}
	}
	return out, prow.Err()
}

// MatchDepartmentIndex returns the index in refs of the department a source
// department name refers to (same matcher as the admin Secretaries sync), or -1.
func MatchDepartmentIndex(sourceName string, refs []DepartmentRef) int {
	return matchDepartment(sourceName, len(refs), func(i int) (string, map[string]bool) {
		return refs[i].Slug, refs[i].tokens
	})
}

// DirectorateScore rates how well a HOD-directory organisation matches the
// directorate behind one of the department's HOD/Senior posts (same scorer
// and threshold as the admin officer sync). The organisation last matched to
// the department by that sync scores highest; 0 means not relevant.
func (d DepartmentRef) DirectorateScore(org string) float64 {
	if d.HODOrganisation != "" && NormalizeName(d.HODOrganisation) == NormalizeName(org) {
		return 2
	}
	orgSubj := subjectTokens(org)
	if len(orgSubj) == 0 {
		return 0
	}
	best := 0.0
	for _, p := range d.posts {
		if sc := combineScore(p, orgSubj); sc > best {
			best = sc
		}
	}
	if best < officerMatchThreshold {
		return 0
	}
	return best
}

// officialContactColumns lists every official-record table whose phone/email
// columns must stay empty: those details are fetched live from the official
// source instead of being stored (owner decision, 2026-11). Hospitals, AIS
// officers, users and social agencies are maintained by their own processes
// and are intentionally not listed.
var officialContactColumns = []struct {
	table   string
	columns []string
	empty   string // value meaning "none" (NULL, or '' for NOT NULL columns)
}{
	{"police_officers", []string{"phone", "email"}, "NULL"},
	{"police_stations", []string{"phone", "email"}, "''"},
	{"org_members", []string{"phone", "email"}, "NULL"},
	{"department_hods", []string{"phone"}, "NULL"},
	{"district_collectors", []string{"phone"}, "NULL"},
	{"division_officers", []string{"phone", "email"}, "NULL"},
	{"government_officials", []string{"phone", "email"}, "NULL"},
	{"offices", []string{"phone", "email"}, "NULL"},
}

// ClearStoredOfficialContacts empties the phone/email columns of official
// records. Idempotent (touches only rows that still hold a value) and safe to
// run at every boot; tables that do not exist yet are skipped. Returns the
// number of rows cleared.
func ClearStoredOfficialContacts(ctx context.Context, pool *pgxpool.Pool) (int, error) {
	total := 0
	for _, t := range officialContactColumns {
		var exists bool
		if err := pool.QueryRow(ctx, `SELECT to_regclass($1) IS NOT NULL`, "public."+t.table).Scan(&exists); err != nil {
			return total, err
		}
		if !exists {
			continue
		}
		set, where := "", ""
		for i, c := range t.columns {
			if i > 0 {
				set += ", "
				where += " OR "
			}
			set += fmt.Sprintf("%s = %s", c, t.empty)
			where += fmt.Sprintf("COALESCE(%s,'') <> ''", c)
		}
		tag, err := pool.Exec(ctx, fmt.Sprintf(`UPDATE %s SET %s WHERE %s`, t.table, set, where))
		if err != nil {
			return total, fmt.Errorf("clear %s contacts: %w", t.table, err)
		}
		total += int(tag.RowsAffected())
	}
	return total, nil
}
