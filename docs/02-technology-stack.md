# 02 — Technology Stack & Language Decision

This document first performs a rigorous engineering analysis of candidate implementation languages,
selects the final architecture, and then enumerates the complete technology stack with rationale for
every choice. Selections are driven by the project's hard constraints — high concurrency, low
memory footprint, strong typing, deployment portability, security, and AI integration — **not** by
popularity.

---

## 2.1 Language Decision

### 2.1.1 Evaluation Criteria

Each language is scored against the dimensions the platform actually demands:

1. **Performance** — throughput and latency under heavy fan-out I/O.
2. **Memory usage** — cost per concurrent request; suitability for high-density deployment.
3. **Concurrency** — model and cost of handling thousands of simultaneous provider calls.
4. **Security** — type/memory safety, supply-chain tooling, binary hardening.
5. **Deployment** — artifact size, static linking, cross-platform, container footprint.
6. **Maintainability** — typing, tooling, refactoring safety, long-term readability.
7. **AI integration** — ecosystem for LLM/agent frameworks, vector stores, model serving.
8. **API development** — quality of HTTP/gRPC frameworks and OpenAPI tooling.
9. **Plugin support** — ability to host a safe, hot-loadable provider/agent plugin model.
10. **Cross-platform deployment** — Linux containers, Windows edge, on-prem appliances.
11. **Future scaling** — operational maturity at very large scale.

### 2.1.2 Candidate Analysis

#### Go

- **Performance:** Compiled, native concurrency; excellent for I/O-bound fan-out. Throughput is
  within 10–25% of Rust for network-bound workloads while using far simpler code.
- **Memory:** Low per-goroutine footprint (~8 KB stack growable); high request density per pod.
- **Concurrency:** Goroutines + channels are the cheapest, most ergonomic concurrency model
  available. Ideal for fanning out to 30–60 providers per request.
- **Security:** Memory-safe, statically typed, no uninitialized memory, strong supply-chain tooling
  (`govulncheck`, OSV-SCANNER, `gosec`), CGO is optional and avoidable.
- **Deployment:** Single static binary, scratch/distroless images, trivial cross-compilation.
- **Maintainability:** Simple language, fast builds, `gofmt`/`golangci-lint`, excellent tooling.
- **AI integration:** Adequate via gRPC to a Python AI sidecar/cluster; not the primary AI host.
- **API development:** First-class (`chi`/`echo`/`gin`, `grpc-go`, `oapi-codegen`, `buf`).
- **Plugin support:** Hashicorp `go-plugin` (RPC-over-local-socket) and gRPC plugin model; mature.
- **Cross-platform:** Linux, Windows, macOS, ARM64; trivial.
- **Future scaling:** Proven at Google, Uber, Cloudflare, Twitch scale.

**Verdict:** Best fit for the data plane (gateway, API, workers, providers, normalization, scoring,
correlation, orchestrator control).

#### Rust

- **Performance:** Best-in-class; zero-cost abstractions, no GC pauses.
- **Memory:** Lowest footprint and deterministic; ideal for edge/embedded.
- **Concurrency:** `async/await` + `tokio`; excellent but steeper than Go.
- **Security:** Strongest memory safety without GC; great for parsing untrusted input.
- **Deployment:** Static binary, small image; compile times are the main cost.
- **Maintainability:** Highest correctness guarantees; higher learning curve slows contribution.
- **AI integration:** Growing (`candle`, `hf-hub`, `rig`) but far behind Python for agent work.
- **API development:** Strong (`axum`, `tonic`) but smaller ecosystem than Go.
- **Plugin support:** Possible via WASM/dynamic loading; more complex than Go's go-plugin.
- **Cross-platform:** Excellent.
- **Future scaling:** Excellent, but team velocity and contribution bandwidth matter for OSS.

**Verdict:** Ideal for hot, security-critical parsers (IOC parsing, URL/IDN handling, certificate
parsing, normalization codecs) and any future high-performance ingestion path. **Adopted as a
targeted secondary language** for a `parsers` crate consumed via FFI/gRPC, not as the primary
service language — to preserve contributor velocity.

#### Python

