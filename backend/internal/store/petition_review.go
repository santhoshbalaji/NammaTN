package store

// The review gate. Most new petitions are public at once. A risky one is saved
// hidden, with hidden_reason 'review' and the reasons in review_reasons, so
// every existing gate (lists, search, similar suggestions, signing, the SEO
// head and body, the sitemap, X) already treats it as not public, while its
// author and admins can open it. Only an admin releases it: publishing re-runs
// the duplicate check, and hiding it with a reason tells the author why. No
// timer ever publishes a held post. Nobody edits its words.

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"nammatn/backend/internal/petitioncheck"
)

// Why a post was held. The order here is the order they are stored in.
const (
	// ReviewPersonal: it reads like one person's application or benefit
	// (petitioncheck's looks_personal warning).
	ReviewPersonal = "personal"
	// ReviewPrivacy: a home address, a family member or someone's age
	// (petitioncheck's personal_details warning).
	ReviewPrivacy = "privacy"
	// ReviewNearDuplicate: a published petition in the same or a wider place
	// has the same or a very close title.
	ReviewNearDuplicate = "near_duplicate"
	// ReviewNewAccount: the account's first post, made within its first hours.
	ReviewNewAccount = "new_account"
	// ReviewBurst: several accounts posted close titles within the hour.
	ReviewBurst = "burst"
)

const (
	// reviewHiddenReason is the hidden_reason of a held post. An admin can
	// never choose it: it is set only when a post is created.
	reviewHiddenReason = "review"

	defaultNewAccountWindow = 24 * time.Hour

	// nearDuplicateSimilarity is the pg_trgm title similarity at which a new
	// post is held as a near-duplicate. Calibrated on the live posts: #34 and
	// #35 (the same statewide health ask as #9) score 1.0 against #9; #4 and
	// #5 (two areas, similar template wording) score 0.35; no other pair of
	// distinct asks reaches 0.37.
	nearDuplicateSimilarity = 0.6
	// burstSimilarity and burstAuthors: a post is held when at least
	// burstAuthors accounts, its own included, posted titles this close within
	// burstWindow.
	burstSimilarity = 0.5
	burstAuthors    = 3
	burstWindow     = time.Hour
)

// SetNewAccountWindow sets how young an account's first post must be to be
// held; 0 or less turns the rule off.
func (s *ParticipationStore) SetNewAccountWindow(d time.Duration) {
	s.newAccountWindow = max(d, 0)
}

// adminHiddenReason reports whether an admin may hide a petition with this
// reason: any reason the author can be told, except the review hold.
func adminHiddenReason(reason string) bool {
	_, ok := petitionHiddenText[reason]
	return ok && reason != reviewHiddenReason
}

// SimilarScore is a published petition a held post resembles.
type SimilarScore struct {
	ID    int     `json:"id"`
	Score float64 `json:"score"` // title similarity, 1 for the same title
}

// petitionReview is what the gate found for a new post.
type petitionReview struct {
	reasons []string
	similar []SimilarScore // the near-duplicates
	burst   []int          // the other posts of a burst
}

// reviewPetition runs inside the create transaction, after the title lock
// and the exact duplicate check.
func (s *ParticipationStore) reviewPetition(ctx context.Context, tx pgx.Tx, in CreatePetitionInput) (petitionReview, error) {
	var r petitionReview
	for _, w := range petitioncheck.Warnings(petitioncheck.Input{
		Title: in.Title, Body: in.Body, Area: in.Area, Statewide: in.Statewide, DistrictID: in.DistrictID,
		HasContact: func(s string) bool { return MaskContactDetails(s) != s },
	}) {
		switch w {
		case petitioncheck.LooksPersonal:
			r.reasons = append(r.reasons, ReviewPersonal)
		case petitioncheck.PersonalDetails:
			r.reasons = append(r.reasons, ReviewPrivacy)
		}
	}

	var err error
	if r.similar, err = s.nearDuplicates(ctx, tx, in.Title, in.Statewide, in.DistrictID); err != nil {
		return r, err
	}
	if len(r.similar) > 0 {
		r.reasons = append(r.reasons, ReviewNearDuplicate)
	}

	if s.newAccountWindow > 0 && in.AuthorID != "" {
		var fresh bool
		if err := tx.QueryRow(ctx, `SELECT u.created_at > now() - make_interval(secs => $2)
			AND NOT EXISTS (SELECT 1 FROM proposals p WHERE p.author_user_id = u.id)
			FROM users u WHERE u.id = $1`, in.AuthorID, s.newAccountWindow.Seconds()).Scan(&fresh); err != nil {
			return r, err
		}
		if fresh {
			r.reasons = append(r.reasons, ReviewNewAccount)
		}
	}

	if r.burst, err = s.burstPosts(ctx, tx, in.Title, in.AuthorID); err != nil {
		return r, err
	}
	if len(r.burst) > 0 {
		r.reasons = append(r.reasons, ReviewBurst)
	}
	return r, nil
}

