# 20 — Roadmap

The roadmap is phased to deliver a usable platform early and harden/expand incrementally. Each
phase is a releasable milestone. Dates are intentionally omitted; phases are sequenced by
dependency and value.

## Phase 1 — Foundation (MVP Enrichment)

**Goal:** A working enrichment platform with a few providers, normalization, scoring, and a basic
API/UI.

- Repo, CI, signing, SBOM, docs site skeleton.
- Go data plane: gateway, coordinator, workers, provider engine, normalization, scoring.
- Postgres + Timescale + Redis + NATS + MinIO + OpenSearch.
- Providers: VirusTotal, AbuseIPDB, GreyNoise, URLhaus, RDAP (5 providers).
- Universal schema + normalization mappers.
- Deterministic risk scoring (threat/confidence/reputation/evidence).
- Basic correlation (domain→IP, IP→ASN, domain→registrar).
- REST API v1 (`/enrich`, `/iocs`, `/search`).
- Docker Compose dev + Helm chart + Argo CD staging.
- Observability: Prometheus, Loki, Tempo, Grafana, Sloth.
- Security: OIDC, API keys, mTLS (Linkerd), Vault, OPA, Kyverno admission.
- Frontend: search, IOC detail, evidence, scores.

**Exit criteria:** end-to-end enrichment of all IOC types; golden set green; staging SLOs met.

## Phase 2 — AI Layer & Correlation Depth

**Goal:** Multi-agent AI system and deep correlation.

- Python AI layer: AI Gateway, Orchestrator (LangGraph), Model Gateway (LiteLLM), local model
  runtime (vLLM/Ollama).
- Agents: classification, validation, threat intel, correlation, risk, FP, summary,
  recommendation, ATT&CK, actor, campaign, relationship, confidence, NL report, memory, QA.
- Memory: vector (pgvector), structured, short-term.
- Eval harness + golden AI set; Langfuse.
- Deep correlation: certs, WHOIS history, malware family, campaign clusters, ATT&CK mappings.
- GraphQL API + WebSocket/SSE.
- Bulk jobs + exports (CSV/JSON).
- Provider plugin marketplace scaffolding; 10 more providers.
- Frontend: correlation graph, AI summary, reports, jobs, admin console.

**Exit criteria:** AI analyses explainable and grounded; eval pass rate ≥ target; correlation graph
usable for pivoting.

## Phase 3 — Enterprise Readiness

**Goal:** Production-grade, multi-tenant, enterprise features.

- Multi-tenancy (RLS + tenant-scoped vector indexes).
- SSO/SAML, advanced RBAC, audit export, break-glass.
- STIX 2.1 export; public gRPC API; webhooks.
- Provider Health Agent + auto-reweighting; Plugin Suggestion Agent.
- Learning Agent (calibration proposals, human-approved).
- Blue/green + canary deploys; multi-region DR (enterprise).
- Threat model completed; SOC 2/ISO hooks.
- Air-gapped deployment guide + mirrored artifacts.
- 15+ providers; commercial provider adapters (opt-in).

**Exit criteria:** enterprise SLOs (99.95%); DR drill passed; security review passed.

## Phase 4 — Intelligence Sharing & Automation

**Goal:** Sharing and detection automation.

- TAXII 2.1 feed production + consumption; MISP sync.
- Detection-as-code generation (Sigma, YARA, Suricata, Snort) from enriched IOCs.
- Auto-blocklist publishing to firewalls/proxies/EDR/SIEM (policy-gated).
- Threat actor & campaign authoring workbench with timelines.
- Federated enrichment (peer-to-peer sharing with consent).
- Streaming connectors (Kafka/Redpanda) for real-time pipelines.
- Research Agent (curated KBs); Documentation Agent (auto-docs).

**Exit criteria:** bidirectional STIX/TAXII; detection content generated and tested.

## Phase 5 — Scale & Intelligence

**Goal:** Scale to 100M+/day and smarter AI.

- Vector search over the threat graph (semantic pivots at scale).
- Continuous profiling + predictive autoscaling.
- Advanced ML: calibration model, anomaly detection, embedding signals (gated).
- Provider marketplace GA with revenue share (commercial track).
- Mobile/edge analyst experience (PWA).
- Cost observability + FinOps.

**Exit criteria:** 100M/day load test passed; ML models monitored for drift.

## Production — Hardening

- Chaos engineering (Litmus/Chaos Mesh) in staging.
- Long-running soak (30 days).
- Performance budgets enforced in CI.
- Incident response drills; runbooks validated.
- Accessibility (WCAG 2.2 AA) for the UI.
- Internationalization of reports.

## Commercial — Open-Core Launch

- Apache-2.0 community edition GA.
- Website, docs site, marketplace, contributor program.
- Enterprise edition: SSO/SAML, multi-tenancy, audit export, SLA, premium providers, on-prem.

## Enterprise — Expansion

- Hosted SaaS (multi-tenant) with usage-based pricing.
- Hybrid on-prem ↔ cloud migration.
- Premium AI models (policy-gated, tenant-opt-in).
- Professional services & partner program.
- Compliance certifications (operator-driven).

---

Next: [Engineering Decisions](./21-engineering-decisions.md)
