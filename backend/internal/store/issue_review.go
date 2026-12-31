package store

// Correcting reports after they are filed. Reports come from the public: the
// same problem is reported more than once, the category or place can be wrong,
// and some say nothing at all. The daily review fixes what the record itself
// proves, through the admin API:
//
//   - a duplicate is linked to the original and leaves the public lists;
//   - the category and the place are corrected, and the routing worked out again;
//   - a report nobody could act on is marked "needs details";
//   - a title the app made from the category name is replaced by the reporter's
//     own form answers;
//   - a photo that shows somebody's private details is taken out of public view
//     while the report stays.
//
// The citizen's words are never changed. Every action is logged with what it
// replaced and can be undone.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
)

// Why a report is out of public view when a review, not a person, hid it. Any
// person hiding it clears this, and only a report that still has it is published
// again by a review action.
const (
	issueHiddenDuplicate    = "duplicate"
	issueHiddenNeedsDetails = "needs_details"
)

// IssueReviewError is a correction that cannot be made as asked; its text is
// shown to the admin.
type IssueReviewError string

func (e IssueReviewError) Error() string { return string(e) }

func (s *IssueStore) ensureReviewSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS duplicate_of_id INTEGER REFERENCES issues (id) ON DELETE SET NULL;
		CREATE INDEX IF NOT EXISTS idx_issues_duplicate_of ON issues (duplicate_of_id) WHERE duplicate_of_id IS NOT NULL;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS needs_details BOOLEAN NOT NULL DEFAULT FALSE;
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS hidden_reason TEXT NOT NULL DEFAULT '';
		-- The report's photo while NammaTN keeps it out of public view. photo_url is
		-- then empty, so no page, list, map or preview image can show it.
		ALTER TABLE issues ADD COLUMN IF NOT EXISTS withheld_photo_url TEXT NOT NULL DEFAULT '';
		-- The linked duplicate a follow or a confirmation came from, NULL for one a
		-- person made here. Undoing the link takes back exactly these.
		ALTER TABLE issue_follows ADD COLUMN IF NOT EXISTS via_issue_id INTEGER;
		ALTER TABLE issue_votes   ADD COLUMN IF NOT EXISTS via_issue_id INTEGER;
		CREATE INDEX IF NOT EXISTS idx_issue_follows_via ON issue_follows (via_issue_id) WHERE via_issue_id IS NOT NULL;
		CREATE INDEX IF NOT EXISTS idx_issue_votes_via ON issue_votes (via_issue_id) WHERE via_issue_id IS NOT NULL;

		CREATE TABLE IF NOT EXISTS issue_review_log (
			id         BIGSERIAL PRIMARY KEY,
			issue_id   INTEGER NOT NULL REFERENCES issues (id) ON DELETE CASCADE,
			action     TEXT NOT NULL,
			detail     JSONB NOT NULL DEFAULT '{}'::jsonb,
			actor_id   UUID REFERENCES users (id) ON DELETE SET NULL,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_issue_review_log_issue ON issue_review_log (issue_id, id DESC);`)
	return err
}

func logIssueReview(ctx context.Context, tx pgx.Tx, issueID int, action string, detail map[string]any, actorID string) error {
	b, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, `INSERT INTO issue_review_log (issue_id, action, detail, actor_id)
		VALUES ($1, $2, $3::jsonb, NULLIF($4,'')::uuid)`, issueID, action, string(b), actorID)
	return err
}

// reviewNote adds a NammaTN note to the thread without a notification: a routine
// correction is on the record but does not ring anyone's phone.
func reviewNote(ctx context.Context, tx pgx.Tx, issueID int, actorID, body string) error {
	_, err := tx.Exec(ctx, platformNoteSQL, issueID, actorID, body)
	return err
}

const platformNoteSQL = `
	INSERT INTO issue_updates (issue_id, user_id, body, update_type, is_official, official_label, official_dept, official_kind)
	VALUES ($1, NULLIF($2,'')::uuid, $3, 'official_reply', TRUE, 'NammaTN team', 'NammaTN', 'platform')`

// ── Duplicates ───────────────────────────────────────────────────────────────

type reviewIssue struct {
	public, confidential bool
	duplicateOf          int
	reporter, fixStatus  string
	hiddenReason         string
}

func lockReviewIssue(ctx context.Context, tx pgx.Tx, id int) (reviewIssue, error) {
	var r reviewIssue
	var slug string
	err := tx.QueryRow(ctx, `
		SELECT i.is_public, COALESCE(c.confidential, FALSE), COALESCE(c.slug,''), COALESCE(i.duplicate_of_id, 0),
			COALESCE(i.reporter_user_id::text,''), i.fix_status, i.hidden_reason
		FROM issues i LEFT JOIN issue_categories c ON c.id = i.category_id
		WHERE i.id = $1 FOR UPDATE OF i`, id).
		Scan(&r.public, &r.confidential, &slug, &r.duplicateOf, &r.reporter, &r.fixStatus, &r.hiddenReason)
	if errors.Is(err, pgx.ErrNoRows) {
		return r, ErrIssueNotFound
	}
	r.confidential = r.confidential || SensitiveCategory(slug)
	return r, err
}

func collectIDs[T any](ctx context.Context, tx pgx.Tx, query string, args ...any) ([]T, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[T])
}

// duplicateLog is what linking a duplicate changed on other reports.
type duplicateLog struct {
	Of        int   `json:"of"`
	Repointed []int `json:"repointed"`
}

// MarkIssueDuplicate links a report to the earlier one it repeats. It leaves the
// public lists, map and counts; its link leads to the original; its reporter and
// followers now follow the original, and people who confirmed it count there
// too. Repeating the same link changes nothing.
func (s *IssueStore) MarkIssueDuplicate(ctx context.Context, id, ofID int, actorID string) error {
	if id == ofID {
		return IssueReviewError("a report cannot be a duplicate of itself")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if err := lockLinked(ctx, tx, id, ofID); err != nil {
		return err
	}
	src, err := lockReviewIssue(ctx, tx, id)
	if err != nil {
		return err
	}
	dst, err := lockReviewIssue(ctx, tx, ofID)
	if err != nil {
		return err
	}
	switch {
	case src.duplicateOf == ofID:
		return nil
	case src.duplicateOf != 0:
		return IssueReviewError(fmt.Sprintf("already a duplicate of #%d", src.duplicateOf))
	case src.confidential || dst.confidential:
		return IssueReviewError("confidential reports are never linked")
	case !src.public || !dst.public:
		return IssueReviewError("both reports must be public")
	case dst.fixStatus == "verified":
		return IssueReviewError("the original is already fixed, so this may be a new problem")
	}

	if err := copySupport(ctx, tx, []int{id}, ofID, nil, nil); err != nil {
		return err
	}
	if err := recomputeGate(ctx, tx, ofID, "report"); err != nil {
		return err
	}
	entry := duplicateLog{Of: ofID}
	// Reports already linked to this one follow it to the original.
	if entry.Repointed, err = collectIDs[int](ctx, tx,
		`UPDATE issues SET duplicate_of_id = $2 WHERE duplicate_of_id = $1 RETURNING id`, id, ofID); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, `UPDATE issues SET duplicate_of_id = $2, is_public = FALSE, visibility_locked = TRUE,
		hidden_reason = $3, updated_at = now() WHERE id = $1`, id, ofID, issueHiddenDuplicate); err != nil {
		return err
	}
	if err := logIssueReview(ctx, tx, id, "duplicate", map[string]any{"of": entry.Of, "repointed": entry.Repointed}, actorID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.syncReviewedMedia(ctx, id)
	if src.reporter != "" {
		// No number here: the page links to the original only while it is public.
		s.reviewReply(ctx, id, actorID,
			"This is the same problem as an earlier report, so we linked them. You now follow the earlier report and will be told when it changes.\n\n"+
				"இதே பிரச்சினை முன்பே புகாரளிக்கப்பட்டுள்ளது; எனவே இரண்டையும் இணைத்துள்ளோம். இனி அந்த முந்தைய புகாரைப் பின்தொடர்கிறீர்கள்; அதில் மாற்றம் வந்தால் தெரிவிப்போம்.")
	}
	return nil
}

// UndoIssueDuplicate unlinks a report, taking back only the followers and
// confirmations the link had added. It is public again unless a person has hidden
// it since. False when the report is not a linked duplicate.
func (s *IssueStore) UndoIssueDuplicate(ctx context.Context, id int, actorID string) (bool, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	r, err := lockDuplicate(ctx, tx, id)
	if err != nil {
		return false, err
	}
	// The original may have been deleted, which clears duplicate_of_id.
	if r.duplicateOf == 0 && r.hiddenReason != issueHiddenDuplicate {
		return false, nil
	}
	if err := undoDuplicate(ctx, tx, id, r, actorID); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	s.syncReviewedMedia(ctx, id)
	return true, nil
}

// copySupport lets the followers, reporters and confirmers of some duplicates count
// on the report they lead to; followers and voters, when set, limit it to those users. Each row remembers the
// duplicate it came from; support that reached a duplicate from an earlier one
// keeps that source, so undoing the earlier link still finds it. What a person did
// on the report itself is never touched, and its own reporter is left out.
func copySupport(ctx context.Context, tx pgx.Tx, from []int, to int, followers, voters []string) error {
	if _, err := tx.Exec(ctx, `
		INSERT INTO issue_follows (issue_id, user_id, via_issue_id)
		SELECT $2, u, via FROM (
			SELECT user_id AS u, COALESCE(via_issue_id, issue_id) AS via FROM issue_follows WHERE issue_id = ANY($1)
			UNION ALL
			SELECT reporter_user_id, id FROM issues WHERE id = ANY($1) AND reporter_user_id IS NOT NULL
		) people
		WHERE ($3::text[] IS NULL OR u::text = ANY($3)) AND via <> $2
		  AND u IS DISTINCT FROM (SELECT reporter_user_id FROM issues WHERE id = $2)
		ORDER BY via ON CONFLICT DO NOTHING`, from, to, followers); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `
		INSERT INTO issue_votes (issue_id, user_id, gate, value, via_issue_id)
		SELECT $2, user_id, gate, value, COALESCE(via_issue_id, issue_id) FROM issue_votes
		WHERE issue_id = ANY($1) AND gate = 'report' AND value = 'confirm'
		  AND ($3::text[] IS NULL OR user_id::text = ANY($3)) AND via_issue_id IS DISTINCT FROM $2
		  AND user_id IS DISTINCT FROM (SELECT reporter_user_id FROM issues WHERE id = $2)
		ORDER BY issue_id ON CONFLICT DO NOTHING`, from, to, voters)
	return err
}

// lockLinked locks, in id order, the given reports and every report a link or its
// undoing may touch: the originals, the reports that lead or led to them, and
// those holding their support. One order for all means no deadlock; when another
// link was saved while this one waited, it is refused rather than locked late.
func lockLinked(ctx context.Context, tx pgx.Tx, ids ...int) error {
	const linked = `SELECT id FROM issues
		WHERE id = ANY($1) OR duplicate_of_id = ANY($1)
		   OR id IN (SELECT duplicate_of_id FROM issues WHERE id = ANY($1))
		   OR id IN (SELECT issue_id FROM issue_votes WHERE via_issue_id = ANY($1))
		   OR id IN (SELECT jsonb_array_elements_text(detail->'repointed')::int FROM issue_review_log
		             WHERE issue_id = ANY($1) AND action = 'duplicate' AND jsonb_typeof(detail->'repointed') = 'array')
		ORDER BY id`
	locked, err := collectIDs[int](ctx, tx, linked+` FOR UPDATE`, ids)
	if err != nil {
		return err
	}
	now, err := collectIDs[int](ctx, tx, linked, ids)
	if err != nil {
		return err
	}
	if slices.ContainsFunc(now, func(id int) bool { return !slices.Contains(locked, id) }) {
		return errReportChanged
	}
	return nil
}

// lockDuplicate locks a report for undoing its link. A vote being saved on the
// original is waited for, and counted.
func lockDuplicate(ctx context.Context, tx pgx.Tx, id int) (reviewIssue, error) {
	if err := lockLinked(ctx, tx, id); err != nil {
		return reviewIssue{}, err
	}
	return lockReviewIssue(ctx, tx, id)
}

// undoDuplicate is UndoIssueDuplicate on a report locked by lockDuplicate.
func undoDuplicate(ctx context.Context, tx pgx.Tx, id int, r reviewIssue, actorID string) error {
	var logID int64
	var raw []byte
	var entry duplicateLog
	err := tx.QueryRow(ctx, `SELECT id, detail FROM issue_review_log
		WHERE issue_id = $1 AND action = 'duplicate' ORDER BY id DESC LIMIT 1`, id).Scan(&logID, &raw)
	if err != nil && !errors.Is(err, pgx.ErrNoRows) {
		return err
	}
	if err == nil {
		if err := json.Unmarshal(raw, &entry); err != nil {
			return err
		}
	}
	// Reports that led here before the link lead here again, unless they have been
	// linked or unlinked themselves since.
	back, err := collectIDs[int](ctx, tx, `
		UPDATE issues i SET duplicate_of_id = $1
		WHERE i.id = ANY($2) AND i.duplicate_of_id = $3 AND NOT EXISTS (
			SELECT 1 FROM issue_review_log l
			WHERE l.issue_id = i.id AND l.id > $4 AND l.action IN ('duplicate', 'undo_duplicate'))
		RETURNING i.id`, id, entry.Repointed, r.duplicateOf, logID)
	if err != nil {
		return err
	}
	earlier, err := collectIDs[int](ctx, tx, `SELECT DISTINCT issue_id FROM issue_votes WHERE via_issue_id = $1 ORDER BY issue_id`, id)
	if err != nil {
		return err
	}
	// What came through this report goes from everywhere; what came through the
	// reports that lead here again goes from the former original only.
	const taken = `WHERE via_issue_id = $1 OR (issue_id = $2 AND via_issue_id = ANY($3))`
	unfollowed, err := collectIDs[string](ctx, tx, `WITH gone AS (DELETE FROM issue_follows `+taken+` RETURNING issue_id, user_id)
		SELECT user_id::text FROM gone WHERE issue_id = $2`, id, r.duplicateOf, back)
	if err != nil {
		return err
	}
	unvoted, err := collectIDs[string](ctx, tx, `WITH gone AS (DELETE FROM issue_votes `+taken+` RETURNING issue_id, user_id)
		SELECT user_id::text FROM gone WHERE issue_id = $2`, id, r.duplicateOf, back)
	if err != nil {
		return err
	}
	if r.duplicateOf != 0 {
		// Somebody who also backed a report still linked to the original stays with it.
		others, err := collectIDs[int](ctx, tx, `SELECT id FROM issues WHERE duplicate_of_id = $1 AND id <> $2 ORDER BY id`, r.duplicateOf, id)
		if err != nil {
			return err
		}
		if err := copySupport(ctx, tx, others, r.duplicateOf, unfollowed, unvoted); err != nil {
			return err
		}
	}
	// The reports that lead here again bring their support back.
	if err := copySupport(ctx, tx, back, id, nil, nil); err != nil {
		return err
	}
	changed := []int{id}
	if r.duplicateOf != 0 {
		changed = append(changed, r.duplicateOf)
	}
	for _, n := range earlier {
		if n != r.duplicateOf {
			changed = append(changed, n)
		}
	}
	for _, n := range changed {
		if err := recomputeGate(ctx, tx, n, "report"); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE issues SET duplicate_of_id = NULL,
		is_public = is_public OR hidden_reason = $2,
		visibility_locked = visibility_locked AND hidden_reason <> $2,
		hidden_reason = CASE WHEN hidden_reason = $2 THEN '' ELSE hidden_reason END,
		updated_at = now() WHERE id = $1`, id, issueHiddenDuplicate); err != nil {
		return err
	}
	return logIssueReview(ctx, tx, id, "undo_duplicate", map[string]any{"of": r.duplicateOf}, actorID)
}

