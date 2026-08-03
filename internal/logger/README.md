# internal/logger

Structured logging with slog and correlation ID extraction.

## Purpose

Wraps the standard library `slog` package with helpers that automatically add
`trace_id`, `request_id`, `tenant_id`, and `correlation_id` fields from the
request context. This ensures all log entries are correlated across services.

## Architecture

Layer 2 package. Depends on `internal/context` and `internal/constants`.

## Usage

```go
import "github.com/project-t/projectt/internal/logger"

log := logger.New("INFO", "json", "gateway")
log.Info("starting server", "addr", ":8080")

// With context correlation IDs
ctxLogger := log.WithContext(ctx)
ctxLogger.Info("processing request")
```
