package store

import (
	"context"
	"strconv"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/push"
)

// Notification is one in-app alert for a recipient user. Notifications are never
// delivered to anonymous reporters (they have no user account) and never to the
// actor who triggered them.
type Notification struct {
	ID      int64  `json:"id"`
	Type    string `json:"type"`
	IssueID int    `json:"issueId,omitempty"`
	// EntityType and EntityID name what a notice is about when that is not an
	// issue ("petition").
	EntityType string `json:"entityType,omitempty"`
	EntityID   int    `json:"entityId,omitempty"`
	ActorID    string `json:"-"`
	ActorName  string `json:"actorName,omitempty"`
	Title      string `json:"title"`
	Body       string `json:"body,omitempty"`
	// TitleTa/BodyTa are optional Tamil renderings; clients show them when the
	// UI language is Tamil and fall back to Title/Body when they are empty.
	TitleTa   string     `json:"titleTa,omitempty"`
	BodyTa    string     `json:"bodyTa,omitempty"`
	Read      bool       `json:"read"`
	ReadAt    *time.Time `json:"readAt,omitempty"`
	CreatedAt time.Time  `json:"createdAt"`
}

// NewNotification identifies a row the batched fan-out actually created (as
// opposed to a burst-collapsed refresh, which produces no row). It drives the
// post-commit side effects: the SSE badge tick and the push mirror.
type NewNotification struct {
	ID     int64
	UserID string
}

// NotifyInput is the payload for emitting a single notification.
type NotifyInput struct {
	RecipientID string // users.id (UUID); skipped when ""
	ActorID     string // who triggered it; the emission is skipped if == recipient
	ActorName   string
	Type        string
	IssueID     int
	// EntityType/EntityID identify a non-issue subject. They are part of the
	// burst-collapse key, so notices about different petitions stay separate.
	EntityType string
	EntityID   int
	Title      string
	Body       string
	// TitleTa/BodyTa are optional Tamil copies of Title/Body. In-app clients pick
	// them by UI language; push picks them by the device's registered locale.
	TitleTa string
	BodyTa  string
	// Sensitive marks the underlying issue as a confidential category (women-safety,
	// crime-reporting, corruption-bribery, or an admin-flagged confidential category).
	// The in-app notification (behind auth) still shows Title/Body as given; the
	// push mirror redacts them to a generic alert so a lock screen never surfaces
	// sensitive content. See buildPushMessage.
	Sensitive bool
}

// NotificationStore is the in-app notification center plus the async fan-out
// pipeline that mirrors new alerts to push. See notify_workers.go for the
// worker/pool/scanner half.
type NotificationStore struct {
	pool *pgxpool.Pool
	// Optional push fan-out: when both are set, a newly-inserted notification is
	// also delivered to the recipient's registered devices over APNs/FCM. Both
	// are nil-guarded so in-app notifications work without any push transport.
	devices *DeviceStore
	pusher  push.Sender

	// publish, when set, is invoked with a recipient's user id whenever a new
	// notification lands, so the SSE hub can push a live unread-badge tick. Never
	// blocks (the hub fan-out is non-blocking).
	publish func(userID string)

	// Async fan-out + durable push worker plumbing (started by Start/SetPush,
	// torn down by Close). See notify_workers.go.
	ingest    chan fanoutJob
	pushCh    chan pushJob
	workerCtx context.Context
	cancel    context.CancelFunc
	wg        sync.WaitGroup
	startOnce sync.Once
	pushOnce  sync.Once
	closeOnce sync.Once
}

func NewNotificationStore(pool *pgxpool.Pool) *NotificationStore {
	ctx, cancel := context.WithCancel(context.Background())
	return &NotificationStore{pool: pool, workerCtx: ctx, cancel: cancel}
}

// SetPublish installs the SSE badge-tick callback. Call once at startup with the
// notification hub's publish function. Nil-safe: no callback → no SSE ticks.
func (s *NotificationStore) SetPublish(fn func(userID string)) { s.publish = fn }

// SetPush wires the device registry + push dispatcher used to mirror new in-app
// notifications to background push, and starts the bounded push worker pool +
// durable retry scanner (only when a transport is actually configured). Call
// once at startup. A nil/disabled dispatcher leaves the push path inert.
func (s *NotificationStore) SetPush(devices *DeviceStore, pusher push.Sender) {
	s.devices = devices
	s.pusher = pusher
	if pusher != nil && pusher.Enabled() && devices != nil {
		s.startPushPool()
	}
}

