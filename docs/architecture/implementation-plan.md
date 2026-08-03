# Implementation Plan — Project-T

> **Status:** DRAFT — awaiting review. No code has been written.
> **Source of truth:** `docs/00`–`docs/23`. This plan implements the documented architecture
> faithfully. Where the build prompt and the docs disagree, the docs win (flagged below).

This plan maps every architecture document to concrete implementation tasks, estimates
dependencies and build order, and defines a per-phase milestone checklist. It follows the
18-phase implementation order specified by the lead engineering team, with dependency-driven
adjustments called out explicitly.

---

## 1. Pre-Implementation Blockers & Conflicts (MUST RESOLVE FIRST)

Three issues block Phase 1. None require redesigning the architecture; they require decisions
or environment setup.

### 1.1 Conflict: Next.js (build prompt) vs React + Vite (docs)

- **Build prompt (TypeScript responsibilities / Phase 13):** lists **Next.js**.
- **Docs `02-technology-stack.md` §2.2.1:** UI framework = **React 18 + TypeScript**; build tool =
  **Vite**; state = TanStack Query + Zustand; routing = TanStack Router; UI = shadcn/ui + Radix +
  Tailwind. **Next.js is not in the documented stack.**
- **Docs `17-repository-structure.md`:** `web/` = "React + TS frontend".
- **Docs `21-engineering-decisions.md` §21.1:** TS adopted for "frontend + BFF" with the
  "TS ecosystem (React, TanStack, Vite, Hono)".

**Per the rule (docs are the single source of truth), the implementation will use React + Vite +
TanStack + Tailwind, NOT Next.js.** This is flagged for explicit confirmation. If Next.js is
intended, the docs must be updated first via an ADR — I will not silently deviate.

### 1.2 Blocker: Missing toolchains

Read-only checks on this Windows machine show:

| Tool | Status | Required for |
|---|---|---|
| git | present (2.55) | all phases |
| node | present (v25.2.1) | frontend (Phase 13), BFF |
| python | present (3.13.7) | AI layer (Phase 10/11) |
| **go** | **MISSING** | **entire data plane (Phases 1–12, 14–18)** — critical |
| **rustc / cargo** | **MISSING** | parsers (Phase 6) |
| **uv** | **MISSING** | Python AI tooling (Phase 10) |
| **pnpm** | **MISSING** | frontend package manager (Phase 13) |
| **docker** | **MISSING** | containerization, Compose dev env (Phase 1, 15) |
| **buf** | **MISSING** | proto/OpenAPI codegen — contracts are the source of truth (Phase 1) |
| golangci-lint, cosign, syft, helm, terraform, kubectl | MISSING | CI/security/deploy (later phases) |

**Go and buf are hard blockers for Phase 1** (the data plane is Go; `api/` contracts are managed
with buf). Docker is needed for the Compose dev environment and Phase 15. Rust is needed by
Phase 6. Installing these on your machine is a side-effecting action I will not take without
confirmation.

### 1.3 Blocker: npm blocked by PowerShell execution policy

`npm` is installed but cannot run: "running scripts is disabled on this system"
(ExecutionPolicyRestricted). This blocks all JS tooling. Resolution options: set execution policy
for the current user (`Set-ExecutionPolicy -Scope CurrentUser RemoteSigned`) or use `pnpm`/`npx`
via a bypass. This is a config change on your machine — needs your approval.

### 1.4 Dependency note: Phase 3 (Auth) depends on Phase 4 (DB)

The build prompt orders Auth (Phase 3) before Database (Phase 4). Auth persistence (API keys in
`api_keys`, RBAC in `roles`/`role_bindings`, users) requires the DB. JWT/OIDC verification and OPA
authorization middleware do **not** require DB.

**Proposed handling (no reorder needed):** split Phase 3 into
- **3a — Auth middleware + JWT/OIDC verification + OPA authorization** (no DB; uses JWKS + in-memory
  policy cache), then
- **3b — API key + RBAC persistence** (after Phase 4 DB lands).

