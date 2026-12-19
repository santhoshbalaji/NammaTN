package store

// Moderating and answering petitions. Nothing here deletes a petition: hiding
// and merging change its visibility and can both be undone. The one path that
// removes a row is the moderation queue's "remove", for unlawful content.

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

var (
	// ErrPetitionMerged: the petition was folded into another one.
	ErrPetitionMerged = errors.New("this petition has been merged")
	// ErrPetitionNotPublic: the action needs a published petition.
	ErrPetitionNotPublic = errors.New("this petition is not public")
	// ErrPetitionTargetMerged: merges are undone newest first.
	ErrPetitionTargetMerged = errors.New("undo the merge of the target petition first")
	// ErrPetitionChanged: another admin changed the petition at the same time.
	ErrPetitionChanged = errors.New("the petition changed, try again")
)

// PetitionInputError is a request the caller has to correct.
type PetitionInputError string

func (e PetitionInputError) Error() string { return string(e) }

// Why a petition is not public. The author is told, in these words.
var petitionHiddenText = map[string]struct{ en, ta string }{
	"vague": {
		"It did not say what should change, or where.",
		"என்ன மாற வேண்டும், எங்கே என்று அதில் குறிப்பிடப்படவில்லை.",
	},
	"place_problem": {
		"It is about a problem at a place. Report it with a photo and location instead.",
		"அது ஓர் இடத்தில் உள்ள பிரச்சினை பற்றியது. அதற்குப் பதிலாக, புகைப்படம் மற்றும் இருப்பிடத்துடன் புகார் செய்யுங்கள்.",
	},
	"personal_request": {
		"It is about a personal application or benefit, which a public petition cannot decide. Please use the official CM Helpline, or call 1100.",
		"அது தனிப்பட்ட விண்ணப்பம் அல்லது பயன் பற்றியது; அதைப் பொது மனுவால் தீர்க்க முடியாது. அதிகாரப்பூர்வ முதல்வர் உதவி மையத்தைப் பயன்படுத்துங்கள், அல்லது 1100-ஐ அழையுங்கள்.",
	},
	"moderation": {
		"A NammaTN moderator hid it.",
		"நம்ம TN நெறியாளர் ஒருவர் அதை மறைத்துள்ளார்.",
	},
	// Set only when a post is created (petition_review.go); an admin cannot
	// choose it.
	reviewHiddenReason: {
		"It is being checked before it goes public.",
		"பொதுவில் வெளியிடும் முன் அது சரிபார்க்கப்படுகிறது.",
	},
}

func logPetitionAction(ctx context.Context, tx pgx.Tx, id int, action, reason string, detail map[string]any, actorID string) error {
	if detail == nil {
		detail = map[string]any{}
	}
	var actor any
	if actorID != "" {
		actor = actorID
	}
	_, err := tx.Exec(ctx, `INSERT INTO proposal_moderation_log (proposal_id, action, reason, detail, actor_id)
		VALUES ($1,$2,$3,$4,$5)`, id, action, reason, detail, actor)
	return err
}

type lockedPetition struct {
	visibility, status, response, hiddenReason string
	departmentSlug, departmentName             string
	statewide                                  bool
	level                                      int
	milestoneAt                                *time.Time
	mergedInto                                 *int
}

func (p lockedPetition) signingOpen() bool {
	return petitionSigningOpen(petitionDisplayStatus(p.visibility, p.status, p.response, p.milestoneAt))
}

// lockPetitions locks the rows in id order, so two merges cannot deadlock.
// Ids that do not exist are absent from the result.
func lockPetitions(ctx context.Context, tx pgx.Tx, ids ...int) (map[int]lockedPetition, error) {
	rows, err := tx.Query(ctx, `SELECT p.id, p.visibility, p.status, p.response, p.hidden_reason,
		COALESCE(p.department_slug,''), COALESCE((SELECT d.name FROM departments d WHERE d.slug = p.department_slug),''),
		p.statewide, p.milestone_level, p.milestone_at, p.merged_into_id
		FROM proposals p WHERE p.id = ANY($1) ORDER BY p.id FOR UPDATE`, ids)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[int]lockedPetition{}
	for rows.Next() {
		var id int
		var p lockedPetition
		if err := rows.Scan(&id, &p.visibility, &p.status, &p.response, &p.hiddenReason,
			&p.departmentSlug, &p.departmentName, &p.statewide, &p.level, &p.milestoneAt, &p.mergedInto); err != nil {
			return nil, err
		}
		out[id] = p
	}
	return out, rows.Err()
}