- **Performance:** Interpreter; GIL limits CPU parallelism (mitigated by multiprocessing/async).
- **Memory:** High per-process footprint; mitigated by horizontal scaling.
- **Concurrency:** `asyncio` good for I/O; CPU-bound work needs separate processes.
- **Security:** Dynamically typed; requires discipline + `mypy`/`ruff`/`bandit`. Dependency
  supply-chain tooling is improving but less mature than Go/Rust.
- **Deployment:** Larger images; needs pinned deps and reproducible environments.
- **Maintainability:** Excellent readability; large talent pool.
- **AI integration:** **Best in class.** LangChain/LangGraph, LlamaIndex, Pydantic, vLLM, Ollama
  bindings, every model SDK, vector stores, eval frameworks.
- **API development:** FastAPI is excellent and OpenAPI-native.
- **Plugin support:** Dynamic import + entry points; easy but less isolated than Go plugins.
- **Cross-platform:** Good.
- **Future scaling:** Workable behind a gRPC boundary with autoscaling.

**Verdict:** Best fit for the **AI layer** (agents, orchestrator, model gateway, eval harness) and
provider adapters that wrap Python-only SDKs. **Adopted as the AI-layer language**, isolated behind
a gRPC contract so the data plane never depends on Python runtime characteristics.

#### Node.js (TypeScript)

- **Performance:** V8 is fast; excellent for I/O.
- **Memory:** Moderate; single-process event loop.
- **Concurrency:** Event loop + worker threads; good but CPU-bound work blocks the loop.
- **Security:** TS adds typing; npm supply-chain risk is significant and well-documented.
- **Deployment:** Reasonable images; needs careful dependency hygiene.
- **Maintainability:** Good with TS; large talent pool.
- **AI integration:** Good and improving (LangChain.js, Vercel AI SDK) but behind Python.
- **API development:** Excellent (Fastify, NestJS, tRPC, GraphQL tools).
- **Plugin support:** Dynamic require; flexible but weak isolation.
- **Cross-platform:** Good.

**Verdict:** Strong candidate for the **frontend BFF (Backend-for-Frontend)** and any future
real-time websocket layer. **Adopted for the frontend/BFF only**, where the TS ecosystem
(React, TanStack, Vite, Hono) is dominant. Not used for the core data plane or AI layer.

#### Java

- **Performance:** Excellent (JIT); competitive with Go after warmup.
- **Memory:** High baseline (JVM); heavier pods.
- **Concurrency:** Excellent (virtual threads in JDK 21+).
- **Security:** Mature (Spring Security, strong crypto).
- **Deployment:** Larger images; GraalVM native-image helps but adds complexity.
- **Maintainability:** Strong typing; verbose; large frameworks.
- **AI integration:** Improving (Spring AI, LangChain4j) but behind Python.
- **API development:** Excellent (Spring Boot, Quarkus, gRPC).
- **Plugin support:** Good (SPI, OSGi) but heavyweight.
- **Cross-platform:** JVM-based.

**Verdict:** Capable but heavier than necessary for this workload and with a smaller OSS contributor
pool in the CTI niche. **Rejected as primary**; would be reconsidered only for an enterprise
Java-centric distribution.

#### .NET (C#)

- **Performance:** Excellent (.NET 8+); competitive with Go.
- **Memory:** Moderate; improved greatly.
- **Concurrency:** Excellent (`async/await`, channels).
- **Security:** Mature; strong crypto and supply-chain tooling.
- **Deployment:** Good cross-platform; smaller OSS CTI ecosystem.
- **AI integration:** Improving (Semantic Kernel) but behind Python.
- **API development:** Excellent (ASP.NET Core, gRPC).
- **Plugin support:** Good (AssemblyLoadContext).
- **Cross-platform:** Good.

**Verdict:** Technically excellent but ecosystem and OSS contributor alignment in CTI is weaker.
**Rejected as primary**; viable for a Windows-heavy enterprise distribution in the future.

### 2.1.3 Final Language Architecture

