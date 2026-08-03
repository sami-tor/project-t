# 15 — Observability

Observability is a first-class concern. Project-T emits metrics, structured logs, and distributed
traces from every service, with explicit SLOs, SLIs, error budgets, dashboards, and alerts.

## 15.1 Pillars

| Pillar | Tool |
|---|---|
| Metrics | Prometheus + Grafana |
| Logs | Loki + Grafana (structured `slog` JSON) |
| Traces | OpenTelemetry → Tempo + Grafana |
| Profiling | Pyroscope + Go `pprof` |
| AI observability | Langfuse (prompts, completions, evals) |

All four pillars correlate via `trace_id`, `request_id`, `tenant_id`, and `ioc_id` labels.

## 15.2 Metrics

### 15.2.1 Naming
- Prometheus naming conventions: `<subsystem>_<name>_<unit>{labels}`.
- All metrics include `tenant_id`, `service`, `version` labels where meaningful.

### 15.2.2 Core metric catalogue (selection)

| Metric | Type | Purpose |
|---|---|---|
| `http_requests_total` | counter | gateway RPS |
| `http_request_duration_seconds` | histogram | gateway latency |
| `enrich_requests_total` | counter | enrichment volume |
| `enrich_duration_seconds` | histogram | end-to-end enrichment latency |
| `enrich_cache_hit_total` | counter | cache effectiveness |
| `provider_query_duration_seconds` | histogram | per-provider latency |
| `provider_errors_total` | counter | per-provider errors |
| `provider_circuit_open` | gauge | circuit state |
| `provider_rate_limited_total` | counter | rate-limit hits |
| `queue_depth` | gauge | NATS stream depth |
| `worker_inflight` | gauge | in-flight enrichments |
| `ai_agent_duration_seconds` | histogram | per-agent latency |
| `ai_agent_tokens_total` | counter | token usage |
| `ai_agent_confidence` | histogram | agent confidence distribution |
| `ai_agent_degraded_total` | counter | degraded agent runs |
| `db_pool_in_use` | gauge | DB connection pool |
| `db_query_duration_seconds` | histogram | DB latency |
| `audit_events_total` | counter | audit volume |
| `cache_hit_ratio` | gauge | per-layer cache ratio |

## 15.3 Logging

- **Structured JSON** (`slog`) with fields: `ts`, `level`, `service`, `msg`, `trace_id`,
  `request_id`, `tenant_id`, `ioc_id`, `provider`, `error`, etc.
- **Levels:** DEBUG (off in prod), INFO, WARN, ERROR.
- **No secrets** in logs (CI redaction + review).
- **Sampling** for high-volume debug logs.
- **Loki** ingests via Promtail/Docker driver; retention: 30 days hot, 90 days cold (configurable).
- **Audit logs** are separate (see Security) and not subject to standard log retention.

## 15.4 Tracing

- **OpenTelemetry** SDK in all services; OTLP export to Tempo.
- **Trace propagation** through NATS headers to workers and the AI layer.
- **Sampling:** head-based 100% for errors/slow requests; tail-based sampling for representative
  traces.
- **Trace → log → metric correlation** in Grafana via `trace_id`.

## 15.5 Dashboards

| Dashboard | Audience |
|---|---|
| Platform Overview | SRE/on-call |
| Enrichment SLO | SRE |
| Provider Health | TI admins |
| AI Agents | AI engineers |
| Tenant Usage | Product/billing |
| Security & Audit | Security |
| Database & Cache | DBA/SRE |
| Cost (tokens, infra) | FinOps |

## 15.6 Alerts

- **Alertmanager** routes to on-call (PagerDuty/Grafana OnCall) and Slack/email.
- Alerts are SLO-based (error budget burn) plus symptom-based (queue depth, provider mass-failure,
  audit chain break, image signature failure).
- **Runbook links** in every alert annotation.

## 15.7 SLOs and SLIs

### 15.7.1 Service Level Indicators

| SLI | Definition |
|---|---|
| Availability | fraction of `GET /api/v1/iocs/{id}` and `POST /api/v1/enrich` returning non-5xx |
| Enrichment latency | p95 of `enrich_duration_seconds` (sync, warm) < 400 ms |
| Bulk throughput | sustained ≥ 5,000 IOCs/sec |
| Provider success | ≥ 95% of provider queries succeed (excluding 429) |
| AI availability | ≥ 99% of AI analyses return non-degraded |

### 15.7.2 Service Level Objectives

| SLO | Target | Window |
|---|---|---|
| API availability | 99.9% (community) / 99.95% (enterprise) | 30 days |
| Enrichment latency p95 (warm) | ≥ 99% of requests < 400 ms | 30 days |
| Enrichment latency p95 (cold) | ≥ 99% of requests < 2.5 s | 30 days |
| Bulk job completion | ≥ 99% of jobs complete within SLA by size | 30 days |

### 15.7.3 Error Budgets

- **Sloth** generates Prometheus SLO rules and error budget metrics.
- Error budget burn-rate alerts (fast-burn and slow-burn) trigger before SLO breach.
- Budget exhaustion → freeze risky deploys (policy-gated) and prioritize reliability work.

## 15.8 AI Observability

- **Langfuse** logs every agent invocation: prompt, completion, tokens, latency, confidence,
  degraded flag, trace context.
- **Eval harness** (promptfoo + golden set) runs nightly and on prompt changes; results dashboarded.
- **Drift detection** on agent confidence and verdict distributions over time.

## 15.9 Health Checks

- `/healthz` (liveness) and `/readyz` (readiness) per service.
- Readiness reflects critical downstream connectivity; liveness does not (to avoid cascading
  restarts).
- Used by Kubernetes for probes and by the gateway for routing.

## 15.10 Cost Observability

- Token usage per tenant (AI budget), infra cost per tenant (where attributable), storage growth.
- FinOps dashboard; alerts on anomalous spend.

---

Next: [Deployment](./16-deployment.md)
