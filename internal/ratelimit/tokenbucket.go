package ratelimit

import (
	"context"
	"sync"
	"time"

	ptime "github.com/project-t/projectt/internal/time"
)

// bucket holds the token state for a single key.
type bucket struct {
	tokens     float64
	lastRefill time.Time
}

// TokenBucket is an in-memory, per-key token bucket rate limiter. Tokens are
// refilled continuously at Rate.Limit tokens per second up to Rate.Burst. Each
// allowed request consumes exactly one token. The limiter is safe for
// concurrent use by multiple goroutines.
type TokenBucket struct {
	rate   Rate
	clock  ptime.Clock
	mu     sync.Mutex
	tokens map[string]*bucket
}

// NewTokenBucket creates a TokenBucket limiter with the given rate and clock.
// The clock is used to compute token refill so that behavior is deterministic
// in tests; pass ptime.SystemClock{} in production.
func NewTokenBucket(rate Rate, clock ptime.Clock) *TokenBucket {
	return &TokenBucket{
		rate:   rate,
		clock:  clock,
		tokens: make(map[string]*bucket),
	}
}

// Allow reports whether a single request for key is permitted. When permitted,
// one token is consumed; when denied, no state is changed. A cancelled context
// is honored before any state is observed.
func (tb *TokenBucket) Allow(ctx context.Context, key string) (bool, error) {
	if err := ctx.Err(); err != nil {
		return false, err
	}

	now := tb.clock.Now()
	tb.mu.Lock()
	defer tb.mu.Unlock()

	b := tb.tokens[key]
	if b == nil {
		b = &bucket{
			tokens:     float64(tb.rate.Burst),
			lastRefill: now,
		}
		tb.tokens[key] = b
	} else {
		tb.refill(b, now)
	}

	if b.tokens < 1 {
		return false, nil
	}
	b.tokens--
	return true, nil
}

// refill adds tokens accrued since the last refill, capped at Burst. It must be
// called with tb.mu held.
func (tb *TokenBucket) refill(b *bucket, now time.Time) {
	elapsed := now.Sub(b.lastRefill)
	if elapsed <= 0 {
		return
	}
	added := float64(elapsed) / float64(time.Second) * tb.rate.Limit
	b.tokens += added
	if maxTokens := float64(tb.rate.Burst); b.tokens > maxTokens {
		b.tokens = maxTokens
	}
	b.lastRefill = now
}

// Reset clears the token state for the given key so that the next Allow call
// starts with a full burst. It is safe to call for a key that has no bucket.
func (tb *TokenBucket) Reset(key string) {
	tb.mu.Lock()
	defer tb.mu.Unlock()
	delete(tb.tokens, key)
}

// Compile-time interface check.
var _ Limiter = (*TokenBucket)(nil)
