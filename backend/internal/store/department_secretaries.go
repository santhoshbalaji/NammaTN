package store

import (
	"context"
	"strings"
)

// SecretaryInput is one scraped "Secretary to Government" record from tn.gov.in.
type SecretaryInput struct {
	Department  string
	Name        string
	Designation string
}

const secretariatOffice = "Secretariat, Fort St. George, Chennai"

// SyncSecretaries matches each scraped record to a department and fills in the
// Secretary-level org member (updating it, or inserting one under the Minister if
// the department had no Secretary node). Returns how many matched and the source
// department names that could not be matched to a known department.
func (s *DepartmentStore) SyncSecretaries(ctx context.Context, scraped []SecretaryInput) (int, []string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT d.id, d.slug, d.name,
			(SELECT id FROM org_members WHERE department_id = d.id AND parent_id IS NULL ORDER BY position, id LIMIT 1),
			(SELECT id FROM org_members WHERE department_id = d.id AND level = 'Secretary' ORDER BY position, id LIMIT 1)
		FROM departments d`)
	if err != nil {
		return 0, nil, err
	}
	type deptMatch struct {
		id     int
		slug   string
		tokens map[string]bool
		rootID *int
		secID  *int
	}
	var depts []deptMatch
	for rows.Next() {
		var d deptMatch
		var name string
		if err := rows.Scan(&d.id, &d.slug, &name, &d.rootID, &d.secID); err != nil {
			rows.Close()
			return 0, nil, err
		}
		d.tokens = deptTokens(name)
		depts = append(depts, d)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return 0, nil, err
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, nil, err
	}
	defer tx.Rollback(ctx)

	matched := 0
	var unmatched []string
	for _, sec := range scraped {
		idx := matchDepartment(sec.Department, len(depts), func(i int) (string, map[string]bool) {
			return depts[i].slug, depts[i].tokens
		})
		if idx < 0 {
			unmatched = append(unmatched, sec.Department)
			continue
		}
		d := depts[idx]
		designation := sec.Designation
		if designation == "" {
			designation = "Secretary to Government"
		}
		if d.secID != nil {
			_, err = tx.Exec(ctx, `
				UPDATE org_members
				SET name = $1, designation = $2, email = NULL, phone = NULL, office = $3
				WHERE id = $4`,
				sec.Name, designation, secretariatOffice, *d.secID)
		} else {
			_, err = tx.Exec(ctx, `
				INSERT INTO org_members (department_id, parent_id, name, designation, level, office, position)
				VALUES ($1, $2, $3, $4, 'Secretary', $5, -1)`,
				d.id, d.rootID, sec.Name, designation, secretariatOffice)
		}
		if err != nil {
			return 0, nil, err
		}
		matched++
	}

	if err := tx.Commit(ctx); err != nil {
		return 0, nil, err
	}
	return matched, unmatched, nil
}

var deptStopwords = map[string]bool{
	"department": true, "and": true, "the": true, "of": true,
	"to": true, "government": true, "for": true, "a": true, "": true,
}

// deptTokens normalises a department name into a set of significant tokens.
func deptTokens(s string) map[string]bool {
	s = strings.ToLower(strings.ReplaceAll(s, "&", " and "))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	tokens := map[string]bool{}
	for _, t := range strings.Fields(b.String()) {
		if t == "dev" {
			t = "development"
		}
		if deptStopwords[t] {
			continue
		}
		tokens[t] = true
	}
	return tokens
}

func jaccard(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if b[k] {
			inter++
		}
	}
	union := len(a) + len(b) - inter
	if union == 0 {
		return 0
	}
	return float64(inter) / float64(union)
}

// matchDepartment finds the index of the best-matching department for a scraped
// name. It applies a couple of explicit aliases for names that differ too much
// for token overlap, then falls back to Jaccard similarity above a threshold.
func matchDepartment(scraped string, n int, get func(i int) (string, map[string]bool)) int {
	low := strings.ToLower(scraped)
	alias := ""
	switch {
	case strings.Contains(low, "mbc"):
		alias = "bc-mbc"
	case strings.Contains(low, "social reform"):
		alias = "social-welfare"
	}
	if alias != "" {
		for i := 0; i < n; i++ {
			if slug, _ := get(i); slug == alias {
				return i
			}
		}
	}

	st := deptTokens(scraped)
	best, bestScore := -1, 0.0
	for i := 0; i < n; i++ {
		_, tokens := get(i)
		if sc := jaccard(st, tokens); sc > bestScore {
			best, bestScore = i, sc
		}
	}
	if best >= 0 && bestScore >= 0.5 {
		return best
	}

	// Containment fallback: a department whose every token appears in the scraped
	// name (e.g. our "Industries" inside "Industries, Investment Promotion & Commerce").
	// Pick the most specific such department (largest token set).
	contained, containedSize := -1, 0
	for i := 0; i < n; i++ {
		_, tokens := get(i)
		if len(tokens) == 0 {
			continue
		}
		subset := true
		for t := range tokens {
			if !st[t] {
				subset = false
				break
			}
		}
		if subset && len(tokens) > containedSize {
			contained, containedSize = i, len(tokens)
		}
	}
	return contained
}
