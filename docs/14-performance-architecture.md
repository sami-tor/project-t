# 14 — Performance Architecture

This document defines the caching, concurrency, scaling, and throughput strategy that lets
Project-T serve millions of IOC enrichments per day with sub-second warm latency.

## 14.1 Caching Strategy

### 14.1.1 Cache layers

| Layer | Store | Key | TTL | Invalidation |
|---|---|---|---|---|
| Normalized result cache | Redis | `ioc:{tenant}:{type}:{canonical}:v{n}` | per IOC type (e.g., IP 6h, domain 24h, hash 72h) | TTL; admin invalidation; provider config change |
| Provider response cache | Redis | `prov:{provider}:{ioc}:v{ver}` | per provider manifest | TTL; provider reload |
| Scoring cache | Redis | `score:{ioc}:v{n}` | = result cache TTL | recomputed on evidence change |
| Graph traversal cache | Redis | `graph:{start}:{hops}:{filter_hash}` | 5 min | on `correlation.updated` for affected nodes |
| AI context cache | Redis | `ai:{ioc}:ctx` | 1 h | on evidence change |
| Search cache | Redis | `search:{tenant}:{query_hash}` | 60 s | TTL only |
| Static UI | CDN | path | 1 y (immutable assets) | build hash in filename |

### 14.1.2 Cache-first serving

- Workers serve from cache when fresh; otherwise call providers and store.
- **Stale-while-revalidate:** stale records served with `stale=true` while a refresh runs
  asynchronously (sync mode returns stale + triggers refresh; async mode returns tracking ID).

### 14.1.3 Cache hit ratio target

- ≥ 70% for repeat IOCs in steady state (SOCs re-query the same IOCs frequently).
- Monitored via `cache_hit_ratio` metric per layer.

## 14.2 Redis Configuration

- **Cluster mode** with hash-slot sharding; AOF + RDB persistence; replicas for HA.
- **Memory policy:** `allkeys-lru` with a sized eviction budget per cache class (namespaced keys).
- **Pipelining** for batch writes; **lua scripts** for atomic rate-limit + dedup.
- **TLS** enabled; ACLs per service.

## 14.3 Memory Optimization (Go services)

- `slog` with zero-allocation structured logging on hot paths.
- Object pooling (`sync.Pool`) for hot allocations (evidence records, response builders).
- `pprof` + Pyroscope continuous profiling; heap budgets per pod.
- Protobuf for internal RPCs (smaller, faster than JSON).
- Streaming JSON responses (encoder to `http.ResponseWriter`) to avoid buffering.

## 14.4 Connection Pooling

- Postgres: `pgx` pool sized per worker (e.g., 20 conns); PgBouncer in front for large clusters.
- Redis: pooled connections; pipelined commands.
- OpenSearch: pooled HTTP clients; keep-alive.
- NATS: shared connection per worker with reconnect/backoff.
- Provider HTTP: pooled transport with per-host connection caps; HTTP/2 where supported.

## 14.5 Concurrency Model

- **Workers:** goroutines per request; per-provider fan-out via a bounded semaphore (default 64).
- **Provider engine:** per-provider bulkhead (max concurrent calls) + per-provider circuit breaker.
- **AI layer:** asyncio + bounded semaphore per tenant/model; token budget enforcement.
- **Bulkhead isolation:** provider failures cannot exhaust worker goroutines; AI failures cannot
  block enrichment.

## 14.6 Horizontal Scaling

- **Stateless services** (gateway, coordinator, search, admin, workers, AI gateway, AI
  orchestrator) autoscale on RPS / queue depth / CPU.
- **KEDA** scales workers on NATS queue depth and AI on RPS.
- **PodDisruptionBudgets** ensure quorum during node drains.
- **Affinity/anti-affinity** spreads replicas across AZs.

## 14.7 Load Balancing

- Cloud LB / ingress in front of the gateway (L7); round-robin + least-connections.
- Internal gRPC load balancing via Linkerd (per-request, client-side).
- NATS cluster for queue HA; consumers balanced across workers.

## 14.8 Queue Strategy

- **NATS JetStream** durable streams with consumer groups.
- **Partitioning** by IOC type for cache affinity (separate streams/subjects per type).
- **At-least-once** delivery; idempotent workers; ack after persist.
- **Backpressure:** when queue depth exceeds threshold, coordinator returns 202 (async) instead of
  waiting; bulk jobs throttle submission.
- **Dead-letter** stream for poison messages after N redeliveries.

## 14.9 Expected Throughput

| Path | Target |
|---|---|
| Gateway RPS per replica | ~5,000 |
| Worker enrichments/sec per replica | ~200 (cold), ~2,000 (warm) |
| Cluster bulk throughput | ≥ 5,000 IOCs/sec sustained |
| AI analyses/sec per orchestrator replica | ~20 (bounded by model latency) |
| Postgres writes/sec | ~50,000 (partitioned, batched) |
| OpenSearch indexing lag | < 5 s |

## 14.10 Database Performance

- Read replicas for search/graph; primary for writes.
- Partitioning + Timescale hypertables keep working sets small.
- Batched writes from workers (e.g., evidence in batches of 100).
- Connection pooling (PgBouncer transaction mode).
- Vacuum/analyze tuning; autovacuum scaled to write volume.

## 14.11 Search Performance

- OpenSearch sharded by IOC type; replica shards for HA and read throughput.
- k-NN (HNSW) for vector search; tuned `ef_search` per workload.
- Aggregations cached for hot queries.

## 14.12 AI Performance

- Local models on a dedicated GPU node pool; autoscaled on queue depth.
- Model concurrency via vLLM continuous batching.
- Critical-path agents only in sync mode; report/actor/campaign async when budget tight.
- Caching of agent outputs keyed by `(ioc, evidence_hash, agent_version)`.

## 14.13 Performance Testing

- k6 load tests in CI (nightly) and pre-release; targets from §14.9.
- Performance regression alerts on p95/p99 latency and throughput.

## 14.14 Capacity Planning

- Per-tenant usage metrics drive capacity decisions.
- Predictive scaling on diurnal patterns (KEDA + custom external scalers).

---

Next: [Observability](./15-observability.md)
