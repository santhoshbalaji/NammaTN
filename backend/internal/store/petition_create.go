package store

// Starting a petition: the checks that need the database, and the insert.

import (
	"context"
	"errors"
	"strings"
	"unicode"

	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/petitioncheck"
)

// DuplicatePetitionError: a published petition already has this title and place.
type DuplicatePetitionError struct{ ID int }

func (e *DuplicatePetitionError) Error() string { return "a petition with this title already exists" }

// petitionTitleCleanSQL keeps titles that carry an address or a long digit run
// out of title matching, so matching cannot be used to guess what the responses
// mask. New petitions cannot contain them; only old posts can.
const petitionTitleCleanSQL = `p.title !~ '[A-Za-z0-9._%+-]+@[A-Za-z0-9-]+(\.[A-Za-z0-9-]+)+'
	AND p.title !~ '\+?[0-9][0-9 -]{8,16}[0-9]'`

type rowsQuerier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// firstSameTitle returns the first (id, title) row whose normalised title is
// want, or 0.
func firstSameTitle(ctx context.Context, q rowsQuerier, want, sql string, args ...any) (int, error) {
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var title string
		if err := rows.Scan(&id, &title); err != nil {
			return 0, err
		}
		if petitioncheck.Normalize(title) == want {
			return id, nil
		}
	}
	return 0, rows.Err()
}

// duplicatePetition returns the published petition with the same normalised
// title in the same place, or 0. In a district the area counts too: the same
// ask for two different localities is two petitions (an area left empty is its
// own place, the whole district). A petition across several districts counts
// as statewide here, and also as the same place as each of its districts: a
// district petition repeating its title is a duplicate of it.
func duplicatePetition(ctx context.Context, q rowsQuerier, title string, statewide bool, districtID int, area string) (int, error) {
	want := petitioncheck.Normalize(title)
	if want == "" {
		return 0, nil
	}
	wantArea := petitioncheck.Normalize(area)
	rows, err := q.Query(ctx, `SELECT p.id, p.title, COALESCE(p.area, ''), p.statewide FROM proposals p
		WHERE p.visibility = 'published'
		  AND CASE WHEN $1::boolean THEN p.statewide
		      ELSE (NOT p.statewide AND p.district_id = $2::int)
		        OR EXISTS (SELECT 1 FROM proposal_districts x WHERE x.proposal_id = p.id AND x.district_id = $2::int) END
		  AND p.title ILIKE $3 AND `+petitionTitleCleanSQL+`
		ORDER BY p.id`, statewide, districtID, titleShapePattern(want))
	if err != nil {
		return 0, err
	}
	defer rows.Close()
	for rows.Next() {
		var id int
		var t, a string
		var wide bool
		if err := rows.Scan(&id, &t, &a, &wide); err != nil {
			return 0, err
		}
		// A wider petition (several districts) has no locality to compare.
		if petitioncheck.Normalize(t) == want && (statewide || wide || petitioncheck.Normalize(a) == wantArea) {
			return id, nil
		}
	}
	return 0, rows.Err()
}

func recentOwnPetition(ctx context.Context, q rowsQuerier, authorID, title string) (int, error) {
	want := petitioncheck.Normalize(title)
	if want == "" {
		return 0, nil
	}
	return firstSameTitle(ctx, q, want, `SELECT id, title FROM proposals
		WHERE author_user_id = $1 AND created_at > now() - interval '10 minutes'
		ORDER BY created_at DESC, id DESC`, authorID)
}

// FindDuplicatePetition returns the published petition with the same normalised
// title in the same place (and, in a district, the same area), or 0.
func (s *ParticipationStore) FindDuplicatePetition(ctx context.Context, title string, statewide bool, districtID int, area string) (int, error) {
	return duplicatePetition(ctx, s.pool, title, statewide, districtID, area)
}

