package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"nammatn/backend/internal/auth"
	"nammatn/backend/internal/store"
)

const webSubJSON = `{"subscription":{"endpoint":"https://updates.push.services.mozilla.com/wpush/v2/test-web-push","p256dh":"BCVxsr7N_eNgVRqvHtD0zTZsEc6-VV-JvLexhqUzORcxaOzi6-AYWXvTBHm4bjyPjs7Vd8pZGH6SRpkNtoIAiw4","auth":"BTBZMqHH6r4Tts7J_aSIgg"},"locale":"ta"}`

func TestWebPushRefusals(t *testing.T) {
	h := NewDeviceHandler(nil)
	call := func(f http.HandlerFunc, body string, claims *auth.Claims) int {
		r := httptest.NewRequest("PUT", "/", strings.NewReader(body))
		if claims != nil {
			r = r.WithContext(auth.WithClaims(r.Context(), claims))
		}
		w := httptest.NewRecorder()
		f(w, r)
		return w.Code
	}
	if got := call(h.RegisterWeb, webSubJSON, nil); got != http.StatusUnauthorized {
		t.Errorf("without a sign-in: %d", got)
	}
	elsewhere := strings.Replace(webSubJSON, "updates.push.services.mozilla.com", "example.com", 1)
	if got := call(h.RegisterWeb, elsewhere, &auth.Claims{UserID: "x"}); got != http.StatusBadRequest {
		t.Errorf("another host: %d", got)
	}
	if got := call(h.UnregisterWeb, `{}`, nil); got != http.StatusBadRequest {
		t.Errorf("no subscription: %d", got)
	}
}

// A shared computer: the last account to ask gets the alerts, and the browser
// can stop them after the session is gone.
func TestWebPushOwnership(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer pool.Close()
	devices := store.NewDeviceStore(pool)
	if err := devices.EnsureSchema(ctx); err != nil {
		t.Fatal(err)
	}
	var users []string
	for _, email := range []string{"webpush-a@example.com", "webpush-b@example.com"} {
		var id string
		if err := pool.QueryRow(ctx, `INSERT INTO users (email, display_name, password_hash) VALUES ($1, 'Test', '') ON CONFLICT (email) DO UPDATE SET display_name = 'Test' RETURNING id::text`, email).Scan(&id); err != nil {
			t.Fatal(err)
		}
		users = append(users, id)
	}
	defer func() { _, _ = pool.Exec(ctx, `DELETE FROM users WHERE id = ANY($1::uuid[])`, users) }()
	h := NewDeviceHandler(devices)
	has := func(user string) int {
		t.Helper()
		tokens, err := devices.TokensForUser(ctx, user)
		if err != nil {
			t.Fatal(err)
		}
		return len(tokens)
	}
	for _, u := range users {
		r := httptest.NewRequest("PUT", "/", strings.NewReader(webSubJSON))
		w := httptest.NewRecorder()
		h.RegisterWeb(w, r.WithContext(auth.WithClaims(ctx, &auth.Claims{UserID: u})))
		if w.Code != http.StatusNoContent {
			t.Fatalf("register: %d %s", w.Code, w.Body)
		}
	}
	if a, b := has(users[0]), has(users[1]); a != 0 || b != 1 {
		t.Errorf("devices = %d, %d; want 0, 1", a, b)
	}
	w := httptest.NewRecorder()
	h.UnregisterWeb(w, httptest.NewRequest("DELETE", "/", strings.NewReader(webSubJSON)))
	if w.Code != http.StatusNoContent || has(users[1]) != 0 {
		t.Errorf("after stopping: %d, %d devices", w.Code, has(users[1]))
	}
}
