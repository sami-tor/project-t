# testing (testutil)

Test helpers for Project-T services.

## Overview

The `testutil` package (directory `internal/testing/`) provides reusable
helpers for writing tests across all Project-T Go services. It is named
`testutil` rather than `testing` to avoid shadowing the standard library
`testing` package, which is imported in every test file.

## Helpers

| Function | Description |
|---|---|
| `NewTestLogger(tb testing.TB) *slog.Logger` | Returns a logger that writes to the test's own log output. |
| `NewTestServer(t *testing.T, handler http.Handler) *httptest.Server` | Starts an ephemeral HTTP server with automatic cleanup. |
| `NewTestContext() context.Context` | Returns a context with trace ID, request ID, and tenant ID. |
| `AssertJSONBody(t *testing.T, want any, got []byte)` | Decodes `got` as JSON and compares to `want`. |
| `AssertStatus(t *testing.T, got, want int)` | Checks an HTTP status code. |
| `AssertError(t *testing.T, err error, contains string)` | Checks `err` is non-nil and message contains `contains`. |
| `LoadFixture(t *testing.T, name string) []byte` | Loads a file from `testdata/`. |
| `AssertHeader(t *testing.T, rec, key, want string)` | Checks a response header value. |
| `AssertContentType(t *testing.T, rec, want string)` | Checks the Content-Type header. |
| `AssertContextValue(t *testing.T, ctx, accessor, want string)` | Checks a context value via an accessor function. |

## Usage

```go
import (
    "testing"
    "github.com/project-t/projectt/internal/testing"
)

func TestHandler(t *testing.T) {
    logger := testutil.NewTestLogger(t)
    ctx := testutil.NewTestContext()

    handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.WriteHeader(http.StatusOK)
        _, _ = w.Write([]byte(`{"status":"ok"}`))
    })

    server := testutil.NewTestServer(t, handler)
    resp, err := http.Get(server.URL)
    if err != nil {
        t.Fatal(err)
    }
    defer resp.Body.Close()

    testutil.AssertStatus(t, resp.StatusCode, http.StatusOK)
    body, _ := io.ReadAll(resp.Body)
    testutil.AssertJSONBody(t, map[string]any{"status": "ok"}, body)
}
```

## Architecture

- **Layer**: test-support (no production dependencies)
- **Imports**: `context`, `constants`, `json`, `uuid` (Layer 0-1), standard library
- **Package name**: `testutil` (avoids stdlib `testing` shadow)
