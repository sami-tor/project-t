# 04 — Detailed Component Architecture

This document describes each service independently: responsibilities, inputs, outputs, internal
logic, dependencies, scaling strategy, and failure handling. Services are grouped by plane.

---

## 4.1 Frontend (Web UI + BFF)

**Responsibilities**
- Render the analyst experience: global search, IOC detail (evidence, scoring, correlation graph,
  AI summary, reports), bulk jobs, provider/agent/admin consoles, audit viewer.
- Aggregate REST + GraphQL from the gateway; expose WebSocket/SSE for live job progress and
  provider health.
- Enforce client-side RBAC visibility (server is source of truth).

**Inputs**
- User interactions; OIDC token from IdP; gateway API responses; WebSocket/SSE streams.

**Outputs**
- Rendered UI; BFF-mediated API calls to the gateway.

**Internal logic**
- TanStack Query cache with stale-while-revalidate; optimistic UI for non-destructive actions.
- BFF holds no business state; it composes gateway calls and shapes payloads for the UI.
- Cytoscape.js graph for correlation; Recharts/visx for reputation trends.

**Dependencies**
- API Gateway, OIDC IdP, CDN/WAF (optional).

**Scaling strategy**
- Stateless BFF behind a load balancer; horizontal autoscale on RPS.
- Static UI assets served via CDN.

**Failure handling**
- Graceful degradation: show cached data with a "stale" banner when the gateway is slow.
- BFF circuit-breaks per gateway endpoint; surfaces partial failures clearly.

---

## 4.2 API Gateway

**Responsibilities**
- Terminate TLS; authenticate (OIDC/JWT/API key); authorize (OPA); validate; rate-limit; version;
  route; emit access logs and metrics; enforce request size limits and timeouts.

**Inputs**
- HTTPS requests to `/api/v1/*`, `/graphql`, `/ws`, `/healthz`, `/readyz`.

**Outputs**
- gRPC calls to internal services (Enrichment Coordinator, Search & Graph API, Admin & Jobs API).
- Standardized JSON error envelopes (see [API Design](./12-api-design.md)).

**Internal logic**
- Middleware chain: TLS → request ID → access log → authN → authZ (OPA) → rate limit → size limit
  → validation → routing → timeout → response.
- JWT validated via JWKS cached from IdP; JTI revocation checked against a Redis set.
- API keys validated against Argon2id hashes in Postgres with cache-aside in Redis.
- GraphQL via a single field-level authorization gateway delegating to OPA.

**Dependencies**
- OIDC IdP (JWKS), OPA sidecar, Redis (rate limit + revocation), internal services.

**Scaling strategy**
- Stateless; horizontal autoscale on CPU/RPS; behind a cloud LB or ingress.

**Failure handling**
- OPA/Redis degradation → fail-closed for writes, fail-open with cached policy for reads (configurable).
- IdP unreachable → reject new tokens; continue serving unexpired cached JWKS until TTL.

---

## 4.3 Enrichment Coordinator

**Responsibilities**
- Receive enrichment requests; decide sync/async/stream; deduplicate in-flight requests; track
  lifecycle; return results or tracking IDs.

**Inputs**
- gRPC `EnrichRequest { ioc, mode, options }` from the gateway.

**Outputs**
- gRPC `EnrichResponse` (sync) or `EnrichJobRef` (async); publishes `enrich.requests` to NATS.

**Internal logic**
- Cache check in Redis (keyed by IOC + options hash + freshness policy).
- In-flight dedup: if an `enrich.requests` for the same key exists within TTL, attach to the
  existing reply subject rather than publishing a new request.
- Sync mode: publish with a unique reply subject; wait with a bounded timeout; on timeout return a
  tracking ID and let the client poll/subscribe.
- Async mode: publish and return job ID immediately.

**Dependencies**
- Redis, NATS JetStream, Jobs store (Postgres).

**Scaling strategy**
- Stateless; horizontal autoscale on RPS.

**Failure handling**
- NATS unavailable → 503 with retry-after; does not accept new sync requests.
- Worker timeout → return tracking ID; client retries via Jobs API.

---

## 4.4 Search & Graph API

**Responsibilities**
- Read-only search, filter, pivot, and graph traversal over IOCs, evidence, relationships, reports.