// EnsureSchema mirrors db/init/016_engagement.sql for the notifications table,
// the denormalized unread counter, and the push-delivery bookkeeping columns
// (existing volumes bootstrap here; db/init SQL only runs on a fresh volume).
func (s *NotificationStore) EnsureSchema(ctx context.Context) error {
	_, err := s.pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS notifications (
			id         BIGSERIAL PRIMARY KEY,
			user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
			type       TEXT NOT NULL,
			issue_id   INTEGER REFERENCES issues (id) ON DELETE CASCADE,
			actor_id   UUID REFERENCES users (id) ON DELETE SET NULL,
			actor_name TEXT NOT NULL DEFAULT '',
			title      TEXT NOT NULL DEFAULT '',
			body       TEXT NOT NULL DEFAULT '',
			read_at    TIMESTAMPTZ,
			created_at TIMESTAMPTZ NOT NULL DEFAULT now()
		);
		CREATE INDEX IF NOT EXISTS idx_notifications_user_created ON notifications (user_id, created_at DESC);
		CREATE INDEX IF NOT EXISTS idx_notifications_user_unread  ON notifications (user_id) WHERE read_at IS NULL;

		-- Push-delivery bookkeeping: a durable, at-least-once mirror to APNs/FCM.
		-- 'pending' rows are drained immediately after insert and re-scanned on a
		-- timer (retry/backoff + restart recovery); 'skipped' means push was off
		-- when the row was created; 'sent'/'failed' are terminal.
		ALTER TABLE notifications ADD COLUMN IF NOT EXISTS sensitive     BOOLEAN NOT NULL DEFAULT false;
		ALTER TABLE notifications ADD COLUMN IF NOT EXISTS push_state    TEXT NOT NULL DEFAULT 'skipped';
		ALTER TABLE notifications ADD COLUMN IF NOT EXISTS push_attempts INTEGER NOT NULL DEFAULT 0;
		ALTER TABLE notifications ADD COLUMN IF NOT EXISTS push_next_at  TIMESTAMPTZ;
		ALTER TABLE notifications ADD COLUMN IF NOT EXISTS title_ta      TEXT NOT NULL DEFAULT '';
		ALTER TABLE notifications ADD COLUMN IF NOT EXISTS body_ta       TEXT NOT NULL DEFAULT '';
		-- What a notice is about when it is not an issue. Issue notices keep
		-- using issue_id, so existing rows need no backfill.
		ALTER TABLE notifications ADD COLUMN IF NOT EXISTS entity_type   TEXT NOT NULL DEFAULT '';
		ALTER TABLE notifications ADD COLUMN IF NOT EXISTS entity_id     INTEGER;
		CREATE INDEX IF NOT EXISTS idx_notifications_push_pending
			ON notifications (push_next_at) WHERE push_state = 'pending';

		-- Denormalized unread badge count: a single-row PK read instead of a
		-- COUNT(*) aggregate on every poll/stream tick. Maintained transactionally
		-- by emit/mark-read and healed by ReconcileCounters at startup.
		CREATE TABLE IF NOT EXISTS notification_counters (
			user_id UUID PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
			unread  INTEGER NOT NULL DEFAULT 0
		);`)
	return err
}

// ReconcileCounters recomputes the denormalized unread counters from the source
// notifications table. Run at startup so the badge is exact even after a crash
// that dropped a counter update (or a migration from the pre-counter schema).
func (s *NotificationStore) ReconcileCounters(ctx context.Context) error {
	if _, err := s.pool.Exec(ctx, `
		INSERT INTO notification_counters (user_id, unread)
		SELECT user_id, count(*) FROM notifications WHERE read_at IS NULL GROUP BY user_id
		ON CONFLICT (user_id) DO UPDATE SET unread = EXCLUDED.unread`); err != nil {
		return err
	}
	// Zero any counter whose user no longer has unread rows.
	_, err := s.pool.Exec(ctx, `
		UPDATE notification_counters c SET unread = 0
		WHERE unread <> 0
		  AND NOT EXISTS (SELECT 1 FROM notifications n WHERE n.user_id = c.user_id AND n.read_at IS NULL)`)
	return err
}

// Emit inserts one notification (see EmitBatch for the shared machinery). Skips
// self-notifications, anonymous recipients, and bursts. Best-effort: callers log
// errors but never fail the originating action on a notification write error.
func (s *NotificationStore) Emit(ctx context.Context, in NotifyInput) error {
	newRows, err := s.EmitBatch(ctx, []string{in.RecipientID}, in)
	s.afterEmit(newRows, in)
	return err
}

// EmitMany fans a notification out to multiple recipients in a single batched
// write (e.g. an issue's followers). Each recipient is de-duplicated and subject
// to the self/anonymous/burst guards.
func (s *NotificationStore) EmitMany(ctx context.Context, recipients []string, in NotifyInput) error {
	newRows, err := s.EmitBatch(ctx, recipients, in)
	s.afterEmit(newRows, in)
	return err
}

// afterEmit runs the post-commit side effects for the rows a batch actually
// created: a live SSE badge tick and the push mirror. Both are cheap, non-
// blocking hand-offs.
func (s *NotificationStore) afterEmit(newRows []NewNotification, in NotifyInput) {
	for _, n := range newRows {
		if s.publish != nil {
			s.publish(n.UserID)
		}
		s.enqueuePush(n.ID, n.UserID, pushMessage{ntype: in.Type, issueID: in.IssueID, entityType: in.EntityType, entityID: in.EntityID, title: in.Title, body: in.Body, titleTa: in.TitleTa, bodyTa: in.BodyTa, sensitive: in.Sensitive})
	}
}

// emitChunkSize bounds how many recipient rows a single fan-out statement
// inserts, so a viral issue's follower list can't blow up a query's parameter
// array or lock footprint. The fan-out loops over chunks.
const emitChunkSize = 1000

// EmitBatch inserts a notification for every recipient in one statement per
// chunk, folding in the burst-collapse (an unread notification of the same type
// about the same issue or entity within the last hour refreshes in place instead
// of duplicating) and maintaining the
// denormalized unread counter — all transactionally. It returns the rows it
// genuinely created (collapsed refreshes are excluded), which drive push + SSE.
func (s *NotificationStore) EmitBatch(ctx context.Context, recipients []string, in NotifyInput) ([]NewNotification, error) {
	// De-dupe and drop the actor / anonymous recipients up front.
	seen := make(map[string]struct{}, len(recipients))
	rec := make([]string, 0, len(recipients))
	for _, r := range recipients {
		if r == "" || r == in.ActorID {
			continue
		}
		if _, dup := seen[r]; dup {
			continue
		}
		seen[r] = struct{}{}
		rec = append(rec, r)
	}
	if len(rec) == 0 {
		return nil, nil
	}

	var actorID any
	if in.ActorID != "" {
		actorID = in.ActorID
	}
	var issueID any
	if in.IssueID > 0 {
		issueID = in.IssueID
	}
	pushState, pushNextAt := s.initialPushState()

	var created []NewNotification
	for start := 0; start < len(rec); start += emitChunkSize {
		end := start + emitChunkSize
		if end > len(rec) {
			end = len(rec)
		}
		chunk := rec[start:end]
		rows, err := s.emitChunk(ctx, chunk, in, actorID, issueID, pushState, pushNextAt)
		if err != nil {
			return created, err
		}
		created = append(created, rows...)
	}
	return created, nil
}

func (s *NotificationStore) emitChunk(ctx context.Context, chunk []string, in NotifyInput, actorID, issueID any, pushState string, pushNextAt any) ([]NewNotification, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback(ctx)

	// Burst-collapse with refresh (matches the pre-batch behaviour): a repeat
	// event within the hour UPDATEs the unread row's body so a tally like "2 of 3
	// confirmations" stays current; everyone else gets a fresh row. RETURNING
	// yields only the genuinely-new rows.
	var entityID any
	if in.EntityID > 0 {
		entityID = in.EntityID
	}
	rows, err := tx.Query(ctx, `
		WITH input AS (SELECT unnest($1::uuid[]) AS user_id),
		refreshed AS (
			UPDATE notifications n SET title = $6, body = $7, title_ta = $11, body_ta = $12
			FROM input i
			WHERE n.user_id = i.user_id AND n.type = $2
			  AND n.issue_id IS NOT DISTINCT FROM $3
			  AND n.entity_type = $13
			  AND n.entity_id IS NOT DISTINCT FROM $14
			  AND n.read_at IS NULL
			  AND n.created_at > now() - interval '1 hour'
			RETURNING n.user_id
		)
		INSERT INTO notifications
			(user_id, type, issue_id, actor_id, actor_name, title, body, sensitive, push_state, push_next_at, title_ta, body_ta, entity_type, entity_id)
		SELECT i.user_id, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14
		FROM input i
		WHERE i.user_id NOT IN (SELECT user_id FROM refreshed)
		RETURNING id, user_id::text`,
		chunk, in.Type, issueID, actorID, in.ActorName, in.Title, in.Body, in.Sensitive, pushState, pushNextAt, in.TitleTa, in.BodyTa,
		in.EntityType, entityID)
	if err != nil {
		return nil, err
	}
	var created []NewNotification
	for rows.Next() {
		var n NewNotification
		if err := rows.Scan(&n.ID, &n.UserID); err != nil {
			rows.Close()
			return nil, err
		}
		created = append(created, n)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if len(created) > 0 {
		users := make([]string, len(created))
		for i, n := range created {
			users[i] = n.UserID
		}
		if _, err := tx.Exec(ctx, `
			INSERT INTO notification_counters (user_id, unread)
			SELECT unnest($1::uuid[]), 1
			ON CONFLICT (user_id) DO UPDATE SET unread = notification_counters.unread + 1`, users); err != nil {
			return nil, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return created, nil
}

// sensitivePushTitle/Body replace the real issue text on the lock screen for
// confidential-category issues (women-safety, crime-reporting, corruption-bribery,
// or an admin-flagged confidential category). The in-app notification a signed-in
// user sees inside the app is unaffected — only the push payload is genericised.
const (
	sensitivePushTitle = "New activity on your report"
	sensitivePushBody  = "Open the app to see the details."
)

// buildPushMessage assembles the push payload for a notification, redacting the
// title/body for confidential-category issues so nothing sensitive lands on a
// lock screen. "sensitive":"true" also tells the native clients to apply their
// own redaction/priority rules.
func buildPushMessage(m pushMessage) push.Message {
	title, body, sensitive := m.title, m.body, m.sensitive
	if sensitive {
		title, body = sensitivePushTitle, sensitivePushBody
	}
	msg := push.Message{Title: title, Body: body, Data: map[string]string{"type": m.ntype}}
	if sensitive {
		msg.Data["sensitive"] = "true"
	}
	// issueId makes the native apps open an issue, so only issue notices carry it.
	if m.issueID > 0 {
		msg.Data["issueId"] = strconv.Itoa(m.issueID)
	}
	if m.entityType != "" && m.entityID > 0 {
		msg.Data["entityType"] = m.entityType
		msg.Data["entityId"] = strconv.Itoa(m.entityID)
	}
	return msg
}

// List returns a recipient's notifications, newest first.
func (s *NotificationStore) List(ctx context.Context, userID string, limit, offset int, unreadOnly bool) ([]Notification, error) {
	if limit <= 0 || limit > 100 {
		limit = 30
	}
	where := "user_id = $1"
	if unreadOnly {
		where += " AND read_at IS NULL"
	}
	rows, err := s.pool.Query(ctx, `
		SELECT id, type, COALESCE(issue_id,0), entity_type, COALESCE(entity_id,0),
			COALESCE(actor_id::text,''), COALESCE(actor_name,''),
			title, COALESCE(body,''), COALESCE(title_ta,''), COALESCE(body_ta,''), read_at, created_at
		FROM notifications
		WHERE `+where+`
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`, userID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var items []Notification
	for rows.Next() {
		var n Notification
		if err := rows.Scan(&n.ID, &n.Type, &n.IssueID, &n.EntityType, &n.EntityID, &n.ActorID, &n.ActorName,
			&n.Title, &n.Body, &n.TitleTa, &n.BodyTa, &n.ReadAt, &n.CreatedAt); err != nil {
			return nil, err
		}
		n.Read = n.ReadAt != nil
		items = append(items, n)
	}
	return items, rows.Err()
}

// UnreadCount returns the number of unread notifications for a user, read from
// the denormalized counter (a single-row PK lookup) rather than a COUNT(*).
func (s *NotificationStore) UnreadCount(ctx context.Context, userID string) (int, error) {
	var n int
	err := s.pool.QueryRow(ctx,
		`SELECT COALESCE((SELECT unread FROM notification_counters WHERE user_id = $1), 0)`, userID).Scan(&n)
	return n, err
}

// MarkRead marks one notification read (scoped to the owner) and decrements the
// unread counter iff a row actually flipped.
func (s *NotificationStore) MarkRead(ctx context.Context, userID string, id int64) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx,
		`UPDATE notifications SET read_at = now() WHERE id = $1 AND user_id = $2 AND read_at IS NULL`, id, userID)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 1 {
		if _, err := tx.Exec(ctx,
			`UPDATE notification_counters SET unread = GREATEST(unread - 1, 0) WHERE user_id = $1`, userID); err != nil {
			return err
		}
	}
	return tx.Commit(ctx)
}

// MarkAllRead marks every unread notification for a user as read; returns the count.
func (s *NotificationStore) MarkAllRead(ctx context.Context, userID string) (int, error) {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer tx.Rollback(ctx)
	tag, err := tx.Exec(ctx,
		`UPDATE notifications SET read_at = now() WHERE user_id = $1 AND read_at IS NULL`, userID)
	if err != nil {
		return 0, err
	}
	n := int(tag.RowsAffected())
	if n > 0 {
		if _, err := tx.Exec(ctx,
			`UPDATE notification_counters SET unread = 0 WHERE user_id = $1`, userID); err != nil {
			return 0, err
		}
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return n, nil
}
