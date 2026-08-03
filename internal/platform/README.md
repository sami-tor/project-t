# platform

Service abstraction for Project-T services.

## Overview

The `platform` package provides the `Service` type that all Project-T
services use to bootstrap their runtime. It wires together logging, metrics,
health checks, graceful shutdown, the HTTP server, and the standard
middleware chain.

## Usage

### Top-level entry point

```go
package main

import (
    "net/http"
    "github.com/project-t/projectt/internal/platform"
    "github.com/project-t/projectt/internal/constants"
)

func main() {
    err := platform.Run(constants.ServiceGateway, func(svc *platform.Service) http.Handler {
        router := svc.Router()
        svc.RegisterHealthChecks(router)
        router.Get("/api/v1/health", func(w http.ResponseWriter, r *http.Request) {
            w.WriteHeader(http.StatusOK)
        })
        return router
    })
    if err != nil {
        panic(err)
    }
}
```

### Manual setup

```go
cfg := platform.NewServiceConfig(constants.ServiceGateway)
svc, err := platform.New(cfg)
if err != nil {
    log.Fatal(err)
}
router := svc.Router()
svc.RegisterHealthChecks(router)
handler := svc.MiddlewareChain(router)
svc.Start(context.Background(), handler)
```

## ServiceConfig

| Field | Default | Description |
|---|---|---|
| `ServiceSlug` | (required) | Short service name (e.g. "gateway"). |
| `HTTPAddr` | `:8080` | HTTP listen address. |
| `LogLevel` | `INFO` | Log level (DEBUG, INFO, WARN, ERROR). |
| `LogFormat` | `json` | Log format (json, text). |
| `Environment` | `development` | Deployment environment. |
| `OTLPEndpoint` | (empty) | OpenTelemetry OTLP endpoint. |

## Middleware Chain

The standard middleware chain (applied in order, outermost first):

1. **Recovery** — recovers from panics, logs and returns 500.
2. **RequestID** — extracts or generates X-Request-ID.
3. **Logging** — logs each request with method, path, status, duration.
4. **Metrics** — records Prometheus HTTP metrics.
5. **SecurityHeaders** — sets CSP, HSTS, X-Content-Type-Options, etc.
6. **CORS** — enforces Cross-Origin Resource Sharing policy.

Additional middleware can be passed to `MiddlewareChain` as extra arguments.

## Architecture

- **Layer**: 4 (top-level service bootstrap)
- **Imports**: config, constants, health, http, metrics, middleware, security, shutdown, version
- **Logging**: uses `log/slog` directly (structured logging)
