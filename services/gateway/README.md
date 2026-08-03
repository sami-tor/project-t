# `services/gateway` — API Gateway — TLS termination, authN/authZ, rate limiting, routing

Go service in the Project-T data plane. See
[`docs/04-detailed-component-architecture.md`](../../docs/04-detailed-component-architecture.md)
for the full service specification.

## Phase 1 status

Real skeleton: `/healthz`, `/readyz`, `/version`, structured JSON logging
(`slog`), 12-factor config via env, graceful shutdown. Business logic lands
in later phases.

## Build & run

```bash
# from repo root (WSL2)
go build -ldflags "-X main.serviceSlugValue=gateway -X main.buildVersion=0.1.0" ./services/gateway
./gateway
```

Or via the workspace:

```bash
go build ./services/gateway
```

## Configuration (env)

| Var | Default | Description |
|---|---|---|
| `HTTP_ADDR` | `:8080` | HTTP listen address |
| `LOG_LEVEL` | `INFO` | One of `DEBUG`, `INFO`, `WARN`, `ERROR` |

## Endpoints

| Path | Description |
|---|---|
| `GET /healthz` | Liveness (always 200 in Phase 1) |
| `GET /readyz` | Readiness (always 200 in Phase 1; gated on downstreams from Phase 2) |
| `GET /version` | Build provenance |
