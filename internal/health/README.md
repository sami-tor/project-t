# internal/health

Health check system for Project-T services.

## Purpose

Provides liveness and readiness health checks with an HTTP handler:

- `Checker` interface and `CheckerFunc` adapter for individual health probes.
- `Health` holds named checkers; `AddChecker` registers them.
- `CheckLiveness` always returns `SERVING` (the process is up).
- `CheckReadiness` runs all checkers:
  - all pass → `SERVING`
  - some fail → `DEGRADED`
  - all fail → `NOT_SERVING`
  - no checkers → `SERVING` (no dependencies = ready)
- `Result` and `CheckResult` carry the aggregated and per-check outcomes.
- `Result.IsHealthy` returns true for `SERVING` and `DEGRADED`.
- `Handler` returns an `http.HandlerFunc` writing JSON with content type
  `application/health+json`; HTTP 200 when healthy, 503 when not.

## Architecture

Layer 1 package — depends on the standard library and the internal `constants`
and `json` packages. No higher-layer dependencies.

## Usage

```go
import (
    "net/http"

    "github.com/project-t/projectt/internal/health"
)

h := health.NewHealth()
h.AddChecker("database", health.CheckerFunc(func(ctx context.Context) error {
    return db.Ping(ctx)
}))
h.AddChecker("redis", health.CheckerFunc(func(ctx context.Context) error {
    return redis.Ping(ctx).Err()
}))

mux := http.NewServeMux()
mux.HandleFunc("/healthz", health.Handler(h, false)) // liveness
mux.HandleFunc("/readyz", health.Handler(h, true))   // readiness
```

## Response shape

```json
{
  "status": "SERVING",
  "checks": {
    "database": { "status": "SERVING" },
    "redis":    { "status": "NOT_SERVING", "error": "connection refused" }
  }
}
```
