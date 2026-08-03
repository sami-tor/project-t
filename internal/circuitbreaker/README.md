# internal/circuitbreaker

Circuit breaker pattern for protecting Project-T services against cascading failures.

## Purpose

Provides a `CircuitBreaker` that wraps a fallible operation and tracks recent
successes and failures across three states:

- **Closed** — requests are allowed. Counters reset every `Interval`. After
  `MaxRequests` consecutive failures the circuit trips to **Open**.
- **Open** — requests are fast-failed with `ErrCircuitOpen` without invoking
  the wrapped operation. After `Timeout` the circuit transitions to **HalfOpen**.
- **HalfOpen** — a limited number of trial requests (`MaxRequests`) are
  permitted. The first success closes the circuit; any failure re-opens it.
  Extra trial requests beyond `MaxRequests` are rejected with
  `ErrTooManyRequests`.

`MaxRequests` serves two roles: it is the half-open in-flight trial cap and the
closed-state consecutive-failure threshold. `Interval` (0 = never) controls
closed-state counter rotation. `OnStateChange` is an optional synchronous
callback invoked after every transition.

The implementation follows the `sony/gobreaker` state model but is written from
scratch. It is safe for concurrent use by multiple goroutines and uses an
injectable clock (from `internal/time`) so time-driven transitions are
deterministic in tests.

## Architecture

Layer 3 package — depends on the standard library and `internal/time`. No
higher-layer Project-T dependencies.

## Usage

```go
import (
    "context"
    "time"

    "github.com/project-t/projectt/internal/circuitbreaker"
)

cfg := circuitbreaker.DefaultConfig()
cfg.MaxRequests = 5
cfg.Timeout = 30 * time.Second
cfg.OnStateChange = func(name string, from, to circuitbreaker.State) {
    log.Printf("circuit %s: %s -> %s", name, from, to)
}

cb := circuitbreaker.New("provider-x", cfg)

err := cb.Execute(ctx, func(ctx context.Context) error {
    return callProvider(ctx)
})
if errors.Is(err, circuitbreaker.ErrCircuitOpen) {
    // fast-failed; do not retry immediately
}
```
