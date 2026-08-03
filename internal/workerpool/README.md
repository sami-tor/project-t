# internal/workerpool

Bounded worker pool with graceful shutdown for Project-T services.

## Purpose

Provides a `Pool` that runs a fixed number of worker goroutines consuming jobs
from a bounded queue:

- `New(cfg, logger)` — creates a pool (not started until `Start`).
- `Start(ctx)` — launches worker goroutines; `ctx` is propagated to each job
  as its execution context.
- `Submit(fn)` — enqueues a job. Returns `ErrPoolFull` when the queue is at
  capacity, `ErrPoolClosed` after shutdown, or an error for a nil function.
- `Shutdown(ctx)` — stops accepting new jobs, drains queued and in-flight jobs,
  and waits for workers to finish. Honours the context deadline and returns
  the context error on timeout. Idempotent: a second call returns
  `ErrPoolClosed`.
- `QueueLen()` — current number of buffered jobs.
- `DefaultConfig()` — 10 workers, queue capacity 100.

The pool is safe for concurrent use by multiple goroutines and is single-use:
once `Shutdown` has been called it cannot be restarted. Job errors are logged
via the configured `*slog.Logger` (a nil logger is replaced with a no-op
handler).

## Architecture

Layer 3 package — depends only on the standard library. No internal Project-T
dependencies.

## Usage

```go
import (
    "context"
    "log/slog"

    "github.com/project-t/projectt/internal/workerpool"
)

pool := workerpool.New(workerpool.DefaultConfig(), slog.Default())
pool.Start(ctx)

for _, item := range work {
    if err := pool.Submit(func(ctx context.Context) error {
        return process(ctx, item)
    }); err != nil {
        if errors.Is(err, workerpool.ErrPoolFull) {
            // backpressure: slow down or drop
        }
        break
    }
}

if err := pool.Shutdown(ctx); err != nil {
    log.Printf("pool shutdown timed out: %v", err)
}
```
