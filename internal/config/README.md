# internal/config

12-factor configuration loader for Project-T services.

## Purpose

Reads runtime configuration from environment variables using the names defined
in `internal/constants` and applies defaults for any variable that is unset.
An explicitly empty value is preserved (not replaced with the default) so that
operators can intentionally clear a setting.

## Architecture

Layer 1 package — depends only on the Layer 0 `constants` package and the
standard library.

## Usage

```go
import "github.com/project-t/projectt/internal/config"

cfg := config.Load()
if cfg.IsProduction() {
    // production-only setup
}
log.Printf("starting with config: %s", cfg.String())
```

### Fields

| Field          | Env var                       | Default            |
| -------------- | ----------------------------- | ------------------ |
| HTTPAddr       | `HTTP_ADDR`                   | `:8080`            |
| LogLevel       | `LOG_LEVEL`                   | `INFO`             |
| LogFormat      | `LOG_FORMAT`                  | `json`             |
| ServiceSlug    | `SERVICE_SLUG`                | `gateway`          |
| Environment    | `ENVIRONMENT`                 | `development`      |
| OTLPEndpoint   | `OTEL_EXPORTER_OTLP_ENDPOINT` | (empty)            |
| RedisURL       | `REDIS_URL`                   | (empty)            |
| DatabaseURL    | `DATABASE_URL`                | (empty)            |
| NATSURL        | `NATS_URL`                    | (empty)            |
| TenantID       | `TENANT_ID`                   | (empty)            |

### Safe logging

`Config.String()` redacts passwords embedded in `DatabaseURL` and `RedisURL`
so the output is safe to write to logs:

```
postgres://user:secret@host/db  ->  postgres://user:***@host/db
```