Alternatively, swap Phase 3 and Phase 4 so DB precedes Auth. I recommend the split (3a/3b) to keep
the prompt's ordering while respecting the dependency. **Awaiting confirmation.**

---

## 2. Document → Implementation Task Mapping

| Doc | Maps to | Primary phase(s) |
|---|---|---|
| 00 Executive Summary | Context; non-functional targets | (acceptance criteria across all) |
| 01 System Objectives | F/NF/P/R/S/D goals → test targets & SLOs | 1, 14, 17 |
| 02 Technology Stack | Toolchain setup; per-layer dependency choices | 1, 2 |
| 03 High-Level Architecture | Service skeletons; topology; Compose | 1, 15 |
| 04 Detailed Component Architecture | Per-service implementation | 3–12 |
| 05 AI Architecture (21 agents) | Each agent = a module with input/output/confidence/reasoning/health | 10 |
| 06 AI Orchestrator | DAG runtime, memory, consensus | 11 |
| 07 Provider Architecture | Provider SDK, plugin loader, lifecycle | 5 |
| 08 Normalization Engine | Universal schema, mappers, evidence merge | 6 |
| 09 Risk Scoring Engine | Threat/confidence/reputation/evidence + breakdown | 9 |
| 10 Correlation Engine | Graph nodes/edges, extractors, clustering | 8 |
| 11 Database Design | Migrations, indexes, repos, partitioning | 4 |
| 12 API Design | REST/GraphQL/streaming/versioning/errors | 12 |
| 13 Security Architecture | Hardening (mTLS, Vault, SBOM, audit, etc.) | 3, 16 (+ cross-cutting) |
| 14 Performance Architecture | Caching, pooling, concurrency, throughput | 4, 18 (+ cross-cutting) |
| 15 Observability | Metrics/logs/traces/SLO/alerts | 2, 14 |
| 16 Deployment | Docker/Compose/K8s/Helm/prod config | 1, 15 |
| 17 Repository Structure | Monorepo folder layout | 1 |
| 18 Documentation Structure | Docs site skeleton + per-package docs | 1 (+ ongoing) |
| 19 Testing Strategy | Unit/integration/load/security/AI/E2E | 17 (+ per-phase) |
| 20 Roadmap | Milestone sequencing (aligns with 18 phases) | all |
| 21 Engineering Decisions | ADRs | 1 (+ ongoing) |
| 22 Portfolio Review | Priority improvements folded in (idempotency doc P1, eval targets P10, etc.) | 1, 10, 16 |
| 23 Final Deliverables | Implementation readiness checklist | (final acceptance) |

---

## 3. Dependency Graph (build order)

```
Phase 1  Bootstrap (toolchain, repo, CI, contracts skeleton)
   │
   ▼
Phase 2  Shared Go libs (config, logging, metrics, tracing, errors, DI, validation)
   │
   ├─► Phase 3a  Auth middleware + JWT/OIDC + OPA (no DB)
   │
   ▼
Phase 4  Database (migrations, indexes, repos, pooling, Redis cache)
   │
   ├─► Phase 3b  API key + RBAC persistence (closes Phase 3)
   │
   ▼
Phase 5  Provider SDK + plugin loader + lifecycle (go-plugin gRPC)
   │
   ▼
Phase 6  IOC Detection Engine (Rust parsers + Go validation/classification/normalization)
   │
   ├─► Phase 7  Provider implementations (5 seed + mock + conformance suite)
   │
   ▼
Phase 8  Correlation Engine (entities, edges, extractors, clustering)  [needs Phase 4 + 6]
   │
   ▼
Phase 9  Risk Scoring Engine (threat/confidence/reputation/evidence + breakdown)  [needs 6 + 8]
   │
   ▼
Phase 10 AI Platform — 21 agents (Python, each independently testable)  [needs 6 + 8 + 9 + 4]
   │
   ▼
Phase 11 AI Orchestrator (DAG, parallelism, retries, consensus, memory)  [needs 10]
   │
   ▼
Phase 12 REST + GraphQL + streaming API (gateway/coordinator/search/admin wired)  [needs 3 + 4 + 5..11]
   │
   ├─► Phase 13 Frontend (React+Vite+Tailwind dashboards)  [needs 12]
   │
   ▼
Phase 14 Observability (Prometheus/Loki/Tempo/Grafana/Sloth/alerts)  [foundations in 2]
   │
   ▼
Phase 15 Deployment (Docker/Compose/K8s/Helm/prod config)  [needs all buildable]
   │
   ▼
Phase 16 Security Hardening (mTLS, Vault, SBOM, signing, audit chain, RLS, hardening)  [cross-cutting, finalized here]
   │
   ▼
Phase 17 Testing (unit/integration/load/security/provider/AI/E2E + golden set)  [per-phase unit tests from P1]
   │
   ▼
Phase 18 Optimization (benchmarks, profiling, allocation/latency/query tuning)
```