// ── Needs details ────────────────────────────────────────────────────────────

// SetNeedsDetails marks a report that does not say enough to act on, or clears
// the mark. hide also takes it out of public view, until its reporter adds a
// photo or a line about it (answerNeedsDetails). A reporter with an account is
// asked for the details in the thread.
func (s *IssueStore) SetNeedsDetails(ctx context.Context, id int, needed, hide bool, actorID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	r, err := lockReviewIssue(ctx, tx, id)
	if err != nil {
		return err
	}
	if r.confidential {
		return IssueReviewError("confidential reports are not marked")
	}
	if r.duplicateOf != 0 {
		return IssueReviewError("this report is linked as a duplicate")
	}
	var already bool
	if err := tx.QueryRow(ctx, `SELECT needs_details FROM issues WHERE id = $1`, id).Scan(&already); err != nil {
		return err
	}
	hideNow := needed && hide && r.public
	showNow := !needed && r.hiddenReason == issueHiddenNeedsDetails
	if already == needed && !hideNow && !showNow {
		return nil
	}
	switch {
	case hideNow:
		_, err = tx.Exec(ctx, `UPDATE issues SET needs_details = TRUE, is_public = FALSE, visibility_locked = TRUE,
			hidden_reason = $2, updated_at = now() WHERE id = $1`, id, issueHiddenNeedsDetails)
	case showNow:
		_, err = tx.Exec(ctx, `UPDATE issues SET needs_details = FALSE, is_public = TRUE, visibility_locked = FALSE,
			hidden_reason = '', updated_at = now() WHERE id = $1`, id)
	default:
		_, err = tx.Exec(ctx, `UPDATE issues SET needs_details = $2, updated_at = now() WHERE id = $1`, id, needed)
	}
	if err != nil {
		return err
	}
	if err := logIssueReview(ctx, tx, id, "needs_details", map[string]any{"needed": needed, "hid": hideNow, "showed": showNow}, actorID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if hideNow || showNow {
		s.syncReviewedMedia(ctx, id)
	}
	if needed && !already && r.reporter != "" {
		s.reviewReply(ctx, id, actorID,
			"This report does not say enough for anyone to act on it. Please add an update here with the exact place, what is wrong, or a photo.\n\n"+
				"இந்தப் புகாரில் நடவடிக்கை எடுக்கப் போதுமான விவரம் இல்லை. சரியான இடம், என்ன பிரச்சினை அல்லது ஒரு புகைப்படத்தை இங்கே சேர்க்கவும்.")
	}
	return nil
}

// minDetailRunes is how much a reporter's update must say, without a photo, to
// answer "needs details".
const minDetailRunes = 15

// answerNeedsDetails clears the mark when the reporter adds a photo or says more,
// and puts the report back in public view if the mark had hidden it.
func (s *IssueStore) answerNeedsDetails(ctx context.Context, in AddUpdateInput) {
	if in.UserID == "" || (in.PhotoURL == "" && utf8.RuneCountInString(strings.TrimSpace(in.Body)) < minDetailRunes) {
		return
	}
	var mine bool
	if err := s.pool.QueryRow(ctx, `SELECT needs_details AND reporter_user_id = $2::uuid FROM issues WHERE id = $1`,
		in.IssueID, in.UserID).Scan(&mine); err != nil || !mine {
		return
	}
	if err := s.SetNeedsDetails(ctx, in.IssueID, false, false, in.UserID); err != nil {
		slog.Warn("issue review: clear needs-details", "issue", in.IssueID, "err", err)
	}
}

// ── Photo ────────────────────────────────────────────────────────────────────

// SetIssuePhotoHidden takes a report's photo out of public view, or puts it
// back. The report itself stays as it is. Repeating it finishes a move of the
// file that broke off, so a failed call is simply made again.
func (s *IssueStore) SetIssuePhotoHidden(ctx context.Context, id int, hidden bool, actorID string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := lockReviewIssue(ctx, tx, id); err != nil {
		return err
	}
	var photo, withheld string
	if err := tx.QueryRow(ctx, `SELECT photo_url, withheld_photo_url FROM issues WHERE id = $1`, id).Scan(&photo, &withheld); err != nil {
		return err
	}
	if photo == "" && withheld == "" {
		return IssueReviewError("this report has no photo")
	}
	if hidden != (withheld != "") {
		note := "NammaTN hid this report's photo because it shows someone's private details."
		if hidden {
			_, err = tx.Exec(ctx, `UPDATE issues SET withheld_photo_url = photo_url, photo_url = '', updated_at = now() WHERE id = $1`, id)
		} else {
			note = "NammaTN put this report's photo back."
			_, err = tx.Exec(ctx, `UPDATE issues SET photo_url = withheld_photo_url, withheld_photo_url = '', updated_at = now() WHERE id = $1`, id)
		}
		if err != nil {
			return err
		}
		if err := logIssueReview(ctx, tx, id, "photo", map[string]any{"hidden": hidden}, actorID); err != nil {
			return err
		}
		if err := reviewNote(ctx, tx, id, actorID, note); err != nil {
			return err
		}
	}
	// Always, before the file moves: the move updates this same row.
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	return s.SyncIssueMedia(context.WithoutCancel(ctx), id)
}

// ── Category, place, department, title ───────────────────────────────────────

// IssueCorrection is what a review changes on a report. Nil fields stay as they
// are. At most one of the place fields may be set.
type IssueCorrection struct {
	CategorySlug *string `json:"categorySlug"`
	// DepartmentSlug sets the department outright. Without it, a corrected
	// category or place moves the report only if the old department was the one
	// the routing rules gave; a department somebody chose is kept.
	DepartmentSlug *string `json:"departmentSlug"`
	// PlaceFromGPS takes the district, taluk, village and constituency from the
	// report's own GPS point.
	PlaceFromGPS bool `json:"placeFromGps"`
	// DropGPS removes a point that is not where the problem is (a phone's location
	// far from the place the report names) and keeps the constituency.
	DropGPS bool `json:"dropGps"`
	// AcID moves the report to a constituency and its district. It drops a GPS
	// point outside that constituency.
	AcID *int `json:"acId"`
	// AutoTitle replaces a title the app made from the category name with one from
	// the reporter's form answers. A title the reporter wrote is refused.
	AutoTitle bool `json:"autoTitle"`
	// Undo puts back everything the last correction changed. It stands alone.
	Undo bool `json:"undo"`
}

// correctedColumns are all a correction may write. Each correction logs them
// before and after, so undoing it restores the row exactly: the reporter's
// answers, GPS point and chosen station included.
const correctedColumns = `title, category_id, department_slug, district_id, taluk_id, village_id, ac_id,
	latitude, longitude, attributes, police_station_id, wing_slug, water_asset_id, local_body_id, ward_id, delivery_agency_slug`

// correctedSnapshot reads those columns of issue $1 as one JSON object.
const correctedSnapshot = `SELECT to_jsonb(x) FROM (SELECT ` + correctedColumns + ` FROM issues WHERE id = $1) x`

const errReportChanged = IssueReviewError("the report changed in the meantime; look at it again")

// sameSecrecy refuses to move a report into or out of a confidential category, as
// the categories stand now: an admin may have changed one since. They stay locked
// until the move is saved. category is SQL for the new category's id, from $2.
func sameSecrecy(ctx context.Context, tx pgx.Tx, id int, category string, arg any) error {
	rows, err := tx.Query(ctx, `
		SELECT c.id, c.slug, c.confidential, i.category_id IS DISTINCT FROM `+category+`
		FROM issue_categories c, issues i
		WHERE i.id = $1 AND (c.id = i.category_id OR c.id = `+category+`) ORDER BY c.id FOR SHARE OF c`, id, arg)
	if err != nil {
		return err
	}
	var catID int
	var slug string
	var confidential, moves, refused bool
	if _, err := pgx.ForEachRow(rows, []any{&catID, &slug, &confidential, &moves}, func() error {
		refused = refused || moves && (confidential || SensitiveCategory(slug))
		return nil
	}); err != nil {
		return err
	}
	if refused {
		return errSecretCategory
	}
	return nil
}

const errSecretCategory = IssueReviewError("a report is never moved into or out of a confidential category")

// UndoCorrection puts back what the last correction changed. Refused when the
// report has changed since, so a later decision (a reassignment) is never lost.
func (s *IssueStore) UndoCorrection(ctx context.Context, id int, actorID string) (*IssueDetail, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := lockReviewIssue(ctx, tx, id); err != nil {
		return nil, err
	}
	var logID int64
	var same bool
	err = tx.QueryRow(ctx, `
		SELECT l.id, l.detail->'after' = (`+correctedSnapshot+`)
		FROM issue_review_log l
		WHERE l.issue_id = $1 AND l.action = 'correct' AND NOT EXISTS (
			SELECT 1 FROM issue_review_log u
			WHERE u.issue_id = $1 AND u.action = 'undo_correct' AND (u.detail->>'undoes')::bigint = l.id)
		ORDER BY l.id DESC LIMIT 1`, id).Scan(&logID, &same)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, IssueReviewError("there is no correction to undo")
	}
	if err != nil {
		return nil, err
	}
	if !same {
		return nil, errReportChanged
	}
	if err := sameSecrecy(ctx, tx, id, `(SELECT (detail->'before'->>'category_id')::int FROM issue_review_log WHERE id = $2)`, logID); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE issues SET (`+correctedColumns+`) = (
			SELECT `+correctedColumns+` FROM jsonb_populate_record(NULL::issues,
				(SELECT detail->'before' FROM issue_review_log WHERE id = $2))), updated_at = now()
		WHERE id = $1`, id, logID); err != nil {
		return nil, err
	}
	if err := logIssueReview(ctx, tx, id, "undo_correct", map[string]any{"undoes": logID}, actorID); err != nil {
		return nil, err
	}
	if err := reviewNote(ctx, tx, id, actorID, "The last correction by NammaTN was undone."); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.Get(ctx, id, actorID)
}

// CorrectIssue applies a review's correction and works the routing out again. It
// returns the updated report. Everything is worked out first, without holding a
// connection; the write then refuses a report that changed in the meantime.
func (s *IssueStore) CorrectIssue(ctx context.Context, id int, c IssueCorrection, actorID string) (*IssueDetail, error) {
	places := 0
	for _, set := range []bool{c.PlaceFromGPS, c.DropGPS, c.AcID != nil} {
		if set {
			places++
		}
	}
	if places > 1 {
		return nil, IssueReviewError("choose one way to correct the place")
	}
	if c.Undo {
		if places > 0 || c.CategorySlug != nil || c.DepartmentSlug != nil || c.AutoTitle {
			return nil, IssueReviewError("undo stands alone")
		}
		return s.UndoCorrection(ctx, id, actorID)
	}
	if places == 0 && c.CategorySlug == nil && c.DepartmentSlug == nil && !c.AutoTitle {
		return nil, IssueReviewError("nothing to correct")
	}

	var in CreateIssueInput
	var catName, catDept, dept, attrs, snapshot string
	var confidential bool
	var station, waterAsset int
	err := s.pool.QueryRow(ctx, `
		SELECT (`+correctedSnapshot+`)::text, COALESCE(c.confidential, FALSE), COALESCE(i.police_station_id,0), COALESCE(i.water_asset_id,0),
			i.title, COALESCE(c.slug,''), COALESCE(c.name,''), COALESCE(c.department_slug,''), COALESCE(i.department_slug,''),
			COALESCE(i.district_id,0), COALESCE(i.taluk_id,0), COALESCE(i.village_id,0), COALESCE(i.ac_id,0),
			COALESCE(i.latitude,0), COALESCE(i.longitude,0), COALESCE(i.attributes::text,'{}')
		FROM issues i LEFT JOIN issue_categories c ON c.id = i.category_id WHERE i.id = $1`, id).
		Scan(&snapshot, &confidential, &station, &waterAsset, &in.Title, &in.CategorySlug, &catName, &catDept, &dept,
			&in.DistrictID, &in.TalukID, &in.VillageID, &in.AcID, &in.Latitude, &in.Longitude, &attrs)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrIssueNotFound
	}
	if err != nil {
		return nil, err
	}
	confidential = confidential || SensitiveCategory(in.CategorySlug)
	if err := json.Unmarshal([]byte(attrs), &in.Attributes); err != nil {
		return nil, err
	}
	before := in
	oldRoute, err := s.routeIssue(ctx, before, catDept)
	if err != nil {
		return nil, err
	}
	now := map[string]any{}
	record := func(key string, old, new any) {
		if old != new {
			now[key] = new
		}
	}

	if c.CategorySlug != nil && *c.CategorySlug != in.CategorySlug {
		slug := strings.TrimSpace(*c.CategorySlug)
		var newConfidential bool
		err := s.pool.QueryRow(ctx, `SELECT name, COALESCE(department_slug,''), confidential FROM issue_categories WHERE slug = $1 AND active`, slug).
			Scan(&catName, &catDept, &newConfidential)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, IssueReviewError("unknown category " + slug)
		}
		if err != nil {
			return nil, err
		}
		if confidential || newConfidential || SensitiveCategory(slug) {
			return nil, errSecretCategory
		}
		in.CategorySlug = slug
		// The answers belong to the old category's form; keep those the new one shares.
		kept, msg := ValidateAttributes(slug, in.Attributes)
		if msg != "" {
			kept = map[string]any{}
		}
		in.Attributes = kept
	}

	switch {
	case c.PlaceFromGPS:
		if in.Latitude == 0 || in.Longitude == 0 {
			return nil, IssueReviewError("the report has no GPS point")
		}
		if err := s.pool.QueryRow(ctx, `
			WITH p AS (SELECT ST_SetSRID(ST_MakePoint($1, $2), 4326) AS g)
			SELECT
				COALESCE((SELECT d.id FROM districts d, p WHERE d.geom IS NOT NULL AND ST_Contains(d.geom, p.g) ORDER BY d.id LIMIT 1), 0),
				COALESCE((SELECT t.id FROM taluks t, p WHERE t.geom IS NOT NULL AND ST_Contains(t.geom, p.g) ORDER BY t.id LIMIT 1), 0),
				COALESCE((SELECT v.id FROM villages v, p WHERE v.geom IS NOT NULL AND ST_Contains(v.geom, p.g) ORDER BY v.id LIMIT 1), 0),
				COALESCE((SELECT a.id FROM assembly_constituencies a, p WHERE a.geom IS NOT NULL AND ST_Contains(a.geom, p.g) ORDER BY a.id LIMIT 1), 0)`,
			in.Longitude, in.Latitude).Scan(&in.DistrictID, &in.TalukID, &in.VillageID, &in.AcID); err != nil {
			return nil, err
		}
		if in.DistrictID == 0 || in.AcID == 0 {
			return nil, IssueReviewError("the GPS point is outside Tamil Nadu's mapped districts")
		}
	case c.DropGPS:
		if in.Latitude == 0 || in.Longitude == 0 {
			return nil, IssueReviewError("the report has no GPS point")
		}
		if in.AcID == 0 {
			return nil, IssueReviewError("without the GPS point the report would have no place")
		}
		in.Latitude, in.Longitude = 0, 0
	case c.AcID != nil:
		var district *int
		var inside *bool
		err := s.pool.QueryRow(ctx, `SELECT district_id, ST_Contains(geom, ST_SetSRID(ST_MakePoint($2, $3), 4326))
			FROM assembly_constituencies WHERE id = $1`, *c.AcID, in.Longitude, in.Latitude).Scan(&district, &inside)
		if errors.Is(err, pgx.ErrNoRows) || (err == nil && district == nil) {
			return nil, IssueReviewError("unknown constituency")
		}
		if err != nil {
			return nil, err
		}
		if *c.AcID != in.AcID {
			// Taluk and village were for the old place.
			in.TalukID, in.VillageID = 0, 0
		}
		in.AcID, in.DistrictID = *c.AcID, *district
		if inside == nil || !*inside {
			in.Latitude, in.Longitude = 0, 0
		}
	}

	// A title the app made up follows the category and place it was made from.
	made, suffix, err := s.appMadeTitle(ctx, before)
	if err != nil {
		return nil, err
	}
	if c.AutoTitle && !made {
		return nil, IssueReviewError("the reporter wrote this title, so it stays")
	}
	if made && (c.AutoTitle || in.CategorySlug != before.CategorySlug || in.AcID != before.AcID) {
		in.Title = catName
		if suffix && in.AcID > 0 {
			var acName string
			if err := s.pool.QueryRow(ctx, `SELECT COALESCE(name,'') FROM assembly_constituencies WHERE id = $1`, in.AcID).Scan(&acName); err != nil {
				return nil, err
			}
			if acName != "" {
				in.Title = catName + " — " + acName
			}
		}
		in.Title = s.improveAutoTitle(ctx, in.Title, in.CategorySlug, in.AcID, in.Attributes)
	}

	if c.DepartmentSlug != nil {
		in.DepartmentSlug = strings.TrimSpace(*c.DepartmentSlug)
	}
	route, err := s.routeIssue(ctx, in, catDept)
	if err != nil {
		return nil, err
	}
	if in.CategorySlug == before.CategorySlug {
		// Same for a station or waterbody the reporter picked: only the category
		// decides whether it still belongs on the report.
		if station != 0 && station != oldRoute.policeStationID {
			route.policeStationID = station
		}
		if waterAsset != 0 && waterAsset != oldRoute.waterAssetID {
			route.waterAssetID = waterAsset
		}
	}
	newDept := route.departmentSlug
	if c.DepartmentSlug == nil && (dept != oldRoute.departmentSlug || newDept == "") {
		newDept = dept
	}

	record("title", before.Title, in.Title)
	record("category", before.CategorySlug, in.CategorySlug)
	record("department", dept, newDept)
	record("districtId", before.DistrictID, in.DistrictID)
	record("talukId", before.TalukID, in.TalukID)
	record("villageId", before.VillageID, in.VillageID)
	record("acId", before.AcID, in.AcID)
	record("latitude", before.Latitude, in.Latitude)
	record("longitude", before.Longitude, in.Longitude)
	if len(now) == 0 {
		return s.Get(ctx, id, actorID)
	}

	// Only what a changed category or place decides is worked out again, so an
	// autotitle never moves a report to another police station.
	moved := in.CategorySlug != before.CategorySlug || places > 0
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := lockReviewIssue(ctx, tx, id); err != nil {
		return nil, err
	}
	var same bool
	if err := tx.QueryRow(ctx, `SELECT $2::jsonb = (`+correctedSnapshot+`)`, id, snapshot).Scan(&same); err != nil {
		return nil, err
	}
	if !same {
		return nil, errReportChanged
	}
	if err := sameSecrecy(ctx, tx, id, `(SELECT x.id FROM issue_categories x WHERE x.slug = $2)`, in.CategorySlug); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `
		UPDATE issues SET title = $2,
			category_id = COALESCE((SELECT id FROM issue_categories WHERE slug = $3), category_id),
			department_slug = NULLIF($4,''), district_id = NULLIF($5::int,0), taluk_id = NULLIF($6::int,0),
			village_id = NULLIF($7::int,0), ac_id = NULLIF($8::int,0),
			latitude = NULLIF($9::float8,0), longitude = NULLIF($10::float8,0), attributes = $11::jsonb,
			police_station_id = CASE WHEN $12 THEN NULLIF($13::int,0) ELSE police_station_id END,
			wing_slug = CASE WHEN $12 THEN NULLIF($14,'') ELSE wing_slug END,
			water_asset_id = CASE WHEN $12 THEN NULLIF($15::int,0) ELSE water_asset_id END,
			local_body_id = CASE WHEN $12 THEN NULLIF($16::int,0) ELSE local_body_id END,
			ward_id = CASE WHEN $12 THEN NULLIF($17::int,0) ELSE ward_id END,
			delivery_agency_slug = CASE WHEN $12 THEN NULLIF($18,'') ELSE delivery_agency_slug END,
			updated_at = now()
		WHERE id = $1`,
		id, in.Title, in.CategorySlug, newDept, in.DistrictID, in.TalukID, in.VillageID, in.AcID,
		in.Latitude, in.Longitude, string(mustJSON(in.Attributes)),
		moved, route.policeStationID, route.wingSlug, route.waterAssetID, route.localBodyID, route.wardID, route.deliveryAgencySlug); err != nil {
		return nil, err
	}
	var after string
	if err := tx.QueryRow(ctx, `SELECT (`+correctedSnapshot+`)::text`, id).Scan(&after); err != nil {
		return nil, err
	}
	if err := logIssueReview(ctx, tx, id, "correct", map[string]any{
		"before": json.RawMessage(snapshot), "after": json.RawMessage(after)}, actorID); err != nil {
		return nil, err
	}
	if note := s.correctionNote(ctx, tx, in, catName, newDept, now); note != "" {
		if err := reviewNote(ctx, tx, id, actorID, note); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return s.Get(ctx, id, actorID)
}

// correctionNote says in the thread what changed, in words.
func (s *IssueStore) correctionNote(ctx context.Context, tx pgx.Tx, in CreateIssueInput, catName, dept string, now map[string]any) string {
	var parts []string
	if _, ok := now["category"]; ok {
		parts = append(parts, "category: "+catName)
	}
	_, district := now["districtId"]
	_, ac := now["acId"]
	if district || ac {
		var acName, districtName string
		_ = tx.QueryRow(ctx, `SELECT COALESCE((SELECT name FROM assembly_constituencies WHERE id = $1),''),
			COALESCE((SELECT name FROM districts WHERE id = $2),'')`, in.AcID, in.DistrictID).Scan(&acName, &districtName)
		if place := strings.Trim(acName+", "+districtName, ", "); place != "" {
			parts = append(parts, "place: "+place)
		}
	}
	if _, ok := now["department"]; ok {
		var name string
		_ = tx.QueryRow(ctx, `SELECT name FROM departments WHERE slug = $1`, dept).Scan(&name)
		if name != "" {
			parts = append(parts, "department: "+name)
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "Corrected by NammaTN — " + strings.Join(parts, "; ") + "."
}

func mustJSON(m map[string]any) []byte {
	if len(m) == 0 {
		return []byte("{}")
	}
	b, err := json.Marshal(m)
	if err != nil {
		return []byte("{}")
	}
	return b
}

func (s *IssueStore) syncReviewedMedia(ctx context.Context, id int) {
	if err := s.SyncIssueMedia(context.WithoutCancel(ctx), id); err != nil {
		slog.Warn("issue media: sync after review", "issue", id, "err", err)
	}
}

// reviewReply is a NammaTN reply that notifies the reporter alone: followers of a
// report that has just been hidden can no longer open it. The review itself is
// already saved, so a failed reply is only logged.
func (s *IssueStore) reviewReply(ctx context.Context, id int, actorID, body string) {
	ctx = context.WithoutCancel(ctx)
	if _, err := s.pool.Exec(ctx, platformNoteSQL, id, actorID, body); err != nil {
		slog.Warn("issue review: reply", "issue", id, "err", err)
		return
	}
	if s.notifier == nil {
		return
	}
	meta := s.issueMeta(ctx, id)
	if meta.Reporter == "" {
		return
	}
	s.notifier.EnqueueOne(NotifyInput{
		RecipientID: meta.Reporter, ActorID: actorID, ActorName: "NammaTN", Type: "official_reply", IssueID: id,
		Title: "NammaTN replied to your report", Body: "Open your report to read the reply.", Sensitive: meta.Sensitive,
	})
}
