package cache

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

func TestGetCachesWithinTTL(t *testing.T) {
	c := New(time.Hour)
	defer c.Stop()

	var calls int32
	fill := func() (int, error) {
		atomic.AddInt32(&calls, 1)
		return 42, nil
	}

	for i := 0; i < 5; i++ {
		v, err := Get(c, "k", time.Minute, fill)
		if err != nil {
			t.Fatalf("Get: %v", err)
		}
		if v != 42 {
			t.Fatalf("Get = %d, want 42", v)
		}
	}
	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("fill called %d times, want 1 (subsequent Gets should hit cache)", got)
	}
}

func TestGetRefillsAfterExpiry(t *testing.T) {
	c := New(time.Hour)
	defer c.Stop()

	var calls int32
	fill := func() (int, error) {
		n := atomic.AddInt32(&calls, 1)
		return int(n), nil
	}

	v1, _ := Get(c, "k", 10*time.Millisecond, fill)
	if v1 != 1 {
		t.Fatalf("v1 = %d, want 1", v1)
	}
	time.Sleep(30 * time.Millisecond)
	v2, _ := Get(c, "k", 10*time.Millisecond, fill)
	if v2 != 2 {
		t.Fatalf("v2 = %d, want 2 (expired entry should refill)", v2)
	}
}

func TestGetSingleflightCoalescesConcurrentFills(t *testing.T) {
	c := New(time.Hour)
	defer c.Stop()

	var calls int32
	started := make(chan struct{})
	release := make(chan struct{})
	fill := func() (int, error) {
		atomic.AddInt32(&calls, 1)
		close(started)
		<-release
		return 7, nil
	}

	const n = 10
	var wg sync.WaitGroup
	results := make([]int, n)
	wg.Add(n)
	for i := 0; i < n; i++ {
		go func(i int) {
			defer wg.Done()
			v, err := Get(c, "shared-key", time.Minute, fill)
			if err != nil {
				t.Errorf("Get: %v", err)
			}
			results[i] = v
		}(i)
	}

	<-started
	time.Sleep(20 * time.Millisecond) // let the rest queue up behind the in-flight call
	close(release)
	wg.Wait()

	if got := atomic.LoadInt32(&calls); got != 1 {
		t.Fatalf("fill called %d times under concurrent Get, want 1 (singleflight should coalesce)", got)
	}
	for i, v := range results {
		if v != 7 {
			t.Fatalf("results[%d] = %d, want 7", i, v)
		}
	}
}

func TestGetDoesNotCacheErrors(t *testing.T) {
	c := New(time.Hour)
	defer c.Stop()

	wantErr := errors.New("boom")
	var calls int32
	fill := func() (int, error) {
		n := atomic.AddInt32(&calls, 1)
		if n == 1 {
			return 0, wantErr
		}
		return 99, nil
	}

	_, err := Get(c, "k", time.Minute, fill)
	if !errors.Is(err, wantErr) {
		t.Fatalf("first Get err = %v, want %v", err, wantErr)
	}
	v, err := Get(c, "k", time.Minute, fill)
	if err != nil {
		t.Fatalf("second Get err = %v, want nil", err)
	}
	if v != 99 {
		t.Fatalf("second Get = %d, want 99 (a failed fill must not be cached)", v)
	}
}

func TestSweepEvictsExpiredEntries(t *testing.T) {
	c := New(time.Hour) // long ticker interval; we call sweep directly
	defer c.Stop()

	if _, err := Get(c, "k", time.Millisecond, func() (int, error) { return 1, nil }); err != nil {
		t.Fatalf("Get: %v", err)
	}

	c.mu.Lock()
	n := len(c.entries)
	c.mu.Unlock()
	if n != 1 {
		t.Fatalf("entries after Get = %d, want 1", n)
	}

	c.sweep(time.Now().Add(time.Hour)) // force-expire everything

	c.mu.Lock()
	n = len(c.entries)
	c.mu.Unlock()
	if n != 0 {
		t.Fatalf("entries after sweep = %d, want 0", n)
	}
}