**Key dependency facts:**
- Phase 1 is blocked by §1.2/§1.3 (toolchains + npm policy).
- Phase 3 cannot fully complete until Phase 4 (DB) → split into 3a/3b (§1.4).
- Phase 7 (providers) needs Phase 5 (SDK) + Phase 6 (normalization mapper reference).
- Phase 9 needs Phase 8 (relationship signals) + Phase 4 (Timescale history).
- Phase 10 needs grounding inputs from 6/8/9 + memory tables/pgvector from Phase 4.
- Phase 13 needs Phase 12 (API surface).
- Observability (14) and Security (16) are cross-cutting; their **foundations** land in Phase 2
  (metrics/tracing libs) and Phase 1 (signing/SBOM CI), with full hardening in their named phases.

---

## 4. Milestone Checklist (per phase, with exit criteria)

> Every phase must: compile, be formatted, pass lint, pass its tests, and be documented before
> the next phase begins. "Stop and wait for review" after each phase.

### Phase 1 — Repository Bootstrap
- [ ] Toolchains installed and verified: go ≥1.22, rust stable, uv, pnpm, docker, buf,
      golangci-lint (cosign/syft/helm/terraform/kubectl can wait until their phases).
- [ ] npm execution policy resolved.
- [ ] Repo folder layout per `docs/17` (api/, services/, ai/, parsers/, providers/, web/, infra/,
      tools/, test/, .github/, docs/ subdirs).
- [ ] Go workspace (`go.work`) with module skeleton per service.
- [ ] Python workspace (`uv` workspace / pyproject) for `ai/`.
- [ ] Rust cargo workspace for `parsers/`.
- [ ] TS workspace (pnpm) for `web/` + `services/bff/`.
- [ ] `api/proto/` + `api/openapi/` skeletons with `buf.yaml`/`buf.gen.yaml`; `buf lint` + `buf
      build` pass.
- [ ] GitHub Actions CI: lint/test/build matrix (Go, Python, Rust, TS) + gitleaks + markdown lint.
- [ ] Root health-check convention (`/healthz`, `/readyz`) documented; placeholder not required yet.
- [ ] ADR 0000 + 0001 recorded; `docs/architecture/adr/` established.
- [ ] **Exit:** `go build ./...`, `cargo build`, `uv run pytest` (collect-only), `pnpm build` all
      succeed; CI green.

### Phase 2 — Shared Libraries (Go)
- [ ] `internal/config` (viper, 12-factor, layered).
- [ ] `internal/logging` (slog JSON, trace_id/request_id/tenant_id fields).
- [ ] `internal/metrics` (prometheus client, standard metric catalogue from docs §15.2.2).
- [ ] `internal/tracing` (OpenTelemetry, OTLP export, propagation helpers).
- [ ] `internal/errors` (typed errors → API error codes per docs §12.8).
- [ ] `internal/di` (dependency injection container/interfaces).
- [ ] `internal/validation` (request validation helpers).
- [ ] `internal/health` (liveness/readiness helpers).
- [ ] Unit tests + benchmarks for each.
- [ ] **Exit:** libs compile, lint clean, unit tests pass.

### Phase 3a — Auth Middleware + JWT/OIDC + OPA (no DB)
- [ ] JWT (RS256) verification via cached JWKS; JTI revocation check interface (Redis-backed impl
      stubbed behind interface).
