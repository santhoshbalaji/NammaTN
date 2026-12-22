package store

import (
	"context"
	"strings"
)

// OfficerInput is one officer row scraped from a tn.gov.in directorate / HOD
// detail page. SourceOrg is the directorate name (page title); Designation is the
// officer's role on that page; Name is the cleaned incumbent (e.g. "N. Muruganandam,
// IAS").
type OfficerInput struct {
	SourceOrg   string
	Designation string
	Name        string
	Source      string
}

// SyncOfficers fills the HOD/Senior org-tree posts from the official listings
// named in the reviewed post table (department_posts.go): each post takes the
// one officer its exact organisation page and title list. Posts without a row
// there are never touched. Nothing is guessed from similar wording: an earlier
// fuzzy match put people in posts they never held. Returns the posts filled.
func (s *DepartmentStore) SyncOfficers(ctx context.Context, officers []OfficerInput) (int, error) {
	table, err := departmentPosts()
	if err != nil {
		return 0, err
	}
	police, err := s.policeOfficerInputs(ctx)
	if err != nil {
		return 0, err
	}
	listed := officersByPost(append(append([]OfficerInput{}, officers...), police...))
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	filled := 0
	for _, p := range table.Posts {
		name := listed[p.key()]
		if name == "" {
			continue // page unreadable, post vacant, or two holders listed: keep the last known
		}
		tag, err := tx.Exec(ctx, setPostHolderSQL, name, p.Department, p.Post)
		if err != nil {
			return 0, err
		}
		filled += int(tag.RowsAffected())
	}
	return filled, tx.Commit(ctx)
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
