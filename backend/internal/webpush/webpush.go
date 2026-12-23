// Package webpush sends browser notifications with the open Web Push standard
// (RFC 8030, 8188, 8291 and 8292), so no Google or Apple account is needed.
package webpush

import (
	"bytes"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/ecdh"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/hkdf"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/big"
	"net/http"
	"net/url"
	"strings"
	"time"
)

var b64 = base64.RawURLEncoding

// Subscription is what a browser hands out when the reader allows alerts.
type Subscription struct {
	Endpoint string `json:"endpoint"`
	P256dh   string `json:"p256dh"`
	Auth     string `json:"auth"`
}

// ErrGone: the browser dropped the subscription; forget it.
var ErrGone = errors.New("web push: subscription is gone")

// StatusError is the push service's answer when it did not take a message.
type StatusError int

func (e StatusError) Error() string { return fmt.Sprintf("web push: status %d", int(e)) }

// hosts are the push services of the browsers. The server posts to an address
// a visitor sends us, so nothing else may be used.
var hosts = []string{"fcm.googleapis.com", "updates.push.services.mozilla.com", "web.push.apple.com", ".notify.windows.com"}

// Valid reports whether the subscription can be used safely.
func (s Subscription) Valid() bool {
	u, err := url.Parse(s.Endpoint)
	if err != nil || u.Scheme != "https" || u.User != nil || u.Port() != "" || len(s.Endpoint) > 1000 {
		return false
	}
	ok := false
	for _, h := range hosts {
		if u.Hostname() == h || strings.HasPrefix(h, ".") && strings.HasSuffix(u.Hostname(), h) {
			ok = true
		}
	}
	if !ok {
		return false
	}
	pub, err := b64.DecodeString(strings.TrimRight(s.P256dh, "="))
	if err != nil {
		return false
	}
	if _, err := ecdh.P256().NewPublicKey(pub); err != nil {
		return false
	}
	auth, err := b64.DecodeString(strings.TrimRight(s.Auth, "="))
	return err == nil && len(auth) == 16
}

// Key signs our messages, so a push service can tell they come from one sender.
type Key struct {
	private *ecdsa.PrivateKey
	public  []byte
}

// NewKey makes a key; Bytes and ParseKey keep and restore it.
func NewKey() (*Key, error) {
	k, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return nil, err
	}
	return wrap(k)
}

func ParseKey(raw []byte) (*Key, error) {
	k, err := ecdsa.ParseRawPrivateKey(elliptic.P256(), raw)
	if err != nil {
		return nil, err
	}
	return wrap(k)
}

func wrap(k *ecdsa.PrivateKey) (*Key, error) {
	pub, err := k.PublicKey.Bytes()
	if err != nil {
		return nil, err
	}
	return &Key{private: k, public: pub}, nil
}

func (k *Key) Bytes() ([]byte, error) { return k.private.Bytes() }

// Public is the key as browsers ask for it.
func (k *Key) Public() string { return b64.EncodeToString(k.public) }

// token is the signed note of RFC 8292 for one push service.
func (k *Key) token(audience string, now time.Time) (string, error) {
	claims, err := json.Marshal(map[string]any{"aud": audience, "exp": now.Add(12 * time.Hour).Unix(), "sub": "https://nammatn.in"})
	if err != nil {
		return "", err
	}
	msg := b64.EncodeToString([]byte(`{"typ":"JWT","alg":"ES256"}`)) + "." + b64.EncodeToString(claims)
	sum := sha256.Sum256([]byte(msg))
	r, s, err := ecdsa.Sign(rand.Reader, k.private, sum[:])
	if err != nil {
		return "", err
	}
	return msg + "." + b64.EncodeToString(append(fixed(r), fixed(s)...)), nil
}

func fixed(n *big.Int) []byte { return n.FillBytes(make([]byte, 32)) }

const recordSize = 4096

// MaxPayload is the longest message that fits one record.
const MaxPayload = recordSize - 86 - 17 - 1

// encrypt seals a message for one browser (RFC 8291). The sender key and the
// salt must be fresh for every message.
func encrypt(payload []byte, sub Subscription, sender *ecdh.PrivateKey, salt []byte) ([]byte, error) {
	if len(payload) > MaxPayload {
		return nil, errors.New("web push: message too long")
	}
	rawPub, err := b64.DecodeString(strings.TrimRight(sub.P256dh, "="))
	if err != nil {
		return nil, err
	}
	auth, err := b64.DecodeString(strings.TrimRight(sub.Auth, "="))
	if err != nil {
		return nil, err
	}
	receiver, err := ecdh.P256().NewPublicKey(rawPub)
	if err != nil {
		return nil, err
	}
	shared, err := sender.ECDH(receiver)
	if err != nil {
		return nil, err
	}
	own := sender.PublicKey().Bytes()
	ikm, err := hkdf.Key(sha256.New, shared, auth, "WebPush: info\x00"+string(rawPub)+string(own), 32)
	if err != nil {
		return nil, err
	}
	cek, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: aes128gcm\x00", 16)
	if err != nil {
		return nil, err
	}
	nonce, err := hkdf.Key(sha256.New, ikm, salt, "Content-Encoding: nonce\x00", 12)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(cek)
	if err != nil {
		return nil, err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	out := append([]byte{}, salt...)
	out = binary.BigEndian.AppendUint32(out, recordSize)
	out = append(out, byte(len(own)))
	out = append(out, own...)
	return gcm.Seal(out, nonce, append(append([]byte{}, payload...), 2), nil), nil // 2 ends the last record
}

// Client sends messages.
type Client struct {
	key  *Key
	http *http.Client
}

func NewClient(key *Key) *Client {
	return &Client{key: key, http: &http.Client{
		Timeout: 15 * time.Second,
		// A push service never redirects; following one could lead anywhere.
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}}
}

func (c *Client) PublicKey() string { return c.key.Public() }

// Send delivers one message; the push service keeps it for up to ttl while the
// phone is off.
func (c *Client) Send(ctx context.Context, sub Subscription, payload []byte, ttl time.Duration) error {
	if !sub.Valid() {
		return ErrGone
	}
	sender, err := ecdh.P256().GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	salt := make([]byte, 16)
	if _, err := rand.Read(salt); err != nil {
		return err
	}
	body, err := encrypt(payload, sub, sender, salt)
	if err != nil {
		return err
	}
	u, err := url.Parse(sub.Endpoint)
	if err != nil {
		return err
	}
	token, err := c.key.token(u.Scheme+"://"+u.Host, time.Now())
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, sub.Endpoint, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Encoding", "aes128gcm")
	req.Header.Set("Content-Type", "application/octet-stream")
	req.Header.Set("TTL", fmt.Sprint(int(ttl.Seconds())))
	req.Header.Set("Authorization", "vapid t="+token+", k="+c.key.Public())
	resp, err := c.http.Do(req)
	if err != nil {
		// The error text holds the address, which works like a password.
		return errors.New("web push: the push service did not answer")
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 1<<16))
	switch {
	case resp.StatusCode == http.StatusNotFound || resp.StatusCode == http.StatusGone:
		return ErrGone
	case resp.StatusCode >= 300:
		return StatusError(resp.StatusCode)
	}
	return nil
}