func recountSignatures(ctx context.Context, tx pgx.Tx, id int) (int, error) {
	var n int
	err := tx.QueryRow(ctx, `UPDATE proposals SET upvotes =
		(SELECT count(*) FROM proposal_votes WHERE proposal_id = $1) WHERE id = $1 RETURNING upvotes`, id).Scan(&n)
	return n, err
}

// ---- Visibility ----

// SetPetitionVisibility hides a petition ("hidden", with a reason) or makes it
// public again ("published"). Publishing a merged petition undoes the merge.
// Repeating a call changes nothing.
func (s *ParticipationStore) SetPetitionVisibility(ctx context.Context, id int, visibility, reason, actorID string) error {
	switch visibility {
	case "published":
		reason = ""
	case "hidden":
		if !adminHiddenReason(reason) {
			return PetitionInputError("reason must be vague, place_problem, personal_request or moderation")
		}
	default:
		return PetitionInputError("visibility must be published or hidden")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	n, err := setPetitionVisibilityTx(ctx, tx, id, visibility, reason, actorID)
	if err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	switch {
	case n.hidden:
		s.notifyHidden(ctx, id, reason, n.fromReview, actorID)
	case n.restored && n.fromReview:
		s.notifyPublished(ctx, id, actorID)
	case n.restored:
		s.notifyRestored(ctx, id, actorID)
	}
	return nil
}

// visibilityNotice is what the author is owed once a visibility change
// commits.
type visibilityNotice struct {
	hidden     bool // it was public, or held for review, and is now hidden
	restored   bool // it is public again, or for the first time
	fromReview bool // it was held for review: it was never public
}

// setPetitionVisibilityTx is SetPetitionVisibility inside the caller's
// transaction, for an already validated visibility and reason. It reports
// which notice the author is owed once the transaction commits. Publishing a
// post held for review first runs the duplicate check a new post gets.
func setPetitionVisibilityTx(ctx context.Context, tx pgx.Tx, id int, visibility, reason, actorID string) (n visibilityNotice, err error) {
	// A merged petition's target has to be locked with it, so find it first.
	var into *int
	err = tx.QueryRow(ctx, `SELECT merged_into_id FROM proposals WHERE id = $1`, id).Scan(&into)
	if errors.Is(err, pgx.ErrNoRows) {
		return n, ErrNotFound
	}
	if err != nil {
		return n, err
	}
	ids := []int{id}
	if into != nil {
		ids = append(ids, *into)
	}
	locked, err := lockPetitions(ctx, tx, ids...)
	if err != nil {
		return n, err
	}
	p, ok := locked[id]
	if !ok {
		return n, ErrNotFound
	}
	if (into == nil) != (p.mergedInto == nil) || (into != nil && *into != *p.mergedInto) {
		return n, ErrPetitionChanged
	}

	switch {
	case visibility == "hidden" && p.visibility == "merged":
		return n, ErrPetitionMerged
	case visibility == "hidden" && p.visibility == "hidden" && p.hiddenReason == reason:
		return n, nil
	case visibility == "published" && p.visibility == "published":
		return n, nil
	case visibility == "published" && p.visibility == "merged":
		n.restored = true
		return n, unmergePetition(ctx, tx, id, into, locked, actorID)
	}
	n.fromReview = p.visibility == "hidden" && p.hiddenReason == reviewHiddenReason
	if visibility == "published" && n.fromReview {
		// Someone may have published the same ask in the same place meanwhile;
		// then it is merged instead.
		if err := publishHeldCheck(ctx, tx, id); err != nil {
			return n, err
		}
	}
	// Publishing again also drops the link to a report it was moved to.
	// Leaving review records when an admin decided.
	if _, err := tx.Exec(ctx, `UPDATE proposals SET visibility = $2, hidden_reason = $3,
		moved_issue_id = CASE WHEN $2 = 'published' THEN NULL ELSE moved_issue_id END,
		reviewed_at = CASE WHEN $4 THEN now() ELSE reviewed_at END, updated_at = now()
		WHERE id = $1`, id, visibility, reason, n.fromReview); err != nil {
		return n, err
	}
	action := "publish"
	n.restored = visibility == "published" && p.visibility == "hidden"
	if visibility == "hidden" {
		action = "hide"
		// A held post was never public, but its author is waiting to hear.
		n.hidden = p.visibility == "published" || n.fromReview
		// Hiding answers any open reports about the petition.
		if _, err := tx.Exec(ctx, `UPDATE content_flags SET status = $2
			WHERE target_type = 'proposal' AND target_id = $1 AND status = 'open'`,
			strconv.Itoa(id), FlagStatusHidden); err != nil {
			return n, err
		}
	}
	return n, logPetitionAction(ctx, tx, id, action, reason, nil, actorID)
}

// unmergePetition takes back the signatures a merge copied and republishes the
// petition. A milestone the merge reached stays reached.
func unmergePetition(ctx context.Context, tx pgx.Tx, id int, into *int, locked map[int]lockedPetition, actorID string) error {
	if into != nil {
		// The target's signatures were since copied onward; taking these back now
		// would leave the copies behind.
		if t, ok := locked[*into]; ok && t.visibility == "merged" {
			return ErrPetitionTargetMerged
		}
		rows, err := tx.Query(ctx, `DELETE FROM proposal_votes WHERE proposal_id = $1 AND moved_from = $2
			RETURNING user_id::text`, *into, id)
		if err != nil {
			return err
		}
		removed, err := pgx.CollectRows(rows, pgx.RowTo[string])
		if err != nil {
			return err
		}
		// Someone who also signed another petition still merged into the target
		// keeps their signature there.
		if _, err := tx.Exec(ctx, `INSERT INTO proposal_votes (proposal_id, user_id, created_at, moved_from)
			SELECT $1, v.user_id, v.created_at, v.proposal_id
			FROM proposal_votes v JOIN proposals p ON p.id = v.proposal_id
			WHERE p.merged_into_id = $1 AND p.visibility = 'merged' AND p.id <> $2 AND v.user_id = ANY($3::uuid[])
			ON CONFLICT (proposal_id, user_id) DO NOTHING`, *into, id, removed); err != nil {
			return err
		}
		if _, err := recountSignatures(ctx, tx, *into); err != nil {
			return err
		}
	}
	if _, err := tx.Exec(ctx, `UPDATE proposals SET visibility = 'published', hidden_reason = '',
		merged_into_id = NULL, updated_at = now() WHERE id = $1`, id); err != nil {
		return err
	}
	if _, err := recountSignatures(ctx, tx, id); err != nil {
		return err
	}
	return logPetitionAction(ctx, tx, id, "unmerge", "", map[string]any{"from": into}, actorID)
}

// ---- Merge ----

// MergePetitions folds one published petition into another: its signatures are
// copied across (one person counts once) and it stops being public. The source
// keeps its own signatures, so the merge can be undone.
func (s *ParticipationStore) MergePetitions(ctx context.Context, sourceID, intoID int, actorID string) error {
	if sourceID == intoID {
		return PetitionInputError("a petition cannot be merged into itself")
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	m, err := s.mergePetitionsTx(ctx, tx, sourceID, intoID, actorID)
	if err != nil || m.unchanged {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	s.notifyMerged(ctx, sourceID, intoID, m.moved, actorID)
	if m.reached {
		s.notifyMilestone(ctx, intoID)
	}
	return nil
}

// petitionMerge is what a merge did, for the notices sent after it commits.
type petitionMerge struct {
	unchanged bool     // already merged into that petition
	moved     []string // signers copied to the target
	reached   bool     // the target crossed a milestone
}

// mergePetitionsTx is MergePetitions inside the caller's transaction.
func (s *ParticipationStore) mergePetitionsTx(ctx context.Context, tx pgx.Tx, sourceID, intoID int, actorID string) (m petitionMerge, err error) {
	locked, err := lockPetitions(ctx, tx, sourceID, intoID)
	if err != nil {
		return m, err
	}
	source, ok := locked[sourceID]
	if !ok {
		return m, ErrNotFound
	}
	target, ok := locked[intoID]
	switch {
	case !ok:
		return m, PetitionInputError("the petition to merge into does not exist")
	case source.visibility == "merged" && source.mergedInto != nil && *source.mergedInto == intoID:
		m.unchanged = true
		return m, nil
	case source.visibility == "merged":
		return m, ErrPetitionMerged
	case source.visibility != "published" && !(source.visibility == "hidden" && source.hiddenReason == reviewHiddenReason):
		// A post held for review can be merged: that is how a near-duplicate
		// joins the petition it repeats.
		return m, ErrPetitionNotPublic
	case target.visibility == "merged":
		return m, PetitionInputError("cannot merge into a merged petition")
	case target.visibility != "published":
		return m, PetitionInputError("the petition to merge into must be published")
	}

	rows, err := tx.Query(ctx, `INSERT INTO proposal_votes (proposal_id, user_id, created_at, moved_from)
		SELECT $2, user_id, created_at, $1 FROM proposal_votes WHERE proposal_id = $1
		ON CONFLICT (proposal_id, user_id) DO NOTHING RETURNING user_id::text`, sourceID, intoID)
	if err != nil {
		return m, err
	}
	if m.moved, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		return m, err
	}
	if _, err := tx.Exec(ctx, `UPDATE proposals SET visibility = 'merged', merged_into_id = $2,
		hidden_reason = '', reviewed_at = CASE WHEN hidden_reason = 'review' THEN now() ELSE reviewed_at END,
		updated_at = now() WHERE id = $1`, sourceID, intoID); err != nil {
		return m, err
	}
	count, err := recountSignatures(ctx, tx, intoID)
	if err != nil {
		return m, err
	}
	// Sticky, as for a signature: the level only ever goes up.
	level := s.milestones.reached(target.statewide, count)
	m.reached = target.signingOpen() && level > target.level
	if m.reached {
		if _, err := tx.Exec(ctx, `UPDATE proposals SET milestone_level = $2,
			milestone_at = COALESCE(milestone_at, now()), updated_at = now() WHERE id = $1`, intoID, level); err != nil {
			return m, err
		}
	}
	return m, logPetitionAction(ctx, tx, sourceID, "merge", "",
		map[string]any{"into": intoID, "moved": len(m.moved)}, actorID)
}

// ---- Place, department and topic ----

// PetitionPlaceUpdate is what an admin may correct. A petition's words are the
// citizen's and have no field here. A nil field is left alone.
type PetitionPlaceUpdate struct {
	DepartmentSlug *string `json:"departmentSlug"` // "" clears
	DistrictID     *int    `json:"districtId"`     // 0 clears
	Statewide      *bool   `json:"statewide"`
	// DistrictIDs makes it a petition across 2 to 10 districts (statewide,
	// with no single district); [] makes it plain statewide again.
	DistrictIDs *[]int  `json:"districtIds"`
	Area        *string `json:"area"`
	Topic       *string `json:"topic"` // one of PetitionTopics; "" clears
}

// UpdatePetitionPlace sets a petition's department, place and topic. A change
// of scope that changes the milestone ladder (district to statewide, or back)
// recomputes the level the signatures have reached on the new ladder; the log
// records the scope and level before and after.
func (s *ParticipationStore) UpdatePetitionPlace(ctx context.Context, id int, in PetitionPlaceUpdate, actorID string) error {
	if in.DepartmentSlug == nil && in.DistrictID == nil && in.Statewide == nil && in.DistrictIDs == nil &&
		in.Area == nil && in.Topic == nil {
		return PetitionInputError("nothing to change")
	}
	statewide := in.Statewide != nil && *in.Statewide
	district := 0
	if in.DistrictID != nil {
		district = *in.DistrictID
	}
	if district < 0 {
		return PetitionInputError("invalid districtId")
	}
	if statewide && district > 0 {
		return PetitionInputError("choose statewide or a district, not both")
	}
	var list []int
	if in.DistrictIDs != nil {
		var err error
		if list, err = normalizeDistrictList(*in.DistrictIDs); err != nil {
			return err
		}
	}
	if len(list) > 0 && district > 0 {
		return PetitionInputError("choose one district or a district list, not both")
	}
	if len(list) > 0 && in.Statewide != nil && !*in.Statewide {
		return PetitionInputError("a petition across several districts is statewide; statewide cannot be false with districtIds")
	}
	if in.Topic != nil && *in.Topic != "" {
		if _, ok := petitionTopic(*in.Topic); !ok {
			return PetitionInputError("unknown topic")
		}
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	locked, err := lockPetitions(ctx, tx, id)
	if err != nil {
		return err
	}
	p, ok := locked[id]
	if !ok {
		return ErrNotFound
	}
	before, upvotes, _, err := readPetitionScope(ctx, tx, id)
	if err != nil {
		return err
	}

	args := []any{id}
	sets := []string{"updated_at = now()"}
	set := func(column string, v any) {
		args = append(args, v)
		sets = append(sets, fmt.Sprintf("%s = $%d", column, len(args)))
	}
	changed := map[string]any{}
	exists := func(query string, v any) (bool, error) {
		var ok bool
		err := tx.QueryRow(ctx, query, v).Scan(&ok)
		return ok, err
	}
	if in.DepartmentSlug != nil {
		slug := strings.TrimSpace(*in.DepartmentSlug)
		if slug == "" {
			set("department_slug", nil)
		} else {
			ok, err := exists(`SELECT EXISTS(SELECT 1 FROM departments WHERE slug = $1)`, slug)
			if err != nil {
				return err
			}
			if !ok {
				return PetitionInputError("unknown department")
			}
			set("department_slug", slug)
		}
		changed["departmentSlug"] = slug
	}

	// The scope after this change; the columns are written only when it moved.
	after := before
	if in.DistrictID != nil {
		if district > 0 {
			ok, err := exists(`SELECT EXISTS(SELECT 1 FROM districts WHERE id = $1)`, district)
			if err != nil {
				return err
			}
			if !ok {
				return PetitionInputError("unknown district")
			}
		}
		after.DistrictID = district
		changed["districtId"] = district
	}
	switch {
	case statewide:
		if in.DistrictID == nil {
			after.DistrictID = 0
		}
		after.Statewide = true
		changed["statewide"] = true
	case in.Statewide != nil || district > 0:
		after.Statewide = false
		changed["statewide"] = false
	}
	if !after.Statewide {
		after.Districts = nil
	}
	if in.DistrictIDs != nil {
		if len(list) > 0 {
			var n int
			if err := tx.QueryRow(ctx, `SELECT count(*) FROM districts WHERE id = ANY($1)`, list).Scan(&n); err != nil {
				return err
			}
			if n != len(list) {
				return PetitionInputError("unknown district")
			}
			after.Statewide, after.DistrictID = true, 0
		}
		after.Districts = list
		changed["districtIds"] = append([]int{}, list...)
	}
	if !after.equal(before) {
		var d any
		if after.DistrictID > 0 {
			d = after.DistrictID
		}
		set("statewide", after.Statewide)
		set("district_id", d)
		if !slices.Equal(after.Districts, before.Districts) {
			if _, err := tx.Exec(ctx, `DELETE FROM proposal_districts WHERE proposal_id = $1`, id); err != nil {
				return err
			}
			if len(after.Districts) > 0 {
				if _, err := tx.Exec(ctx, `INSERT INTO proposal_districts (proposal_id, district_id)
					SELECT $1, unnest($2::int[])`, id, after.Districts); err != nil {
					return err
				}
			}
		}
		changed["scope"] = map[string]any{"before": before, "after": after, "signatures": upvotes}
		// The level was earned on the old ladder. On a new one it is what the
		// signatures reach there now, and a petition that reaches none is no
		// longer at a community goal. No one is notified of either.
		if after.Statewide != before.Statewide {
			level := s.milestones.reached(after.Statewide, upvotes)
			set("milestone_level", level)
			if level == 0 {
				sets = append(sets, "milestone_at = NULL")
			} else {
				sets = append(sets, "milestone_at = COALESCE(milestone_at, now())")
			}
			changed["milestoneLevel"] = map[string]any{"before": p.level, "after": level}
		}
	}
	if in.Area != nil {
		area := strings.TrimSpace(*in.Area)
		if len([]rune(area)) > 80 {
			return PetitionInputError("area is limited to 80 characters")
		}
		set("area", area)
		changed["area"] = area
	}
	if in.Topic != nil {
		set("topic", *in.Topic)
		changed["topic"] = *in.Topic
	}
	if _, err := tx.Exec(ctx, `UPDATE proposals SET `+strings.Join(sets, ", ")+` WHERE id = $1`, args...); err != nil {
		return err
	}
	if err := logPetitionAction(ctx, tx, id, "edit", "", changed, actorID); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

// ---- Replies ----

// PetitionReply is a reply to a petition.
type PetitionReply struct {
	Outcome   string `json:"outcome"` // replied | accepted | implemented | declined
	Response  string `json:"response"`
	SourceURL string `json:"sourceUrl"`
}

var petitionOutcomeStatus = map[string]string{
	"replied": "under_review", "accepted": "accepted", "implemented": "implemented", "declined": "declined",
}

const (
	replySourceOfficial = "official" // entered by the department's own official
	replySourceRecorded = "recorded" // entered by an admin from a public source
	recordedByLabel     = "Recorded by NammaTN"
)

// ReplyPetition records a reply. An admin is recording one given elsewhere and
// must link to it; anyone else is a department official, whose department the
// caller has already checked.
func (s *ParticipationStore) ReplyPetition(ctx context.Context, id int, actorID string, admin bool, in PetitionReply) error {
	status, ok := petitionOutcomeStatus[in.Outcome]
	if !ok {
		return PetitionInputError("outcome must be replied, accepted, implemented or declined")
	}
	response := strings.TrimSpace(in.Response)
	if n := len([]rune(response)); n < 10 || n > 4000 {
		return PetitionInputError("response must be 10 to 4,000 characters")
	}
	source := strings.TrimSpace(in.SourceURL)
	if source == "" && admin {
		return PetitionInputError("a public source link is required to record a reply")
	}
	if source != "" && !validSourceURL(source) {
		return PetitionInputError("sourceUrl must be an https link")
	}
	return s.recordReply(ctx, id, actorID, admin, status, response, source)
}

func validSourceURL(raw string) bool {
	u, err := url.Parse(raw)
	// User info would put an address-like string on a public page.
	return err == nil && len(raw) <= 500 && u.Scheme == "https" && u.Hostname() != "" && u.User == nil
}

// recordReply stores the reply under a role label; the account that entered it
// is kept only in the log. An empty response just sets the status.
func (s *ParticipationStore) recordReply(ctx context.Context, id int, actorID string, admin bool, status, response, sourceURL string) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	locked, err := lockPetitions(ctx, tx, id)
	if err != nil {
		return err
	}
	p, ok := locked[id]
	if !ok {
		return ErrNotFound
	}
	if p.visibility != "published" {
		return ErrPetitionNotPublic
	}
	label, source := "", ""
	switch {
	case response == "":
		sourceURL = ""
	case admin:
		label, source = recordedByLabel, replySourceRecorded
	case p.departmentName != "":
		label, source = p.departmentName+" official", replySourceOfficial
	default:
		label, source = "Department official", replySourceOfficial
	}
	if _, err := tx.Exec(ctx, `UPDATE proposals SET status = $2, response = $3, responder_name = $4,
		response_source = $5, response_url = $6, responded_at = CASE WHEN $3 <> '' THEN now() END, updated_at = now()
		WHERE id = $1`, id, status, response, label, source, sourceURL); err != nil {
		return err
	}
	if err := logPetitionAction(ctx, tx, id, "reply", "", map[string]any{
		"status": status, "response": response, "responseSource": source, "sourceUrl": sourceURL,
	}, actorID); err != nil {
		return err
	}
	if err := tx.Commit(ctx); err != nil {
		return err
	}
	if response != "" {
		s.notifyReply(ctx, id, status, actorID)
	}
	return nil
}
