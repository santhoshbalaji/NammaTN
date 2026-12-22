// Package ratelimit provides a small, dependency-free fixed-window rate limiter,
// keyed by client IP (Middleware) or by a caller-chosen key such as the
// signed-in account (MiddlewareBy), for protecting auth and write endpoints
// from brute-force and spam.
package ratelimit

import (
	"context"
	"log"
	"net"
	"net/http"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"nammatn/backend/internal/httputil"
)

type entry struct {
	count int
	reset time.Time
}

// Backend is a shared counter store that makes rate limiting consistent across
// replicas (the in-memory limiter counts per-process, so N replicas allow N×
// the limit). A nil backend means in-memory only.
type Backend interface {
	// Allow atomically records one hit for (limiterID, key) in the current window
	// and reports whether it is within limit.
	Allow(ctx context.Context, limiterID uint64, key string, limit int, window time.Duration) (bool, error)
}

// sharedBackend, when set via UseBackend, makes every Limiter delegate to a
// replica-safe store instead of its in-process map.
var sharedBackend atomic.Pointer[Backend]

// UseBackend switches all limiters to a shared (e.g. Postgres-backed) backend.
// Call once at startup before serving.
func UseBackend(b Backend) { sharedBackend.Store(&b) }

var limiterSeq atomic.Uint64

// Limiter allows up to `limit` requests per `window` for each client IP. The
// zero value is not usable; construct with New. Safe for concurrent use.
type Limiter struct {
	id      uint64 // namespaces this limiter's keys in a shared backend
	mu      sync.Mutex
	entries map[string]*entry
	limit   int
	window  time.Duration
}

// New returns a Limiter permitting `limit` requests per `window` per client IP.
func New(limit int, window time.Duration) *Limiter {
	return &Limiter{
		id:      limiterSeq.Add(1),
		entries: make(map[string]*entry),
		limit:   limit,
		window:  window,
	}
}

// clientIP returns the address a request is counted under. The visitorAddress
// middleware has already made RemoteAddr a bare address; otherwise it is
// host:port, which we split. An IPv6 address is cut to its /64: a phone or a
// home router holds a whole /64 and can use a new address for every request.
func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	if ip := net.ParseIP(host); ip != nil && ip.To4() == nil {
		return ip.Mask(net.CIDRMask(64, 128)).String()
	}
	return host
}

func (l *Limiter) allow(key string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	e, ok := l.entries[key]
	if !ok || now.After(e.reset) {
		l.entries[key] = &entry{count: 1, reset: now.Add(l.window)}
		// Opportunistically prune expired entries so the map cannot grow without
		// bound under a churn of distinct IPs.
		if len(l.entries) > 10000 {
			for k, v := range l.entries {
				if now.After(v.reset) {
					delete(l.entries, k)
				}
			}
		}
		return true
	}
	if e.count >= l.limit {
		return false
	}
	e.count++
	return true
}

// allowRequest enforces the limit for one request keyed by client IP.
func (l *Limiter) allowRequest(r *http.Request) bool {
	return l.allowKey(r.Context(), clientIP(r))
}

// allowKey enforces the limit for one hit on key, using the shared backend when
// configured (replica-safe) and the in-process map otherwise. A backend error
// fails OPEN — a rate-limit store hiccup must not take the API down. Callers
// that need a hard cap (the petition quotas) count in their own transaction.
func (l *Limiter) allowKey(ctx context.Context, key string) bool {
	if bp := sharedBackend.Load(); bp != nil {
		ok, err := (*bp).Allow(ctx, l.id, key, l.limit, l.window)
		if err != nil {
			log.Printf("ratelimit: backend error (failing open): %v", err)
			return true
		}
		return ok
	}
	return l.allow(key, time.Now())
}

func (l *Limiter) reject(w http.ResponseWriter) {
	w.Header().Set("Retry-After", strconv.Itoa(int(l.window.Seconds())))
	httputil.WriteErrorCode(w, http.StatusTooManyRequests, httputil.CodeRateLimited, "too many requests, please try again later")
}

// Middleware enforces the limit per client IP, responding 429 with a
// Retry-After header when the caller exceeds it.
func (l *Limiter) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !l.allowRequest(r) {
			l.reject(w)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// MiddlewareBy enforces the limit per key(r) instead of per IP — for example
// per signed-in account, behind the authentication middleware. A request whose
// key is empty is counted by its client IP. Keys live in their own namespace,
// so an account key never shares a count with an IP.
func (l *Limiter) MiddlewareBy(key func(*http.Request) string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			k := key(r)
			if k == "" {
				k = clientIP(r)
			} else {
				k = "key:" + k
			}
			if !l.allowKey(r.Context(), k) {
				l.reject(w)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}
