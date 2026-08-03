# Phase 2 — Package Dependency Graph

All 31 packages live under `github.com/project-t/projectt/internal/` in a single
Go module. Dependencies flow strictly downward through layers. No package may
import a package in the same layer or above. No cycles.

## Layer 0 — Leaf packages (no internal deps)

| Package | External deps | Purpose |
|---|---|---|
| `constants` | none | Service names, env vars, headers, defaults |
| `uuid` | google/uuid | UUIDv7 generation + parsing |
| `time` | none | Clock interface, SystemClock, MockClock |
| `json` | encoding/json | Consistent JSON encode/decode, snake_case |
| `crypto` | golang.org/x/crypto | SHA256, Argon2id, AES-GCM, HMAC |
| `types` | none | Domain types: IOCType, Verdict, Severity, TLP |
| `version` | none | BuildInfo, ldflags injection, runtime info |

## Layer 1 — Foundation (depends on Layer 0 only)

| Package | Depends on | Purpose |
|---|---|---|
| `validation` | types, constants | IOC/email/IP/URL/domain/hash validators |
| `context` | constants | Context keys: trace_id, request_id, tenant_id |
| `config` | constants | 12-factor env config loader, typed, layered |
| `errors` | constants | Typed error codes → HTTP status mapping |
| `backoff` | time | Exponential/constant backoff + jitter |

## Layer 2 — Infrastructure (depends on Layer 0-1)

| Package | Depends on | Purpose |
|---|---|---|
| `logger` | context, constants | slog JSON with correlation fields |
| `metrics` | constants, types | Prometheus registry + metric catalogue |
| `telemetry` | context, config, constants | OpenTelemetry tracer, OTLP export |
| `retry` | backoff, errors, time | Retry with predicate + max attempts |
| `response` | errors, json, types | JSON response writer, pagination |
| `request` | context, json, validation | Request ID, body parse, size limit |
| `health` | types, response, constants | Checker interface, Liveness, Readiness |
| `shutdown` | logger | Graceful shutdown for multiple closers |

## Layer 3 — Components (depends on Layer 0-2)

| Package | Depends on | Purpose |
|---|---|---|
| `http` | config, logger, metrics, health, shutdown | Server builder, Router, timeouts |
| `middleware` | http, logger, metrics, context, security, request, response | Chaining, logging, recovery, CORS |
| `security` | constants, config | Security headers, CORS, CSP, HSTS |
| `auth` | http, context, errors, constants | JWT validation, API key, RBAC |
| `cache` | config, metrics, constants | Cache interface, in-memory LRU |
| `database` | config, metrics, health, constants | DB interface, pool config |
| `circuitbreaker` | metrics, errors, time | Closed/open/half-open states |
| `ratelimit` | cache, metrics, constants, time | Token bucket, per-tenant, per-IP |
| `workerpool` | metrics, shutdown, context | Bounded pool, graceful drain |

## Layer 4 — Platform (depends on Layer 0-3)

| Package | Depends on | Purpose |
|---|---|---|
| `testing` | http, health, config, logger, constants | Test helpers, fixtures, assertions |
| `benchmark` | testing, metrics, http | Benchmark helpers, metrics collector |
| `platform` | config, logger, metrics, telemetry, health, shutdown, http, middleware, version | Service abstraction, Run function |

## Graph (ASCII)

```
Layer 0:  constants  uuid  time  json  crypto  types  version
              |        |     |     |      |      |       |
              v        v     v     v      v      v       v
Layer 1:  validation  context  config  errors  backoff
              |          |        |       |       |
              v          v        v       v       v
Layer 2:  logger  metrics  telemetry  retry  response  request  health  shutdown
              |        |        |       |       |        |        |        |
              v        v        v       v       v        v        v        v
Layer 3:  http  middleware  security  auth  cache  database  circuitbreaker  ratelimit  workerpool
              |        |        |       |       |        |            |          |          |
              v        v        v       v       v        v            v          v          v
Layer 4:  testing  benchmark  platform
```

## Rules

1. No package imports another in the same layer.
2. No package imports a package in a higher layer.
3. No global mutable state (except `version` build-time injection).
4. All packages configurable via struct options, not env globals.
5. Public APIs return interfaces where implementation may vary.
6. Errors are wrapped with `fmt.Errorf("...: %w", err)` or use `internal/errors`.