**Inputs**
- gRPC `SearchRequest`, `GraphTraversalRequest` from the gateway.

**Outputs**
- Paginated search results; graph subgraphs; aggregations.

**Internal logic**
- OpenSearch for full-text + vector + aggregations.
- Postgres/AGE for graph traversal (Cypher) for multi-hop relationship expansion.
- Result post-processing: merge with Postgres for authoritative metadata; apply RBAC filtering.

**Dependencies**
- OpenSearch, Postgres read replica, AGE extension.

**Scaling strategy**
- Stateless; horizontal autoscale; reads hit OpenSearch/replica.

**Failure handling**
- OpenSearch down → degrade to Postgres-only search with reduced relevance; surface a banner.
- Timeout on traversal → return partial subgraph with `truncated=true`.

---

## 4.5 Admin & Jobs API

**Responsibilities**
- CRUD for providers, plugins, AI agents, policies, tenants, users/roles; bulk job submission and
  tracking; exports; audit queries.

**Inputs**
- gRPC admin calls from the gateway (admin scope only).

**Outputs**
- Job records, provider/agent configs, audit records, export artifacts.

**Internal logic**
- Bulk jobs split into batches and published to `enrich.requests` with a shared job ID; progress
  tracked in Postgres and streamed via NATS to WebSocket subscribers.
- Exports streamed to S3 and served via pre-signed URLs.

**Dependencies**
- Postgres, NATS, S3, Vault (for provider credential management).

**Scaling strategy**
- Stateless; horizontal autoscale; long-running exports handled by a dedicated export worker pool.

**Failure handling**
- Job batches are individually retried; partial completion is visible and resumable.
- Export failures leave no partial artifact (atomic rename on S3).

---

## 4.6 Enrichment Workers (Go)

**Responsibilities**
- Consume `enrich.requests`; orchestrate provider fan-out, normalization, scoring, correlation,
  persistence, AI invocation, caching, and event publication.

**Inputs**
- `enrich.requests` messages from NATS.

**Outputs**
- Persisted normalized results, scores, relationships, AI conclusions; `evidence.written`,
  `correlation.updated`, `audit.events` events; reply subject response.

**Internal logic (per request)**
1. Parse + validate IOC (Rust parser service for complex types).
2. Resolve applicable providers via capability detection + tenant policy + provider health.
3. Fan out to providers in parallel via the Provider Engine (per-provider timeout, circuit breaker,
   bulkhead).
4. Normalize each response; merge evidence; deduplicate; assign source confidence.
5. Score (threat/confidence/reputation/evidence) with evidence breakdown.
6. Correlate; persist relationships; emit `correlation.updated`.
7. Persist to Postgres/Timescale/OpenSearch/S3; write normalized result to Redis.
8. Invoke AI Gateway for agent analysis; persist AI conclusions.
9. Publish `evidence.written` + `audit.events`; reply on the subject.

**Dependencies**
- Provider Engine, Normalization Engine, Scoring Engine, Correlation Engine, AI Gateway, Redis,
  Postgres, Timescale, OpenSearch, S3, NATS.

**Scaling strategy**
- Horizontal autoscale on queue depth (KEDA); consumer groups partitioned by IOC type for cache
  affinity.

**Failure handling**
- Per-provider failures do not fail the request; partial results returned with degraded confidence.
- Worker crash → NATS redelivers (at-least-once); idempotent persistence keyed by request ID.
- AI Gateway timeout → return result without AI conclusions; mark `ai_pending=true`; a follow-up
  worker completes AI asynchronously.

---

## 4.7 Provider Engine

**Responsibilities**
- Load, isolate, run, and supervise provider plugins; capability detection; health tracking; rate
  limiting; retries; credential injection; response caching.

**Inputs**
- `ProviderQuery { ioc, capabilities, tenant }` from workers; provider configs from Admin API.

**Outputs**
- `ProviderResult { raw, normalized_hint, source_meta, latency, status }`.

**Internal logic**
- Plugins are HashiCorp `go-plugin` gRPC subtypes running as isolated child processes; each plugin
  exposes `Capabilities()`, `Query()`, `Health()`.
