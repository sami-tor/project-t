# 05 — AI Architecture

Project-T's AI layer is a **multi-agent system** in which specialized agents collaborate to produce
explainable, evidence-backed threat intelligence. Agents are **not** autonomous black boxes that
free-form browse the internet; they operate over a **bounded context** (the normalized record,
evidence, scores, relationships, and curated knowledge bases) and emit **structured, validated
outputs**. The system is **model-agnostic** (local or hosted LLMs via LiteLLM) and **air-gap
capable** (self-hosted models via vLLM/Ollama).

This document defines every agent. The coordination layer is defined in
[AI Orchestrator](./06-ai-orchestrator.md).

## 5.1 Agent Contract (common to all agents)

Every agent implements a stable contract:

| Field | Description |
|---|---|
| `id` | Stable agent identifier (e.g., `agent.classification.v1`). |
| `purpose` | One-sentence statement of what the agent decides/produces. |
| `input_schema` | Pydantic schema for required + optional inputs. |
| `output_schema` | Pydantic schema for the agent's structured output. |
| `requires` | List of upstream agent outputs this agent depends on (DAG edges). |
| `produces` | List of outputs consumed by downstream agents or the final response. |
| `memory` | Memory channels used (short-term, structured, vector). |
| `prompt_strategy` | Template family + few-shot policy + grounding policy. |
| `budget` | Max tokens, max latency, max retries. |
| `confidence` | How the agent's own confidence is computed. |
| `fallback` | Behavior when the model fails or confidence is below threshold. |
| `failure_handling` | Exception policy (skip, degrade, retry, escalate). |
| `communication` | How it publishes results to the orchestrator (topic, schema). |

All agents:
- Receive a **grounding bundle** (normalized record + evidence + scores + relationships + relevant
  KB excerpts) instead of free internet access.
- Emit **structured JSON** validated against their `output_schema`; invalid output triggers a
  bounded retry with a repair prompt, then fallback.
- Emit a **confidence** in `[0,1]` and a **reasoning trace** (cited evidence IDs) for every
  conclusion.
- Are **stateless between requests**; memory is externalized (see Orchestrator memory).

## 5.2 Agent Catalogue

### 5.2.1 IOC Classification Agent

- **Purpose:** Determine the IOC type, subtype, and canonical form; flag malformed/ambiguous input.
- **Input:** Raw IOC string + request context.
- **Output:** `{ type, subtype, canonical_form, is_valid, validation_notes, ambiguity_flags }`.
- **Reasoning:** Rule-based pre-classification (deterministic) + LLM only for ambiguous cases
  (e.g., strings that could be a domain or a filename).
- **Memory:** None (pure function).
- **Communication:** Publishes `agent.classification.result`.
- **Fallback:** Deterministic classifier result; LLM skipped.
- **Failure handling:** Invalid IOC → returns `is_valid=false`; never raises.
- **Confidence:** 1.0 for deterministic; LLM confidence for ambiguous.
- **Prompt strategy:** Zero-shot with a strict JSON schema; no few-shot needed for the common path.

### 5.2.2 Threat Intelligence Agent

- **Purpose:** Synthesize a threat verdict (benign/suspicious/malicious/unknown) from normalized
  evidence and historical reputation.
- **Input:** Normalized record, evidence, scores, relationship context.
- **Output:** `{ verdict, severity, rationale[], cited_evidence[], tl;dr }`.
- **Reasoning:** Weighs evidence by source confidence and recency; resolves conflicts via the
  Confidence Agent; explains agreement/disagreement across sources.
- **Memory:** Vector memory of similar past IOCs for analogy.
- **Communication:** `agent.threat_intel.result`.
- **Fallback:** Falls back to the deterministic Risk Scoring Engine verdict.
- **Failure handling:** Model failure → return scoring-engine verdict with `ai_degraded=true`.
- **Confidence:** Agreement ratio × source confidence × recency.
- **Prompt strategy:** Few-shot with verdict rubric; strict JSON; cite evidence IDs only.

