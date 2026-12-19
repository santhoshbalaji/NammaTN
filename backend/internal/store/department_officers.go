package store

import (
	"context"
	"sort"
	"strings"
)

// OfficerInput is one officer row scraped from a tn.gov.in directorate / HOD
// detail page. SourceOrg is the directorate name (page title); Designation is the
// officer's role on that page; Name is the cleaned incumbent (e.g. "N. Muruganandam,
// IAS"). These are matched to the administrative posts in each department's org tree.
type OfficerInput struct {
	SourceOrg   string
	Designation string
	Name        string
	Source      string
}

// fillablePost is an administrative post in the org tree that can hold a single,
// State-wide office-holder (a directorate head). Generic field/regional posts
// (Tahsildar, "Superintending Engineer (Circle)") are excluded by level.
type fillablePost struct {
	id      int
	subject map[string]bool // distinctive subject tokens of the designation
	role    map[string]bool // role tokens (director / commissioner / ...)
}

// loadFillablePosts returns the HOD- and Senior-level posts of every department.
// These are the directorate-head positions normally held by IAS/IPS/IFS officers.
func (s *DepartmentStore) loadFillablePosts(ctx context.Context) ([]fillablePost, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, designation
		FROM org_members
		WHERE level IN ('HOD', 'Senior')
		ORDER BY department_id, position, id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []fillablePost
	for rows.Next() {
		var id int
		var designation string
		if err := rows.Scan(&id, &designation); err != nil {
			return nil, err
		}
		out = append(out, fillablePost{
			id:      id,
			subject: subjectTokens(designation),
			role:    roleTokens(designation),
		})
	}
	return out, rows.Err()
}

// OrgIndicesForPosts returns the indices of directorate org names that look like a
// directorate behind one of our org-tree posts. Used to bound the detail-page crawl
// to the relevant directorates instead of all ~240 organisations.
func (s *DepartmentStore) OrgIndicesForPosts(ctx context.Context, orgNames []string) ([]int, error) {
	posts, err := s.loadFillablePosts(ctx)
	if err != nil {
		return nil, err
	}
	var indices []int
	for i, org := range orgNames {
		orgSubj := subjectTokens(org)
		if len(orgSubj) == 0 {
			continue
		}
		for _, p := range posts {
			if combineScore(p.subject, orgSubj) >= officerMatchThreshold {
				indices = append(indices, i)
				break
			}
		}
	}
	return indices, nil
}

