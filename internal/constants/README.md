# internal/constants

Shared constants for all Project-T services.

## Purpose

Centralizes service names, environment variable names, HTTP header names,
default timeouts, ports, size limits, health paths, and API version strings.
This prevents string duplication and ensures consistency across the platform.

## Architecture

Layer 0 leaf package — no internal dependencies. Must not import any other
`internal/` package.

## Usage

```go
import "github.com/project-t/projectt/internal/constants"

addr := os.Getenv(constants.EnvHTTPAddr)
if addr == "" {
    addr = fmt.Sprintf(":%d", constants.DefaultHTTPPort)
}
```
