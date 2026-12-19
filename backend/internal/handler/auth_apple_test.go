package handler

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"

	"nammatn/backend/internal/config"
	"nammatn/backend/internal/store"
)

// mintAppleToken signs an Apple-style identity token with the test key and kid.
func mintAppleToken(t *testing.T, key *rsa.PrivateKey, kid string, claims appleClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, claims)
	tok.Header["kid"] = kid
	signed, err := tok.SignedString(key)
	if err != nil {
		t.Fatalf("sign token: %v", err)
	}
	return signed
}

func nonceHash(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}

func baseAppleClaims(sub, aud, email, nonce string) appleClaims {
	return appleClaims{
		RegisteredClaims: jwt.RegisteredClaims{
			Issuer:    "https://appleid.apple.com",
			Subject:   sub,
			Audience:  jwt.ClaimStrings{aud},
			ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			IssuedAt:  jwt.NewNumericDate(time.Now()),
		},
		Email: email,
		Nonce: nonce,
	}
}

// injectAppleKey seeds the package JWKS cache so verifyAppleIDToken never touches
// the network during tests.
func injectAppleKey(kid string, pub *rsa.PublicKey) {
	appleKeysMu.Lock()
	appleKeysCache = map[string]*rsa.PublicKey{kid: pub}
	appleKeysFetched = time.Now()
	appleKeysMu.Unlock()
}

func TestVerifyAppleIDToken(t *testing.T) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("gen key: %v", err)
	}
	const kid = "testkid"
	injectAppleKey(kid, &key.PublicKey)

	const (
		aud      = "in.nammatn.app"
		sub      = "apple-sub-001"
		email    = "user@privaterelay.appleid.com"
		rawNonce = "raw-nonce-xyz"
	)
	allowed := []string{aud, ""} // mirrors {AppleClientID, AppleWebClientID(empty)}
	ctx := context.Background()

	t.Run("valid token", func(t *testing.T) {
		tok := mintAppleToken(t, key, kid, baseAppleClaims(sub, aud, email, nonceHash(rawNonce)))
		claims, err := verifyAppleIDToken(ctx, tok, rawNonce, allowed)
		if err != nil {
			t.Fatalf("expected valid, got %v", err)
		}
		if claims.Subject != sub || claims.Email != email {
			t.Fatalf("claims mismatch: sub=%q email=%q", claims.Subject, claims.Email)
		}
	})

	t.Run("wrong audience", func(t *testing.T) {
		tok := mintAppleToken(t, key, kid, baseAppleClaims(sub, "com.someone.else", email, nonceHash(rawNonce)))
		if _, err := verifyAppleIDToken(ctx, tok, rawNonce, allowed); err == nil {
			t.Fatal("expected audience mismatch error")
		}
	})

	t.Run("nonce mismatch", func(t *testing.T) {
		tok := mintAppleToken(t, key, kid, baseAppleClaims(sub, aud, email, nonceHash("a-different-nonce")))
		if _, err := verifyAppleIDToken(ctx, tok, rawNonce, allowed); err == nil {
			t.Fatal("expected nonce mismatch error")
		}
	})

	t.Run("expired token", func(t *testing.T) {
		c := baseAppleClaims(sub, aud, email, nonceHash(rawNonce))
		c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
		tok := mintAppleToken(t, key, kid, c)
		if _, err := verifyAppleIDToken(ctx, tok, rawNonce, allowed); err == nil {
			t.Fatal("expected expired token error")
		}
	})

	t.Run("wrong issuer", func(t *testing.T) {
		c := baseAppleClaims(sub, aud, email, nonceHash(rawNonce))
		c.Issuer = "https://evil.example.com"
		tok := mintAppleToken(t, key, kid, c)
		if _, err := verifyAppleIDToken(ctx, tok, rawNonce, allowed); err == nil {
			t.Fatal("expected issuer mismatch error")
		}
	})

	t.Run("wrong signing key", func(t *testing.T) {
		other, _ := rsa.GenerateKey(rand.Reader, 2048)
		tok := mintAppleToken(t, other, kid, baseAppleClaims(sub, aud, email, nonceHash(rawNonce)))
		if _, err := verifyAppleIDToken(ctx, tok, rawNonce, allowed); err == nil {
			t.Fatal("expected signature verification error")
		}
	})
}

// TestAppleSignInBadRequests pins the HTTP wiring: a missing token is a 400 and a
// malformed/unverifiable token is a 401, before the user store is ever touched.
func TestAppleSignInBadRequests(t *testing.T) {
	key, _ := rsa.GenerateKey(rand.Reader, 2048)
	injectAppleKey("testkid", &key.PublicKey)
	h := NewAuthHandler(config.Config{AppleClientID: "in.nammatn.app"}, store.NewUserStore(nil), nil)

	cases := []struct {
		name string
		body string
		want int
	}{
		{"missing token", `{}`, http.StatusBadRequest},
		{"malformed body", `not json`, http.StatusBadRequest},
		{"garbage token", `{"identityToken":"not-a-jwt"}`, http.StatusUnauthorized},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			r := httptest.NewRequest(http.MethodPost, "/auth/apple", strings.NewReader(c.body))
			w := httptest.NewRecorder()
			h.AppleSignIn(w, r)
			if w.Code != c.want {
				t.Fatalf("status = %d, want %d (body: %s)", w.Code, c.want, w.Body.String())
			}
		})
	}
}
