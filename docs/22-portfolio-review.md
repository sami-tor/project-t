# 22 — GitHub Portfolio Quality Review

This section simulates a hiring panel of senior engineers from leading organizations reviewing
Project-T as a portfolio piece. The goal is honest critique: identify weaknesses and suggest
improvements a strong candidate would act on.

## 22.1 Reviewer: Google (Site Reliability + Distributed Systems)

**Strengths**
- Clear SLOs/SLIs and error budgets; Sloth integration; cache-first degradation; durable queues
  with idempotent consumers.
- Polyglot with gRPC contracts; expand/contract migrations; capacity guidance.

**Weaknesses**
- No explicit mention of **multi-region active-active** for the data plane (only DR standby).
- **Queue ordering** and **exactly-once** semantics are not addressed (at-least-once + idempotency
  is correct, but should document the idempotency key strategy in detail).
- **Backpressure** to clients under overload is underspecified (202 async is good; need client
  guidance + adaptive concurrency limits).
- **Chaos testing** is late (Production phase); should start in Phase 2 staging.

**Improvements**
- Document an active-active read path via read replicas + cache; write path stays primary.
- Add an "Idempotency & Delivery Semantics" doc.
- Add adaptive concurrency limiting (e.g., `failsafe-go` bulkheads + latency-based admission).
- Move chaos engineering earlier; define steady-state hypotheses.

## 22.2 Reviewer: OpenAI (AI Systems)

**Strengths**
- Grounded agents with structured outputs and a QA gate; eval harness + golden set; model-agnostic
  via LiteLLM; air-gap-capable local models.
- Bounded AI refinement over deterministic scoring; confidence voting; memory architecture.

**Weaknesses**
- **Token/cost budgets** are mentioned but not deeply specified per agent and per tenant.
- **Eval metrics** are listed but not quantified (targets missing).
- **Prompt versioning** is mentioned; needs a concrete prompt registry + AB testing story.
- **Model regression** across model upgrades is not fully addressed (eval-on-upgrade policy).
- **Retrieval quality** for vector memory (recall/precision) is not measured.

**Improvements**
- Define per-agent token budgets and fallback ordering; per-tenant monthly credit caps.
- Quantify eval targets (e.g., verdict accuracy ≥ 0.9 on golden set; hallucination rate ≤ 0.01).
- Add a prompt registry with semantic versioning and AB evaluation.
- Add model-upgrade eval gates (block deployment on regression > threshold).
- Add retrieval eval (recall@k) for vector memory.

## 22.3 Reviewer: CrowdStrike (Threat Intelligence)

**Strengths**
- Universal schema with provenance and raw replay; correlation graph across infrastructure/actor/
  campaign/ATT&CK; FP reduction; STIX/TAXII roadmap.

**Weaknesses**
- **IOC freshness** TTLs are static; threat intel staleness is context-dependent (active campaign
  vs. historical artifact).
- **Confidence model** is reasonable but lacks **calibration against ground truth** in v1.
- **Actor/campaign KB** is referenced but sourcing/curation is unspecified.
- **Adversarial IOCs** (e.g., fast-flux, domain generation algorithms) need explicit handling.

**Improvements**
- Adaptive freshness based on activity (last-seen-driven TTLs).
- Calibration of confidence against labeled outcomes (use feedback as labels).
- Document KB curation process and licensing for actor/campaign/ATT&CK data.
- Add DGA/fast-flux detection signals (rule + ML) as evidence inputs.

## 22.4 Reviewer: Microsoft (Defender Threat Intelligence)

**Strengths**
- Infrastructure clustering, cert pivoting, ASN/WHOIS history; explainable scoring; analyst
  reports; ATT&CK mapping.

**Weaknesses**
- **Victimology** is in the graph model but not deeply operationalized.
- **Telemetry ingestion** (internal) is mentioned but not specified (how customers feed their own
  telemetry).
- **Entity resolution** across aliases (same actor, different names) is not detailed.

**Improvements**
- Victimology workbench in Phase 4; victim pseudonymization for privacy.
- Specify a telemetry ingestion API + connectors (SIEM/EDR) in Phase 4.
- Add entity-resolution rules + a merge workflow for actor/campaign aliases.

## 22.5 Reviewer: Recorded Future (Product/Platform)

**Strengths**
- API surface (REST/GraphQL/gRPC), webhooks, SDKs, exports; analyst UI with graph; multi-tenancy.

**Weaknesses**
- **Search relevance** tuning is not detailed (ranking, boost, decay).
- **Alerting on intelligence** (e.g., "notify when an IOC I watch changes verdict") is missing.
- **Collections/lists** (curated IOC lists) are not in the data model.

**Improvements**
- Document search ranking (BM25 + vector hybrid + recency decay + confidence boost).
- Add watchlists + change notifications (Phase 3).
- Add `collections` table for curated IOC lists with sharing.

## 22.6 Reviewer: Cloudflare (Performance + Edge)

**Strengths**
- Cache-first, distroless images, connection pooling, KEDA autoscaling, profiling.

**Weaknesses**
- **Edge caching** of public/non-sensitive intel is not exploited.
- **GraphQL complexity** limits are coarse; need persisted queries for known clients.
- **Cold-start** for AI orchestrator (Python) under autoscale is not addressed.

**Improvements**
- Edge-cache public, non-PII, low-TLP intel responses with short TTLs.
- Add persisted/allow-listed GraphQL queries for production clients.
- Pre-warm AI orchestrator replicas; use scale-to-1-not-0 for the AI layer in prod.

## 22.7 Reviewer: Mandiant (Forensics + IR)

**Strengths**
- Raw payload retention (WORM) for replay; audit chain; temporal edges; DR/IR runbooks.

**Weaknesses**
- **Timeline reconstruction** per IOC/actor/campaign is not a first-class feature.
- **Case/incident** linkage (enrichment ↔ IR case) is not modeled.
- **Evidence chain-of-custody** for exports is not explicit.

**Improvements**
- Add a timeline view (Phase 4) built on temporal edges + evidence history.
- Model cases/incidents and link enrichments to them (enterprise).
- Add signed export manifests (list of evidence IDs + hashes) for chain-of-custody.

## 22.8 Aggregated Weaknesses & Priority Improvements

| Priority | Improvement | Phase |
|---|---|---|
| High | Quantified AI eval targets + model-upgrade gates | Phase 2 |
| High | Idempotency & delivery semantics doc | Phase 1 |
| High | Adaptive freshness + confidence calibration | Phase 2–3 |
| High | Watchlists + change notifications + collections | Phase 3 |
| Medium | Multi-region active-active read path | Phase 3 |
| Medium | Timeline view + case linkage | Phase 4 |
| Medium | DGA/fast-flux signals | Phase 2–3 |
| Medium | Persisted GraphQL queries + edge caching | Phase 3 |
| Low | Entity resolution/alias merge workflow | Phase 4 |
| Low | Chaos engineering moved earlier | Phase 2 |

## 22.9 Overall Verdict

The design demonstrates **principal-level systems thinking**: clear separation of concerns,
explainable AI, supply-chain discipline, and credible scale targets. The most important
differentiator is **explainability + grounded AI** in a domain where black boxes are dangerous.
The main risks are **AI eval rigor**, **calibration of confidence**, and **operational maturity at
very large scale** — all addressable within the roadmap. As a portfolio piece, this is a strong
senior/staff-level artifact; with the priority improvements above, it would be competitive at the
principal level.

---

Next: [Final Deliverables](./23-final-deliverables.md)
