package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"nammatn/backend/internal/config"
	"nammatn/backend/internal/store"
)

// TestErrorEnvelopeCodes pins the machine-readable error taxonomy on real handler
// paths that don't touch the database, so clients can branch on `code` instead of
// matching message strings. No TEST_DATABASE_URL needed.
func TestErrorEnvelopeCodes(t *testing.T) {
	type body struct {
		Error string `json:"error"`
		Code  string `json:"code"`
	}
	decode := func(t *testing.T, w *httptest.ResponseRecorder) body {
		t.Helper()
		var b body
		if err := json.Unmarshal(w.Body.Bytes(), &b); err != nil {
			t.Fatalf("decode: %v (body %q)", err, w.Body.String())
		}
		return b
	}

	t.Run("login malformed body -> validation_error", func(t *testing.T) {
		h := NewAuthHandler(config.Config{}, store.NewUserStore(nil), nil)
		w := httptest.NewRecorder()
		h.Login(w, httptest.NewRequest(http.MethodPost, "/auth/login", strings.NewReader("not json")))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("status = %d, want 400", w.Code)
		}
		if got := decode(t, w); got.Code != "validation_error" {
			t.Fatalf("code = %q, want validation_error", got.Code)
		}
	})

	t.Run("registration disabled -> registration_disabled", func(t *testing.T) {
		h := NewAuthHandler(config.Config{AllowRegistration: false}, store.NewUserStore(nil), nil)
		w := httptest.NewRecorder()
		h.Register(w, httptest.NewRequest(http.MethodPost, "/auth/register", strings.NewReader(`{"email":"a@b.c","password":"secret123"}`)))
		if w.Code != http.StatusForbidden {
			t.Fatalf("status = %d, want 403", w.Code)
		}
		if got := decode(t, w); got.Code != "registration_disabled" {
			t.Fatalf("code = %q, want registration_disabled", got.Code)
		}
	})

	t.Run("apple missing token -> validation_error", func(t *testing.T) {
		h := NewAuthHandler(config.Config{}, store.NewUserStore(nil), nil)
		w := httptest.NewRecorder()
		h.AppleSignIn(w, httptest.NewRequest(http.MethodPost, "/auth/apple", strings.NewReader(`{}`)))
		if got := decode(t, w); got.Code != "validation_error" {
			t.Fatalf("code = %q, want validation_error", got.Code)
		}
	})
}
