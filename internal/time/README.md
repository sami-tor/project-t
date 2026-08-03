# internal/time

Clock abstraction for testable time-dependent code.

## Purpose

Provides a `Clock` interface with two implementations:
- `SystemClock` — returns the real system time via `time.Now()`.
- `MockClock` — returns a fixed or manually advanced time for testing.

Using the `Clock` interface in production code allows tests to control
time without waiting or sleeping, making tests fast and deterministic.

## Architecture

Layer 0 leaf package — depends only on the standard library. No internal
Project-T dependencies.

## Usage

```go
import (
    "time"

    ptime "github.com/project-t/projectt/internal/time"
)

// Production code
clock := ptime.SystemClock{}
now := clock.Now()

// Tests
mock := ptime.NewMockClock(time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC))
mock.Now()    // 2024-01-01 00:00:00 UTC
mock.Advance(5 * time.Second)
mock.Now()    // 2024-01-01 00:00:05 UTC
mock.SetTime(time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC))
mock.Now()    // 2025-01-01 00:00:00 UTC
```
