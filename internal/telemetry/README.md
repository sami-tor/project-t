# internal/telemetry

OpenTelemetry tracing setup with OTLP export.

## Purpose

Wraps the OpenTelemetry SDK with a simplified API for initialising tracers,
exporting spans via OTLP gRPC, and gracefully shutting down. When no OTLP
endpoint is configured, a no-op tracer is returned, allowing services to run
in development without a trace collector.

## Architecture

Layer 2 package. Depends on `internal/config` and `internal/constants`.

## Usage

```go
import "github.com/project-t/projectt/internal/telemetry"

cfg := telemetry.NewConfig("gateway", "localhost:4317", "production")
provider, err := telemetry.Init(ctx, cfg)
if err != nil {
    log.Fatal(err)
}
defer provider.Shutdown(ctx)

tracer := provider.Tracer("gateway")
ctx, span := tracer.Start(ctx, "handle-request")
defer span.End()
```
