package ratelimit

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	ptime "github.com/project-t/projectt/internal/time"
)

var testStart = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

func newTokenBucket(t *testing.T, rate Rate) (*TokenBucket, *ptime.MockClock) {
	t.Helper()
	clock := ptime.NewMockClock(testStart)
	return NewTokenBucket(rate, clock), clock
}

func TestAllowWithinBurst(t *testing.T) {
	tb, _ := newTokenBucket(t, NewRate(10, 5))
	for i := 0; i < 5; i++ {
		ok, err := tb.Allow(context.Background(), "k")
		if err != nil {
			t.Fatalf("Allow() call %d err = %v", i, err)
		}
		if !ok {
			t.Fatalf("Allow() call %d = false, want true (within burst)", i)
		}
	}
}

func TestAllowExceedsBurst(t *testing.T) {
	tb, _ := newTokenBucket(t, NewRate(10, 3))
	for i := 0; i < 3; i++ {
		if ok, _ := tb.Allow(context.Background(), "k"); !ok {
			t.Fatalf("Allow() call %d = false, want true", i)
		}
	}
	if ok, _ := tb.Allow(context.Background(), "k"); ok {
		t.Fatal("Allow() = true, want false (burst exhausted)")
	}
	if ok, _ := tb.Allow(context.Background(), "k"); ok {
		t.Fatal("Allow() second denial = true, want false")
	}
}

func TestAllowRefillOverTime(t *testing.T) {
	tb, clock := newTokenBucket(t, NewRate(10, 2))

	// Exhaust the burst.
	if ok, _ := tb.Allow(context.Background(), "k"); !ok {
		t.Fatal("first Allow() = false, want true")
	}
	if ok, _ := tb.Allow(context.Background(), "k"); !ok {
		t.Fatal("second Allow() = false, want true")
	}
	if ok, _ := tb.Allow(context.Background(), "k"); ok {
		t.Fatal("third Allow() = true, want false (exhausted)")
	}

	// Advance 100ms -> 1 token refilled at 10 tokens/sec.
	clock.Advance(100 * time.Millisecond)
	if ok, _ := tb.Allow(context.Background(), "k"); !ok {
		t.Fatal("after 100ms Allow() = false, want true (1 token refilled)")
	}
	// No more tokens yet.
	if ok, _ := tb.Allow(context.Background(), "k"); ok {
		t.Fatal("after consuming refilled token Allow() = true, want false")
	}

	// Advance 200ms -> 2 tokens refilled, but capped at burst 2.
	clock.Advance(200 * time.Millisecond)
	if ok, _ := tb.Allow(context.Background(), "k"); !ok {
		t.Fatal("after 200ms Allow() = false, want true")
	}
	if ok, _ := tb.Allow(context.Background(), "k"); !ok {
		t.Fatal("second after 200ms Allow() = false, want true")
	}
	if ok, _ := tb.Allow(context.Background(), "k"); ok {
		t.Fatal("third after 200ms Allow() = true, want false (capped at burst)")
	}
}

func TestAllowRefillCappedAtBurst(t *testing.T) {
	tb, clock := newTokenBucket(t, NewRate(10, 2))
	// Exhaust.
	_, _ = tb.Allow(context.Background(), "k")
	_, _ = tb.Allow(context.Background(), "k")
	// Advance a long time; tokens should cap at burst (2), not grow unbounded.
	clock.Advance(10 * time.Second)
	count := 0
	for i := 0; i < 10; i++ {
		if ok, _ := tb.Allow(context.Background(), "k"); ok {
			count++
		}
	}
	if count != 2 {
		t.Fatalf("allowed %d after long refill, want 2 (burst cap)", count)
	}
}

func TestAllowDifferentKeys(t *testing.T) {
	tb, _ := newTokenBucket(t, NewRate(10, 2))
	if ok, _ := tb.Allow(context.Background(), "a"); !ok {
		t.Fatal("key a Allow() = false, want true")
	}
	if ok, _ := tb.Allow(context.Background(), "a"); !ok {
		t.Fatal("key a second Allow() = false, want true")
	}
	if ok, _ := tb.Allow(context.Background(), "a"); ok {
		t.Fatal("key a third Allow() = true, want false (exhausted)")
	}
	// Different key has its own bucket.
	if ok, _ := tb.Allow(context.Background(), "b"); !ok {
		t.Fatal("key b Allow() = false, want true (independent bucket)")
	}
	if ok, _ := tb.Allow(context.Background(), "b"); !ok {
		t.Fatal("key b second Allow() = false, want true")
	}
}

func TestReset(t *testing.T) {
	tb, _ := newTokenBucket(t, NewRate(10, 2))
	// Exhaust key.
	_, _ = tb.Allow(context.Background(), "k")
	_, _ = tb.Allow(context.Background(), "k")
	if ok, _ := tb.Allow(context.Background(), "k"); ok {
		t.Fatal("Allow() = true, want false (exhausted before reset)")
	}
	tb.Reset("k")
	// After reset the bucket starts full again.
	if ok, _ := tb.Allow(context.Background(), "k"); !ok {
		t.Fatal("Allow() after Reset = false, want true")
	}
	if ok, _ := tb.Allow(context.Background(), "k"); !ok {
		t.Fatal("second Allow() after Reset = false, want true")
	}
}

func TestResetUnknownKey(t *testing.T) {
	tb, _ := newTokenBucket(t, NewRate(10, 2))
	tb.Reset("nonexistent") // must not panic
	if ok, _ := tb.Allow(context.Background(), "nonexistent"); !ok {
		t.Fatal("Allow() after Reset of unknown key = false, want true")
	}
}

func TestAllowHonoursCancelledContext(t *testing.T) {
	tb, _ := newTokenBucket(t, NewRate(10, 5))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	ok, err := tb.Allow(ctx, "k")
	if ok {
		t.Fatal("Allow() = true, want false (cancelled context)")
	}
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("Allow() err = %v, want %v", err, context.Canceled)
	}
}

func TestDefaultRate(t *testing.T) {
	r := DefaultRate()
	if r.Limit != 10 {
		t.Fatalf("DefaultRate().Limit = %v, want 10", r.Limit)
	}
	if r.Burst != 20 {
		t.Fatalf("DefaultRate().Burst = %d, want 20", r.Burst)
	}
}

func TestNewRate(t *testing.T) {
	r := NewRate(42.5, 7)
	if r.Limit != 42.5 {
		t.Fatalf("Limit = %v, want 42.5", r.Limit)
	}
	if r.Burst != 7 {
		t.Fatalf("Burst = %d, want 7", r.Burst)
	}
}

func TestTokenBucketConcurrent(t *testing.T) {
	tb, _ := newTokenBucket(t, NewRate(1000, 100))
	var wg sync.WaitGroup
	var allowed atomic.Uint32
	const goroutines = 50
	const perG = 10
	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := 0; j < perG; j++ {
				if ok, _ := tb.Allow(context.Background(), "shared"); ok {
					allowed.Add(1)
				}
			}
		}()
	}
	wg.Wait()
	// Total requests = 500; burst = 100 so at most 100 are allowed (no refill
	// because the mock clock does not advance during the test).
	if got := allowed.Load(); got > 100 {
		t.Fatalf("allowed = %d, want <= 100 (burst cap)", got)
	}
	if got := allowed.Load(); got != 100 {
		t.Fatalf("allowed = %d, want exactly 100 (burst cap, no refill)", got)
	}
}