// RecentOwnPetition returns the petition this author started with the same
// title in the last 10 minutes, or 0. It makes a double tap harmless.
func (s *ParticipationStore) RecentOwnPetition(ctx context.Context, authorID, title string) (int, error) {
	return recentOwnPetition(ctx, s.pool, authorID, title)
}

// CheckCreateQuota returns a PetitionQuotaError when the author cannot start
// another petition now, so the start page hears it before the draft checks.
// CreatePetition counts again under its lock; that count is the real cap.
func (s *ParticipationStore) CheckCreateQuota(ctx context.Context, authorID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	return s.checkCreateQuota(ctx, tx, authorID)
}

// SimilarPetition is a published petition that may already say the same thing.
type SimilarPetition struct {
	ID                int    `json:"id"`
	Title             string `json:"title"`
	SignatureCount    int    `json:"signatureCount"`
	DistrictName      string `json:"districtName"`
	DistrictNameLocal string `json:"districtNameLocal,omitempty"`
	Statewide         bool   `json:"statewide"`
	// DistrictCount is set for a petition across several districts.
	DistrictCount int `json:"districtCount,omitempty"`
}

const similarPetitionSelect = `SELECT p.id, p.title, p.upvotes, COALESCE(pd.name,''), COALESCE(pd.name_local,''), p.statewide,
	(SELECT count(*)::int FROM proposal_districts x WHERE x.proposal_id = p.id)
	FROM proposals p LEFT JOIN districts pd ON pd.id = p.district_id`

// similarPetitionWhere: published, and the same district, or either side
// statewide (a petition across several districts is statewide). Old posts with
// no place yet could be about anywhere.
const similarPetitionWhere = ` WHERE p.visibility = 'published'
	AND ($1::boolean OR p.statewide OR p.district_id IS NULL OR p.district_id = $2::int)
	AND ` + petitionTitleCleanSQL

// SimilarPetitions returns up to three published petitions with a close title.
// Without pg_trgm it asks for two shared words of four letters or more.
func (s *ParticipationStore) SimilarPetitions(ctx context.Context, title string, statewide bool, districtID int) ([]SimilarPetition, error) {
	out := []SimilarPetition{}
	var sql string
	var match any
	if s.trigramOK {
		// `%` lets the trigram index narrow the rows.
		sql = similarPetitionSelect + similarPetitionWhere + `
			AND p.title % $3 AND similarity(p.title, $3) >= 0.30
			ORDER BY similarity(p.title, $3) DESC, p.upvotes DESC, p.id LIMIT 3`
		match = title
	} else {
		patterns := titleWordPatterns(title)
		if len(patterns) < 2 {
			return out, nil
		}
		sql = similarPetitionSelect + `
			CROSS JOIN LATERAL (SELECT count(*) AS hits FROM unnest($3::text[]) AS w(pattern)
				WHERE p.title ILIKE w.pattern) m` + similarPetitionWhere + `
			AND m.hits >= 2 ORDER BY m.hits DESC, p.upvotes DESC, p.id LIMIT 3`
		match = patterns
	}
	rows, err := s.pool.Query(ctx, sql, statewide, districtID, match)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var p SimilarPetition
		if err := rows.Scan(&p.ID, &p.Title, &p.SignatureCount, &p.DistrictName, &p.DistrictNameLocal, &p.Statewide, &p.DistrictCount); err != nil {
			return nil, err
		}
		p.Title = MaskContactDetails(p.Title)
		out = append(out, p)
	}
	return out, rows.Err()
}

// titleWordPatterns is one ILIKE pattern per distinct word of four or more
// letters.
func titleWordPatterns(title string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, w := range strings.Fields(strings.ToLower(title)) {
		w = strings.TrimFunc(w, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsMark(r) && !unicode.IsDigit(r) })
		if countLetters(w) < 4 || seen[w] {
			continue
		}
		seen[w] = true
		out = append(out, "%"+likeEscaper.Replace(w)+"%")
	}
	return out
}