### 5.2.3 Correlation Agent

- **Purpose:** Interpret and explain discovered relationships; propose additional pivots.
- **Input:** Relationship subgraph from the Correlation Engine.
- **Output:** `{ clusters[], notable_pivots[], infrastructure_summary, actor_inference? }`.
- **Reasoning:** Identifies infrastructure clusters (shared ASN/cert/WHOIS), actor clusters, and
  campaign linkage; suggests high-value pivots for the analyst.
- **Memory:** Vector memory of known clusters; structured memory of campaign/actor profiles.
- **Communication:** `agent.correlation.result`.
- **Fallback:** Return raw relationship subgraph without interpretation.
- **Failure handling:** Subgraph too large → summarize top-K edges.
- **Confidence:** Edge confidence aggregation.
- **Prompt strategy:** Graph-to-text grounding; strict JSON.

### 5.2.4 Risk Scoring Agent

- **Purpose:** Review and optionally adjust the deterministic Risk Scoring Engine output; explain
  the score in analyst terms.
- **Input:** Deterministic scores + evidence breakdown.
- **Output:** `{ final_threat, final_confidence, adjustments[], explanation }`.
- **Reasoning:** May adjust within a bounded delta (±10 points) when evidence context warrants;
  every adjustment cites evidence and a rule.
- **Memory:** Historical score calibration data (structured).
- **Communication:** `agent.risk.result`.
- **Fallback:** Return deterministic scores unchanged.
- **Failure handling:** Out-of-bound adjustment → clamp + log.
- **Confidence:** Deterministic confidence; adjustment confidence separate.
- **Prompt strategy:** Rubric-grounded; strict JSON; never invents evidence.

### 5.2.5 Threat Summary Agent

- **Purpose:** Produce a concise, analyst-readable summary of the IOC and its threat posture.
- **Input:** All prior agent outputs.
- **Output:** `{ summary_markdown, bullet_points[], tlp }`.
- **Reasoning:** Composes a coherent narrative from verdict, correlations, ATT&CK, and reputation.
- **Memory:** Short-term context only.
- **Communication:** `agent.summary.result`.
- **Fallback:** Templated summary from deterministic fields.
- **Failure handling:** Model failure → template fallback.
- **Confidence:** N/A (generation); inherits upstream confidence.
- **Prompt strategy:** Few-shot analyst-report style; markdown; TLP-aware.

### 5.2.6 Recommendation Agent

- **Purpose:** Suggest concrete, prioritized actions (block, monitor, hunt, escalate, ignore).
- **Input:** Verdict, scores, correlations, ATT&CK, asset context (if provided).
- **Output:** `{ recommendations[{ action, priority, rationale, conditions }], auto_actions[] }`.
- **Reasoning:** Maps verdict/severity/ATT&CK to a recommendation matrix; respects policy
  (e.g., never auto-block without explicit policy).
- **Memory:** Policy memory (OPA-derived rules).
- **Communication:** `agent.recommendation.result`.
- **Fallback:** Static recommendation matrix.
- **Failure handling:** Policy conflict → defer to human; never auto-act.
- **Confidence:** Policy-derived; never exceeds deterministic confidence.
- **Prompt strategy:** Policy-grounded; strict JSON; conservative defaults.

### 5.2.7 MITRE ATT&CK Agent

- **Purpose:** Map the IOC/infrastructure/campaign to MITRE ATT&CK techniques/tactics/groups.
- **Input:** Correlations, malware family, campaign inferences, evidence.
- **Output:** `{ mappings[{ tactic, technique, subtechnique, confidence, evidence[] }], groups[] }`.
- **Reasoning:** Grounded in the ATT&CK KB (loaded as structured memory); maps observed
  infrastructure/behavior to techniques; never invents technique IDs.