- [ ] OIDC discovery/JWKS client.
- [ ] API key auth extractor (hash verification wired in 3b).
- [ ] OPA/Rego authorization sidecar client + policy loader; default-deny.
- [ ] RBAC permission model (`ioc:read`, `ioc:enrich`, `provider:manage`, `agent:manage`,
      `policy:manage`, `audit:read`, `admin:*`).
- [ ] Middleware chain order per docs §4.2.
- [ ] Unit tests with mocked JWKS/OPA.
- [ ] **Exit:** auth middleware compiles + tests pass (no DB yet).

### Phase 4 — Database
- [ ] Postgres + Timescale + AGE + pgvector migration set (golang-migrate, forward-only,
      expand/contract) per docs §11.2 (all tables: tenants, users, roles, role_bindings, api_keys,
      ioc, evidence, reputation_history, entities, edges, proposed_edges, clusters,
      cluster_membership, providers, provider_versions, provider_health, jobs, job_items,
      ai_conclusions, ai_reports, attack_mappings, actors, campaigns, malware_families, victims,
      feedback, learning_proposals, audit_events, configs, policies, vector_memory).
- [ ] Indexes + partitioning + Timescale hypertables + continuous aggregates per docs §11.3/§11.4.
- [ ] RLS policies for tenant isolation.
- [ ] Repository layer (pgx, parameterized queries only) + connection pooling.
- [ ] Redis cache client (result/provider/score/graph/ai/search caches per docs §14.1.1).
- [ ] testcontainers-go integration tests for migrations + repos.
- [ ] **Exit:** migrations apply cleanly on a fresh Postgres; repo tests pass; RLS verified.

### Phase 3b — API Key + RBAC Persistence
- [ ] `api_keys` (Argon2id hash), `roles`, `role_bindings`, `users` repos + services.
- [ ] Wire API key verifier + JTI revocation to Redis/Postgres.
- [ ] RBAC binding enforcement via OPA with DB-backed data.
- [ ] **Exit:** end-to-end auth (issue JWT → verify → authorize via OPA → DB-backed API key).

### Phase 5 — Provider SDK + Plugin System
- [ ] Provider gRPC contract (`Capabilities`, `Query`, `Health`, `Shutdown`) in `api/proto/`.
- [ ] HashiCorp `go-plugin` gRPC subtype loader; process isolation; supervision.
- [ ] Manifest (`provider.yaml`) parser + signature verification hook (cosign; configurable in dev).
- [ ] Auto-discovery (watch plugin dir) + hot-swap (rolling reload, drain old version).
- [ ] Capability detection → routing table (IOC type × operation → providers).
- [ ] Per-provider rate limiter (Redis token bucket), circuit breaker, bulkhead, retries
      (failsafe-go) per docs §7.5–§7.7.
- [ ] Credential injection interface (Vault path → env at plugin start).
- [ ] Provider response cache.
- [ ] Provider conformance suite harness.
- [ ] **Exit:** a mock provider loads, answers Query/Health, hot-swaps, and passes conformance.

### Phase 6 — IOC Detection Engine
- [ ] Rust `parsers` crate: IPv4/IPv6 canonicalization + bogon detection; domain (Punycode/IDN,
      public-suffix); URL (scheme allowlist, default-port strip, IDN); email; hash (MD5/SHA1/SHA256
      length+hex). Property-based tests (proptest).
- [ ] gRPC boundary to Rust parsers (tonic) + Go client.
- [ ] Go classification (deterministic type detection; ambiguous → LLM hook interface).
- [ ] Go validation (schema + semantic checks) per docs §8.2/§8.9.
- [ ] Go normalization engine: universal `NormalizedRecord`/`Evidence`/`Edge` types; per-provider
      mapper interface; evidence merging + dedup; source confidence model (docs §8.4); freshness
      TTL (docs §8.8); provenance/raw_ref to object storage.
- [ ] Object storage client (S3-compatible; MinIO dev) for raw payloads.
- [ ] **Exit:** golden IOC set canonicalizes/validates/classifies correctly; normalization merges
      multi-provider evidence as expected.

