# internal/retry

Retry helper with backoff for Project-T services.

## Purpose

Provides a `Do` function that re-invokes a caller-supplied function with a
backoff strategy until it succeeds, the maximum number of attempts is reached,
or the context is cancelled.

- `Config` — holds `MaxAttempts`, a `backoff.Strategy`, and a `RetryIf`
  predicate.
- `NewConfig` — constructs a `Config` with the default `RetryIf`.
- `DefaultConfig` — 3 attempts, `backoff.DefaultExponential`, retry on all
  non-nil errors.
- `Do` — executes the function with retries, respecting context cancellation.
- `IsRetryable` — default predicate that retries on all non-nil errors.

## Architecture

Layer 1 package — depends on the standard library and the internal `backoff`
package. No higher-layer dependencies.

## Usage

```go
import (
    "context"

    "github.com/project-t/projectt/internal/retry"
)

cfg := retry.DefaultConfig()
err := retry.Do(ctx, cfg, func(ctx context.Context) error {
    return callProvider(ctx)
})

// Custom config
cfg := retry.NewConfig(5, backoff.NewConstant(100*time.Millisecond))
cfg.RetryIf = func(err error) bool {
    return !errors.Is(err, ErrPermanent)
}
err := retry.Do(ctx, cfg, fn)
```