- **Memory:** Structured ATT&CK KB; vector memory of past mappings.
- **Communication:** `agent.attack.result`.
- **Fallback:** Empty mappings with `attack_unmapped=true`.
- **Failure handling:** Unknown technique → reject; log.
- **Confidence:** Evidence corroboration × KB match.
- **Prompt strategy:** KB-grounded; strict JSON; technique IDs validated against KB.

### 5.2.8 False Positive Reduction Agent

- **Purpose:** Identify likely false positives (benign infrastructure, CDNs, sinkholes, shared
  hosting, dynamic DNS, reputation poisoning).
- **Input:** Normalized record, scores, correlations, allowlists.
- **Output:** `{ fp_likelihood, fp_reasons[], adjusted_verdict? }`.
- **Reasoning:** Cross-references allowlists (CDN/cloud/sinkhole ranges), shared-hosting signals,
  and reputation-poisoning patterns.
- **Memory:** Allowlist memory (structured); FP precedent (vector).
- **Communication:** `agent.fp.result`.
- **Fallback:** No adjustment.
- **Failure handling:** Allowlist unavailable → conservative (no FP reduction).
- **Confidence:** Allowlist authority × signal strength.
- **Prompt strategy:** Rule-first, LLM-second; strict JSON.

### 5.2.9 Data Validation Agent

- **Purpose:** Validate that evidence and normalized data are internally consistent and
  well-formed before scoring/AI.
- **Input:** Normalized record + evidence.
- **Output:** `{ is_valid, issues[], sanitized_record? }`.
- **Reasoning:** Schema + semantic checks (e.g., domain not resolvable to a reserved IP, hash
  length matches algorithm, URL scheme allowed).
- **Memory:** None.
- **Communication:** `agent.validation.result`.
- **Fallback:** Reject record on unresolvable issues.
- **Failure handling:** Issues logged; record quarantined if critical.
- **Confidence:** Deterministic.
- **Prompt strategy:** Rule-based; LLM only for ambiguous semantic checks.

### 5.2.10 Threat Actor Agent

- **Purpose:** Infer and attribute threat actor(s) when evidence supports it.
- **Input:** Correlations, malware family, ATT&CK mappings, campaign inferences.
- **Output:** `{ actors[{ name, aliases, confidence, evidence[], attribution_basis }], unknown? }`.
- **Reasoning:** Grounded in a curated actor KB; conservative attribution; never asserts without
  evidence.
- **Memory:** Structured actor KB; vector memory of past attributions.
- **Communication:** `agent.actor.result`.
- **Fallback:** `unknown=true`.
- **Failure handling:** Low evidence → `unknown`.
- **Confidence:** Evidence corroboration × KB match × attribution precedent.
- **Prompt strategy:** KB-grounded; strict JSON; conservative.

### 5.2.11 Campaign Agent

- **Purpose:** Link the IOC to known or emergent campaigns; propose new campaign clusters.
- **Input:** Correlations, actor inferences, ATT&CK, temporal patterns.
- **Output:** `{ campaigns[{ id, name, confidence, evidence[], role }], emergent_clusters[] }`.
- **Reasoning:** Temporal + infrastructural clustering; links to known campaigns; flags emergent
  clusters for analyst review (does not auto-create campaigns).
- **Memory:** Structured campaign KB; vector memory of clusters.
- **Communication:** `agent.campaign.result`.
- **Fallback:** No campaign linkage.
- **Failure handling:** Insufficient data → empty.
- **Confidence:** Cluster cohesion × KB match.
- **Prompt strategy:** KB-grounded; strict JSON.

### 5.2.12 IOC Relationship Agent

- **Purpose:** Propose additional relationships not captured by deterministic correlation, using
  semantic similarity and KB lookup.
- **Input:** Normalized record, existing relationships.
- **Output:** `{ proposed_edges[{ from, to, type, confidence, evidence[] }] }`.
- **Reasoning:** Vector similarity over the threat graph + KB lookup; proposed edges are
  **suggestions**, not auto-stored (analyst or policy approval required).
