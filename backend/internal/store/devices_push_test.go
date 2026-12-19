package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"nammatn/backend/internal/push"
)

// recordingSender is a fake push.Sender that reports delivery results the test
// dictates and signals each Send over a channel so the test can synchronize with
// the async fan-out goroutine.
type recordingSender struct {
	sent        chan []push.Token
	markInvalid bool
}

func (r *recordingSender) Enabled() bool { return true }
func (r *recordingSender) Send(_ context.Context, tokens []push.Token, _ push.Message) []push.Result {
	out := make([]push.Result, len(tokens))
	for i, t := range tokens {
		out[i] = push.Result{Token: t.Token, OK: !r.markInvalid, Invalid: r.markInvalid}
	}
	// Non-blocking-ish: the channel is buffered by the test.
	r.sent <- tokens
	return out
}

// uniqueType keeps each test run's notification type distinct so the
// burst-collapse window can never silently swallow a fresh emit because of a
// leftover unread row from a previous run.
func uniqueType(prefix string) string {
	return fmt.Sprintf("%s_%d", prefix, time.Now().UnixNano())
}

// TestPushFanoutOnNewNotification verifies a newly-created in-app notification
// is mirrored to the recipient's registered device, and that a burst-collapsed
// repeat does NOT re-push. Gated on TEST_DATABASE_URL.
func TestPushFanoutOnNewNotification(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	var recipient string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&recipient); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}

	notif := NewNotificationStore(pool)
	if err := notif.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure notifications schema: %v", err)
	}
	devices := NewDeviceStore(pool)
	if err := devices.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure devices schema: %v", err)
	}

	token := uniqueType("tok")
	if err := devices.Register(ctx, recipient, "ios", token, "1.0.0", "en"); err != nil {
		t.Fatalf("register device: %v", err)
	}
	t.Cleanup(func() { _ = devices.Delete(context.Background(), recipient, token) })

	sender := &recordingSender{sent: make(chan []push.Token, 4)}
	notif.SetPush(devices, sender)

	ntype := uniqueType("test_push")
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM notifications WHERE user_id = $1 AND type = $2`, recipient, ntype)
	})

	// First emit → new row → should push.
	if err := notif.Emit(ctx, NotifyInput{RecipientID: recipient, Type: ntype, Title: "hi", Body: "first"}); err != nil {
		t.Fatalf("emit: %v", err)
	}
	select {
	case got := <-sender.sent:
		if len(got) != 1 || got[0].Token != token {
			t.Fatalf("pushed to wrong tokens: %v", got)
		}
	case <-time.After(3 * time.Second):
		t.Fatal("expected a push for the new notification, got none")
	}

	// Second identical emit within the hour → burst-collapse → must NOT push.
	if err := notif.Emit(ctx, NotifyInput{RecipientID: recipient, Type: ntype, Title: "hi", Body: "second"}); err != nil {
		t.Fatalf("emit 2: %v", err)
	}
	select {
	case got := <-sender.sent:
		t.Fatalf("burst-collapsed notification must not re-push, but pushed to %v", got)
	case <-time.After(700 * time.Millisecond):
		// good — no second push
	}
}

// TestPushPrunesInvalidToken verifies a token the provider rejects as permanently
// dead is removed from the registry. Gated on TEST_DATABASE_URL.
func TestPushPrunesInvalidToken(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()

	var recipient string
	if err := pool.QueryRow(ctx, `SELECT id::text FROM users LIMIT 1`).Scan(&recipient); err != nil {
		t.Fatalf("need a seeded user: %v", err)
	}
	notif := NewNotificationStore(pool)
	_ = notif.EnsureSchema(ctx)
	devices := NewDeviceStore(pool)
	_ = devices.EnsureSchema(ctx)

	token := uniqueType("deadtok")
	if err := devices.Register(ctx, recipient, "android", token, "1.0.0", "ta"); err != nil {
		t.Fatalf("register: %v", err)
	}
	t.Cleanup(func() { _ = devices.Delete(context.Background(), recipient, token) })

	sender := &recordingSender{sent: make(chan []push.Token, 4), markInvalid: true}
	notif.SetPush(devices, sender)

	ntype := uniqueType("test_prune")
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM notifications WHERE user_id = $1 AND type = $2`, recipient, ntype)
	})

	if err := notif.Emit(ctx, NotifyInput{RecipientID: recipient, Type: ntype, Title: "x", Body: "y"}); err != nil {
		t.Fatalf("emit: %v", err)
	}
	<-sender.sent // wait for the send

	// Prune happens just after Send in the fan-out goroutine; poll briefly.
	deadline := time.Now().Add(3 * time.Second)
	for {
		toks, err := devices.TokensForUser(ctx, recipient)
		if err != nil {
			t.Fatalf("tokens: %v", err)
		}
		found := false
		for _, tk := range toks {
			if tk.Token == token {
				found = true
			}
		}
		if !found {
			return // pruned — success
		}
		if time.Now().After(deadline) {
			t.Fatal("invalid token was not pruned")
		}
		time.Sleep(50 * time.Millisecond)
	}
}
