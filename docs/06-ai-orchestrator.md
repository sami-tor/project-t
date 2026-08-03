# 06 — AI Orchestrator

The AI Orchestrator is the runtime that executes the agent DAG defined in
[AI Architecture](./05-ai-architecture.md). It is implemented as a **stateful LangGraph** agent
graph with externalized memory, deterministic control flow, and explicit consensus/confidence
voting. It runs inside the Python AI layer behind the AI Gateway gRPC boundary.

## 6.1 Responsibilities

- Execute the agent DAG with correct ordering and maximal parallelism.
- Manage agent retries, timeouts, and fallbacks.
- Resolve conflicts between agents (consensus + confidence voting).
- Manage short-term, structured, and vector memory.
- Enforce token/credit budgets and trace propagation.
- Gate the final response through the QA Agent.
- Stream progress events to the data plane for live UI updates.

## 6.2 Execution Model

- **Graph, not free agents.** Agents are nodes in a LangGraph `StateGraph`; edges are the
  dependencies from §5.3. The graph is compiled once at startup and reused.
- **State object** carries: request context, normalized record, evidence, scores, relationships,
  per-agent outputs, memory handles, budget counters, trace context.
- **Parallel execution.** Agents whose dependencies are satisfied run concurrently (asyncio + a
  bounded semaphore). The semaphore size is configurable per tenant/model.
- **Deterministic core.** Classification, validation, scoring, and confidence use deterministic
  implementations; LLM agents wrap them and may refine within bounded deltas.
- **Bounded feedback.** The `relationship → correlation` feedback edge is bounded to one iteration
  to prevent runaway loops.

## 6.3 Execution Order (typical)

1. `classification` (deterministic) →
2. `validation` (deterministic) in parallel with evidence ingestion →
3. fan-out: `threat_intel`, `correlation`, `fp`, `attack`, `relationship` (parallel) →
4. `risk` (after `threat_intel` + `fp`) →
5. `actor`, `campaign` (after `correlation` + `attack`) →
6. `confidence` (after all producers) →
7. `summary` (after `threat_intel`, `correlation`, `risk`, `fp`, `attack`) →
8. `recommendation` (after `threat_intel`, `risk`) →
9. `report` (after `summary`, `recommendation`, `actor`, `campaign`, `attack`) →
10. `qa` (gate) →
11. final response assembly.

`memory`, `learning`, `provider_health`, `plugin_suggestion`, `documentation`, `research` run
asynchronously or on schedule, not in the critical path.

## 6.4 Retry, Timeout, and Fallback

- **Per-agent timeout** (default per agent, e.g., 2–8 s). On timeout: invoke the agent's declared
  fallback (deterministic result, template, or skip with `degraded`).
- **Retry policy:** up to 2 retries with a repair prompt on schema validation failure; exponential
  backoff; no retry on policy violations.
- **Model fallback:** if the primary model times out or errors, the Model Gateway routes to a
  smaller/local fallback model (configured per agent).
- **Cascading degradation:** if `threat_intel` degrades, `risk` uses the deterministic score; if
  `correlation` degrades, `attack`/`actor`/`campaign` skip; the final response always includes a
  `degraded_components[]` list.

## 6.5 Conflict Resolution & Consensus

- **Confidence voting.** When multiple agents opine on the same dimension (e.g., verdict from
  `threat_intel` vs. adjusted verdict from `risk`), the Confidence Agent computes a weighted
  consensus: `weight_i = confidence_i × authority_i`, where authority is a per-agent policy weight.
- **Outlier down-weighting.** Agents whose conclusion deviates beyond a policy threshold from the
  group are down-weighted and flagged in `conflict_notes`.
- **Tie-breaking.** On exact ties, the conservative (lower-severity) conclusion wins by default;
  policy can invert this per IOC type.
- **Human escalation.** Unresolvable conflicts (variance above threshold) are flagged
  `needs_human_review=true` and surfaced in the UI; no auto-action.