- **Memory:** Vector memory (threat graph embeddings).
- **Communication:** `agent.relationship.result`.
- **Fallback:** No proposals.
- **Failure handling:** Vector store unavailable → skip.
- **Confidence:** Similarity score × KB corroboration.
- **Prompt strategy:** Embedding-first; LLM explains top candidates; strict JSON.

### 5.2.13 Provider Health Agent

- **Purpose:** Monitor provider quality (latency, error rate, agreement rate, staleness) and
  recommend enabling/disabling/reweighting providers.
- **Input:** Provider metrics (Prometheus) + recent agreement stats.
- **Output:** `{ health[{ provider, status, recommended_weight, reasons[] }], actions[] }`.
- **Reasoning:** Statistical health scoring; recommends weight changes; never disables a provider
  without policy approval.
- **Memory:** Time-series health memory (structured).
- **Communication:** `agent.provider_health.result` (also consumed by the Scheduler/Admin API).
- **Fallback:** Last known health.
- **Failure handling:** Metrics gap → conservative (no change).
- **Confidence:** Sample size × variance.
- **Prompt strategy:** Mostly deterministic; LLM summarizes for admins.

### 5.2.14 Confidence Agent

- **Purpose:** Resolve confidence conflicts across agents/sources and produce a unified confidence
  for the final verdict and score.
- **Input:** All agent confidences + source confidences.
- **Output:** `{ unified_confidence, per_component{}, conflict_notes[] }`.
- **Reasoning:** Weighted consensus with conflict detection; down-weights outliers.
- **Memory:** Calibration data (structured).
- **Communication:** `agent.confidence.result`.
- **Fallback:** Min-of-inputs (conservative).
- **Failure handling:** Always returns a value.
- **Confidence:** Meta-confidence from agreement variance.
- **Prompt strategy:** Deterministic; LLM explains conflicts.

### 5.2.15 Natural Language Report Agent

- **Purpose:** Produce an analyst-grade, exportable report (Markdown + PDF/HTML via the worker).
- **Input:** All agent outputs + evidence + scores + correlations.
- **Output:** `{ report_markdown, sections[], references[], tlp }`.
- **Reasoning:** Composes a structured report: executive summary, IOC profile, evidence, scoring,
  correlations, ATT&CK, actor/campaign, recommendations, references.
- **Memory:** Short-term context; report templates (structured).
- **Communication:** `agent.report.result`.
- **Fallback:** Templated report from deterministic fields.
- **Failure handling:** Model failure → template fallback.
- **Confidence:** Inherits upstream.
- **Prompt strategy:** Few-shot analyst-report; markdown; citation discipline.

### 5.2.16 Memory Agent

- **Purpose:** Manage memory writes/reads for other agents; maintain vector and structured memory.
- **Input:** Agent outputs flagged for memory.
- **Output:** Memory write confirmations; retrieval results on query.
- **Reasoning:** Decides what is worth persisting (high-confidence, novel) vs. ephemeral.
- **Memory:** Owns the memory subsystem (vector via pgvector, structured via Postgres, short-term
  via Redis).
- **Communication:** `agent.memory.*` topics.
- **Fallback:** Skip persistence on failure.
- **Failure handling:** Memory store unavailable → degrade to short-term only.
- **Confidence:** N/A.
- **Prompt strategy:** Rule-based retention policy.

### 5.2.17 Learning Agent

- **Purpose:** Incorporate analyst feedback (confirm/reject verdicts, corrections) to calibrate
  scoring weights and agent prompts over time.
- **Input:** Analyst feedback events + historical outcomes.
- **Output:** `{ weight_adjustments[], prompt_patch_candidates[], eval_delta }`.
- **Reasoning:** Offline-style calibration; proposes (never auto-applies) weight/prompt changes;
  runs against the eval harness before any change is promoted.