- A registry maps IOC type → capable providers; tenant policy filters the set.
- Per-provider token-bucket rate limiter in Redis; per-provider circuit breaker (`failsafe-go`).
- Credentials injected from Vault at plugin start; never logged.
- Response cache in Redis keyed by provider + IOC + version; TTL per provider.

**Dependencies**
- Vault, Redis, plugin binaries (signed), Admin API.

**Scaling strategy**
- Workers host plugin processes; plugin pool sized per worker; autoscale workers.

**Failure handling**
- Plugin crash → supervisor restarts it; circuit breaker trips after N failures; provider marked
  unhealthy; excluded from fan-out until healthy.
- Hot-swap: new plugin version registered → rolling reload without worker restart.

---

## 4.8 Normalization Engine

**Responsibilities**
- Map provider responses to the universal schema; merge evidence; deduplicate; assign source
  confidence; write historical time-series records.

**Inputs**
- `ProviderResult` set for one IOC.

**Outputs**
- `NormalizedRecord` (universal schema) + `Evidence[]` (time-series).

**Internal logic**
- Per-provider mapper functions (declared in provider manifests) transform raw responses into the
  universal schema.
- Evidence merging: same fact from multiple sources → merged with provenance list and source
  confidence weights.
- Deduplication: canonicalization of domains (Punycode), IPs (canonical form), URLs (normalized),
  hashes (lowercase).
- Source confidence: per-provider base confidence × recency factor × agreement factor.

**Dependencies**
- Rust parser service (canonicalization), Postgres/Timescale.

**Scaling strategy**
- In-process within workers; scales with workers.

**Failure handling**
- Mapper errors → quarantine raw payload to S3; emit `audit.events`; continue with other providers.

---

## 4.9 Risk Scoring Engine

**Responsibilities**
- Compute threat, confidence, reputation, and evidence scores with full evidence breakdown.

**Inputs**
- `NormalizedRecord` + `Evidence[]` + relationship context.

**Outputs**
- `Score { threat, confidence, reputation, evidence, breakdown[] }`.

**Internal logic**
- Weighted model: weights per evidence type and per source class; configurable via policy.
- Confidence score reflects source agreement, recency, and coverage.
- Reputation score incorporates historical trend (Timescale) and relationship reputation.
- False-positive reduction: allowlist/denylist policies, known-benign infrastructure, CDN/cloud
  ranges, sinkholed IPs.

**Dependencies**
- Policy (OPA), Timescale (history), Correlation Engine (relationship context).

**Scaling strategy**
- In-process within workers; CPU-light.

**Failure handling**
- Missing history → lower confidence; never fail the request.

---

## 4.10 Correlation Engine

**Responsibilities**
- Discover and persist relationships across IOCs, infrastructure, actors, campaigns, malware,
  ATT&CK.

**Inputs**
- `NormalizedRecord` + `Evidence[]`.

**Outputs**
- Relationship edges in Postgres/AGE; `correlation.updated` events.

**Internal logic**
- Rule-based extractors (domain→IP, IP→ASN, cert→domain, hash→malware family, email→actor,
  IOC→campaign, IOC→ATT&CK) plus graph-based inference.
- Confidence per edge derived from source confidence and corroboration.
- Bidirectional edges; idempotent upserts.

**Dependencies**
- Postgres/AGE, OpenSearch, knowledge bases (ATT&CK, malware family DB).

**Scaling strategy**
- In-process within workers; heavy traversals offloaded to Search & Graph API.

**Failure handling**
- Extractor errors → log + continue; never block enrichment.

---

## 4.11 AI Gateway (gRPC boundary)

**Responsibilities**
- The only entry point from the data plane to the AI layer; enforce agent contract, budgets,
  timeouts, tracing.

**Inputs**
- gRPC `AIAnalyzeRequest { ioc, normalized, scores, relationships, options }` from workers.

**Outputs**
- gRPC `AIAnalyzeResponse { agent_results[], summary, report, tokens, latency }`.

**Internal logic**
- Validates request schema; enforces per-tenant token/credit budgets; routes to the AI
  Orchestrator; propagates trace context.

**Dependencies**
- AI Orchestrator (Python), Redis (budget counters), OPA (policy).

**Scaling strategy**
- Stateless Go sidecar per worker pod (or shared deployment); autoscale on RPS.