### Phase 7 — Provider Implementations
- [ ] `providers/_template/` scaffold + `providers/_mock/` (canned + latency/failure injection).
- [ ] Record/replay recorder + sanitized fixtures.
- [ ] Seed providers per docs §20 Phase 1: VirusTotal v3, AbuseIPDB, GreyNoise, URLhaus, RDAP.
- [ ] Each provider: binary, `provider.yaml`, mapper, unit tests, conformance pass, integration
      test with mocked HTTP, provider guide doc in `docs/providers/`.
- [ ] **Exit:** 5 providers + mock pass conformance; no live calls in CI.

### Phase 8 — Correlation Engine
- [ ] Entity/edge repos (append-only, valid_from/valid_to) per docs §10/§11.
- [ ] Deterministic edge extractors (resolves_to, registered_by, hosted_on, member_of_asn,
      cert_seen, uses_registrar, whois_history, hashes_to, malware_family, seen_with).
- [ ] Bounded graph inference (1–2 hops): shared-infra clustering, ASN clustering, cert pivot.
- [ ] KB linkage (actor/campaign/ATT&CK/malware) with confidence; `proposed_edges` for AI proposals.
- [ ] Edge confidence formula (docs §10.4); cluster membership materialization.
- [ ] `correlation.updated` event emission.
- [ ] **Exit:** golden set correlations match; traversal bounded + idempotent.

### Phase 9 — Risk Scoring Engine
- [ ] Deterministic threat score (weighted signals, policy-driven weights, normalized) per docs §9.2.
- [ ] Confidence score (coverage × agreement × recency × source_quality).
- [ ] Reputation score (Timescale history: trend, stability, longevity, recency).
- [ ] Evidence score (quantity × quality × diversity).
- [ ] Verdict mapping (docs §9.6 table).
- [ ] FP reduction (allowlists, shared hosting, sinkhole, reputation poisoning; caps).
- [ ] Full `breakdown[]` with cited evidence IDs (explainability).
- [ ] Policy config (`scoring_weights.yaml`) + per-tenant override interface.
- [ ] **Exit:** golden set scores within tolerance; breakdown fully explains each score.

### Phase 10 — AI Platform (21 agents, Python)
- [ ] AI Gateway gRPC service (FastAPI + grpcio) — contract to Go data plane.
- [ ] Model Gateway (LiteLLM abstraction; local vLLM/Ollama + hosted behind policy).
- [ ] Memory: short-term (request state), structured (Postgres repos), vector (pgvector +
      sentence-transformers embeddings, HNSW).
- [ ] Agent contract (Pydantic input/output schemas, confidence, reasoning trace, health,
      fallback) per docs §5.1.
- [ ] Implement all 21 agents (classification, validation, threat_intel, correlation, risk, fp,
      summary, recommendation, attack, actor, campaign, relationship, provider_health, confidence,
      report, memory, learning, research, plugin_suggestion, documentation, qa) — each with
      deterministic core + LLM refinement where documented, grounded context, schema validation,
      bounded retries/repair.
- [ ] Each agent independently testable (unit + schema + golden).
- [ ] Eval harness (promptfoo + golden set) with quantified targets per docs §22 (verdict accuracy,
      hallucination rate, etc.); model-upgrade eval gate.
- [ ] Langfuse integration.
- [ ] **Exit:** every agent unit-tested; eval pass rate ≥ target on golden set.

### Phase 11 — AI Orchestrator
- [ ] LangGraph stateful agent graph (DAG from docs §5.3/§6.3); compiled once.
- [ ] Parallel execution (asyncio + bounded semaphore per tenant/model).
- [ ] Retries (2 + repair prompt), timeouts, model fallback, cascading degradation.
- [ ] Confidence voting + consensus + outlier down-weighting + tie-breaking + human escalation.
- [ ] Task delegation (bounded 1 hop).
- [ ] Budgets (token/credit/latency) + guardrails; QA gate before final response.
- [ ] Tracing (OTel spans per agent) + metrics (docs §6.9).
- [ ] Agent/prompt versioning recorded in every response.
- [ ] **Exit:** orchestrator runs the DAG end-to-end on golden IOCs; degradation paths verified.