## 6.6 Task Delegation

- The orchestrator can **delegate sub-tasks** to specialized agents dynamically (e.g., ask the
  `research` agent to gather KB context for `attack` if confidence is low). Delegation is bounded
  by budget and depth (max 1 delegation hop in v1).
- Delegation requests are queued in an in-process async channel with their own timeouts.

## 6.7 Memory Architecture

### 6.7.1 Short-term memory (request-scoped)
- The LangGraph `State` object itself; lives for the duration of a request; not persisted.
- Holds intermediate agent outputs, grounding bundle, and budget counters.

### 6.7.2 Structured memory (durable, relational)
- Postgres tables: `actor_profiles`, `campaign_profiles`, `attack_mappings`, `provider_health`,
  `feedback`, `learning_proposals`, `calibration`.
- Used by `actor`, `campaign`, `attack`, `provider_health`, `learning`, `confidence`.
- Read-heavy; cached in Redis with short TTL.

### 6.7.3 Vector memory (semantic)
- pgvector store of embeddings for: prior IOC analyses, cluster signatures, ATT&CK technique
  descriptions, actor TTPs.
- Used by `threat_intel`, `correlation`, `relationship`, `research`, `actor`, `campaign` for
  similarity/analogy retrieval.
- Embedding model: `sentence-transformers` (default) or a configurable hosted embedding model.
- Index: HNSW on pgvector; dimension per model.

### 6.7.4 Long-term memory (cross-request)
- Composed of structured + vector memory. The Memory Agent governs what is persisted: only
  high-confidence, novel, or analyst-confirmed outputs are written.
- Retention policy: structured memory retained per data retention (see
  [Database Design](./11-database-design.md)); vector memory pruned by recency × confidence.

### 6.7.5 Memory isolation
- Per-tenant memory isolation is enforced at the query layer (tenant-scoped indexes/tables).
- Cross-tenant memory sharing is opt-in and policy-gated (e.g., shared ATT&CK KB).

## 6.8 Budgets and Guardrails

- **Token budget** per request (per tenant), enforced by the AI Gateway; orchestrator tracks
  consumption and short-circuits low-priority agents when near budget.
- **Credit budget** for hosted models (cost control); local models are free.
- **Latency budget** per request; agents beyond the critical path are skipped if budget is
  exhausted.
- **Content guardrails:** every model output is schema-validated; the QA Agent rejects uncited
  claims and policy violations.

## 6.9 Tracing and Observability

- Every agent invocation is an OpenTelemetry span (service: `ai-orchestrator`, span: `agent.<id>`).
- Langfuse captures prompts, completions, token usage, and latency for QA and eval.
- Metrics per agent: `ai_agent_duration_seconds`, `ai_agent_tokens_total`,
  `ai_agent_confidence`, `ai_agent_degraded_total`, `ai_agent_fallback_total`.

## 6.10 Failure Handling (orchestrator-level)

- **Agent exception:** caught, logged, agent marked `degraded`, fallback invoked; other agents
  continue.
- **Model unavailable:** Model Gateway returns `model_unavailable`; orchestrator uses fallback
  model or skips agent.
- **Budget exhausted:** orchestrator skips non-critical agents (priority order:
  classification/validation/threat_intel/risk/summary are critical; report/recommendation/
  actor/campaign are important; relationship/plugin_suggestion/documentation are optional).
- **QA failure:** sanitize outputs (strip unverified claims), downgrade confidence, flag
  `needs_human_review`; never return unverified claims as fact.

## 6.11 Determinism and Reproducibility

- Agent graphs and prompts are versioned (`agent.<id>.v<n>`); the version is recorded in every
  response for reproducibility.
- Temperature is configurable per agent (0 for classification/validation/qa; low for others).
- The eval harness (promptfoo + golden set) runs on every prompt change and on a nightly schedule.

---

Next: [Provider Architecture](./07-provider-architecture.md)
