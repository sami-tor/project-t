# 21 — Engineering Decisions

This document records the **why** behind major decisions, with tradeoffs and rejected alternatives.
It complements the ADRs in `docs/architecture/adr/`.

## 21.1 Polyglot: Go core + Python AI + Rust parsers + TS UI

**Decision:** Use Go for the data plane, Python for the AI layer, Rust for high-performance
parsers, and TypeScript for the UI — connected by versioned gRPC contracts.

**Why:** Each language is strongest in its domain. Go gives a small, fast, memory-safe,
statically-linked data plane with the cheapest concurrency model for provider fan-out. Python is
the only mature ecosystem for LLM/agent work. Rust gives memory-safe, fastest parsing of untrusted
input. TypeScript dominates the analyst-UI ecosystem.

**Tradeoffs:** Operational complexity of multiple runtimes; cross-language contract discipline
required; contributor must know multiple languages for full-stack work.

**Rejected alternatives:**
- **Single-language (Go everywhere):** would force a weak AI ecosystem onto Go (no LangGraph, poor
  agent tooling) and a weaker UI ecosystem.
- **Single-language (Python everywhere):** unacceptable memory/CPU footprint and concurrency model
  for the high-throughput data plane.
- **Rust everywhere:** highest performance but slowest contributor velocity and weakest AI ecosystem.
- **Java/.NET everywhere:** capable but heavier runtime and smaller OSS CTI contributor pool.

## 21.2 Monorepo

**Decision:** Single repository for all services, providers, AI, infra, docs, tests.

**Why:** Single source of truth for `api/` contracts; atomic cross-service changes; one CI; simpler
releases; easier contributor onboarding.

**Tradeoffs:** Larger repo; need path-based CODEOWNERS and selective CI to keep PR feedback fast.

**Rejected:** Polyrepo (higher contract drift, harder atomic changes, more release coordination).

## 21.3 gRPC internal + REST/GraphQL external

**Decision:** gRPC for all internal communication; REST (primary) + GraphQL (analyst flexibility)
external; public gRPC in Phase 3.

**Why:** Typed contracts across languages; performance; REST for broad client compatibility;
GraphQL for flexible analyst queries.

**Tradeoffs:** Two external surfaces to document and maintain.

**Rejected:** REST-only (less efficient internally, weaker contracts); GraphQL-only (over-fetching
risk for programmatic clients, harder caching).

## 21.4 Postgres-centric data substrate (Timescale + AGE + pgvector)

**Decision:** Use Postgres as the authoritative store with TimescaleDB (time-series), Apache AGE
(graph), and pgvector (vector) extensions; OpenSearch as a search/graph projection.

**Why:** One operational engine to master; mature; strong ecosystem; extensions cover the platform's
diverse needs without adding many separate stores; RLS for multi-tenancy.

**Tradeoffs:** Postgres is not the absolute best at any one of time-series/graph/vector; very large
scale may require dedicated stores later.

**Rejected:**
- **Separate Neo4j for graph:** adds an engine; AGE covers traversal needs in v1.
- **Separate vector DB (Pinecone/Weaviate):** adds an engine + potential SaaS dependency; pgvector
  suffices at v1 scale and keeps air-gap capability.
- **Dedicated time-series DB (InfluxDB):** Timescale keeps everything in Postgres.

## 21.5 NATS JetStream for the event backbone

**Decision:** NATS JetStream for enrichment requests, evidence events, correlation updates, audit.

**Why:** Lightweight, persistent, at-least-once, horizontally scalable, low operational burden
versus Kafka; excellent Go client.

**Tradeoffs:** Smaller ecosystem than Kafka; fewer managed offerings.

**Rejected:** Kafka/Redpanda (heavier operationally for v1; justified only at very large scale or
when integrating existing Kafka pipelines — supported via connectors in Phase 4).

## 21.6 Deterministic scoring as system of record; AI as bounded refinement

