# internal/response

JSON HTTP response helpers for Project-T services.

## Purpose

Provides a `Writer` that wraps `http.ResponseWriter` with convenience methods
for writing JSON success, error, and paginated responses, plus standalone
functions for one-off use.

- `Writer` — wraps `http.ResponseWriter`; methods `JSON`, `Error`, `NoContent`,
  `Header`.
- `WriteJSON` — standalone JSON response writer.
- `WriteError` — maps an `error` to an HTTP status and writes a JSON error
  envelope. `*errors.Error` values use their code/message/details; plain errors
  default to 500 `internal`.
- `Pagination` — holds `Total`, `Page`, `PageSize`, `TotalPages`; `ToMap`
  serializes it for JSON.
- `WritePaginated` — writes a `{"data":..., "pagination":...}` response.

## Architecture

Layer 1 package — depends on the standard library and the internal `constants`,
`errors`, and `json` packages. No higher-layer dependencies.

## Usage

```go
import (
    "net/http"

    "github.com/project-t/projectt/internal/response"
)

// Using Writer
w := response.NewWriter(rw)
w.JSON(http.StatusOK, payload)
w.Error(http.StatusBadRequest, "invalid_input", "bad input", nil)
w.NoContent(http.StatusNoContent)

// Standalone
response.WriteJSON(rw, http.StatusOK, payload)
response.WriteError(rw, err)
response.WritePaginated(rw, http.StatusOK, items, response.Pagination{
    Total: 100, Page: 1, PageSize: 20, TotalPages: 5,
})
```

## Error envelope

```json
{
  "error": {
    "code": "not_found",
    "message": "ioc not found",
    "details": { "field": "value" }
  }
}
```
