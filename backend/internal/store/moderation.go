package store

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// ModerationStore backs the App Store / Play Store user-generated-content
// safeguards (Apple Guideline 1.2, Google UGC policy): citizens can flag
// objectionable content for review, and block another citizen so they no longer
// see that person's contributions. Both act only on the caller's own behalf.
type ModerationStore struct {
	pool *pgxpool.Pool
}

func NewModerationStore(pool *pgxpool.Pool) *ModerationStore {
	return &ModerationStore{pool: pool}
}

var (
	ErrInvalidFlagTarget = errors.New("invalid flag target type")
	ErrInvalidFlagReason = errors.New("invalid flag reason")
	ErrCannotBlockSelf   = errors.New("cannot block yourself")
)

// The user-generated surfaces a citizen can flag: a civic report (issue), a
// Makkal Arangam idea (proposal), a consultation response (comment), or a
// third-party X post / official reply shown on an issue's X timeline
// (issue_x_posts.id / issue_x_responses.id).
var validFlagTarget = map[string]bool{
	"issue":                 true,
	"proposal":              true,
	"consultation_response": true,
	"x_post":                true,
	"x_response":            true,
}

// Reason codes mirror the client's report sheet. "other" carries a free-text note.
var validFlagReason = map[string]bool{
	"spam":           true,
	"harassment":     true,
	"hate_or_abuse":  true,
	"misinformation": true,
	"personal_info":  true,
	"other":          true,
}

func (s *ModerationStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS content_flags (
			id               BIGSERIAL PRIMARY KEY,
			reporter_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			target_type      TEXT NOT NULL,
			target_id        TEXT NOT NULL,
			reason           TEXT NOT NULL,
			note             TEXT NOT NULL DEFAULT '',
			status           TEXT NOT NULL DEFAULT 'open',
			created_at       TIMESTAMPTZ NOT NULL DEFAULT now(),
			-- One open flag per user per item; re-flagging is idempotent.
			UNIQUE (reporter_user_id, target_type, target_id)
		);
		CREATE INDEX IF NOT EXISTS idx_content_flags_target ON content_flags (target_type, target_id);
		CREATE INDEX IF NOT EXISTS idx_content_flags_status ON content_flags (status);

		CREATE TABLE IF NOT EXISTS user_blocks (
			blocker_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			blocked_user_id UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			created_at      TIMESTAMPTZ NOT NULL DEFAULT now(),
			PRIMARY KEY (blocker_user_id, blocked_user_id),
			CHECK (blocker_user_id <> blocked_user_id)
		);
		CREATE INDEX IF NOT EXISTS idx_user_blocks_blocker ON user_blocks (blocker_user_id);`)
	return err
}

// FlagContent records a citizen's report that a piece of content is objectionable.
// Re-flagging the same item by the same user is a no-op (idempotent) so the button
// never errors on a double tap.
func (s *ModerationStore) FlagContent(ctx context.Context, reporterID, targetType, targetID, reason, note string) error {
	targetType = strings.TrimSpace(targetType)
	targetID = strings.TrimSpace(targetID)
	reason = strings.TrimSpace(reason)
	if !validFlagTarget[targetType] {
		return ErrInvalidFlagTarget
	}
	if !validFlagReason[reason] {
		return ErrInvalidFlagReason
	}
	if targetID == "" {
		return ErrInvalidFlagTarget
	}
	if len(note) > 1000 {
		note = note[:1000]
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO content_flags (reporter_user_id, target_type, target_id, reason, note)
		VALUES ($1::uuid, $2, $3, $4, $5)
		ON CONFLICT (reporter_user_id, target_type, target_id) DO NOTHING`,
		reporterID, targetType, targetID, reason, note)
	return err
}

// BlockUser makes blockedID's content invisible to blockerID. Idempotent; blocking
// yourself is rejected. Callers must pass validated UUID strings.
func (s *ModerationStore) BlockUser(ctx context.Context, blockerID, blockedID string) error {
	if blockerID == blockedID {
		return ErrCannotBlockSelf
	}
	_, err := s.pool.Exec(ctx, `
		INSERT INTO user_blocks (blocker_user_id, blocked_user_id)
		VALUES ($1::uuid, $2::uuid)
		ON CONFLICT DO NOTHING`, blockerID, blockedID)
	return err
}

// UnblockUser reverses a prior block. Idempotent.
func (s *ModerationStore) UnblockUser(ctx context.Context, blockerID, blockedID string) error {
	_, err := s.pool.Exec(ctx,
		`DELETE FROM user_blocks WHERE blocker_user_id=$1::uuid AND blocked_user_id=$2::uuid`,
		blockerID, blockedID)
	return err
}

// ---- Admin moderation queue ----

// Terminal flag statuses set once an admin has actioned an item.
const (
	FlagStatusDismissed = "dismissed"        // reviewed, no violation — content kept
	FlagStatusHidden    = "actioned_hidden"  // content hidden from public view
	FlagStatusRemoved   = "actioned_removed" // content deleted
)

