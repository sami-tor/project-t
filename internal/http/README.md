# internal/http

HTTP server builder and router for Project-T services.

## Purpose

Provides a configurable HTTP server with context-driven graceful shutdown and a
thin router wrapper around `net/http.ServeMux` (Go 1.22+ pattern routing):

- `Config` holds server tunables; `DefaultConfig` populates it from the
  `constants` package.
- `New` creates a `Server` from a `Config` and `http.Handler`.
- `Start` binds the listener, serves requests, and blocks until the context is
  cancelled (then performs graceful shutdown).
- `Shutdown` performs graceful shutdown without interrupting active requests.
- `Addr` returns the configured or bound address.
- `Router` wraps `*http.ServeMux` with method-specific helpers (`Get`, `Post`,
  `Put`, `Delete`, `Patch`) and a generic `Handle`.

## Architecture

Layer 2 package — depends on the standard library and the internal `constants`
package. No higher-layer dependencies.

## Usage

```go
import (
    "context"
    "net/http"

    "github.com/project-t/projectt/internal/http"
    httpserver "github.com/project-t/projectt/internal/http"
)

r := httpserver.NewRouter()
r.Get("/healthz", func(w http.ResponseWriter, _ *http.Request) {
    w.WriteHeader(http.StatusOK)
})

srv := httpserver.New(httpserver.DefaultConfig(), r)

ctx, cancel := context.WithCancel(context.Background())
defer cancel()

go func() {
    if err := srv.Start(ctx); err != nil {
        panic(err)
    }
}()

// ... serve traffic ...

cancel() // triggers graceful shutdown
```