// SyncOfficers fills each HOD/Senior org-tree post with the best-matching scraped
// officer. Each post and each officer is used at most once (global greedy match by
// score). Only posts with a confident match are updated; others keep their current
// value. Returns the number of posts filled.
func (s *DepartmentStore) SyncOfficers(ctx context.Context, officers []OfficerInput) (int, error) {
	posts, err := s.loadFillablePosts(ctx)
	if err != nil {
		return 0, err
	}
	if len(posts) == 0 || len(officers) == 0 {
		return 0, nil
	}

	// Pre-compute officer token sets once.
	type offTokens struct {
		desigSubj map[string]bool
		orgSubj   map[string]bool
		role      map[string]bool
	}
	ot := make([]offTokens, len(officers))
	for i, o := range officers {
		ot[i] = offTokens{
			desigSubj: subjectTokens(o.Designation),
			orgSubj:   subjectTokens(o.SourceOrg),
			role:      roleTokens(o.Designation),
		}
	}

	// Score every (post, officer) pair that clears the bar, then assign greedily so
	// the strongest matches win and nothing is double-assigned.
	type pair struct {
		post, off int
		score     float64
	}
	var pairs []pair
	for pi, p := range posts {
		for oi := range officers {
			if officers[oi].Name == "" {
				continue
			}
			sDesig := combineScore(p.subject, ot[oi].desigSubj)
			sOrg := combineScore(p.subject, ot[oi].orgSubj)
			if sDesig < officerMatchThreshold && sOrg < officerMatchThreshold {
				continue
			}
			score := sDesig + 0.55*sOrg + 0.2*roleOverlap(p.role, ot[oi].role)
			pairs = append(pairs, pair{post: pi, off: oi, score: score})
		}
	}
	sort.SliceStable(pairs, func(i, j int) bool { return pairs[i].score > pairs[j].score })

	usedPost := make([]bool, len(posts))
	usedOff := make([]bool, len(officers))
	assigned := map[int]int{} // postID -> officer index
	for _, pr := range pairs {
		if usedPost[pr.post] || usedOff[pr.off] {
			continue
		}
		usedPost[pr.post] = true
		usedOff[pr.off] = true
		assigned[posts[pr.post].id] = pr.off
	}
	if len(assigned) == 0 {
		return 0, nil
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	for postID, oi := range assigned {
		o := officers[oi]
		if _, err := tx.Exec(ctx, `
			UPDATE org_members
			SET name = $1, phone = NULL, email = NULL
			WHERE id = $2`, o.Name, postID); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(assigned), nil
}

const officerMatchThreshold = 0.5

// roleWords identify the rank/role part of a designation. They are excluded from the
// distinctive "subject" of a post and collected separately as role tokens.
var roleWords = map[string]bool{
	"director": true, "commissioner": true, "secretary": true, "principal": true,
	"additional": true, "chief": true, "joint": true, "deputy": true, "general": true,
	"inspector": true, "registrar": true, "chairman": true, "managing": true,
	"member": true, "engineer": true, "controller": true, "head": true, "officer": true,
	"dgp": true, "adgp": true, "ig": true, "dg": true, "special": true, "nodal": true,
}

// subjectStopwords are non-distinctive connective / boilerplate words.
var subjectStopwords = map[string]bool{
	"of": true, "to": true, "the": true, "for": true, "and": true, "a": true, "an": true,
	"in": true, "on": true, "at": true, "govt": true, "government": true, "department": true,
	"dept": true, "directorate": true, "commissionerate": true, "office": true, "wing": true,
	"tamil": true, "nadu": true, "tn": true, "cum": true, "vice": true, "project": true,
	"state": true, "": true,
}

// subjectTokens reduces a designation/organisation name to its distinctive subject
// tokens (role words and boilerplate removed, light stemming applied).
func subjectTokens(s string) map[string]bool {
	out := map[string]bool{}
	for _, t := range splitTokens(s) {
		if roleWords[t] || subjectStopwords[t] {
			continue
		}
		out[stem(t)] = true
	}
	return out
}

// roleTokens returns the role words present in a designation.
func roleTokens(s string) map[string]bool {
	out := map[string]bool{}
	for _, t := range splitTokens(s) {
		if roleWords[t] {
			out[t] = true
		}
	}
	return out
}

// splitTokens lowercases and splits on any non-alphanumeric run.
func splitTokens(s string) []string {
	s = strings.ToLower(strings.ReplaceAll(s, "&", " and "))
	var b strings.Builder
	for _, r := range s {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') {
			b.WriteRune(r)
		} else {
			b.WriteRune(' ')
		}
	}
	return strings.Fields(b.String())
}

// stem applies light suffix stripping so e.g. "agriculture"/"agricultural" and
// singular/plural forms collide.
func stem(t string) string {
	switch {
	case len(t) > 5 && strings.HasSuffix(t, "ing"):
		t = t[:len(t)-3]
	case len(t) > 4 && strings.HasSuffix(t, "al"):
		t = t[:len(t)-2]
	}
	if len(t) > 4 && strings.HasSuffix(t, "s") {
		t = t[:len(t)-1]
	}
	if len(t) > 3 && strings.HasSuffix(t, "e") {
		t = t[:len(t)-1]
	}
	return t
}

// combineScore is the similarity between two token sets: the larger of Jaccard and
// (for sets of 2+) containment, so a specific post still matches a longer combined
// organisation name that contains it.
func combineScore(a, b map[string]bool) float64 {
	if len(a) == 0 || len(b) == 0 {
		return 0
	}
	inter := 0
	for k := range a {
		if b[k] {
			inter++
		}
	}
	if inter == 0 {
		return 0
	}
	union := len(a) + len(b) - inter
	jac := float64(inter) / float64(union)
	minSize := len(a)
	if len(b) < minSize {
		minSize = len(b)
	}
	cont := 0.0
	if minSize >= 2 {
		cont = float64(inter) / float64(minSize)
	}
	if cont > jac {
		return cont
	}
	return jac
}

// roleOverlap is the fraction of the post's role words also present on the officer.
func roleOverlap(post, off map[string]bool) float64 {
	if len(post) == 0 {
		return 0
	}
	inter := 0
	for k := range post {
		if off[k] {
			inter++
		}
	}
	return float64(inter) / float64(len(post))
}
