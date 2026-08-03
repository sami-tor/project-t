# internal/backoff

Retry backoff strategies for Project-T services.

## Purpose

Provides a `Strategy` interface with two implementations and a jitter helper:

- `Exponential` — grows the delay by a multiplicative factor after each call,
  capped at a maximum value.
- `Constant` — always returns the same delay.
- `WithJitter` — adds bounded ±ratio randomness to a delay.
- `DefaultExponential` — 100ms initial, 10s max, factor 2.0.

Strategies are **not** safe for concurrent use; create one per goroutine or
synchronize access externally.

## Architecture

Layer 0 leaf package — depends only on the standard library. No internal
Project-T dependencies.

## Usage

```go
import (
    "time"

    "github.com/project-t/projectt/internal/backoff"
)

// Exponential with defaults
b := backoff.DefaultExponential()
for {
    if err := doWork(); err == nil {
        break
    }
    wait := backoff.WithJitter(b.Next(), 0.2)
    time.Sleep(wait)
}
b.Reset()

// Constant
c := backoff.NewConstant(500 * time.Millisecond)
wait := c.Next() // 500ms every time
```
