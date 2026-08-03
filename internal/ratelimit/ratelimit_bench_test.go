package ratelimit

import (
	"context"
	"testing"

	ptime "github.com/project-t/projectt/internal/time"
)

// BenchmarkTokenBucketAllow measures the cost of a single Allow decision in
// the steady state (bucket already initialised, no map insertion). It uses a
// mock clock so no real time is spent in the hot path.
func BenchmarkTokenBucketAllow(b *testing.B) {
	clock := ptime.NewMockClock(testStart)
	tb := NewTokenBucket(NewRate(1<<20, 1<<20), clock)
	// Prime the bucket so the map entry exists.
	if ok, _ := tb.Allow(context.Background(), "bench"); !ok {
		b.Fatal("priming Allow() failed")
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = tb.Allow(context.Background(), "bench")
	}
}

// BenchmarkTokenBucketAllowNewKey measures the cost of an Allow decision when
// the key is not yet present (exercises map allocation).
func BenchmarkTokenBucketAllowNewKey(b *testing.B) {
	clock := ptime.NewMockClock(testStart)
	tb := NewTokenBucket(NewRate(1<<20, 1<<20), clock)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, _ = tb.Allow(context.Background(), "key")
	}
}