**Decision:** The deterministic Risk Scoring Engine is the authoritative score; the AI Risk Agent
may adjust within bounded deltas (±10) with cited rationale.

**Why:** Explainability, auditability, and trust; deterministic scores are reproducible and
policy-governed; AI adds nuance without replacing accountability.

**Tradeoffs:** AI cannot dramatically override deterministic scores automatically (by design).

**Rejected:** Pure AI scoring (black box, not auditable); pure deterministic (loses nuanced
context).

## 21.7 AI agents grounded, not free-roaming

**Decision:** Agents operate over a bounded grounding bundle (normalized record + evidence + scores
+ relationships + curated KBs); no open internet access.

**Why:** Reproducibility, safety, air-gap capability, and prevention of hallucination/prompt
injection via external content.

**Tradeoffs:** Cannot dynamically browse the web (by design; the Research Agent uses curated KBs).

**Rejected:** Tool-using agents with web browsing (unreproducible, unsafe, not air-gap-capable).

## 21.8 HashiCorp `go-plugin` for providers

**Decision:** Providers are isolated child-process plugins via `go-plugin` (gRPC subtype), signed
and verified.

**Why:** Process isolation (a provider crash never crashes the worker); hot-swap; language-agnostic
plugin possibility; mature.

**Tradeoffs:** Plugin process overhead (small); plugin authors must conform to the gRPC contract.

**Rejected:** In-process providers (no isolation); WASM plugins (weaker ecosystem for this use case
in v1; possible future).

## 21.9 Linkerd for mTLS (no sidecar)

**Decision:** Linkerd for the service mesh (Rust data plane, no sidecar).

**Why:** Automatic mTLS, low overhead, simple operation.

**Tradeoffs:** Smaller feature set than Istio.

**Rejected:** Istio (heavier); no mesh + app-level TLS (more code, easier to misconfigure).

## 21.10 Open-core licensing

**Decision:** Apache-2.0 community edition; enterprise features in a separate track.

**Why:** Adoption + commercial viability; preserves community trust.

**Tradeoffs:** Must keep the community edition genuinely production-usable to maintain credibility.

**Rejected:** AGPL (adoption friction); fully proprietary (no community flywheel).

## 21.11 Stale-while-revalidate caching

**Decision:** Serve stale cached results with a flag while refreshing asynchronously.

**Why:** Keeps analyst-facing latency low even when providers are slow; freshness still converges.

**Tradeoffs:** Analysts may briefly see stale data (clearly flagged).

**Rejected:** Strict TTL (higher latency on miss); always-fresh (high provider load).

## 21.12 Expand/contract DB migrations

**Decision:** Forward-only migrations with expand/contract for breaking changes.

**Why:** Safe rollbacks without schema revert; zero-downtime deploys.

**Tradeoffs:** More migration steps; requires discipline.

**Rejected:** In-place breaking migrations (downtime + rollback risk).

## 21.13 Sigstore keyless signing + SBOM + Kyverno admission

**Decision:** cosign keyless signing, Syft SBOM, Kyverno admission control.

**Why:** Verifiable provenance without key management burden; supply-chain defense by default.

**Tradeoffs:** Requires Rekor access (mirrored for air-gap).

**Rejected:** Manual signing keys (operational burden, key leakage risk); no admission control
(unsafe default).

## 21.14 LangGraph for agent orchestration

**Decision:** LangGraph stateful agent graphs.

**Why:** Deterministic control flow over agents; explicit DAG, parallelism, memory, and
fallback — better than ad-hoc agent loops.

**Tradeoffs:** Tied to the LangChain ecosystem (mitigated by keeping agent contracts
framework-agnostic at the gRPC boundary).

**Rejected:** Hand-rolled orchestration (more code, less rigor); fully autonomous agent loops
(non-deterministic, unsafe).

---

Next: [GitHub Portfolio Quality Review](./22-portfolio-review.md)
