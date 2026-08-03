# internal/context

Typed key/value helpers for propagating request metadata through Go contexts.

## Purpose

Provides accessor pairs for the request-scoped identifiers used across
Project-T services: trace, request, tenant, user, API key, correlation, and
service-slug identifiers.

## Architecture

Layer 0 leaf package — depends only on the Go standard library. It must not
import any other internal package. All keys use an unexported `ctxKey` type so
they cannot collide with keys defined elsewhere. Getters return `""` when a
key is absent. There is no global mutable state.

## Functions

- `WithTraceID(ctx, id string) context.Context` / `TraceID(ctx) string`
- `WithRequestID(ctx, id string) context.Context` / `RequestID(ctx) string`
- `WithTenantID(ctx, id string) context.Context` / `TenantID(ctx) string`
- `WithUserID(ctx, id string) context.Context` / `UserID(ctx) string`
- `WithAPIKey(ctx, key string) context.Context` / `APIKey(ctx) string`
- `WithCorrelationID(ctx, id string) context.Context` / `CorrelationID(ctx) string`
- `WithServiceSlug(ctx, slug string) context.Context` / `ServiceSlug(ctx) string`

## Usage

```go
import (
	"context"

	"github.com/project-t/projectt/internal/context"
)

func handler(ctx context.Context) {
	ctx = context.WithTraceID(ctx, "trace-123")
	ctx = context.WithTenantID(ctx, "tenant-1")
	// pass ctx downstream; retrieve with context.TraceID(ctx)
}
```

## Testing

- `context_test.go` — tests every `With*`/get pair, unset returns `""`, nested
  contexts, value overwrite, nil-context safety, key distinctness, and empty
  value round-trips.
