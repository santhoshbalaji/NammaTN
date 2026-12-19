package push

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// APNsConfig holds the credentials for token-based APNs authentication (the .p8
// key flow — no per-app certificate). All fields are required to enable the
// sender; any missing field yields a disabled no-op.
type APNsConfig struct {
	KeyP8      string // contents of the AuthKey_XXXX.p8 (PKCS#8 PEM)
	KeyID      string // the 10-char Key ID
	TeamID     string // the 10-char Apple Team ID
	Topic      string // the app bundle id, e.g. in.nammatn.ios
	Production bool   // true → api.push.apple.com, false → sandbox
}

// Enabled reports whether every required field is present.
func (c APNsConfig) Enabled() bool {
	return c.KeyP8 != "" && c.KeyID != "" && c.TeamID != "" && c.Topic != ""
}

// apnsSender delivers alerts to api(.sandbox).push.apple.com over HTTP/2 using a
// cached ES256 provider JWT. Apple requires the auth token be refreshed no more
// often than every 20 minutes and no less than every 60; we mint a fresh one
// every ~50 minutes.
type apnsSender struct {
	cfg    APNsConfig
	key    *ecdsa.PrivateKey
	client *http.Client
	host   string

	mu        sync.Mutex
	token     string
	tokenTime time.Time
}

// NewAPNs builds an APNs sender. It returns a disabled no-op sender (Enabled()
// false) when the config is incomplete, and an error only when the provided key
// material is present but unparseable.
func NewAPNs(cfg APNsConfig) (Sender, error) {
	if !cfg.Enabled() {
		return disabled{}, nil
	}
	key, err := jwt.ParseECPrivateKeyFromPEM([]byte(normalizePEM(cfg.KeyP8)))
	if err != nil {
		return disabled{}, fmt.Errorf("apns: parse .p8 key: %w", err)
	}
	host := "https://api.sandbox.push.apple.com"
	if cfg.Production {
		host = "https://api.push.apple.com"
	}
	return &apnsSender{
		cfg: cfg,
		key: key,
		// ForceAttemptHTTP2 is the default; APNs only speaks HTTP/2 and Go's
		// transport negotiates h2 via ALPN over TLS automatically.
		client: &http.Client{Timeout: 10 * time.Second},
		host:   host,
	}, nil
}

func (s *apnsSender) Enabled() bool { return true }

// providerToken returns a valid (cached or freshly minted) APNs provider JWT.
func (s *apnsSender) providerToken() (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token != "" && time.Since(s.tokenTime) < 50*time.Minute {
		return s.token, nil
	}
	now := time.Now()
	tok := jwt.NewWithClaims(jwt.SigningMethodES256, jwt.MapClaims{
		"iss": s.cfg.TeamID,
		"iat": now.Unix(),
	})
	tok.Header["kid"] = s.cfg.KeyID
	signed, err := tok.SignedString(s.key)
	if err != nil {
		return "", err
	}
	s.token = signed
	s.tokenTime = now
	return signed, nil
}

// apnsPayload is the APNs body: the reserved "aps" dictionary plus our flat
// custom keys (issueId, type, notificationId) that the app reads on tap.
func buildAPNsPayload(msg Message) []byte {
	aps := map[string]any{
		"alert": map[string]string{"title": msg.Title, "body": msg.Body},
		"sound": "default",
	}
	body := map[string]any{"aps": aps}
	for k, v := range msg.Data {
		body[k] = v
	}
	b, _ := json.Marshal(body)
	return b
}

func (s *apnsSender) Send(ctx context.Context, tokens []Token, msg Message) []Result {
	results := make([]Result, 0, len(tokens))
	jwtTok, err := s.providerToken()
	if err != nil {
		for _, t := range tokens {
			results = append(results, Result{Token: t.Token, Err: fmt.Errorf("apns auth: %w", err)})
		}
		return results
	}
	payload := buildAPNsPayload(msg)
	for _, t := range tokens {
		results = append(results, s.sendOne(ctx, jwtTok, t.Token, payload))
	}
	return results
}

func (s *apnsSender) sendOne(ctx context.Context, jwtTok, deviceToken string, payload []byte) Result {
	url := s.host + "/3/device/" + deviceToken
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(payload))
	if err != nil {
		return Result{Token: deviceToken, Err: err}
	}
	req.Header.Set("authorization", "bearer "+jwtTok)
	req.Header.Set("apns-topic", s.cfg.Topic)
	req.Header.Set("apns-push-type", "alert")
	req.Header.Set("apns-priority", "10")
	resp, err := s.client.Do(req)
	if err != nil {
		return Result{Token: deviceToken, Err: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return Result{Token: deviceToken, OK: true}
	}
	bodyBytes, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	reason := apnsReason(bodyBytes)
	// 410 Gone (Unregistered) and the bad-token 400 reasons mean the token will
	// never work again → signal the caller to prune it.
	invalid := resp.StatusCode == http.StatusGone ||
		reason == "BadDeviceToken" || reason == "Unregistered" || reason == "DeviceTokenNotForTopic"
	return Result{
		Token:   deviceToken,
		Invalid: invalid,
		Err:     fmt.Errorf("apns: status %d reason %q", resp.StatusCode, reason),
	}
}

func apnsReason(body []byte) string {
	var r struct {
		Reason string `json:"reason"`
	}
	_ = json.Unmarshal(body, &r)
	return r.Reason
}

// normalizePEM lets the key be supplied as a single-line env var with literal
// "\n" sequences in place of real newlines (common in CI/secret stores).
func normalizePEM(s string) string {
	if strings.Contains(s, "\\n") && !strings.Contains(s, "\n") {
		return strings.ReplaceAll(s, "\\n", "\n")
	}
	return s
}

// disabled is the shared no-op Sender used when a transport is not configured.
type disabled struct{}

func (disabled) Enabled() bool { return false }
func (disabled) Send(context.Context, []Token, Message) []Result {
	return nil
}
