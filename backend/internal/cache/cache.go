// Package cache is a tiny in-process TTL cache with per-key singleflight
// coalescing, built for read-heavy, expensive-to-compute aggregate payloads
// (department/portal insights, GIS rollups) that don't need cross-instance
// consistency — a single Go binary, no Redis. Cold after every deploy is fine:
// the first request after a restart pays the full query cost, everything after
// it within the TTL window is a cache hit.
package cache

import (
	"sync"
	"time"
)

// entry is one cached value, generic over T via an any-typed value plus the
// concrete type held safely behind Get's type parameter (see Get's comment).
type entry struct {
	value    any
	expireAt time.Time
}

// Cache is a generic, key-value TTL cache with per-key singleflight: concurrent
// callers asking for the same key while a fill is in flight all block on and
// share that one fill's result, instead of hammering the underlying query N
// times. Safe for concurrent use. The zero value is not usable — use New.
type Cache struct {
	mu      sync.Mutex
	entries map[string]entry

	// inflight de-duplicates concurrent fills for the same key. Each value is a
	// *call, guarding a single fill's result for every waiter.
	inflight map[string]*call

	sweepInterval time.Duration
	stop          chan struct{}
	stopOnce      sync.Once
}

// call is one in-flight fill, shared by every concurrent Get for the same key.
type call struct {
	wg    sync.WaitGroup
	value any
	err   error
}

// New creates a Cache and starts its periodic sweep goroutine (interval
// sweepInterval; a sensible default of 1 minute is used when sweepInterval <= 0).
// Call Stop to release the sweep goroutine (tests, graceful shutdown) — not
// required for the lifetime of a server process.
func New(sweepInterval time.Duration) *Cache {
	if sweepInterval <= 0 {
		sweepInterval = time.Minute
	}
	c := &Cache{
		entries:       make(map[string]entry),
		inflight:      make(map[string]*call),
		sweepInterval: sweepInterval,
		stop:          make(chan struct{}),
	}
	go c.sweepLoop()
	return c
}

// Stop terminates the periodic sweep goroutine. Safe to call more than once.
func (c *Cache) Stop() {
	c.stopOnce.Do(func() { close(c.stop) })
}

func (c *Cache) sweepLoop() {
	t := time.NewTicker(c.sweepInterval)
	defer t.Stop()
	for {
		select {
		case <-c.stop:
			return
		case now := <-t.C:
			c.sweep(now)
		}
	}
}

// sweep evicts every expired entry. Runs on the ticker; also safe to call
// directly (e.g. from a test) with an explicit "now".
func (c *Cache) sweep(now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, e := range c.entries {
		if now.After(e.expireAt) {
			delete(c.entries, k)
		}
	}
}

// Get returns the cached value for key if present and unexpired; otherwise it
// calls fill exactly once (even under concurrent callers for the same key —
// singleflight), caches the result for ttl, and returns it. A fill error is
// never cached (so the next call retries) and is returned to every waiter of
// that in-flight call.
//
// Get is a free function (not a Cache method) because Go methods cannot be
// generic — it takes the Cache as its first argument instead.
func Get[T any](c *Cache, key string, ttl time.Duration, fill func() (T, error)) (T, error) {
	var zero T

	c.mu.Lock()
	if e, ok := c.entries[key]; ok && time.Now().Before(e.expireAt) {
		c.mu.Unlock()
		v, ok := e.value.(T)
		if !ok {
			// Defensive: a key reused across incompatible types. Should never
			// happen with the namespaced cache keys this package's callers use,
			// but fail safe rather than panic.
			return zero, nil
		}
		return v, nil
	}

	// Miss (or expired). Join or start the singleflight call for this key.
	if inflight, ok := c.inflight[key]; ok {
		c.mu.Unlock()
		inflight.wg.Wait()
		v, _ := inflight.value.(T)
		return v, inflight.err
	}
	call := &call{}
	call.wg.Add(1)
	c.inflight[key] = call
	c.mu.Unlock()

	v, err := fill()
	call.value = v
	call.err = err

	c.mu.Lock()
	delete(c.inflight, key)
	if err == nil {
		c.entries[key] = entry{value: v, expireAt: time.Now().Add(ttl)}
	}
	c.mu.Unlock()

	call.wg.Done()
	return v, err
}
