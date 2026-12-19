package store

import (
	"context"
	"sync"
	"testing"
	"time"

	"nammatn/backend/internal/push"
)

// msgSender records which message each token received.
type msgSender struct {
	mu   sync.Mutex
	got  map[string]push.Message
	done chan struct{}
	want int
}

func (m *msgSender) Enabled() bool { return true }
func (m *msgSender) Send(_ context.Context, tokens []push.Token, msg push.Message) []push.Result {
	m.mu.Lock()
	out := make([]push.Result, len(tokens))
	for i, t := range tokens {
		m.got[t.Token] = msg
		out[i] = push.Result{Token: t.Token, OK: true}
	}
	if len(m.got) >= m.want {
		select {
		case <-m.done:
		default:
			close(m.done)
		}
	}
	m.mu.Unlock()
	return out
}

// TestNotificationTamilCopy verifies Tamil copy is stored and listed alongside
// the English, and that push picks the copy by each device's registered locale.
func TestNotificationTamilCopy(t *testing.T) {
	pool := testPool(t)
	ctx := context.Background()
	recipient := makeUsers(t, ctx, pool, 1)[0]

	notif := NewNotificationStore(pool)
	if err := notif.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure notifications schema: %v", err)
	}
	devices := NewDeviceStore(pool)
	if err := devices.EnsureSchema(ctx); err != nil {
		t.Fatalf("ensure devices schema: %v", err)
	}
	enTok, taTok := uniqueType("en_tok"), uniqueType("ta_tok")
	if err := devices.Register(ctx, recipient, "ios", enTok, "1.0", "en"); err != nil {
		t.Fatalf("register en: %v", err)
	}
	if err := devices.Register(ctx, recipient, "android", taTok, "1.0", "ta"); err != nil {
		t.Fatalf("register ta: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), `DELETE FROM users WHERE id = $1`, recipient)
	})

	sender := &msgSender{got: map[string]push.Message{}, done: make(chan struct{}), want: 2}
	notif.SetPush(devices, sender)

	ntype := uniqueType("locale")
	if err := notif.Emit(ctx, NotifyInput{RecipientID: recipient, Type: ntype, IssueID: 0,
		Title: "Hello", Body: "English body", TitleTa: "வணக்கம்", BodyTa: "தமிழ் உரை"}); err != nil {
		t.Fatalf("emit: %v", err)
	}
	select {
	case <-sender.done:
	case <-time.After(3 * time.Second):
		t.Fatalf("expected pushes to both devices, got %d", len(sender.got))
	}
	sender.mu.Lock()
	if m := sender.got[enTok]; m.Title != "Hello" || m.Body != "English body" {
		t.Errorf("en device got %q / %q", m.Title, m.Body)
	}
	if m := sender.got[taTok]; m.Title != "வணக்கம்" || m.Body != "தமிழ் உரை" {
		t.Errorf("ta device got %q / %q", m.Title, m.Body)
	}
	sender.mu.Unlock()

	items, err := notif.List(ctx, recipient, 10, 0, false)
	if err != nil || len(items) != 1 {
		t.Fatalf("list: %v (%d items)", err, len(items))
	}
	if items[0].TitleTa != "வணக்கம்" || items[0].BodyTa != "தமிழ் உரை" || items[0].Title != "Hello" {
		t.Errorf("listed copy = %+v", items[0])
	}

	// A notification with no Tamil copy falls back to English for a Tamil device.
	sender2 := &msgSender{got: map[string]push.Message{}, done: make(chan struct{}), want: 2}
	notif.SetPush(devices, sender2)
	if err := notif.Emit(ctx, NotifyInput{RecipientID: recipient, Type: uniqueType("locale_en"), Title: "Only English", Body: "b"}); err != nil {
		t.Fatalf("emit 2: %v", err)
	}
	select {
	case <-sender2.done:
	case <-time.After(3 * time.Second):
		t.Fatalf("expected fallback pushes, got %d", len(sender2.got))
	}
	sender2.mu.Lock()
	defer sender2.mu.Unlock()
	if m := sender2.got[taTok]; m.Title != "Only English" {
		t.Errorf("ta device without Tamil copy should get English, got %q", m.Title)
	}
}