| Layer | Language | Rationale |
|---|---|---|
| Data plane (gateway, API, workers, providers, normalization, scoring, correlation, orchestrator control, scheduler) | **Go** | Best concurrency-to-simplicity ratio, static binaries, distroless images, strong supply-chain tooling, dominant in cloud-native infra. |
| AI layer (agents, orchestrator runtime, model gateway, eval) | **Python** (FastAPI + gRPC) | Unmatched AI/agent ecosystem; isolated behind gRPC so data plane never depends on Python runtime. |
| High-performance parsers (IOC, URL/IDN, certificates, normalization codecs) | **Rust** (WASM/gRPC) | Memory-safe, fastest, zero-overhead parsing of untrusted input; consumed as a library service. |
| Frontend + BFF | **TypeScript** (React + Hono/Fastify BFF) | Dominant ecosystem for analyst dashboards and real-time UI. |

This **polyglot** design is deliberate: each language is used where it is strongest, and boundaries
are enforced by **versioned gRPC contracts** so teams can evolve each layer independently. The data
plane (Go) is the system's spine; the AI layer (Python) and parsers (Rust) are swappable; the
frontend (TS) is a thin consumer of the BFF.

---

## 2.2 Complete Technology Stack

### 2.2.1 Frontend

| Component | Choice | Why |
|---|---|---|
| UI framework | **React 18 + TypeScript** | Industry standard, large talent pool, component ecosystem. |
| Build tool | **Vite** | Fast HMR, ESM-native, simple config. |
| State/data | **TanStack Query + Zustand** | Server-cache-first data fetching; minimal global state. |
| Routing | **TanStack Router** (type-safe) | Type-safe routes; aligns with TS-first approach. |
| UI components | **shadcn/ui + Radix + Tailwind CSS** | Accessible, unstyled primitives; no heavy component lock-in. |
| Charts/graphs | **visx / Recharts + Cytoscape.js** | Reputations/trends charts; correlation graph visualization. |
| Forms | **React Hook Form + Zod** | Type-safe validation shared with BFF schemas. |
| Auth | **OIDC PKCE flow via `oidc-client-ts`** | Standards-based SSO; no custom auth UI for enterprise. |
| Realtime | **WebSocket/SSE via BFF** | Job progress, provider health, live enrichment streams. |

### 2.2.2 Backend (Data Plane — Go)

| Component | Choice | Why |
|---|---|---|
| HTTP framework | **`chi`** | Minimal, idiomatic, `net/http`-compatible, great middleware story. |
| gRPC | **`grpc-go` + `buf`** | Typed contracts across Go/Python/Rust; `buf` for schema management. |
| Codegen | **`oapi-codegen`** (OpenAPI→Go), **`buf`** (proto→Go/Py/Rust) | Single source of truth for API + internal contracts. |
| Config | **`viper` + env** (12-factor) | Layered config: defaults → file → env → flags. |
| Validation | **`go-playground/validator`** + custom IOC validators | Struct tag validation + domain-specific IOC parsing. |
| Logging | **`log/slog`** (stdlib) | Structured logging, zero-allocation hot paths. |
| Metrics | **Prometheus client (`prometheus/client_golang`)** | Native histogram/counter; OpenMetrics exposition. |
| Tracing | **OpenTelemetry Go SDK** | Vendor-neutral traces; OTLP export. |
| Resilience | **`failsafe-go`** (retries, circuit breakers, bulkheads, timeouts) | Composable resilience policies per provider call. |
| Plugin runtime | **HashiCorp `go-plugin`** (gRPC subtype) | Process-isolated, hot-swappable provider plugins. |
| Background jobs | **NATS JetStream consumers** | Durable, at-least-once delivery with ack/redelivery. |
| Testing | **`testify` + `testcontainers-go` + `gotestsum`** | Real-service integration tests; JUnit output for CI. |

### 2.2.3 AI Layer (Python)

