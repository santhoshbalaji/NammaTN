// Package push delivers background notifications to registered mobile devices
// over APNs (iOS), FCM (Android) and Web Push (browsers). It is the server half of the
// report→get-notified re-engagement loop: when the in-app notification store
// inserts a new alert, it asks a Dispatcher to fan the same alert out to the
// recipient's devices.
//
// Everything here is config-gated and inert by default. With no APNs key and
// no FCM service account configured, NewDispatcher returns a dispatcher whose
// Enabled() is false and whose Send is a no-op, so the build and the whole notification path work unchanged without
// any push credentials.
package push

import "context"

// Platform identifies which transport delivers to a token.
type Platform string

const (
	PlatformIOS     Platform = "ios"
	PlatformAndroid Platform = "android"
	PlatformWeb     Platform = "web" // Token is a WebToken
)

// Token is a single device's push address plus the transport it belongs to.
type Token struct {
	Platform Platform
	Token    string
	// Locale is the UI language the device registered with ("ta" or "en").
	// Transports ignore it; the notification store uses it to pick copy.
	Locale string
}

// Message is the platform-neutral payload. Data carries the deep-link context
// (issueId, type, notificationId) the clients route on when the user taps.
type Message struct {
	Title string
	Body  string
	Data  map[string]string
}

// Result reports the per-token delivery outcome so the caller can prune tokens
// the provider has rejected as permanently dead (APNs 410, FCM UNREGISTERED).
type Result struct {
	Token   string
	OK      bool
	Invalid bool // permanently invalid → delete from the registry
	Err     error
	// Permanent: this message was refused for good; trying again cannot help.
	Permanent bool
}

// Sender delivers to the tokens of a single platform.
type Sender interface {
	// Send delivers msg to every token (all of one platform) and returns one
	// Result per token, in the same order. It never returns an error itself —
	// transport failures are reported per-token so one bad token cannot abort
	// the batch.
	Send(ctx context.Context, tokens []Token, msg Message) []Result
	// Enabled reports whether the sender has credentials and will actually
	// attempt delivery.
	Enabled() bool
}

// Dispatcher routes a mixed batch of tokens to the per-platform Sender that can
// deliver each one. A nil Dispatcher, or one with no enabled senders, is a safe
// no-op.
type Dispatcher struct {
	apns Sender
	fcm  Sender
	web  Sender
}

// NewDispatcher builds a Dispatcher from the platform senders. Any may be
// a disabled (no-op) sender; the Dispatcher tolerates nil too.
func NewDispatcher(apns, fcm, web Sender) *Dispatcher {
	return &Dispatcher{apns: apns, fcm: fcm, web: web}
}

// Enabled reports whether at least one underlying transport is configured.
func (d *Dispatcher) Enabled() bool {
	if d == nil {
		return false
	}
	return (d.apns != nil && d.apns.Enabled()) || (d.fcm != nil && d.fcm.Enabled()) || (d.web != nil && d.web.Enabled())
}

// Send splits tokens by platform and delivers each group through its transport.
// Results from all transports are concatenated; ordering within a platform is
// preserved. Tokens whose platform has no configured transport are skipped
// silently (no Result), so callers do not prune them.
func (d *Dispatcher) Send(ctx context.Context, tokens []Token, msg Message) []Result {
	if d == nil || len(tokens) == 0 {
		return nil
	}
	var ios, fcm, web []Token
	for _, t := range tokens {
		switch t.Platform {
		case PlatformIOS:
			ios = append(ios, t)
		case PlatformAndroid:
			fcm = append(fcm, t)
		case PlatformWeb:
			web = append(web, t)
		}
	}
	var out []Result
	if len(ios) > 0 && d.apns != nil && d.apns.Enabled() {
		out = append(out, d.apns.Send(ctx, ios, msg)...)
	}
	if len(fcm) > 0 && d.fcm != nil && d.fcm.Enabled() {
		out = append(out, d.fcm.Send(ctx, fcm, msg)...)
	}
	if len(web) > 0 && d.web != nil && d.web.Enabled() {
		out = append(out, d.web.Send(ctx, web, msg)...)
	}
	return out
}
