package push

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"nammatn/backend/internal/webpush"
)

// webTTL is how long the browser's push service keeps an alert for a device that
// is off.
const webTTL = 24 * time.Hour

// WebToken is how a browser's subscription is kept in the device registry.
func WebToken(sub webpush.Subscription) string {
	b, _ := json.Marshal(sub) // three strings: cannot fail
	return string(b)
}

// webClient is the part of webpush.Client used here.
type webClient interface {
	Send(ctx context.Context, sub webpush.Subscription, payload []byte, ttl time.Duration) error
}

type webSender struct{ client webClient }

// NewWeb delivers to browsers with the open Web Push standard and the site's own
// key, so no Firebase account is needed.
func NewWeb(client *webpush.Client) Sender { return webSender{client: client} }

func (webSender) Enabled() bool { return true }

func (s webSender) Send(ctx context.Context, tokens []Token, msg Message) []Result {
	out := make([]Result, 0, len(tokens))
	for _, t := range tokens {
		var sub webpush.Subscription
		if json.Unmarshal([]byte(t.Token), &sub) != nil || !sub.Valid() {
			out = append(out, Result{Token: t.Token, Invalid: true, Err: webpush.ErrGone})
			continue
		}
		err := s.client.Send(ctx, sub, webPayload(msg, t.Locale), webTTL)
		out = append(out, Result{Token: t.Token, OK: err == nil, Invalid: errors.Is(err, webpush.ErrGone), Err: err, Permanent: refused(err)})
	}
	return out
}

// refused: the push service will not take this message however often it is sent.
func refused(err error) bool {
	var status webpush.StatusError
	return errors.As(err, &status) && status < 500 && status != http.StatusTooManyRequests && status != http.StatusRequestTimeout
}

// webPayload is the message in the form Angular's service worker shows.
func webPayload(msg Message, lang string) []byte {
	if lang != "ta" {
		lang = "en"
	}
	link := webLink(msg.Data)
	n := map[string]any{
		"title": clip(msg.Title, 200), "body": clip(msg.Body, 600), "lang": lang,
		"icon": "/assets/logo/icon-192.png?v=cs1", "badge": "/assets/logo/icon-192.png?v=cs1",
		"data": map[string]any{"onActionClick": map[string]any{"default": map[string]string{"operation": "navigateLastFocusedOrOpen", "url": link}}},
	}
	// News about one issue or petition replaces the older alert about it, and
	// still makes itself heard.
	if link != "/notifications" {
		n["tag"], n["renotify"] = "account"+link, true
	}
	b, _ := json.Marshal(map[string]any{"notification": n}) // strings only: cannot fail
	return b
}

func clip(s string, n int) string {
	if r := []rune(s); len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// webLink is the page an alert opens. Keep in step with
// NotificationService.destination in the web app; a test compares them.
func webLink(data map[string]string) string {
	t := data["type"]
	switch {
	case strings.HasPrefix(t, "feedback_update_"):
		return "/feedback"
	case strings.HasPrefix(t, "budget_watch_"):
		return "/admin/budget-rollover"
	case t == "petition_cleanup_vague":
		return "/makkal-arangam"
	case t == "petition_cleanup_report":
		return "/report"
	case t == "petition_cleanup_helpline":
		return "/departments/mudhalvarin-mugavari"
	case data["entityType"] == "petition" && data["entityId"] != "":
		return "/makkal-arangam/" + data["entityId"]
	case t == "petition_merged":
		return "/makkal-arangam"
	case data["issueId"] != "":
		return "/issues/" + data["issueId"]
	}
	return "/notifications"
}