### Phase 12 — REST + GraphQL + Streaming API
- [ ] Gateway service (chi) wiring auth middleware + routing + rate limit + size limits + timeouts.
- [ ] REST v1 resources per docs §12.4 (enrich, iocs, evidence, relationships, report, search,
      graph/traverse, graph/similar, jobs, providers, ai, admin, exports, health).
- [ ] GraphQL endpoint (field-level auth via OPA; complexity limits depth ≤7, score ≤1000;
      subscriptions over WebSocket).
- [ ] SSE/WebSocket streaming for sync/stream modes + job progress.
- [ ] Cursor pagination, RQL-style filtering, sorting.
- [ ] Uniform error envelope (docs §12.8); `Idempotency-Key` support.
- [ ] OpenAPI 3.1 generated (oapi-codegen) + Swagger/Redoc playground.
- [ ] Coordinator service (sync/async/stream, in-flight dedup, NATS publish, reply-subject wait).
- [ ] Search & Graph API service (OpenSearch + AGE traversal, bounded, RBAC-filtered).
- [ ] Admin & Jobs API service (bulk jobs, exports to S3, provider/agent/policy CRUD, audit).
- [ ] **Exit:** REST + GraphQL endpoints functional against real services; contract tests green.

### Phase 13 — Frontend (React + Vite + Tailwind)  [subject to §1.1 confirmation]
- [ ] `web/` app: React 18 + Vite + TS + TanStack Query/Router + Zustand + shadcn/ui + Tailwind.
- [ ] Pages: Dashboard, IOC Search, Analyst View (evidence/scores/AI summary/report), Provider
      Health, AI Results, Timeline, Graph View (Cytoscape), Jobs, Admin.
- [ ] BFF (`services/bff/`, Hono/Fastify) aggregating gateway calls + WebSocket/SSE.
- [ ] OIDC PKCE auth (`oidc-client-ts`); client-side RBAC visibility.
- [ ] Vitest unit + Playwright E2E + MSW mocks.
- [ ] **Exit:** dashboards render against gateway; E2E happy paths pass.

### Phase 14 — Observability
- [ ] Prometheus scrape + metric catalogue (docs §15.2.2) exposed by every service.
- [ ] Loki structured-log ingestion; Tempo OTLP traces; trace↔log↔metric correlation.
- [ ] Grafana dashboards (docs §15.5 set).
- [ ] Alertmanager + on-call routing; SLO-based + symptom-based alerts with runbook links.
- [ ] Sloth SLO rules + error-budget burn alerts (docs §15.7).
- [ ] Langfuse for AI; Pyroscope/pprof continuous profiling.
- [ ] **Exit:** dashboards live; SLO alerts fire on simulated burn.

### Phase 15 — Deployment
- [ ] Dockerfiles per service (distroless/scratch Go; slim Python; node-slim BFF; nginx UI);
      non-root, read-only rootfs, dropped caps, seccomp; pinned by digest.
- [ ] `docker compose up` dev env (all services + Postgres+Timescale+AGE+pgvector, OpenSearch,
      Redis, NATS, MinIO, Vault dev, observability stack) + seed data + mock providers.
- [ ] Helm umbrella + subcharts; values per env; HPA/KEDA, PDBs, topology spread, NetworkPolicies.
- [ ] Argo CD apps + sync waves; image updater promotion.
- [ ] Terraform modules (EKS/GKE/AKS/on-prem) + envs; remote state.
- [ ] golang-migrate init job; expand/contract policy enforced.
- [ ] **Exit:** `compose up` yields a working local platform; `helm template` + `terraform plan`
      clean.

