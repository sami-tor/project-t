# 03 — High-Level Architecture

This document describes the end-to-end topology of Project-T: every top-level component, its
responsibilities, and the data flow between them. Per-service deep dives live in
[Detailed Component Architecture](./04-detailed-component-architecture.md).

## 3.1 Architectural Style

Project-T is a **modular monorepo of independently deployable microservices** communicating over
**gRPC** internally and exposing **REST + GraphQL** externally. The architecture follows:

- **12-factor** configuration and externalized state.
- **CQRS-lite**: read paths (search, graph traversal) hit OpenSearch/Postgres replicas; write paths
  (enrichment, evidence ingestion) go through workers and the event backbone.
- **Event-driven fan-out**: enrichment requests are published to NATS JetStream; workers consume,
  call providers, normalize, score, correlate, and persist.
- **Cache-first serving**: the API serves cached normalized results when fresh; misses trigger
  enrichment.
- **AI as a bounded subsystem**: the AI layer is reached only through the AI Gateway gRPC contract;
  the data plane never imports AI SDKs.

## 3.2 Topology Diagram (textual)

```
                          ┌──────────────────────────────────────────────┐
                          │                   Clients                     │
                          │  Web UI · API clients · SIEM/EDR · Feed peers │
                          └───────────────┬──────────────────────────────┘
                                          │ HTTPS (TLS 1.2+)
                                          ▼
                          ┌──────────────────────────────────────────────┐
                          │              Edge (optional)                  │
                          │       CDN · WAF · DDoS protection              │
                          └───────────────┬──────────────────────────────┘
                                          ▼
                          ┌──────────────────────────────────────────────┐
                          │               API Gateway                     │
                          │  AuthN (OIDC/JWT/API key) · AuthZ (OPA)       │
                          │  Rate limit · Validation · Versioning         │
                          │  REST · GraphQL · WebSocket/SSE               │
                          └──────┬───────────────┬───────────────┬───────┘
                                 │               │               │
                  ┌──────────────▼───┐   ┌───────▼────────┐   ┌──▼──────────────┐
                  │   Enrichment      │   │   Search &     │   │   Admin &       │
                  │   Coordinator     │   │   Graph API    │   │   Jobs API      │
                  │   (Go)            │   │   (Go)         │   │   (Go)          │
                  └──────┬────────────┘   └───────┬────────┘   └──┬──────────────┘
                         │                        │               │
                         │ publish IOC            │ read          │ submit bulk job
                         ▼                        ▼               ▼
                ┌────────────────────┐   ┌────────────────┐  ┌──────────────────┐
                │  NATS JetStream     │   │  OpenSearch    │  │  Jobs Store (PG) │
                │  (enrich.requests)  │   │  + Postgres RO │  │  + Object Store  │
                └────────┬───────────┘   └────────────────┘  └──────────────────┘
                         │ consume
                         ▼
                ┌────────────────────────────────────────────────────┐
                │                  Enrichment Workers (Go)            │
                │  (N consumers, autoscaled)                          │
                │                                                     │
                │  ┌────────────┐  ┌──────────────┐  ┌──────────────┐ │
                │  │ Provider   │→ │ Normalizer   │→ │ Scoring      │ │
                │  │ Engine     │  │ Engine       │  │ Engine       │ │
                │  └────────────┘  └──────────────┘  └──────────────┘ │
                │        │                │                │           │
                │        ▼                ▼                ▼           │
                │  ┌──────────────────────────────────────────────┐   │
                │  │       Correlation Engine (Go + AGE)           │   │
                │  └──────────────────────────────────────────────┘   │
                │        │                                            │
                │        ▼                                            │
                │  ┌────────────┐  ┌──────────────┐  ┌──────────────┐ │
                │  │ AI Gateway │  │ Cache (Redis)│  │ Persistence  │ │
                │  │ (gRPC)     │  │              │  │ (PG+TS+OS+S3)│ │
                │  └─────┬──────┘  └──────────────┘  └──────────────┘ │
                └────────┼───────────────────────────────────────────┘
                         ▼
                ┌────────────────────────────────────────────────────┐
                │                  AI Layer (Python)                  │
                │   AI Gateway · Orchestrator · Agents · Model GW     │
                │   Memory (Vector/Structured) · Eval Harness         │
                └────────────────────────────────────────────────────┘

  Cross-cutting: Vault (secrets) · Linkerd (mTLS) · OPA (policy) · Prometheus/Loki/Tempo/Grafana
                 · Sigstore/SBOM · Argo CD · Terraform
```

