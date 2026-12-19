package store

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// makeUsers inserts n fresh users (random uuids) and returns their ids.
func makeUsers(t *testing.T, ctx context.Context, pool *pgxpool.Pool, n int) []string {
	t.Helper()
	ids := make([]string, n)
	for i := range ids {
		var id string
		if err := pool.QueryRow(ctx,
			`INSERT INTO users (id, display_name, email) VALUES (gen_random_uuid(), 'Test', 'batch-' || gen_random_uuid() || '@example.test') RETURNING id::text`).Scan(&id); err != nil {
			t.Fatalf("make user: %v", err)
		}
		ids[i] = id
	}
	return ids
}

// unread reads a user's denormalized unread counter.
func unread(t *testing.T, ctx context.Context, notif *NotificationStore, userID string) int {
	t.Helper()
	c, err := notif.UnreadCount(ctx, userID)
	if err != nil {
		t.Fatalf("unread count: %v", err)
	}
	return c
}

// TestEmitBatchCollapseAndCounter exercises the batched fan-out: one statement
// per chunk, burst-collapse of same-type/issue unread rows, and the denormalized
// unread counter staying exact through emit / mark-read / mark-all-read.
func TestEmitBatchCollapseAndCounter(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	// Minimal base tables so the notifications FKs resolve on a bare DB. On the
	// full app DB these already exist and IF NOT EXISTS is a no-op.
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS users (id UUID PRIMARY KEY, display_name TEXT)`); err != nil {
		t.Fatalf("users table: %v", err)
	}
	if _, err := pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS issues (id SERIAL PRIMARY KEY)`); err != nil {
		t.Fatalf("issues table: %v", err)
	}

	notif := NewNotificationStore(pool)
	if err := notif.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure schema: %v", err)
	}

	users := makeUsers(t, ctx, pool, 3)
	u1, u2, u3 := users[0], users[1], users[2]
	ntype := uniqueType("batch")

	// First fan-out to all three → three genuinely-new rows.
	created, err := notif.EmitBatch(ctx, []string{u1, u2, u3}, NotifyInput{Type: ntype, Title: "t1", Body: "b1"})
	if err != nil {
		t.Fatalf("emit batch: %v", err)
	}
	if len(created) != 3 {
		t.Fatalf("expected 3 new rows, got %d", len(created))
	}
	for _, u := range users {
		if c := unread(t, ctx, notif, u); c != 1 {
			t.Fatalf("user %s unread = %d, want 1", u, c)
		}
	}

	// Repeat within the hour → burst-collapse: no new rows, counters unchanged,
	// and the body is refreshed in place.
	created, err = notif.EmitBatch(ctx, []string{u1, u2, u3}, NotifyInput{Type: ntype, Title: "t2", Body: "b2"})
	if err != nil {
		t.Fatalf("emit batch 2: %v", err)
	}
	if len(created) != 0 {
		t.Fatalf("burst-collapse should create 0 rows, got %d", len(created))
	}
	if c := unread(t, ctx, notif, u1); c != 1 {
		t.Fatalf("after collapse u1 unread = %d, want 1", c)
	}
	items, err := notif.List(ctx, u1, 10, 0, false)
	if err != nil || len(items) != 1 {
		t.Fatalf("list u1: err=%v items=%d", err, len(items))
	}
	if items[0].Body != "b2" {
		t.Fatalf("collapse should refresh body to b2, got %q", items[0].Body)
	}

	// Mark one read → its counter drops; the others are untouched.
	if err := notif.MarkRead(ctx, u1, items[0].ID); err != nil {
		t.Fatalf("mark read: %v", err)
	}
	if c := unread(t, ctx, notif, u1); c != 0 {
		t.Fatalf("u1 unread after read = %d, want 0", c)
	}
	if c := unread(t, ctx, notif, u2); c != 1 {
		t.Fatalf("u2 unread = %d, want 1 (untouched)", c)
	}

	// Mark-all-read zeroes the counter.
	if _, err := notif.MarkAllRead(ctx, u2); err != nil {
		t.Fatalf("mark all: %v", err)
	}
	if c := unread(t, ctx, notif, u2); c != 0 {
		t.Fatalf("u2 unread after mark-all = %d, want 0", c)
	}
	_ = u3
}

// TestEmitBatchExcludesActorAndDedupes verifies the actor never notifies
// themselves and duplicate recipient ids collapse to one row.
func TestEmitBatchExcludesActorAndDedupes(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	_, _ = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS users (id UUID PRIMARY KEY, display_name TEXT)`)
	notif := NewNotificationStore(pool)
	if err := notif.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	users := makeUsers(t, ctx, pool, 2)
	recipient, actor := users[0], users[1]
	ntype := uniqueType("actor")

	created, err := notif.EmitBatch(ctx, []string{recipient, recipient, actor}, NotifyInput{
		ActorID: actor, Type: ntype, Title: "x",
	})
	if err != nil {
		t.Fatalf("emit: %v", err)
	}
	if len(created) != 1 || created[0].UserID != recipient {
		t.Fatalf("expected exactly 1 row for the recipient, got %+v", created)
	}
	if c := unread(t, ctx, notif, actor); c != 0 {
		t.Fatalf("actor must not be notified, unread = %d", c)
	}
}

// TestReconcileCountersHealsDrift confirms the startup reconcile recomputes a
// counter that has drifted from the source rows.
func TestReconcileCountersHealsDrift(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	_, _ = pool.Exec(ctx, `CREATE TABLE IF NOT EXISTS users (id UUID PRIMARY KEY, display_name TEXT)`)
	notif := NewNotificationStore(pool)
	if err := notif.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure: %v", err)
	}
	u := makeUsers(t, ctx, pool, 1)[0]
	ntype := uniqueType("drift")
	if _, err := notif.EmitBatch(ctx, []string{u}, NotifyInput{Type: ntype, Title: "x"}); err != nil {
		t.Fatalf("emit: %v", err)
	}
	// Corrupt the counter, then heal it.
	if _, err := pool.Exec(ctx, `UPDATE notification_counters SET unread = 99 WHERE user_id = $1`, u); err != nil {
		t.Fatalf("corrupt: %v", err)
	}
	if err := notif.ReconcileCounters(ctx); err != nil {
		t.Fatalf("reconcile: %v", err)
	}
	if c := unread(t, ctx, notif, u); c != 1 {
		t.Fatalf("after reconcile unread = %d, want 1", c)
	}
}