| Component | Choice | Why |
|---|---|---|
| Service framework | **FastAPI + Uvicorn/Gunicorn** | Async, OpenAPI-native, Pydantic validation. |
| gRPC | **`grpcio` + `betterproto`/`buf`** | Contract with Go data plane. |
| Agent orchestration | **LangGraph** (stateful agent graphs) | Deterministic agent graphs with branching, parallelism, memory. |
| LLM abstraction | **LiteLLM** | Uniform interface across OpenAI/Anthropic/local/Ollama/vLLM. |
| Local model runtime | **vLLM / Ollama / llama.cpp** | Self-hosted, air-gap-capable inference; no mandatory cloud LLM. |
| Embeddings / vector | **`sentence-transformers` + pgvector** | Embeddings for similarity search over the threat graph. |
| Validation | **Pydantic v2** | Strict agent I/O schemas; fail-fast on malformed model output. |
| Eval | **`promptfoo` + custom harness** | Regression evals for agent prompts and scoring. |
| Observability | **OpenTelemetry Python + Langfuse** | Trace agent steps; prompt/answer logging for QA. |
| Testing | **`pytest` + `pytest-asyncio` + `respx`** | Async tests with mocked provider/LLM responses. |

### 2.2.4 Database & Storage

| Component | Choice | Why |
|---|---|---|
| Primary OLTP | **PostgreSQL 16** | Mature, JSONB, partitions, row-level security, extensions. |
| Time-series evidence | **TimescaleDB** (Postgres extension) | Hypertables for evidence history; same engine as primary. |
| Search & graph | **OpenSearch** | Full-text + vector (k-NN) + aggregations; Apache 2.0 licensed. |
| Graph relationships | **Postgres + `Apache AGE`** (and/or OpenSearch nested docs) | Relationship store with graph traversal; AGE for Cypher. |
| Cache | **Redis 7 (cluster mode)** | Sub-ms cache, rate-limit tokens, pub/sub, streams. |
| Event backbone / queue | **NATS JetStream** | Lightweight, persistent, at-least-once, horizontally scalable. |
| Object storage | **S3-compatible (MinIO for dev/on-prem; S3 in cloud)** | Raw provider payloads, reports, SBOMs, exports. |
| Vector index | **pgvector** (in Postgres) + OpenSearch k-NN | Hybrid vector search; avoids a separate vector DB in v1. |

### 2.2.5 Containerization & Orchestration

| Component | Choice | Why |
|---|---|---|
| Containers | **Docker + BuildKit + distroless/scratch** | Minimal images; reduced attack surface. |
| Orchestration | **Kubernetes** | De facto standard; portable across clouds. |
| Local dev | **Docker Compose** | One-command dev environment. |
| Helm | **Helm 3 + Umbrella chart + subcharts** | Parametrized, versioned releases. |
| GitOps | **Argo CD** | Declarative, auditable deploys. |
| IaC | **Terraform modules** (AWS/GCP/Azure/Azure Stack/on-prem) | Cloud-portable infra; modules per environment. |
| Service mesh | **Linkerd** (mTLS, no sidecar) | Lightweight, Rust data plane, automatic mTLS. |

### 2.2.6 Observability

| Component | Choice | Why |
|---|---|---|
| Metrics | **Prometheus** | Pull-based, multi-dimensional, OpenMetrics. |
| Dashboards | **Grafana** | Universal dashboards; SLO panels. |
| Logs | **Loki** (structured `slog` JSON) | Cost-effective log aggregation; integrates with Grafana. |
| Traces | **Tempo + OpenTelemetry** | OTLP-native; trace→log correlation. |
| Alerting | **Alertmanager + Grafana OnCall (or PagerDuty)** | SLO-based alerts; on-call rotation. |
| SLO engine | **Sloth** (Prometheus SLO generator) | Declarative SLOs and error budgets. |
| Profiling | **Pyroscope / `pprof`** | Continuous profiling for Go services. |

### 2.2.7 Authentication & Authorization

| Component | Choice | Why |
|---|---|---|
| Identity | **OIDC (Keycloak for self-host; any IdP for enterprise)** | Standards-based SSO; SAML bridge for enterprise. |
| API auth | **JWT (RS256, short-lived) + opaque refresh tokens** | Stateless validation at the gateway; revocation via JTI list. |
| Service auth | **mTLS via Linkerd + SPIFFE/SPIRE** | Workload identity, no long-lived shared secrets. |
| API keys | **Hashed (Argon2id) API keys for service-to-service and CI** | Non-JWT programmatic access with rotation. |
| Policy | **Open Policy Agent (OPA) / Rego** | Externalized RBAC/ABAC; policy-as-code in git. |
| Secrets | **HashiCorp Vault** (or cloud KMS-managed) | Dynamic secrets, leasing, rotation, audit. |

