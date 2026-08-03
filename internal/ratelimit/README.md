# internal/ratelimit

Rate limiting primitives for Project-T services.

## Purpose

Provides a `Limiter` interface and a `TokenBucket` implementation:

- `Limiter` — `Allow(ctx, key) (bool, error)` decides whether a request for a
  given key is permitted.
- `Rate` — `{Limit float64, Burst int}` describing a token-bucket policy.
- `TokenBucket` — in-memory, per-key token bucket. Tokens refill continuously
  at `Rate.Limit` tokens per second, capped at `Rate.Burst`. Each allowed
  request consumes one token. Uses an injectable `internal/time.Clock` so
  refill behavior is deterministic in tests.
- `DefaultRate` — 10 req/s, burst 20 (from `constants.DefaultRateLimit*`).

The limiter is safe for concurrent use by multiple goroutines.

## Architecture

Layer 3 package — depends on the standard library, `internal/time`, and
`internal/constants`. No higher-layer Project-T dependencies.

## Usage

```go
import (
    "context"

    ptime "github.com/project-t/projectt/internal/time"
    "github.com/project-t/projectt/internal/ratelimit"
)

// Production
limiter := ratelimit.NewTokenBucket(ratelimit.DefaultRate(), ptime.SystemClock{})

ok, err := limiter.Allow(ctx, "tenant-42")
if err != nil {
    return err
}
if !ok {
    // reject with 429 Too Many Requests
}

// Tests
clock := ptime.NewMockClock(testStart)
limiter := ratelimit.NewTokenBucket(ratelimit.NewRate(10, 5), clock)
limiter.Allow(ctx, "k") // true
clock.Advance(100 * time.Millisecond) // refill
```
