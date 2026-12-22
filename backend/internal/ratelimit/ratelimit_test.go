package ratelimit

import (
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestInMemoryLimiter(t *testing.T) {
	l := New(3, time.Minute)
	now := time.Now()
	for i := 0; i < 3; i++ {
		if !l.allow("1.2.3.4", now) {
			t.Fatalf("request %d should be allowed", i+1)
		}
	}
	if l.allow("1.2.3.4", now) {
		t.Error("4th request should be denied")
	}
	// A different key is independent.
	if !l.allow("5.6.7.8", now) {
		t.Error("a different IP should have its own budget")
	}
	// After the window, the budget resets.
	if !l.allow("1.2.3.4", now.Add(time.Minute+time.Second)) {
		t.Error("budget should reset after the window")
	}
}

func TestPostgresBackend(t *testing.T) {
	url := os.Getenv("TEST_DATABASE_URL")
	if url == "" {
		t.Skip("TEST_DATABASE_URL not set")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		t.Fatalf("pool: %v", err)
	}
	defer pool.Close()
	b := &PostgresBackend{pool: pool}
	if err := b.ensureSchema(ctx); err != nil {
		t.Fatalf("ensure: %v", err)
	}

	// Use a unique limiter id + key so reruns don't collide within the window.
	id := uint64(time.Now().UnixNano() & 0x7fffffff)
	key := "test-ip"
	for i := 0; i < 3; i++ {
		ok, err := b.Allow(ctx, id, key, 3, time.Minute)
		if err != nil || !ok {
			t.Fatalf("hit %d: ok=%v err=%v (want allowed)", i+1, ok, err)
		}
	}
	ok, err := b.Allow(ctx, id, key, 3, time.Minute)
	if err != nil {
		t.Fatalf("4th: %v", err)
	}
	if ok {
		t.Error("4th request should be denied by the shared backend")
	}
	// A different limiter id (different limiter instance) is independent.
	ok, _ = b.Allow(ctx, id+1, key, 3, time.Minute)
	if !ok {
		t.Error("a different limiter id should have its own budget")
	}
	_, _ = pool.Exec(ctx, `DELETE FROM rate_limits WHERE limiter_id IN ($1,$2)`, int64(id), int64(id+1))
}

func TestMiddlewareByKeysPerAccount(t *testing.T) {
	l := New(2, time.Minute)
	var account string
	h := l.MiddlewareBy(func(*http.Request) string { return account })(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	hit := func(ip string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodDelete, "/petitions/1/sign", nil)
		req.RemoteAddr = ip + ":1234"
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		return rec
	}

	// One account from two networks shares one budget.
	account = "user-a"
	if hit("1.1.1.1").Code != http.StatusNoContent || hit("2.2.2.2").Code != http.StatusNoContent {
		t.Fatal("the first two hits should pass")
	}
	rec := hit("3.3.3.3")
	if rec.Code != http.StatusTooManyRequests || rec.Header().Get("Retry-After") != "60" {
		t.Fatalf("third hit for the account: %d Retry-After %q, want 429 and 60", rec.Code, rec.Header().Get("Retry-After"))
	}
	// Another account on the same network has its own budget.
	account = "user-b"
	if hit("3.3.3.3").Code != http.StatusNoContent {
		t.Error("a second account should have its own budget")
	}
	// No key falls back to the IP, which never shares a count with an account
	// named like it.
	account = ""
	if hit("user-a").Code != http.StatusNoContent {
		t.Error("an IP key must not share the account's count")
	}
}

func TestClientIPKeysOneNetworkTogether(t *testing.T) {
	for addr, want := range map[string]string{
		"203.0.113.7":            "203.0.113.7",
		"203.0.113.7:4431":       "203.0.113.7",
		"2001:db8:1:2:aaaa::1":   "2001:db8:1:2::",
		"2001:db8:1:2:bbbb::9":   "2001:db8:1:2::",
		"[2001:db8:1:3::9]:4431": "2001:db8:1:3::",
	} {
		r := httptest.NewRequest(http.MethodGet, "/", nil)
		r.RemoteAddr = addr
		if got := clientIP(r); got != want {
			t.Errorf("clientIP(%q) = %q, want %q", addr, got, want)
		}
	}
}
