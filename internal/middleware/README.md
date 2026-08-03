# internal/middleware

Composable HTTP middleware for Project-T services.

## Purpose

Provides middleware functions that wrap `http.Handler` with cross-cutting
concerns. All middleware follows the signature `func(http.Handler) http.Handler`
and can be composed with `Chain`.

- `Chain` — composes middlewares so the first in the list is outermost.
- `Logging` — logs method, path, status, duration, and request ID per request.
- `Recovery` — recovers panics, logs them with a stack trace, returns 500.
- `RequestID` — extracts or generates a request ID, sets it on the response
  header and in the request context.
- `CORS` — wraps `security.CORSConfig.Apply` as a `Middleware`.
- `SecurityHeaders` — wraps `security.SecurityHeaders.Apply` as a `Middleware`.
- `Metrics` — records `http_requests_total` (counter) and
  `http_request_duration_seconds` (histogram) via a `metrics.MetricSet`.

## Architecture

Layer 2 package — depends on the standard library and the internal `context`,
`constants`, `metrics`, `security`, and `uuid` packages. No higher-layer
dependencies.

## Usage

```go
import (
    "log/slog"

    "github.com/project-t/projectt/internal/metrics"
    "github.com/project-t/projectt/internal/middleware"
    "github.com/project-t/projectt/internal/security"
)

ms := metrics.NewMetricSet()

handler := middleware.Chain(
    myHandler,
    middleware.RequestID(),
    middleware.Recovery(logger),
    middleware.Logging(logger),
    middleware.SecurityHeaders(&securityHeaders),
    middleware.CORS(&corsCfg),
    middleware.Metrics(ms),
)
```
