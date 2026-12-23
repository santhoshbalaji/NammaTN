package push

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"regexp"
	"strings"
	"testing"
	"time"

	"nammatn/backend/internal/webpush"
)

var testSub = webpush.Subscription{
	Endpoint: "https://updates.push.services.mozilla.com/wpush/v2/abc",
	P256dh:   "BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4",
	Auth:     "BTBZMqHH6r4Tts7J_aSIgg",
}

type fakeWeb struct {
	err  error
	sent [][]byte
}

func (f *fakeWeb) Send(_ context.Context, _ webpush.Subscription, payload []byte, _ time.Duration) error {
	f.sent = append(f.sent, payload)
	return f.err
}

func TestWebSenderOutcomes(t *testing.T) {
	for _, c := range []struct {
		name    string
		token   string
		err     error
		want    Result
		reached int
	}{
		{"delivered", WebToken(testSub), nil, Result{OK: true}, 1},
		{"browser dropped it", WebToken(testSub), webpush.ErrGone, Result{Invalid: true}, 1},
		{"refused for good", WebToken(testSub), webpush.StatusError(413), Result{Permanent: true}, 1},
		{"busy", WebToken(testSub), webpush.StatusError(429), Result{}, 1},
		{"service down", WebToken(testSub), webpush.StatusError(503), Result{}, 1},
		{"no answer", WebToken(testSub), errors.New("no answer"), Result{}, 1},
		{"old Firebase token", "fcm-token", nil, Result{Invalid: true}, 0},
		{"other host", strings.Replace(WebToken(testSub), "updates.push.services.mozilla.com", "example.com", 1), nil, Result{Invalid: true}, 0},
	} {
		f := &fakeWeb{err: c.err}
		r := webSender{client: f}.Send(context.Background(), []Token{{Platform: PlatformWeb, Token: c.token}}, Message{Title: "t"})[0]
		if r.OK != c.want.OK || r.Invalid != c.want.Invalid || r.Permanent != c.want.Permanent || r.Token != c.token || len(f.sent) != c.reached {
			t.Errorf("%s: %+v, sent %d", c.name, r, len(f.sent))
		}
	}
}

func TestWebPayload(t *testing.T) {
	var got struct {
		Notification struct {
			Title, Body, Lang, Tag string
			Renotify               bool
			Data                   struct {
				OnActionClick map[string]struct{ Operation, URL string }
			}
		}
	}
	read := func(m Message, lang string) {
		t.Helper()
		got.Notification.Tag, got.Notification.Renotify = "", false
		raw := webPayload(m, lang)
		if len(raw) > webpush.MaxPayload {
			t.Fatalf("%d bytes do not fit", len(raw))
		}
		if err := json.Unmarshal(raw, &got); err != nil {
			t.Fatal(err)
		}
	}
	read(Message{Title: "புதிய நிலை", Body: strings.Repeat("நீ", 5000), Data: map[string]string{"type": "status_change", "issueId": "7"}}, "ta")
	n := got.Notification
	if n.Lang != "ta" || n.Tag != "account/issues/7" || !n.Renotify || n.Data.OnActionClick["default"].URL != "/issues/7" || n.Title != "புதிய நிலை" {
		t.Errorf("issue: %+v", n)
	}
	read(Message{Title: "Hello", Data: map[string]string{"type": "other"}}, "")
	if n := got.Notification; n.Lang != "en" || n.Tag != "" || n.Renotify || n.Data.OnActionClick["default"].URL != "/notifications" {
		t.Errorf("general: %+v", n)
	}
}

// An alert must open the page the notification list opens.
func TestWebLinkMatchesTheApp(t *testing.T) {
	src, err := os.ReadFile("../../../src/app/core/notifications/notification.service.ts")
	if err != nil {
		t.Fatal(err)
	}
	_, body, ok := strings.Cut(string(src), "destination(notification: AppNotification): string {")
	if !ok {
		t.Fatal("destination() not found")
	}
	body, _, _ = strings.Cut(body, "\n  }\n")
	rule := regexp.MustCompile(`notification\.type(?:\.startsWith\('([a-z_]+)'\)| === '([a-z_]+)')\) return '([^']+)'`)
	found := rule.FindAllStringSubmatch(body, -1)
	if len(found) != strings.Count(body, "notification.type") {
		t.Fatalf("read %d of the rules in destination()", len(found))
	}
	for _, m := range found {
		typ := m[2]
		if m[1] != "" {
			typ = m[1] + "x"
		}
		if got := webLink(map[string]string{"type": typ}); got != m[3] {
			t.Errorf("%s opens %s, the app opens %s", typ, got, m[3])
		}
	}
	if got := webLink(map[string]string{"type": "petition_merged", "entityType": "petition", "entityId": "3"}); got != "/makkal-arangam/3" {
		t.Errorf("petition opens %s", got)
	}
}