- **Memory:** Feedback store (structured); eval results.
- **Communication:** `agent.learning.result` (consumed by Admin API for review).
- **Fallback:** No changes.
- **Failure handling:** Eval regression → discard proposal.
- **Confidence:** Eval delta significance.
- **Prompt strategy:** Deterministic calibration; LLM drafts prompt patches for human review.

### 5.2.18 Research Agent

- **Purpose:** On analyst request, gather additional context from curated, allowlisted knowledge
  bases (e.g., MITRE, vendor advisories in the KB) — **not** open internet crawling.
- **Input:** Analyst query + IOC context.
- **Output:** `{ findings[], sources[], confidence }`.
- **Reasoning:** Searches curated KBs and any licensed content stores; cites sources.
- **Memory:** KB indices (vector).
- **Communication:** `agent.research.result`.
- **Fallback:** No findings.
- **Failure handling:** KB unavailable → empty.
- **Confidence:** Source authority × relevance.
- **Prompt strategy:** Retrieval-grounded; strict JSON with citations.

### 5.2.19 Plugin Suggestion Agent

- **Purpose:** Recommend new provider plugins to integrate based on coverage gaps.
- **Input:** Coverage stats (IOC types × sources) + recent miss patterns.
- **Output:** `{ suggestions[{ provider, capability_gap, expected_value, integration_effort }] }`.
- **Reasoning:** Identifies IOC types/sources with weak coverage and matches to known provider
  catalogs.
- **Memory:** Provider catalog (structured).
- **Communication:** `agent.plugin_suggestion.result` (admin-visible).
- **Fallback:** No suggestions.
- **Failure handling:** Empty on error.
- **Confidence:** Gap severity × provider authority.
- **Prompt strategy:** Deterministic ranking; LLM summarizes.

### 5.2.20 Documentation Agent

- **Purpose:** Auto-generate/maintain per-IOC documentation stubs and provider documentation
  scaffolding from structured data.
- **Input:** Structured records + provider manifests.
- **Output:** `{ docs_markdown, schema_docs? }`.
- **Reasoning:** Templates + LLM polish; never invents facts beyond structured inputs.
- **Memory:** Doc templates.
- **Communication:** `agent.documentation.result`.
- **Fallback:** Template-only.
- **Failure handling:** Template fallback.
- **Confidence:** N/A.
- **Prompt strategy:** Template-first; LLM polishes prose.

### 5.2.21 QA Agent

- **Purpose:** Audit other agents' outputs for hallucination, uncited claims, schema violations,
  and policy compliance before final response.
- **Input:** All agent outputs + grounding bundle.
- **Output:** `{ passes, violations[{ agent, issue, severity, fix? }], sanitized_outputs? }`.
- **Reasoning:** Cross-checks every claim against cited evidence IDs; rejects uncited claims;
  enforces policy (e.g., no auto-block without policy).
- **Memory:** Policy memory.
- **Communication:** `agent.qa.result` (gate for final response).
- **Fallback:** Strip unverified claims; downgrade confidence.
- **Failure handling:** Violations → sanitize + flag.
- **Confidence:** Deterministic pass/fail.
- **Prompt strategy:** Rule-based verification + LLM entailment checks.

## 5.3 Agent DAG (dependency order)

```
classification → validation
validation → threat_intel, correlation, fp, attack, relationship
threat_intel → risk, summary, recommendation
correlation → attack, actor, campaign, relationship, summary
risk → summary, recommendation, report
fp → risk, summary
attack → actor, campaign, summary, report
actor → campaign, report
campaign → report
relationship → correlation (feedback, bounded)
confidence ← (all)
summary → report
recommendation → report
qa ← (all, gate)
```

The orchestrator (next document) executes this DAG with parallelism, retries, timeouts, consensus,
and memory management.

---

Next: [AI Orchestrator](./06-ai-orchestrator.md)
