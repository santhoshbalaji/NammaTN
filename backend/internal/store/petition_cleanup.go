package store

// The one-time tidy-up of the posts that were on Makkal Arangam before it
// became a petition board: a reviewed list, applied at boot. Nothing is
// deleted, and every hide and merge can be undone from the admin API.

import (
	"context"
	"errors"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

// PetitionCleanup is a reviewed list of posts and what to do with each.
type PetitionCleanup struct {
	Version string // recorded in reference_data_refreshes once applied
	Posts   []PetitionCleanupPost
}

// PetitionCleanupPost names a post by id and md5(title). It is touched only
// while both match and it is still public. With Hide or MergeInto it leaves the
// board; otherwise it stays and gets a place.
type PetitionCleanupPost struct {
	ID        int
	TitleHash string
	Hide      string // a hidden reason
	MergeInto int    // the id of a post in this list that stays
	// For a post that stays. A place or department it already has is kept.
	District   string // district name
	Statewide  bool
	Department string // department slug
}

// PetitionCleanupResult counts what one run changed.
type PetitionCleanupResult struct {
	Hidden, Merged, Placed, Notices int
	Skipped                         []int // posts left alone
}

func (r PetitionCleanupResult) String() string {
	s := fmt.Sprintf("hidden=%d merged=%d placed=%d notices=%d skipped=%d",
		r.Hidden, r.Merged, r.Placed, r.Notices, len(r.Skipped))
	if len(r.Skipped) > 0 {
		s += " skippedIds=" + strings.Trim(strings.ReplaceAll(fmt.Sprint(r.Skipped), " ", ","), "[]")
	}
	return s
}

// PetitionCleanup20261216 is the list reviewed on 16 December 2026: of 34
// posts, 21 stay, 2 are merged into a matching one and 11 are hidden.
var PetitionCleanup20261216 = PetitionCleanup{
	Version: "petition-cleanup-2026-12-16",
	Posts: []PetitionCleanupPost{
		{ID: 1, TitleHash: "2a7f32baa621b25e828461e5f4fef639", Hide: "vague"},
		{ID: 2, TitleHash: "4701b822ac26d87b190034274b2faa5c", District: "Chennai"},
		{ID: 3, TitleHash: "921692b52ff406a8481567632da631a9", District: "Thiruvallur"},
		{ID: 4, TitleHash: "a4f26b94bff1e9b09fe2047ffc0be418", District: "Thiruvallur"},
		{ID: 5, TitleHash: "b90a936eb528082b4aca8dd12e63da92", District: "Thiruvallur"},
		{ID: 6, TitleHash: "3ad27eaa2708293753d63d6c1bbcffe7", District: "Thiruvallur"},
		{ID: 7, TitleHash: "98732a6dd7c1636e7b1a228639699861", Hide: "vague"},
		{ID: 8, TitleHash: "98732a6dd7c1636e7b1a228639699861", Hide: "vague"},
		{ID: 9, TitleHash: "fc9e0d12a40a445cf969364b3a34dad9", Statewide: true, Department: "health"},
		{ID: 10, TitleHash: "10d43a63d7bef5e83400d4df3517bc35", Hide: "place_problem"},
		{ID: 11, TitleHash: "f099683295728718b5944e91f32f1daa", Hide: "place_problem"},
		{ID: 12, TitleHash: "8fd30088701ac13ad859243a22f76060", Statewide: true},
		{ID: 13, TitleHash: "a002dd94d6dee99011df99aa28dc8184", District: "Chennai"},
		{ID: 14, TitleHash: "52f7af06ac7eaa873b4512ebcd66902b", District: "Villupuram"},
		{ID: 15, TitleHash: "c2ffc03903c1894f10338c2b4850cb99", District: "Villupuram"},
		{ID: 16, TitleHash: "dba129f4e6529d894ab73fb727941f9a", District: "Thiruvallur"},
		{ID: 17, TitleHash: "726d4bbf875ed90866c87b73f4fb62a7", Hide: "place_problem"},
		{ID: 18, TitleHash: "52f7af06ac7eaa873b4512ebcd66902b", District: "Villupuram"},
		{ID: 19, TitleHash: "f934617912d8689481a74f9a582d2982", District: "Villupuram"},
		{ID: 20, TitleHash: "5ee1dd08d0b53a7b3f85b0af922853bc", Statewide: true},
		{ID: 21, TitleHash: "5ee1dd08d0b53a7b3f85b0af922853bc", MergeInto: 20},
		{ID: 22, TitleHash: "8587c2e7851ba4217d29bc141f200910", District: "Thiruvallur"},
		{ID: 23, TitleHash: "4ecfec39fd943e15967dc81f0ec62689", District: "Thiruvallur"},
		{ID: 24, TitleHash: "ed6efae90cb77be9aeb11a465e864606", Statewide: true},
		{ID: 25, TitleHash: "e84883b759c8805af57f490550760ff3", Hide: "personal_request"},
		{ID: 26, TitleHash: "338d2c075f7d5f110ad260a2199d722b", Hide: "personal_request"},
		{ID: 27, TitleHash: "c6a5d8d8f668b45efb1d18875d7d49fc", Hide: "personal_request"},
		{ID: 28, TitleHash: "b151ddd72cb150798c82b773909a55fe", Hide: "personal_request"},
		{ID: 29, TitleHash: "ff7edfc444cdd887234005a4685ae6b5", Hide: "vague"},
		{ID: 30, TitleHash: "24adcbddc263f1e1ee8dd907d6e9106e", District: "Cuddalore"},
		{ID: 31, TitleHash: "ac8d8dce066e4e1363e21821c2f11bda", Statewide: true},
		{ID: 32, TitleHash: "1737b4af321cc1d1038941272340bdc5", Statewide: true},
		{ID: 33, TitleHash: "2bdfc688d98e74dc5ea9eecda1087f97", District: "Namakkal"},
		{ID: 34, TitleHash: "fc9e0d12a40a445cf969364b3a34dad9", MergeInto: 9},
	},
}

// ApplyPetitionCleanupOnce applies c in one transaction, once per database,
// then queues whatever notices are still owed (also on later boots, so a
// restart cannot lose one). The result is nil when nothing was applied: it was
// done before, or no post matches, as on a development database.
func (s *ParticipationStore) ApplyPetitionCleanupOnce(ctx context.Context, c PetitionCleanup) (*PetitionCleanupResult, error) {
	res, err := s.applyPetitionCleanup(ctx, c)
	if err != nil {
		return nil, err
	}
	notices, err := s.sendPetitionCleanupNotices(ctx, c.Version)
	if res != nil {
		res.Notices = notices
	} else if notices > 0 {
		log.Printf("petitions: clean-up: queued %d notice(s) still owed", notices)
	}
	return res, err
}

func (s *ParticipationStore) applyPetitionCleanup(ctx context.Context, c PetitionCleanup) (*PetitionCleanupResult, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()
	if _, err := tx.Exec(ctx, `SELECT pg_advisory_xact_lock(hashtext($1))`, c.Version); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `CREATE TABLE IF NOT EXISTS reference_data_refreshes (version TEXT PRIMARY KEY, checked_on DATE NOT NULL, sources JSONB NOT NULL, applied_at TIMESTAMPTZ NOT NULL DEFAULT now())`); err != nil {
		return nil, err
	}
	var done bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM reference_data_refreshes WHERE version = $1)`, c.Version).Scan(&done); err != nil || done {
		return nil, err
	}

	res := &PetitionCleanupResult{}
	public, matched, err := lockCleanupPosts(ctx, tx, c.Posts)
	if err != nil {
		return nil, err
	}
	if matched == 0 {
		log.Printf("petitions: clean-up %s: no post matches this database, nothing recorded", c.Version)
		return nil, nil
	}
	skip := func(id int, why string) {
		res.Skipped = append(res.Skipped, id)
		log.Printf("petitions: clean-up: post %d skipped: %s", id, why)
	}

	var changed, milestones []int
	for _, p := range c.Posts {
		switch {
		case !public[p.ID]:
			skip(p.ID, "not found, title differs or no longer public")
		case p.MergeInto != 0:
			if !public[p.MergeInto] {
				skip(p.ID, "the post to merge it into was skipped")
				continue
			}
			m, err := s.mergePetitionsTx(ctx, tx, p.ID, p.MergeInto, "")
			if err != nil {
				return nil, fmt.Errorf("merge post %d: %w", p.ID, err)
			}
			res.Merged++
			changed = append(changed, p.ID)
			if m.reached {
				milestones = append(milestones, p.MergeInto)
			}
		case p.Hide != "":
			if !adminHiddenReason(p.Hide) {
				return nil, fmt.Errorf("post %d: unknown reason %q", p.ID, p.Hide)
			}
			if _, err := setPetitionVisibilityTx(ctx, tx, p.ID, "hidden", p.Hide, ""); err != nil {
				return nil, fmt.Errorf("hide post %d: %w", p.ID, err)
			}
			res.Hidden++
			changed = append(changed, p.ID)
		}
	}
	// After the merges, so that a post is placed only once it is known to stay.
	for _, p := range c.Posts {
		if p.Hide != "" || p.MergeInto != 0 || !public[p.ID] {
			continue
		}
		placed, err := placeCleanupPost(ctx, tx, c.Version, p)
		if err != nil {
			return nil, fmt.Errorf("place post %d: %w", p.ID, err)
		}
		if placed {
			res.Placed++
		}
	}

	// created_at is this transaction's now(), so only the rows written above.
	if _, err := tx.Exec(ctx, `UPDATE proposal_moderation_log
		SET notice_pending = true, detail = detail || jsonb_build_object('cleanup', $1::text)
		WHERE proposal_id = ANY($2) AND action IN ('hide','merge') AND created_at = now()`,
		c.Version, changed); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `INSERT INTO reference_data_refreshes (version, checked_on, sources) VALUES ($1, CURRENT_DATE, '[]')`, c.Version); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	for _, id := range milestones {
		s.notifyMilestone(ctx, id)
	}
	return res, nil
}

// lockCleanupPosts locks the listed rows. public holds the ids whose title
// matches and that are still on the board; matched counts title matches.
func lockCleanupPosts(ctx context.Context, tx pgx.Tx, posts []PetitionCleanupPost) (public map[int]bool, matched int, err error) {
	ids := make([]int, len(posts))
	hashes := make(map[int]string, len(posts))
	for i, p := range posts {
		ids[i], hashes[p.ID] = p.ID, p.TitleHash
	}
	rows, err := tx.Query(ctx, `SELECT id, md5(title), visibility FROM proposals
		WHERE id = ANY($1) ORDER BY id FOR UPDATE`, ids)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	public = map[int]bool{}
	for rows.Next() {
		var id int
		var hash, visibility string
		if err := rows.Scan(&id, &hash, &visibility); err != nil {
			return nil, 0, err
		}
		if hash != hashes[id] {
			continue
		}
		matched++
		public[id] = visibility == "published"
	}
	return public, matched, rows.Err()
}

// placeCleanupPost gives a kept post its place, and its department, where it
// has none. It leaves updated_at alone: the post's words did not change. It
// reports whether the place was set.
func placeCleanupPost(ctx context.Context, tx pgx.Tx, version string, p PetitionCleanupPost) (bool, error) {
	detail := map[string]any{"cleanup": version}
	placed := false
	switch {
	case p.Statewide:
		tag, err := tx.Exec(ctx, `UPDATE proposals SET statewide = true
			WHERE id = $1 AND district_id IS NULL AND NOT statewide`, p.ID)
		if err != nil {
			return false, err
		}
		if placed = tag.RowsAffected() > 0; placed {
			detail["statewide"] = true
		}
	case p.District != "":
		var district int
		err := tx.QueryRow(ctx, `UPDATE proposals SET district_id = d.id FROM districts d
			WHERE proposals.id = $1 AND d.name = $2 AND proposals.district_id IS NULL AND NOT proposals.statewide
			RETURNING d.id`, p.ID, p.District).Scan(&district)
		switch {
		case err == nil:
			placed, detail["districtId"] = true, district
		case !errors.Is(err, pgx.ErrNoRows):
			return false, err
		}
	}
	if p.Department != "" {
		tag, err := tx.Exec(ctx, `UPDATE proposals SET department_slug = $2
			WHERE id = $1 AND COALESCE(department_slug,'') = ''
			AND EXISTS (SELECT 1 FROM departments WHERE slug = $2)`, p.ID, p.Department)
		if err != nil {
			return false, err
		}
		if tag.RowsAffected() > 0 {
			detail["departmentSlug"] = p.Department
		}
	}
	if len(detail) == 1 {
		return false, nil
	}
	return placed, logPetitionAction(ctx, tx, p.ID, "edit", "", detail, "")
}

// ---- Notices ----

// petitionCleanupNotice is the notice for one author and reason. It names no
// post, and carries no entity: it is about all of that author's posts, and the
// client picks the page from its type.
func petitionCleanupNotice(kind string, posts int) (NotifyInput, bool) {
	// pick is the singular or the plural.
	pick := func(one, many string) string {
		if posts > 1 {
			return many
		}
		return one
	}
	switch kind {
	case "vague":
		return NotifyInput{
			Type:    "petition_cleanup_vague",
			Title:   pick("Your post needs more detail", "Your posts need more detail"),
			TitleTa: pick("உங்கள் பதிவில் கூடுதல் விவரம் தேவை", "உங்கள் பதிவுகளில் கூடுதல் விவரம் தேவை"),
			Body: pick("Your post is no longer public. It did not say what should change, or where. You can start a new petition with more detail.",
				"Your posts are no longer public. They did not say what should change, or where. You can start a new petition with more detail."),
			BodyTa: pick("உங்கள் பதிவு இனி பொதுவில் காட்டப்படாது. எது மாற வேண்டும், எங்கே என்று அதில் குறிப்பிடப்படவில்லை. கூடுதல் விவரங்களுடன் புதிய மனுவைத் தொடங்கலாம்.",
				"உங்கள் பதிவுகள் இனி பொதுவில் காட்டப்படாது. எது மாற வேண்டும், எங்கே என்று அவற்றில் குறிப்பிடப்படவில்லை. கூடுதல் விவரங்களுடன் புதிய மனுவைத் தொடங்கலாம்."),
		}, true
	case "place_problem":
		return NotifyInput{
			Type:    "petition_cleanup_report",
			Title:   pick("Please report this problem instead", "Please report these problems instead"),
			TitleTa: pick("இதைப் புகாராகப் பதிவு செய்யுங்கள்", "இவற்றைப் புகாராகப் பதிவு செய்யுங்கள்"),
			Body: pick("Your post is about a problem at a place, so we took it off the petition board. Report it with a photo and location so neighbours can confirm it.",
				"Your posts are about problems at a place, so we took them off the petition board. Report each one with a photo and location so neighbours can confirm it."),
			BodyTa: pick("உங்கள் பதிவு ஒரு இடத்தில் உள்ள சிக்கலைப் பற்றியது; அதனால் அதை மனுப் பலகையிலிருந்து எடுத்துள்ளோம். அண்டையில் உள்ளவர்கள் உறுதிப்படுத்த, புகைப்படம் மற்றும் இருப்பிடத்துடன் புகார் அளிக்கவும்.",
				"உங்கள் பதிவுகள் ஒரு இடத்தில் உள்ள சிக்கல்களைப் பற்றியவை; அதனால் அவற்றை மனுப் பலகையிலிருந்து எடுத்துள்ளோம். அண்டையில் உள்ளவர்கள் உறுதிப்படுத்த, ஒவ்வொன்றையும் புகைப்படம் மற்றும் இருப்பிடத்துடன் புகார் அளிக்கவும்."),
		}, true
	case "personal_request":
		return NotifyInput{
			Type:    "petition_cleanup_helpline",
			Title:   "Off the petition board: use the CM Helpline",
			TitleTa: "மனுப் பலகையில் இல்லை: முதல்வர் உதவி மையத்தைப் பயன்படுத்தவும்",
			Body: pick("Your post is about a personal application or benefit, which a public petition cannot decide. Please file it on the official CM Helpline, or call 1100.",
				"Your posts are about a personal application or benefit, which a public petition cannot decide. Please file them on the official CM Helpline, or call 1100."),
			BodyTa: pick("உங்கள் பதிவு தனிப்பட்ட விண்ணப்பம் அல்லது நலத்திட்டம் பற்றியது; அதைப் பொது மனுவால் தீர்மானிக்க முடியாது. அரசின் முதல்வர் உதவி மையத்தில் பதிவு செய்யவும், அல்லது 1100 என்ற எண்ணை அழைக்கவும்.",
				"உங்கள் பதிவுகள் தனிப்பட்ட விண்ணப்பம் அல்லது நலத்திட்டம் பற்றியவை; அவற்றைப் பொது மனுவால் தீர்மானிக்க முடியாது. அரசின் முதல்வர் உதவி மையத்தில் பதிவு செய்யவும், அல்லது 1100 என்ற எண்ணை அழைக்கவும்."),
		}, true
	case "merged":
		return NotifyInput{
			Type:    "petition_merged",
			Title:   "Petitions combined",
			TitleTa: "மனுக்கள் ஒன்றிணைக்கப்பட்டன",
			Body: pick("Your petition was combined with a matching one. Its signatures were moved there.",
				"Your petitions were combined with matching ones. Their signatures were moved there."),
			BodyTa: pick("உங்கள் மனு, அதை ஒத்த மற்றொரு மனுவுடன் இணைக்கப்பட்டது. அதன் கையெழுத்துகள் அங்கு மாற்றப்பட்டன.",
				"உங்கள் மனுக்கள், அவற்றை ஒத்த மனுக்களுடன் இணைக்கப்பட்டன. அவற்றின் கையெழுத்துகள் அங்கு மாற்றப்பட்டன."),
		}, true
	}
	return NotifyInput{}, false
}

type cleanupNoticeGroup struct {
	author, kind string
	logIDs       []int64
	since        time.Time // the earliest change it reports
}

// sendPetitionCleanupNotices queues one notice per author and reason for the
// log rows still marked pending, and returns how many it queued. A row stays
// pending until its notice is written.
func (s *ParticipationStore) sendPetitionCleanupNotices(ctx context.Context, version string) (int, error) {
	if s.notifier == nil {
		return 0, nil
	}
	// current is false when an admin has since undone the change.
	rows, err := s.pool.Query(ctx, `SELECT l.id, l.created_at, COALESCE(p.author_user_id::text,''),
		CASE WHEN l.action = 'merge' THEN 'merged' ELSE l.reason END,
		CASE WHEN l.action = 'merge' THEN p.visibility = 'merged'
			ELSE p.visibility = 'hidden' AND p.hidden_reason = l.reason END AS current
		FROM proposal_moderation_log l JOIN proposals p ON p.id = l.proposal_id
		WHERE l.notice_pending AND l.detail->>'cleanup' = $1 ORDER BY l.id`, version)
	if err != nil {
		return 0, err
	}
	var groups []*cleanupNoticeGroup
	byKey := map[[2]string]*cleanupNoticeGroup{}
	var moot []int64
	var logID int64
	var at time.Time
	var author, kind string
	var current bool
	if _, err := pgx.ForEachRow(rows, []any{&logID, &at, &author, &kind, &current}, func() error {
		if _, ok := petitionCleanupNotice(kind, 1); !ok || !current || author == "" {
			moot = append(moot, logID)
			return nil
		}
		key := [2]string{author, kind}
		g := byKey[key]
		if g == nil {
			g = &cleanupNoticeGroup{author: author, kind: kind, since: at}
			byKey[key] = g
			groups = append(groups, g)
		}
		g.logIDs = append(g.logIDs, logID)
		return nil
	}); err != nil {
		return 0, err
	}
	if err := s.clearPendingNotices(ctx, moot); err != nil {
		return 0, err
	}

	queued := 0
	for _, g := range groups {
		in, _ := petitionCleanupNotice(g.kind, len(g.logIDs))
		// A restart between writing the notice and clearing the mark must not
		// send it twice.
		var written bool
		if err := s.pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM notifications
			WHERE user_id = $1 AND type = $2 AND entity_type = '' AND created_at >= $3)`,
			g.author, in.Type, g.since).Scan(&written); err != nil {
			return queued, err
		}
		if written {
			if err := s.clearPendingNotices(ctx, g.logIDs); err != nil {
				return queued, err
			}
			continue
		}
		detached := context.WithoutCancel(ctx) // the worker may outlive this call
		s.notifier.EnqueueManyThen([]string{g.author}, in, func(err error) {
			if err == nil {
				ctx, cancel := context.WithTimeout(detached, 10*time.Second)
				defer cancel()
				err = s.clearPendingNotices(ctx, g.logIDs)
			}
			if err != nil {
				log.Printf("petitions: clean-up notice (will retry next boot): %v", err)
			}
		})
		queued++
	}
	return queued, nil
}

func (s *ParticipationStore) clearPendingNotices(ctx context.Context, logIDs []int64) error {
	if len(logIDs) == 0 {
		return nil
	}
	_, err := s.pool.Exec(ctx, `UPDATE proposal_moderation_log SET notice_pending = false WHERE id = ANY($1)`, logIDs)
	return err
}
