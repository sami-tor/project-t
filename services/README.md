# `services/` — Go data plane + TypeScript BFF

Each subdirectory is an independently deployable service. See
[`docs/04-detailed-component-architecture.md`](../docs/04-detailed-component-architecture.md)
for the per-service specification.

## Go services

| Service | Responsibility | Doc ref |
|---|---|---|
| `gateway` | API gateway: TLS, authN/authZ, rate limit, routing | §4.2 |
| `coordinator` | Enrichment coordinator: sync/async/stream, dedup | §4.3 |
| `search` | Search & Graph API: OpenSearch + AGE traversal | §4.4 |
| `admin` | Admin & Jobs API: CRUD, bulk jobs, exports | §4.5 |
| `worker` | Enrichment workers: provider fan-out, normalize, score, correlate | §4.6 |
| `ai-gateway` | AI gRPC boundary to the Python AI layer | §4.10 |
| `scheduler` | Cron scheduler | §4.11 |

The Go workspace (`go.work` at repo root) aggregates all Go modules: `api/go`
and every service under `services/`.

## TypeScript BFF

| Service | Responsibility |
|---|---|
| `bff` | Backend-for-frontend (Hono); aggregates gateway calls + WebSocket/SSE |

## Build

```bash
# from repo root
go work sync
go build ./...
go test ./...
golangci-lint run
```
