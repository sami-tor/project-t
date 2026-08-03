# internal/database

Database abstraction and configuration for Project-T services.

## Purpose

- `DB` interface abstracts the underlying driver (`Ping`, `Close`, `Stats`)
  so service code depends on a stable surface.
- `Stats` describes the connection pool state (open, in-use, idle, wait
  count, wait duration).
- `Config` holds pool tuning (`URL`, `MaxOpenConns`, `MaxIdleConns`,
  `ConnMaxLifetime`, `ConnMaxIdleTime`).
- `DefaultConfig` returns the recommended values: 25 max open, 5 max idle,
  30 minute max lifetime, 5 minute max idle time.
- `New` is a placeholder that returns a descriptive error until the Phase 3
  driver integration (Postgres/MySQL) lands.
- `HealthChecker` adapts a `DB` to the `health.Checker` interface for
  readiness checks.

## Architecture

Layer 2 package — depends on the standard library and the internal `health`
package. The `database/sql` driver is intentionally not imported yet; the
`DB` interface is a placeholder for Phase 3.

## Usage

```go
import (
    "github.com/project-t/projectt/internal/database"
    "github.com/project-t/projectt/internal/health"
)

cfg := database.DefaultConfig()
cfg.URL = "postgres://user:pass@host:5432/projectt"

db, err := database.New(cfg)
if err != nil {
    // Phase 3 will provide database.NewPostgres(cfg)
    log.Fatal(err)
}

h := health.NewHealth()
h.AddChecker("database", database.NewHealthChecker(db))
```