// PetitionRefs reports whether a department slug and a district id exist. An
// empty slug or a zero id is "not given", which is fine.
func (s *ParticipationStore) PetitionRefs(ctx context.Context, departmentSlug string, districtID int) (departmentOK, districtOK bool, err error) {
	err = s.pool.QueryRow(ctx, `SELECT
		$1::text = '' OR EXISTS (SELECT 1 FROM departments WHERE slug = $1),
		$2::int = 0 OR EXISTS (SELECT 1 FROM districts WHERE id = $2)`,
		departmentSlug, districtID).Scan(&departmentOK, &districtOK)
	return departmentOK, districtOK, err
}

// CreatePetitionInput is a draft that has passed the quality checks.
type CreatePetitionInput struct {
	Title, Body, Area string
	CategorySlug      string // only the older POST /proposals sends one
	DepartmentSlug    string
	Statewide         bool
	DistrictID        int // 0 when statewide
	AuthorID          string
}

// CreatePetition saves a petition with its author's signature. If the author
// already started it in the last 10 minutes it returns that one (created
// false); if someone else holds the title in this place it returns a
// DuplicatePetitionError. An author over their quota gets a
// PetitionQuotaError (petition_quota.go). A risky post is saved held for review
// (petition_review.go); the caller reads its visibility back with GetPetition.
func (s *ParticipationStore) CreatePetition(ctx context.Context, in CreatePetitionInput) (id int, created bool, err error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// One writer per title at a time, so neither two taps nor two authors can
	// both pass the checks below.
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('petition:' || $1, 0))`,
		petitioncheck.Normalize(in.Title)); err != nil {
		return 0, false, err
	}
	if id, err = recentOwnPetition(ctx, tx, in.AuthorID, in.Title); err != nil || id != 0 {
		return id, false, err
	}
	// A repeat is not a new post, so the quota is counted after it.
	if err := s.checkCreateQuota(ctx, tx, in.AuthorID); err != nil {
		return 0, false, err
	}
	duplicate, err := duplicatePetition(ctx, tx, in.Title, in.Statewide, in.DistrictID, in.Area)
	if err != nil {
		return 0, false, err
	}
	if duplicate != 0 {
		return 0, false, &DuplicatePetitionError{ID: duplicate}
	}

	// A risky post is saved held for review: hidden, so that nothing public
	// shows it, until an admin decides.
	review, err := s.reviewPetition(ctx, tx, in)
	if err != nil {
		return 0, false, err
	}
	visibility, hiddenReason := "published", ""
	if len(review.reasons) > 0 {
		visibility, hiddenReason = "hidden", reviewHiddenReason
	}

	level := s.milestones.reached(in.Statewide, 1) // normally 0
	err = tx.QueryRow(ctx, `INSERT INTO proposals
		(title, body, area, category_slug, department_slug, statewide, district_id, author_user_id, upvotes, milestone_level, milestone_at,
		 visibility, hidden_reason, review_reasons)
		VALUES ($1,$2,$3,NULLIF($4,''),NULLIF($5,''),$6,NULLIF($7::int,0),$8,1,$9, CASE WHEN $9::int > 0 THEN now() END,
		 $10, $11, $12::text[])
		RETURNING id`,
		in.Title, in.Body, in.Area, in.CategorySlug, in.DepartmentSlug, in.Statewide, in.DistrictID, in.AuthorID, level,
		visibility, hiddenReason, append([]string{}, review.reasons...)).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, false, ErrNotFound
	}
	if err != nil {
		return 0, false, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO proposal_votes (proposal_id, user_id) VALUES ($1,$2)`, id, in.AuthorID); err != nil {
		return 0, false, err
	}
	if hiddenReason != "" {
		detail := map[string]any{"reasons": review.reasons}
		if len(review.similar) > 0 {
			detail["similar"] = review.similar
		}
		if len(review.burst) > 0 {
			detail["burst"] = review.burst
		}
		if err := logPetitionAction(ctx, tx, id, "hold", reviewHiddenReason, detail, ""); err != nil {
			return 0, false, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, false, err
	}
	return id, true, nil
}