// FlaggedItem is one piece of content with one or more open flags, enriched with
// a short summary so an admin can triage it without opening the content.
type FlaggedItem struct {
	TargetType    string    `json:"targetType"`
	TargetID      string    `json:"targetId"`
	FlagCount     int       `json:"flagCount"`
	Reasons       []string  `json:"reasons"`
	LastFlaggedAt time.Time `json:"lastFlaggedAt"`
	Title         string    `json:"title"`
	Exists        bool      `json:"exists"`
	IsPublic      *bool     `json:"isPublic,omitempty"`
}

// ListOpenFlaggedItems groups open flags by target and joins a content summary.
// target_id is TEXT, so a CASE guards the ::int cast against any non-numeric id
// before the per-type joins.
func (s *ModerationStore) ListOpenFlaggedItems(ctx context.Context) ([]FlaggedItem, error) {
	rows, err := s.pool.Query(ctx, `
		WITH grouped AS (
			SELECT target_type, target_id,
			       CASE WHEN target_id ~ '^[0-9]+$' THEN target_id::int ELSE NULL END AS target_int,
			       COUNT(*)                   AS flag_count,
			       array_agg(DISTINCT reason) AS reasons,
			       MAX(created_at)            AS last_flagged_at
			FROM content_flags
			WHERE status = 'open'
			GROUP BY target_type, target_id
		)
		SELECT g.target_type, g.target_id, g.flag_count, g.reasons, g.last_flagged_at,
		       COALESCE(i.title, p.title, LEFT(cr.comment, 140), LEFT(xp.text, 140), LEFT(xr.text, 140), '') AS title,
		       (i.id IS NOT NULL OR p.id IS NOT NULL OR cr.id IS NOT NULL OR xp.id IS NOT NULL OR xr.id IS NOT NULL) AS content_exists,
		       COALESCE(i.is_public, p.visibility = 'published') AS is_public
		FROM grouped g
		LEFT JOIN issues i                  ON g.target_type = 'issue'                 AND i.id  = g.target_int
		LEFT JOIN proposals p               ON g.target_type = 'proposal'              AND p.id  = g.target_int
		LEFT JOIN consultation_responses cr ON g.target_type = 'consultation_response' AND cr.id = g.target_int
		LEFT JOIN issue_x_posts xp          ON g.target_type = 'x_post'                AND xp.id = g.target_int AND xp.removed_at IS NULL
		LEFT JOIN issue_x_responses xr      ON g.target_type = 'x_response'            AND xr.id = g.target_int AND xr.removed_at IS NULL
		ORDER BY g.last_flagged_at DESC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []FlaggedItem{}
	for rows.Next() {
		var it FlaggedItem
		if err := rows.Scan(&it.TargetType, &it.TargetID, &it.FlagCount, &it.Reasons,
			&it.LastFlaggedAt, &it.Title, &it.Exists, &it.IsPublic); err != nil {
			return nil, err
		}
		out = append(out, it)
	}
	return out, rows.Err()
}

// ResolveFlags marks every open flag for a target with a terminal status.
func (s *ModerationStore) ResolveFlags(ctx context.Context, targetType, targetID, status string) error {
	_, err := s.pool.Exec(ctx,
		`UPDATE content_flags SET status=$3 WHERE target_type=$1 AND target_id=$2 AND status='open'`,
		targetType, targetID, status)
	return err
}

// HideIssue removes an issue from public view (admin moderation) and locks it,
// so the reporter cannot make it public again. It is now a person's decision, not
// a review's (hidden_reason), so no review action can publish it. Callers pass a
// validated integer id.
func (s *ModerationStore) HideIssue(ctx context.Context, issueID int) error {
	_, err := s.pool.Exec(ctx, `UPDATE issues SET is_public=false, visibility_locked=true, hidden_reason='' WHERE id=$1`, issueID)
	return err
}

// DeleteProposal / DeleteConsultationResponse remove the secondary UGC types.
// Issues are removed via IssueStore.Delete (which handles its own cascades).
func (s *ModerationStore) DeleteProposal(ctx context.Context, id int) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM proposals WHERE id=$1`, id)
	return err
}

// RemoveXItem soft-removes a flagged X post ("x_post") or official reply
// ("x_response") from an issue's timeline, the same way a contributor's own
// removal does, so the audit trail survives.
func (s *ModerationStore) RemoveXItem(ctx context.Context, targetType string, id int) error {
	table := "issue_x_posts"
	if targetType == "x_response" {
		table = "issue_x_responses"
	}
	_, err := s.pool.Exec(ctx, `UPDATE `+table+` SET removed_at=now(), removed_reason='removed by moderation' WHERE id=$1 AND removed_at IS NULL`, id)
	return err
}

func (s *ModerationStore) DeleteConsultationResponse(ctx context.Context, id int) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM consultation_responses WHERE id=$1`, id)
	return err
}

// BlockedUserIDs returns the IDs blockerID has blocked, newest first, so clients
// can filter those authors out of feeds, reports and comment threads.
func (s *ModerationStore) BlockedUserIDs(ctx context.Context, blockerID string) ([]string, error) {
	rows, err := s.pool.Query(ctx,
		`SELECT blocked_user_id::text FROM user_blocks WHERE blocker_user_id=$1::uuid ORDER BY created_at DESC`,
		blockerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []string{}
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		out = append(out, id)
	}
	return out, rows.Err()
}