### Phase 16 — Security Hardening
- [ ] Linkerd mTLS between services; SPIFFE/SPIRE workload identity.
- [ ] Vault integration (External Secrets Operator); no secrets in env/images/git.
- [ ] cosign keyless image signing + Rekor; Kyverno admission (signature, SBOM, CVE policy).
- [ ] Syft SBOM (CycloneDX + SPDX) per image; govulncheck/pip-audit/cargo-audit/Grype in CI.
- [ ] Input validation everywhere; SSRF/XXE/injection prevention verified; size limits/timeouts.
- [ ] Tamper-resistant audit chain (hash chain + WORM S3 object lock + verification job).
- [ ] Encryption in transit (TLS 1.2+) + at rest (DB/S3/Redis/backups).
- [ ] Container hardening (non-root, RO rootfs, seccomp, AppArmor/SELinux).
- [ ] Threat model docs completed per component (docs §13.11).
- [ ] **Exit:** security review checklist passed; admission denies unsigned images.

### Phase 17 — Testing
- [ ] Unit (≥80% core engines), integration (testcontainers), contract (Pact + buf breaking),
      load (k6 vs docs §14.9 targets), security (ZAP/nuclei/gosec/bandit/gitleaks/Semgrep),
      provider conformance, AI eval (golden + red-team prompt-injection), E2E (Playwright).
- [ ] Golden set in CI; regression gates.
- [ ] Coverage reporting + eval dashboards.
- [ ] **Exit:** all gates green; load targets met; no SAST/SCA blockers.

### Phase 18 — Optimization
- [ ] Benchmarks per hot path (Go bench, cargo bench, pytest-benchmark, k6).
- [ ] pprof/Pyroscope profiling; allocation reduction (sync.Pool, streaming JSON).
- [ ] Latency tuning toward docs §1.3/§14.9 targets (p95 warm <400ms, cold <2.5s, bulk ≥5k/s).
- [ ] Query/index tuning; cache hit ratio ≥70%.
- [ ] **Exit:** performance budgets enforced in CI; targets met.

---

## 5. Cross-Cutting Work Started Early (not deferred to their phase)

To avoid rework, these foundations land early even though their "full" phase is later:

- **Metrics/tracing/log libs** → Phase 2 (needed by every service).
- **CI signing + SBOM scaffolding** → Phase 1 (pipeline shape), enforced in Phase 16.
- **OpenAPI/proto contracts** → Phase 1 (source of truth), extended each phase.
- **Unit tests** → every phase (Phase 17 adds the full suite + load/security/E2E).
- **ADRs** → Phase 1 onward (one per significant decision).
- **Idempotency & delivery semantics doc** (docs §22 high-priority improvement) → Phase 1/12.

---

## 6. Decisions Required Before Phase 1 — RESOLVED

1. **§1.1 Frontend stack → RESOLVED:** Implement **React + Vite + TanStack + Tailwind** per the
   docs. Next.js is **not** used. No docs change required.
2. **§1.2 Toolchains → RESOLVED:** Build environment is **WSL2 Ubuntu 24.04** (user-local installs,
   no sudo). Installed: go 1.26.5, buf 1.72.0, golangci-lint 2.12.2, node v24.18.1 (nvm), npm 11.16,
   pnpm 11.18, uv 0.12.1. Already present: rustc/cargo 1.75.0, python3 3.12.3, git. The repo stays
   on the Windows filesystem (`/mnt/c/...`) so the IDE reflects changes; builds/tests run in WSL.
   **Docker is deferred to Phase 15** (not needed for Phase 1 builds). **Rust 1.75.0 will be
   upgraded via `rustup` at Phase 6** if any parser crate requires a newer toolchain.
3. **§1.3 npm policy → RESOLVED:** `Set-ExecutionPolicy -Scope CurrentUser RemoteSigned` applied.
   (JS tooling runs in WSL, but this keeps Windows-side npm usable if needed.)
4. **§1.4 Auth/DB ordering → RESOLVED:** Phase 3 is split into **3a (JWT/OIDC + OPA middleware, no
   DB)** before Phase 4, and **3b (API key + RBAC persistence)** after Phase 4.

**WSL invocation convention:** bash scripts are written to `.ci/*.sh` on Windows and executed via
`wsl -d Ubuntu -- bash /mnt/c/.../script.sh` to avoid PowerShell `$` interpolation issues.

All blockers cleared. Awaiting approval to begin **Phase 1 — Repository Bootstrap**.
