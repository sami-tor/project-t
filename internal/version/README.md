# internal/version

Build-time metadata for Project-T services.

## Purpose

Exposes the `BuildInfo` struct and a `Get` function that return version,
commit, build time, Go toolchain version, and service slug for a binary.
These values are injected at build time via `-ldflags` and surfaced on
health and `/version` endpoints.

## Architecture

Layer 0 leaf package — no internal dependencies. Must not import any other
`internal/` package.

The package-level `build*` variables are the documented exception to the
no-global-mutable-state rule: they are written once by the linker and read
thereafter.

## API

- `BuildInfo` struct — `Version`, `Commit`, `BuildTime`, `GoVersion`, `Service`
- `Get() BuildInfo` — returns a snapshot of the current build information.
- `(BuildInfo).String() string` — single-line, human-readable representation.

## Default values

When the build variables are not overridden via `-ldflags`, the defaults are:

| Variable          | Default   |
|-------------------|-----------|
| `buildVersion`    | `dev`     |
| `buildCommit`     | `unknown` |
| `buildTime`       | `unknown` |
| `buildGoVersion`  | `unknown` (substituted with `runtime.Version()` by `Get`) |
| `buildService`    | `""`      |

## ldflags injection

```sh
go build -ldflags "\
  -X github.com/project-t/projectt/internal/version.buildVersion=1.2.3 \
  -X github.com/project-t/projectt/internal/version.buildCommit=$(git rev-parse --short HEAD) \
  -X github.com/project-t/projectt/internal/version.buildTime=$(date -u +%Y-%m-%dT%H:%M:%SZ) \
  -X github.com/project-t/projectt/internal/version.buildGoVersion=$(go version | awk '{print $3}') \
  -X github.com/project-t/projectt/internal/version.buildService=gateway" \
  ./services/gateway
```

## Usage

```go
import "github.com/project-t/projectt/internal/version"

info := version.Get()
log.Printf("starting %s", info)
// starting gateway version=1.2.3 commit=abcdef built=2024-01-02T03:04:05Z go=go1.22.0
```