## 3.3 Component Responsibilities (summary)

### 3.3.1 Frontend (Web UI + BFF)
- Analyst dashboard: search, IOC detail, evidence, correlation graph, reports, jobs, providers,
  AI agent status, admin.
- BFF (TypeScript) aggregates REST/GraphQL and provides WebSocket/SSE for live updates.

### 3.3.2 API Gateway
- Single public entry point. Terminates TLS. Performs OIDC/JWT/API-key authentication, OPA-based
  authorization, rate limiting, request size limits, input validation, API versioning, and routing
  to internal services. Exposes REST (`/api/v1`) and GraphQL (`/graphql`).

### 3.3.3 Authentication & Authorization
- OIDC/JWT for users; API keys (Argon2id-hashed) for programmatic clients; mTLS + SPIFFE for
  service-to-service; OPA/Rego for RBAC/ABAC policy; Vault for secrets.

### 3.3.4 Enrichment Coordinator
- Receives enrichment requests from the gateway. Decides synchronous (cache hit / fast path) vs
  asynchronous (publish to queue) handling. Tracks request lifecycle and deduplicates in-flight
  requests for the same IOC.

### 3.3.5 Search & Graph API
- Read-optimized service over OpenSearch (full-text + vector) and Postgres/AGE (graph traversal).
  Powers search, filtering, pivoting, and relationship expansion.

### 3.3.6 Admin & Jobs API
- Manages providers, plugins, AI agents, policies, bulk jobs, tenants, users/roles, and exports.
- Submits and tracks bulk enrichment jobs (durable, resumable).

### 3.3.7 NATS JetStream (Event Backbone)
- Durable streams: `enrich.requests`, `evidence.written`, `correlation.updated`, `audit.events`,
  `provider.health`. At-least-once delivery with ack/redelivery; consumers autoscale.

### 3.3.8 Enrichment Workers (Go)
- The core data-plane workhorse. Per request: fan out to providers (parallel, with per-provider
  timeouts/circuit breakers), normalize, deduplicate, score, correlate, persist, publish events,
  and invoke the AI Gateway for agent analysis.

### 3.3.9 Provider Engine
- Loads, isolates, and runs provider plugins (HashiCorp `go-plugin` gRPC subtype). Handles
  capability detection, health, rate limiting, retries, credential injection from Vault, and
  response caching. Hot-swappable without worker restart.

### 3.3.10 Normalization Engine
- Maps every provider response into the universal schema (see
  [Normalization Engine](./08-normalization-engine.md)). Merges evidence, deduplicates, assigns
  source confidence, and writes historical time-series records.

### 3.3.11 Risk Scoring Engine
- Computes threat, confidence, reputation, and evidence scores from normalized evidence using a
  transparent weighted model with full evidence breakdown (see
  [Risk Scoring Engine](./09-risk-scoring-engine.md)).

### 3.3.12 Correlation Engine
- Discovers and stores relationships across IOCs, infrastructure, actors, campaigns, malware, and
  ATT&CK (see [Correlation Engine](./10-correlation-engine.md)). Uses Postgres/AGE for graph
  storage and OpenSearch for traversal.

### 3.3.13 AI Gateway (gRPC boundary)
- The only entry point from the data plane to the AI layer. Enforces the agent contract, request
  budgets, timeouts, and tracing. The data plane never imports AI SDKs.

### 3.3.14 AI Layer (Python)
- Orchestrator + agents + model gateway + memory (vector/structured) + eval harness. See
  [AI Architecture](./05-ai-architecture.md) and [AI Orchestrator](./06-ai-orchestrator.md).

### 3.3.15 Cache (Redis)
- Normalized result cache (TTL by IOC type), provider response cache, rate-limit token buckets,
  in-flight dedup, pub/sub for invalidation, and short-lived AI context caching.

