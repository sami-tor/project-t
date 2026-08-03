# internal/request

HTTP request helpers for Project-T services.

## Purpose

Provides utilities for extracting common values from `http.Request` objects:

- `ParseJSONBody` — reads, validates size, and decodes a JSON request body.
- `RequestID` — extracts the `X-Request-ID` header or generates a new UUIDv7.
- `EnsureRequestID` — returns the request ID and a header to set on the
  response (nil when the ID was already present).
- `ClientIP` — resolves the client IP from `X-Forwarded-For` or `RemoteAddr`.
- `PathParam` — extracts a path parameter via `r.PathValue` (Go 1.22+
  `ServeMux`) or a context-attached params map (`WithParams`).
- `WithParams` — attaches a path parameter map to a context for routers that
  store params in the context (e.g. chi) and for testing.

## Architecture

Layer 1 package — depends on the standard library and the internal
`constants`, `json`, `validation`, and `uuid` packages. No higher-layer
dependencies.

## Usage

```go
import (
    "net/http"

    "github.com/project-t/projectt/internal/request"
)

// Parse JSON body
var body MyRequest
if err := request.ParseJSONBody(r, &body, constants.DefaultMaxRequestBodyBytes); err != nil {
    response.WriteError(w, err)
    return
}

// Request ID
id, hdr := request.EnsureRequestID(r)
if hdr != nil {
    for k, v := range hdr {
        w.Header()[k] = v
    }
}

// Client IP
ip := request.ClientIP(r)

// Path param (net/http ServeMux)
id := request.PathParam(r, "id")
```