// titleShapePattern is an ILIKE pattern that every title normalising to want
// matches: its characters in order, with anything between. It only narrows
// the rows; the comparison is petitioncheck.Normalize.
func titleShapePattern(want string) string {
	var b strings.Builder
	b.WriteByte('%')
	for _, r := range want {
		b.WriteString(likeEscaper.Replace(string(r)))
		b.WriteByte('%')
	}
	return b.String()
}

// closeTitles returns the rows of a query that selects (id, title, score) and
// keeps those whose score reaches threshold, or whose title normalises to the same
// text. The score is 0 without pg_trgm, so only the same title counts then.
func closeTitles(ctx context.Context, q rowsQuerier, title string, threshold float64, sql string, args ...any) ([]SimilarScore, []string, error) {
	want := petitioncheck.Normalize(title)
	rows, err := q.Query(ctx, sql, args...)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()
	var out []SimilarScore
	var extra []string
	for rows.Next() {
		var id int
		var t, x string
		var score float64
		if err := rows.Scan(&id, &t, &score, &x); err != nil {
			return nil, nil, err
		}
		same := want != "" && petitioncheck.Normalize(t) == want
		if same {
			score = 1
		}
		if same || score >= threshold {
			out = append(out, SimilarScore{ID: id, Score: float64(int(score*1000+0.5)) / 1000})
			extra = append(extra, x)
		}
	}
	return out, extra, rows.Err()
}

// trigramMatch is the SQL that finds candidate titles, with the title as $3
// and its shape pattern as $4: the same title always, and with pg_trgm any
// title over the index's default threshold (0.3, below every threshold used
// here). score is the similarity, or 0 without pg_trgm.
func (s *ParticipationStore) trigramMatch() (match, score string) {
	if !s.trigramOK {
		return `p.title ILIKE $4`, `0::float8`
	}
	return `(p.title % $3 OR p.title ILIKE $4)`, `similarity(p.title, $3)::float8`
}

// nearDuplicates are the published petitions in the same or a wider place
// whose title is the same or close. A statewide draft is compared with
// statewide petitions; a district one with its district's and statewide ones.
// Old posts with no place yet could be about anywhere, so they count for both.
func (s *ParticipationStore) nearDuplicates(ctx context.Context, q rowsQuerier, title string, statewide bool, districtID int) ([]SimilarScore, error) {
	want := petitioncheck.Normalize(title)
	if want == "" {
		return nil, nil
	}
	match, score := s.trigramMatch()
	out, _, err := closeTitles(ctx, q, title, nearDuplicateSimilarity, `SELECT p.id, p.title, `+score+`, ''
		FROM proposals p
		WHERE p.visibility = 'published'
		  AND (p.statewide OR (p.district_id IS NULL AND NOT p.statewide)
		       OR (NOT $1::boolean AND p.district_id = $2::int))
		  AND `+match+` AND `+petitionTitleCleanSQL+`
		ORDER BY 3 DESC, p.upvotes DESC, p.id
		LIMIT 20`, statewide, districtID, title, titleShapePattern(want))
	if len(out) > 5 {
		out = out[:5]
	}
	return out, err
}

// burstPosts are other accounts' posts from the last hour, public or not, with
// a title this close. It returns them only when they come from enough
// accounts to be a burst.
func (s *ParticipationStore) burstPosts(ctx context.Context, q rowsQuerier, title, authorID string) ([]int, error) {
	want := petitioncheck.Normalize(title)
	if want == "" {
		return nil, nil
	}
	match, score := s.trigramMatch()
	found, authors, err := closeTitles(ctx, q, title, burstSimilarity, `SELECT p.id, p.title, `+score+`, p.author_user_id::text
		FROM proposals p
		WHERE p.created_at > now() - make_interval(secs => $1)
		  AND p.author_user_id IS NOT NULL AND p.author_user_id::text <> $2
		  AND `+match+`
		ORDER BY p.id
		LIMIT 200`, burstWindow.Seconds(), authorID, title, titleShapePattern(want))
	if err != nil {
		return nil, err
	}
	distinct := map[string]bool{}
	for _, a := range authors {
		distinct[a] = true
	}
	if len(distinct)+1 < burstAuthors {
		return nil, nil
	}
	ids := make([]int, len(found))
	for i, f := range found {
		ids[i] = f.ID
	}
	return ids, nil
}

// publishHeldCheck is the duplicate check a held post must pass to be
// published, under the same title lock as a new post.
func publishHeldCheck(ctx context.Context, tx pgx.Tx, id int) error {
	var title, area string
	var statewide bool
	var district *int
	if err := tx.QueryRow(ctx, `SELECT title, statewide, district_id, COALESCE(area,'') FROM proposals WHERE id = $1`, id).
		Scan(&title, &statewide, &district, &area); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtextextended('petition:' || $1, 0))`,
		petitioncheck.Normalize(title)); err != nil {
		return err
	}
	d := 0
	if district != nil {
		d = *district
	}
	dup, err := duplicatePetition(ctx, tx, title, statewide, d, area)
	if err != nil {
		return err
	}
	if dup != 0 && dup != id {
		return &DuplicatePetitionError{ID: dup}
	}
	return nil
}