### 3.3.16 Database (PostgreSQL + TimescaleDB)
- Primary OLTP for IOCs, evidence metadata, relationships, jobs, tenants, users, audit.
- TimescaleDB hypertables for evidence history and reputation trends.

### 3.3.17 Search (OpenSearch)
- Full-text and vector search over IOCs, evidence, relationships, and reports. Powers the analyst
  search experience and graph pivoting.

### 3.3.18 Object Storage (S3-compatible)
- Raw provider payloads (for audit/replay), generated reports, SBOMs, exports, and AI artifacts.

### 3.3.19 Scheduler
- Cron-style scheduler for: provider polling, reputation recomputation, score refresh, cache
  warming, retention/archival, and AI eval runs. Backed by Postgres + NATS.

### 3.3.20 Observability
- Prometheus (metrics), Loki (logs), Tempo (traces), Grafana (dashboards), Alertmanager + on-call,
  Sloth (SLOs/error budgets). See [Observability](./15-observability.md).

### 3.3.21 Logging
- Structured `slog` JSON from all Go services; OpenTelemetry log correlation; Loki aggregation;
  tamper-resistant audit log stream (append-only, hashed chain) stored in WORM object storage.

### 3.3.22 Admin Dashboard
- Frontend surface for providers, plugins, agents, jobs, policies, users/roles, tenants, health,
  and audit. Backed by the Admin & Jobs API.

## 3.4 End-to-End Enrichment Flow

1. Client calls `POST /api/v1/enrich` with an IOC (or submits a bulk job).
2. Gateway authenticates, authorizes (OPA), validates, rate-limits, and routes to the Enrichment
   Coordinator.
3. Coordinator checks Redis for a fresh normalized result:
   - **Hit (fresh):** returns immediately (synchronous path).
   - **Miss / stale:** publishes an `enrich.requests` message and either:
     - waits (synchronous wait mode, bounded by timeout) for the worker result via a reply subject,
       or
     - returns a job/IOC tracking ID (async mode).
4. An Enrichment Worker consumes the message, deduplicates in-flight, and fans out to all
   applicable providers via the Provider Engine (parallel, per-provider timeouts/circuit breakers).
5. The Normalization Engine maps each provider response to the universal schema; evidence is
   merged, deduplicated, and assigned source confidence.
6. The Risk Scoring Engine computes threat/confidence/reputation/evidence scores with full
   evidence breakdown.
7. The Correlation Engine discovers and persists relationships; emits `correlation.updated`.
8. The worker persists to Postgres/Timescale/OpenSearch/S3 and writes the normalized result to
   Redis.
9. The worker invokes the AI Gateway; the AI Orchestrator runs the relevant agents (classification,
   correlation, scoring review, ATT&CK mapping, false-positive reduction, summary, report) and
   returns structured conclusions + a natural-language summary.
10. The worker persists AI conclusions and publishes `evidence.written` / `audit.events`.
11. The Coordinator returns the full enriched, scored, correlated, AI-analyzed result to the client
    (synchronous) or makes it available via the Jobs API / WebSocket (async).

## 3.5 Synchronous vs Asynchronous Modes

| Mode | Use case | Behavior |
|---|---|---|
| `sync` | Single IOC, interactive analyst query | Coordinator waits (bounded timeout) for worker result via NATS reply subject; falls back to a tracking ID on timeout. |
| `async` | Bulk jobs, SIEM backfill | Returns job ID immediately; client polls Jobs API or subscribes via WebSocket/SSE. |
| `stream` | Live enrichment pipelines | SSE/WebSocket stream of results as workers complete. |

## 3.6 Cross-Cutting Concerns

- **mTLS** between all services via Linkerd (no app-level TLS for internal traffic).
- **Tracing** via OpenTelemetry; every external request carries a trace context propagated through
  NATS headers to workers and the AI layer.
- **Policy** via OPA sidecars/HTTP; every privileged action checked against Rego policies.
- **Secrets** injected from Vault via the External Secrets Operator; never in env or images.
- **Audit** every data-access and privileged action emits an `audit.events` record.

---

Next: [Detailed Component Architecture](./04-detailed-component-architecture.md)
