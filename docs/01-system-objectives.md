# 01 — System Objectives

This document defines the goals that govern every architectural decision in Project-T. Goals are
partitioned by concern. Every goal is testable and maps to one or more documents in this set.

## 1.1 Functional Goals

| ID | Goal |
|---|---|
| F-01 | Accept and enrich all supported IOC types: IPv4, IPv6, domains, URLs, emails, MD5, SHA1, SHA256. |
| F-02 | Provide a unified enrichment API (REST + GraphQL) returning a normalized, evidence-backed result for any IOC. |
| F-03 | Support synchronous single-IOC enrichment and asynchronous bulk enrichment jobs. |
| F-04 | Integrate intelligence sources through a versioned, hot-swappable provider plugin system. |
| F-05 | Normalize all provider evidence into one universal schema with explicit provenance and source confidence. |
| F-06 | Deduplicate and merge evidence across providers into a single per-IOC evidence record. |
| F-07 | Maintain historical evidence (time-series) per IOC to support reputation trend analysis. |
| F-08 | Compute a transparent risk score (threat, confidence, reputation, evidence) with full evidence breakdown. |
| F-09 | Discover and store relationships (correlations) across IOCs, infrastructure, actors, campaigns, malware, and ATT&CK. |
| F-10 | Expose a queryable threat knowledge graph (search, filter, pivot, traverse). |
| F-11 | Run a multi-agent AI layer that classifies, correlates, scores, summarizes, maps ATT&CK, reduces false positives, and reports. |
| F-12 | Produce analyst-grade natural-language reports per IOC and per investigation bundle. |
| F-13 | Provide an admin dashboard for providers, plugins, AI agents, jobs, health, and policy. |
| F-14 | Support API keys, OAuth2/OIDC, and RBAC for all operations. |
| F-15 | Emit tamper-resistant audit logs for all privileged and data-access actions. |
| F-16 | Support STIX 2.1 export (Phase 3+) and TAXII 2.1 feed production/consumption (Phase 4+). |

## 1.2 Non-Functional Goals

| ID | Goal |
|---|---|
| NF-01 | **Modularity.** Every component is independently deployable, replaceable, and testable. |
| NF-02 | **Extensibility.** New providers and AI agents can be added without core changes. |
| NF-03 | **Cloud-native.** Stateless services, externalized state, horizontal scaling, 12-factor config. |
| NF-04 | **Portability.** Runs on any Kubernetes-capable cloud and on bare-metal/on-prem. |
| NF-05 | **Open-core.** The community edition is fully production-usable without proprietary components. |
| NF-06 | **Explainability.** Every score and AI conclusion is traceable to evidence and reasoning. |
| NF-07 | **Multi-tenancy ready.** Tenancy isolation is designed in from v1 (enterprise edition enables it). |
| NF-08 | **Internationalization.** API and reports are UTF-8 end-to-end; timestamps in RFC 3339 UTC. |

## 1.3 Performance Goals

| ID | Goal | Target |
|---|---|---|
| P-01 | Single-IOC enrichment p95 (warm) | < 400 ms |
| P-02 | Single-IOC enrichment p95 (cold, parallel providers) | < 2.5 s |
| P-03 | Bulk throughput | ≥ 5,000 IOCs/s sustained |
| P-04 | API gateway p99 latency overhead | < 50 ms |
| P-05 | Provider fan-out parallelism | up to 64 concurrent providers per request |
| P-06 | Cache hit ratio (steady state) | ≥ 70% for repeat IOCs |
| P-07 | Correlation graph traversal (1-hop, 1M edges) | < 300 ms p95 |
| P-08 | AI orchestrator end-to-end (single IOC, all agents) | < 6 s p95 |

## 1.4 Reliability Goals

| ID | Goal |
|---|---|
| R-01 | Availability SLO: 99.9% community / 99.95% enterprise. |
| R-02 | No single provider outage degrades the platform; partial results returned with degraded confidence. |
| R-03 | All provider calls are wrapped with timeouts, retries, circuit breakers, and bulkheads. |
| R-04 | Bulk jobs are durable across worker restarts (queue-backed with ack/redelivery). |
| R-05 | Data durability: PostgreSQL with WAL replication + S3 cross-region replication for blobs. |
| R-06 | Graceful degradation: cache-first serving when upstream DB/search is degraded. |
| R-07 | Zero data loss on rolling deploys (stateless services + durable queues). |

## 1.5 Security Goals

| ID | Goal |
|---|---|
| S-01 | Zero Trust architecture: no implicit trust between services; mTLS everywhere. |
| S-02 | Least privilege: every service, secret, and token scoped to minimum required access. |
| S-03 | RBAC with fine-grained permissions (read, enrich, manage providers, manage agents, admin). |
| S-04 | All secrets managed via Vault; no secrets in env, images, or git. |
| S-05 | All container images signed (Sigstore/cosign) and verified at admission. |
| S-06 | SBOM generated per image; dependency + CVE scanning in CI. |
| S-07 | Input validation for every IOC (type, format, length); SSRF/XXE/injection prevention by design. |
| S-08 | Output encoding and response size limits on every API surface. |
| S-09 | Tamper-resistant audit logs (append-only, hashed chain, WORM storage class). |
| S-10 | Encryption in transit (TLS 1.2+) and at rest (database, object storage, backups). |
| S-11 | Threat model documented and maintained per component (see Security Architecture). |
| S-12 | Disaster recovery: RPO ≤ 15 min, RTO ≤ 4 h for the enterprise edition. |

## 1.6 Developer Goals

| ID | Goal |
|---|---|
| D-01 | A new provider can be implemented and registered in < 1 day by following a spec + template. |
| D-02 | A new AI agent can be added by implementing a stable agent contract (input/output/memory). |
| D-03 | Local development via Docker Compose with a single command. |
| D-04 | CI enforces lint, unit, integration, security, and license checks on every PR. |
| D-05 | Reproducible builds (pinned dependencies, pinned base images, build provenance). |
| D-06 | Public contribution guide, ADR (Architecture Decision Records), and RFC process. |
| D-07 | API is versioned (v1) with a deprecation policy and changelog. |
| D-08 | All public APIs documented with OpenAPI 3.1 + examples + try-it playground. |

---

Next: [Technology Stack & Language Decision](./02-technology-stack.md)