### 2.2.8 CI/CD & Supply Chain

| Component | Choice | Why |
|---|---|---|
| CI | **GitHub Actions** (with self-hosted runners for scale) | Ubiquitous; matrix builds; reusable workflows. |
| Build | **BuildKit + `ko` (Go) + `uv` (Python)** | Reproducible, cached, minimal images. |
| Image signing | **Sigstore (`cosign` + Rekor)** | Keyless signing with OIDC; transparency log. |
| SBOM | **Syft** (image SBOM) + `go mod`/`uv` lockfiles | SBOM per image in CycloneDX + SPDX. |
| Vulnerability scan | **Grype + `govulncheck` + `pip-audit` + `cargo-audit`** | Multi-language CVE scanning in CI and admission. |
| Policy scan | **Conftest (OPA) + `gitleaks` + `gosec` + `bandit`** | IaC + secret + SAST gating. |
| License compliance | **`go-licenses` + `pip-licenses` + `cargo-deny`** | License inventory and allowlist enforcement. |
| Release | **GoReleaser (Go) + `uv build` (Python) + Helm + changelog** | Reproducible, signed releases. |
| Admission control | **Kyverno / OPA Gatekeeper** | Verify image signatures, SBOM presence, CVE policy at deploy. |

### 2.2.9 Testing

| Component | Choice | Why |
|---|---|---|
| Go unit/integration | `testify`, `testcontainers-go`, `gotestsum` | Real-service integration; JUnit for CI. |
| Python | `pytest`, `pytest-asyncio`, `respx`, `pytest-cov` | Async + mocked LLM/provider tests. |
| Frontend | Vitest + Playwright + MSW | Unit + E2E with mocked network. |
| Load | **k6** | Scriptable load tests against the API + workers. |
| Security | **OWASP ZAP, nuclei, trivy, gosec, bandit, pip-audit** | DAST + SAST + SCA. |
| AI eval | **promptfoo + custom golden-set harness** | Prompt/agent regression evals. |
| Contract | **Pact (consumer-driven)** + buf breaking-change checks | Cross-language contract safety. |

### 2.2.10 Infrastructure & Cloud Compatibility

| Concern | Choice |
|---|---|
| Compute | Kubernetes on AWS EKS / GCP GKE / Azure AKS / self-managed on-prem. |
| DB managed option | Amazon RDS / Cloud SQL / Azure Postgres / on-prem Postgres. |
| Object storage | S3 / GCS / Azure Blob / MinIO. |
| CDN/WAF (edge) | Cloudflare / AWS WAF / Azure Front Door — optional, in front of the gateway. |
| DNS / private networking | Private service mesh (Linkerd) + private endpoints; no public DB exposure. |
| Secrets | Vault or cloud KMS + External Secrets Operator. |
| Air-gap | All images and models mirrored to a private registry; no runtime egress required. |

### 2.2.11 Why This Stack (Summary)

- **Go at the core** gives the platform a small, fast, memory-safe, statically-linked data plane
  that scales horizontally and ships as distroless containers.
- **Python for AI** gives access to the only mature agent/LLM ecosystem, isolated behind gRPC so the
  core never inherits Python's runtime costs.
- **Rust for parsers** gives memory-safe, fastest-possible handling of untrusted input where it
  matters most.
- **TypeScript for the UI** gives analysts a modern, accessible dashboard with the strongest
  front-end ecosystem.
- **Postgres + Timescale + OpenSearch + Redis + NATS + S3** is a proven, open-source, cloud-portable
  data substrate with no proprietary lock-in.
- **Kubernetes + Helm + Argo CD + Terraform** makes the platform deployable anywhere and GitOps-driven.
- **Sigstore + SBOM + OPA + Vault + mTLS** makes the platform enterprise-grade and supply-chain
  defensible by default.

---

Next: [High-Level Architecture](./03-high-level-architecture.md)
