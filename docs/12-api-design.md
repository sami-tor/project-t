# 12 — API Design

Project-T exposes a versioned, documented, and consistent API surface. REST is the primary
interface; GraphQL is provided for flexible analyst queries; gRPC is the internal contract and the
future high-performance public surface.

## 12.1 API Surfaces

| Surface | Path | Audience | Status |
|---|---|---|---|
| REST | `/api/v1/*` | All clients | v1 |
| GraphQL | `/graphql` | Analyst UI / flexible queries | v1 |
| gRPC (internal) | `projectt.*` | Services | v1 |
| gRPC (public) | `api.projectt.v1.*` | High-perf clients | Phase 3 |
| WebSocket/SSE | `/ws`, `/stream` | Live updates | v1 |

## 12.2 Versioning

- URL versioning for REST (`/api/v1`); deprecation policy: 12 months notice, 24 months support.
- GraphQL: schema versioning with deprecation directives.
- gRPC: proto package versioning (`projectt.v1`); breaking changes → `v2`.
- A `Sunset` header is sent on deprecated endpoints.

## 12.3 Authentication & Authorization

- **User auth:** OIDC bearer access token (JWT RS256, short-lived) + opaque refresh token.
- **Programmatic auth:** API key (`Authorization: Bearer pt_key_...`) or mTLS (enterprise).
- **Authorization:** OPA/Rego at the gateway; RBAC scopes (`read`, `enrich`, `manage_providers`,
  `manage_agents`, `admin`, `export`).
- **Per-tenant isolation** enforced in addition to RBAC.

## 12.4 REST Resources (v1, summary)

### Enrichment
- `POST /api/v1/enrich` — enrich a single IOC (sync/async/stream via `mode`).
  - Body: `{ ioc: { type?, value }, mode: "sync"|"async"|"stream", options: { providers?, freshness?, ai?: bool } }`
  - 200 (sync): `NormalizedRecord`
  - 202 (async): `{ job_id, ioc_id }`
  - 200 (stream): SSE stream of progress + final record
- `POST /api/v1/enrich/bulk` — submit a bulk job. → `202 { job_id }`
- `GET /api/v1/iocs/{id}` — fetch a stored IOC record.
- `GET /api/v1/iocs/{id}/evidence` — paginated evidence.
- `GET /api/v1/iocs/{id}/relationships` — graph edges (filterable).
- `GET /api/v1/iocs/{id}/report` — fetch/generate the analyst report (Markdown/PDF/HTML).

### Search & Graph
- `GET /api/v1/search?q=...&type=...&filters=...` — full-text + vector search.
- `POST /api/v1/graph/traverse` — `{ start, hops, types, min_confidence, time_window }` → subgraph.
- `POST /api/v1/graph/similar` — vector similarity pivot.

### Jobs
- `GET /api/v1/jobs` / `GET /api/v1/jobs/{id}` / `DELETE /api/v1/jobs/{id}` (cancel).
- `GET /api/v1/jobs/{id}/results` (paginated / export download).

### Providers
- `GET /api/v1/providers` / `GET /api/v1/providers/{id}` / `POST /api/v1/providers` (register) /
  `PATCH` / `DELETE` (admin).
- `GET /api/v1/providers/{id}/health`.

### AI
- `POST /api/v1/ai/analyze` — explicit AI analysis on a stored IOC (admin/analyst).
- `GET /api/v1/ai/agents` — agent catalogue + status.
- `POST /api/v1/ai/feedback` — analyst feedback for the Learning Agent.

### Admin
- Users, roles, tenants, policies, configs (admin scope).

### Exports & Sharing
- `POST /api/v1/exports` — export filtered IOCs/evidence to CSV/JSON/STIX (async).
- `GET /api/v1/exports/{id}` — status + pre-signed download URL.
- STIX 2.1 bundle export (Phase 3); TAXII 2.1 feed (Phase 4).

### Health
- `GET /healthz` (liveness), `GET /readyz` (readiness), `GET /metrics` (Prometheus).

## 12.5 Pagination

- Cursor-based pagination for all list endpoints: `{ next_cursor, has_more, items[] }`.
- Page size capped (default 50, max 200) to protect performance.
- Sort keys are stable and indexed.

## 12.6 Filtering & Sorting

- Filter syntax: `?field=value&field2[gte]=...&field2[lt]=...` (RQL-style) for REST; GraphQL native
  arguments.
- Sort: `?sort=field,-field2`.
- All filterable fields are indexed.

## 12.7 Rate Limiting

- Token bucket per identity (user/API key) + per tenant, in Redis.
- Default: 600 req/min per identity, 6000 req/min per tenant (tunable).
- Headers: `X-RateLimit-Limit`, `X-RateLimit-Remaining`, `X-RateLimit-Reset`, `Retry-After`.
- 429 on exceed with `Retry-After`.

## 12.8 Errors

Uniform error envelope:

```json
{
  "error": {
    "code": "ioc_invalid",
    "message": "The provided IOC is not a valid IPv6 address.",
    "request_id": "req_01H...",
    "details": { "field": "ioc.value", "reason": "invalid_format" },
    "retry_after": null
  }
}
```

- HTTP status codes follow RFC 7807-ish semantics.
- `request_id` echoed in logs and traces for support.
- Standard codes: `unauthorized`, `forbidden`, `rate_limited`, `ioc_invalid`, `not_found`,
  `conflict`, `provider_unavailable`, `internal_error`, `validation_error`, `payload_too_large`,
  `timeout`.

## 12.9 Request/Response Conventions

- JSON: UTF-8, `Content-Type: application/json`.
- Timestamps: RFC 3339 UTC (`2026-08-02T13:45:00Z`).
- IDs: UUIDv7 (time-ordered) for entities; ULID for request IDs.
- Request size limit: 1 MB default (10 MB for bulk submit); configurable.
- Timeout: 30 s default for sync; configurable per endpoint.
- Idempotency: `Idempotency-Key` header supported on `POST /enrich`, `POST /enrich/bulk`,
  `POST /exports`.

## 12.10 GraphQL

- Single endpoint `/graphql`; schema generated from the same OpenAPI/proto sources where possible.
- Field-level authorization via OPA.
- Query complexity limits (depth ≤ 7, complexity score ≤ 1000) to prevent abuse.
- Subscriptions over WebSocket for live job progress and provider health.

## 12.11 gRPC (internal + future public)

- Internal services defined in `proto/projectt/v1/*.proto`; managed with `buf`.
- Public gRPC (Phase 3) mirrors REST resources with streaming variants for bulk enrichment.
- `buf` breaking-change checks in CI prevent incompatible changes.

## 12.12 OpenAPI & Documentation

- OpenAPI 3.1 generated from code (`oapi-codegen`); served at `/openapi.json` and
  `/api/v1/docs` (Swagger UI / Redoc).
- Every operation has examples, error codes, and auth requirements.
- A "try it" playground is available in the API docs (with a sandbox token).

## 12.13 Webhooks (Phase 2+)

- `POST /api/v1/webhooks` (admin) to register webhooks for events (`enrich.completed`,
  `correlation.updated`, `provider.unhealthy`, `job.completed`).
- Signed payloads (HMAC-SHA256) with `X-ProjectT-Signature`; retries with backoff.

## 12.14 SDKs (planned)

- Go, Python, TypeScript SDKs generated from OpenAPI/proto.
- Community SDKs welcome; listed in docs.

---

Next: [Security Architecture](./13-security-architecture.md)
