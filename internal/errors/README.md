# internal/errors

Typed error system for Project-T services.

## Purpose

Provides an `Error` type carrying a stable `ErrorCode`, a human-readable
message, optional structured `Details`, and an optional wrapped `Cause`.
Error codes map deterministically to HTTP status codes so transport layers can
convert errors without inspecting messages.

## Architecture

Layer 0 leaf package — depends only on the standard library. No internal
Project-T dependencies.

## Usage

```go
import (
    "errors"

    perr "github.com/project-t/projectt/internal/errors"
)

// Create
err := perr.New(perr.CodeNotFound, "ioc not found")

// Wrap a cause
err := perr.Wrap(perr.CodeInternal, "enrichment failed", cause)

// Inspect
if perr.IsCode(err, perr.CodeNotFound) { ... }

e, ok := perr.AsError(err)
if ok { log.Println(e.Code, e.Message) }

// Map to HTTP
status := perr.HTTPStatus(e.Code)
```

### Code → HTTP status

| Code                  | HTTP |
| --------------------- | ---- |
| `invalid_input`       | 400  |
| `validation_failed`   | 422  |
| `unauthorized`        | 401  |
| `forbidden`           | 403  |
| `not_found`           | 404  |
| `conflict`            | 409  |
| `rate_limited`        | 429  |
| `provider_error`      | 502  |
| `internal`            | 500  |
| `service_unavailable` | 503  |
| `circuit_open`        | 503  |
| `timeout`             | 504  |
| (unknown)             | 500  |
