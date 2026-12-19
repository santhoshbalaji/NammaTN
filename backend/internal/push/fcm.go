package push

import (
	"bytes"
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// FCMConfig holds the Firebase service-account credentials for the FCM HTTP v1
// API. ServiceAccountJSON is the contents of the service-account key file (the
// JSON Google Cloud hands out). ProjectID is optional — it defaults to the
// project_id inside the JSON.
type FCMConfig struct {
	ServiceAccountJSON string
	ProjectID          string
}

// Enabled reports whether a service account is configured.
func (c FCMConfig) Enabled() bool { return strings.TrimSpace(c.ServiceAccountJSON) != "" }

// serviceAccount is the subset of the Google service-account key we need to mint
// an OAuth2 access token for the FCM scope.
type serviceAccount struct {
	ClientEmail string `json:"client_email"`
	PrivateKey  string `json:"private_key"`
	TokenURI    string `json:"token_uri"`
	ProjectID   string `json:"project_id"`
}

// fcmSender delivers to fcm.googleapis.com/v1 using an access token obtained by
// the JWT-bearer grant (RS256-signed assertion → OAuth2 token), cached until
// shortly before expiry.
type fcmSender struct {
	sa        serviceAccount
	key       *rsa.PrivateKey
	projectID string
	client    *http.Client

	mu       sync.Mutex
	token    string
	tokenExp time.Time
}

const fcmScope = "https://www.googleapis.com/auth/firebase.messaging"

// NewFCM builds an FCM sender. It returns a disabled no-op sender when no
// service account is configured, and an error when the JSON or key is malformed.
func NewFCM(cfg FCMConfig) (Sender, error) {
	if !cfg.Enabled() {
		return disabled{}, nil
	}
	var sa serviceAccount
	if err := json.Unmarshal([]byte(cfg.ServiceAccountJSON), &sa); err != nil {
		return disabled{}, fmt.Errorf("fcm: parse service account json: %w", err)
	}
	if sa.ClientEmail == "" || sa.PrivateKey == "" {
		return disabled{}, fmt.Errorf("fcm: service account json missing client_email or private_key")
	}
	if sa.TokenURI == "" {
		sa.TokenURI = "https://oauth2.googleapis.com/token"
	}
	key, err := jwt.ParseRSAPrivateKeyFromPEM([]byte(normalizePEM(sa.PrivateKey)))
	if err != nil {
		return disabled{}, fmt.Errorf("fcm: parse private key: %w", err)
	}
	projectID := cfg.ProjectID
	if projectID == "" {
		projectID = sa.ProjectID
	}
	if projectID == "" {
		return disabled{}, fmt.Errorf("fcm: no project id (set FCM_PROJECT_ID or project_id in the json)")
	}
	return &fcmSender{
		sa:        sa,
		key:       key,
		projectID: projectID,
		client:    &http.Client{Timeout: 10 * time.Second},
	}, nil
}

func (s *fcmSender) Enabled() bool { return true }

// accessToken returns a cached or freshly minted OAuth2 access token.
func (s *fcmSender) accessToken(ctx context.Context) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.token != "" && time.Until(s.tokenExp) > time.Minute {
		return s.token, nil
	}
	now := time.Now()
	assertion := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.MapClaims{
		"iss":   s.sa.ClientEmail,
		"scope": fcmScope,
		"aud":   s.sa.TokenURI,
		"iat":   now.Unix(),
		"exp":   now.Add(time.Hour).Unix(),
	})
	signed, err := assertion.SignedString(s.key)
	if err != nil {
		return "", err
	}
	form := url.Values{
		"grant_type": {"urn:ietf:params:oauth:grant-type:jwt-bearer"},
		"assertion":  {signed},
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.sa.TokenURI, strings.NewReader(form.Encode()))
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := s.client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("fcm token: status %d: %s", resp.StatusCode, body)
	}
	var tr struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int    `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tr); err != nil {
		return "", err
	}
	if tr.AccessToken == "" {
		return "", fmt.Errorf("fcm token: empty access_token")
	}
	s.token = tr.AccessToken
	s.tokenExp = now.Add(time.Duration(tr.ExpiresIn) * time.Second)
	return s.token, nil
}

func (s *fcmSender) Send(ctx context.Context, tokens []Token, msg Message) []Result {
	results := make([]Result, 0, len(tokens))
	access, err := s.accessToken(ctx)
	if err != nil {
		for _, t := range tokens {
			results = append(results, Result{Token: t.Token, Err: fmt.Errorf("fcm auth: %w", err)})
		}
		return results
	}
	endpoint := fmt.Sprintf("https://fcm.googleapis.com/v1/projects/%s/messages:send", s.projectID)
	for _, t := range tokens {
		results = append(results, s.sendOne(ctx, endpoint, access, t.Token, msg))
	}
	return results
}

func (s *fcmSender) sendOne(ctx context.Context, endpoint, access, deviceToken string, msg Message) Result {
	payload := map[string]any{
		"message": map[string]any{
			"token":        deviceToken,
			"notification": map[string]string{"title": msg.Title, "body": msg.Body},
			"data":         msg.Data,
			"android":      map[string]any{"priority": "HIGH"},
			// Web Push options. FCM applies this block only to browser tokens
			// (ignored for Android); the service worker shows the alert and routes
			// the click via data.issueId. Icon matches the PWA manifest.
			"webpush": map[string]any{
				"notification": map[string]any{
					"title": msg.Title,
					"body":  msg.Body,
					"icon":  "/assets/logo/icon-192.png?v=cs1",
				},
			},
		},
	}
	b, _ := json.Marshal(payload)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(b))
	if err != nil {
		return Result{Token: deviceToken, Err: err}
	}
	req.Header.Set("Authorization", "Bearer "+access)
	req.Header.Set("Content-Type", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return Result{Token: deviceToken, Err: err}
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusOK {
		return Result{Token: deviceToken, OK: true}
	}
	body, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<16))
	status := fcmErrorStatus(body)
	// UNREGISTERED → app uninstalled / token rotated; the 404 / INVALID_ARGUMENT
	// likewise mean the token is permanently unusable → prune it.
	invalid := status == "UNREGISTERED" || status == "NOT_FOUND" ||
		resp.StatusCode == http.StatusNotFound ||
		(resp.StatusCode == http.StatusBadRequest && status == "INVALID_ARGUMENT")
	return Result{
		Token:   deviceToken,
		Invalid: invalid,
		Err:     fmt.Errorf("fcm: status %d %q", resp.StatusCode, status),
	}
}

func fcmErrorStatus(body []byte) string {
	var r struct {
		Error struct {
			Status  string `json:"status"`
			Details []struct {
				ErrorCode string `json:"errorCode"`
			} `json:"details"`
		} `json:"error"`
	}
	_ = json.Unmarshal(body, &r)
	// The FCM-specific error code (e.g. UNREGISTERED) lives in details; fall back
	// to the generic gRPC status.
	for _, d := range r.Error.Details {
		if d.ErrorCode != "" {
			return d.ErrorCode
		}
	}
	return r.Error.Status
}
