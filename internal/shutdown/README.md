# internal/shutdown

Graceful shutdown coordination for Project-T services.

## Purpose

Provides a `Manager` that coordinates closing multiple resources in reverse
order of registration (LIFO):

- `Closer` interface — `Close(ctx context.Context) error`.
- `Manager` — holds named closers, a timeout, and a logger.
- `NewManager` — creates a `Manager` with a timeout and `*slog.Logger` (nil
  disables logging).
- `Add` — registers a named `Closer`.
- `AddFunc` — registers a named closer function.
- `Shutdown` — closes all resources in reverse order, logs each, returns the
  first error (remaining closers are still attempted).
- `WaitForSignal` — blocks until a signal is received (defaults to SIGINT and
  SIGTERM).
- `Run` — runs a function, waits for it or a signal, then calls `Shutdown`.

## Architecture

Layer 1 package — depends only on the standard library. No internal
dependencies.

## Usage

```go
import (
    "log/slog"
    "time"

    "github.com/project-t/projectt/internal/shutdown"
)

m := shutdown.NewManager(10*time.Second, slog.Default())
m.AddFunc("http-server", func(ctx context.Context) error {
    return server.Shutdown(ctx)
})
m.AddFunc("db", func(ctx context.Context) error {
    return db.Close()
})

err := shutdown.Run(ctx, m, func(ctx context.Context) error {
    return server.ListenAndServe()
})
```
