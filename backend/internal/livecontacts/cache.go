// Package livecontacts fetches official phone numbers and email addresses from
// the government source pages on demand. Contact details are never written to
// the repository or the database: they are held in memory only (TTL cache,
// one in-flight fetch per key) so every page shows what the source publishes.
package livecontacts

import (
	"context"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"
)

// Default cache behaviour.
const (
	DefaultTTL          = 6 * time.Hour
	DefaultFetchTimeout = 8 * time.Second
	// failureBackoff stops a source that is down from being hit on every page
	// view: after a failed fetch with nothing cached, the key is not retried
	// until the backoff elapses.
	failureBackoff = time.Minute
	// maxEntries bounds memory; keys come from validated DB identifiers so this
	// is a guard rather than an expected limit.
	maxEntries = 4096
)

type cacheEntry struct {
	val       any
	fetchedAt time.Time // zero when only a failure is recorded
	failedAt  time.Time
}

// Cache is an in-memory TTL cache with singleflight de-duplication and
// stale-on-error fallback.
type Cache struct {
	ttl     time.Duration
	timeout time.Duration
	now     func() time.Time

	mu sync.Mutex
	m  map[string]*cacheEntry
	sf singleflight.Group
}

// NewCache returns a cache with the given TTL and per-fetch timeout.
func NewCache(ttl, timeout time.Duration) *Cache {
	return &Cache{ttl: ttl, timeout: timeout, now: time.Now, m: map[string]*cacheEntry{}}
}

// Lookup is the outcome of a cache read.
type Lookup struct {
	Value     any
	FetchedAt time.Time // zero when nothing was ever fetched successfully
	Stale     bool      // true when Value is an older copy served because a refresh failed
}

// Get returns the cached value for key, fetching it when missing or expired.
// The fetch runs detached from the caller's context (bounded by the cache's
// timeout) so one cancelled request never fails the others waiting on it. If
// the refresh fails, the last good copy is returned with Stale=true; if there
// is none, Lookup.Value is nil.
func (c *Cache) Get(ctx context.Context, key string, fetch func(context.Context) (any, error)) Lookup {
	now := c.now()
	c.mu.Lock()
	e := c.m[key]
	if e != nil && !e.fetchedAt.IsZero() && now.Sub(e.fetchedAt) < c.ttl {
		c.mu.Unlock()
		return Lookup{Value: e.val, FetchedAt: e.fetchedAt}
	}
	if e != nil && !e.failedAt.IsZero() && now.Sub(e.failedAt) < failureBackoff {
		c.mu.Unlock()
		return staleOf(e)
	}
	c.mu.Unlock()

	ch := c.sf.DoChan(key, func() (any, error) {
		fctx, cancel := context.WithTimeout(context.Background(), c.timeout)
		defer cancel()
		v, err := fetch(fctx)
		c.mu.Lock()
		defer c.mu.Unlock()
		cur := c.m[key]
		if cur == nil {
			if len(c.m) >= maxEntries {
				c.evictOldestLocked()
			}
			cur = &cacheEntry{}
			c.m[key] = cur
		}
		if err != nil {
			cur.failedAt = c.now()
			return nil, err
		}
		cur.val, cur.fetchedAt, cur.failedAt = v, c.now(), time.Time{}
		return v, nil
	})

	select {
	case <-ctx.Done():
	case <-ch:
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	e = c.m[key]
	if e == nil {
		return Lookup{}
	}
	if !e.fetchedAt.IsZero() && c.now().Sub(e.fetchedAt) < c.ttl && e.failedAt.IsZero() {
		return Lookup{Value: e.val, FetchedAt: e.fetchedAt}
	}
	return staleOf(e)
}

func staleOf(e *cacheEntry) Lookup {
	if e.fetchedAt.IsZero() {
		return Lookup{}
	}
	return Lookup{Value: e.val, FetchedAt: e.fetchedAt, Stale: true}
}

func (c *Cache) evictOldestLocked() {
	var oldestKey string
	var oldest time.Time
	for k, e := range c.m {
		t := e.fetchedAt
		if t.IsZero() {
			t = e.failedAt
		}
		if oldestKey == "" || t.Before(oldest) {
			oldestKey, oldest = k, t
		}
	}
	delete(c.m, oldestKey)
}