**Failure handling**
- Timeout → return `ai_pending`; orchestrator completes asynchronously and writes conclusions.
- Budget exceeded → return `ai_skipped` with reason.

---

## 4.12 AI Layer (Python)

See [AI Architecture](./05-ai-architecture.md) and [AI Orchestrator](./06-ai-orchestrator.md) for
the full design. Summary:

- **AI Gateway service (FastAPI + gRPC)** receives requests.
- **Orchestrator (LangGraph)** runs the agent graph.
- **Agents** (classification, threat intel, correlation, risk, summary, recommendation, ATT&CK,
  false-positive reduction, validation, threat actor, campaign, relationship, provider health,
  confidence, NL report, memory, learning, research, plugin suggestion, documentation, QA).
- **Model Gateway (LiteLLM)** abstracts local (vLLM/Ollama) and hosted LLMs.
- **Memory** (vector via pgvector, structured via Postgres, short-term via Redis).
- **Eval harness** (promptfoo + golden set) for regression.

**Scaling strategy**
- Horizontal autoscale on GPU/CPU; model runtime on dedicated node pool; stateless orchestrator
  with externalized memory.

**Failure handling**
- Model timeout → fallback to a smaller/local model or skip agent with `degraded` flag.
- Agent exception → orchestrator catches, logs, continues other agents.

---

## 4.13 Cache (Redis)

**Responsibilities**
- Normalized result cache, provider response cache, rate-limit tokens, in-flight dedup, pub/sub
  invalidation, AI context cache.

**Inputs/Outputs**
- Standard Redis commands; pub/sub channels.

**Scaling strategy**
- Redis Cluster with hash-slot sharding; persistence AOF + RDB; replicas for reads.

**Failure handling**
- Cache miss is never fatal; cache unavailability degrades latency, not correctness.
- Circuit breaker around Redis; workers continue without cache if Redis is down.

---

## 4.14 Database (PostgreSQL + TimescaleDB)

**Responsibilities**
- Authoritative OLTP store: IOCs, evidence metadata, relationships, jobs, tenants, users, roles,
  audit metadata. TimescaleDB hypertables for evidence history and reputation trends.

**Scaling strategy**
- Primary + synchronous replica for HA; read replicas for search/graph reads; partitioning by time
  for hypertables; partitioning by IOC type for large tables.

**Failure handling**
- Automatic failover (Patroni or cloud-managed); WAL archiving to S3; PITR.

---

## 4.15 Search (OpenSearch)

**Responsibilities**
- Full-text, vector (k-NN), and aggregation queries over IOCs, evidence, relationships, reports.

**Scaling strategy**
- Sharded by IOC type; replica shards for HA; dedicated data nodes for large clusters.

**Failure handling**
- Cluster yellow/red alerts; degrade to Postgres-only search when unavailable.

---

## 4.16 Object Storage (S3-compatible)

**Responsibilities**
- Raw provider payloads, reports, SBOMs, exports, AI artifacts, audit WORM logs.

**Scaling strategy**
- Infinite scale; lifecycle policies to cheaper tiers; versioning enabled.

**Failure handling**
- Cross-region replication; integrity verified via checksums; retry with backoff.

---

## 4.17 Scheduler

**Responsibilities**
- Cron-style scheduling for provider polling, reputation recomputation, score refresh, cache
  warming, retention/archival, AI eval runs.

**Internal logic**
- Postgres-backed cron table; leader election (only one scheduler instance active); publishes
  scheduled jobs to NATS.

**Scaling strategy**
- Active/passive; leader-elected; horizontally safe (only leader fires).

**Failure handling**
- Missed schedules detected on leader failover; configurable catch-up policy.

---

## 4.18 Observability Stack

- **Prometheus** scrapes all services; **Loki** ingests structured logs; **Tempo** stores traces;
  **Grafana** dashboards; **Alertmanager** + on-call; **Sloth** SLOs. See
  [Observability](./15-observability.md).

---

## 4.19 Admin Dashboard

- Frontend surface backed by the Admin & Jobs API. See Frontend (4.1) and Admin & Jobs API (4.5).

---

Next: [AI Architecture](./05-ai-architecture.md)
