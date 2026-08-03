# 07 — Provider Architecture

Providers are the platform's intelligence sources. Each provider is an **isolated, versioned,
hot-swappable plugin** that conforms to a stable gRPC contract. The Provider Engine loads, runs,
supervises, and meters them.

## 7.1 Plugin Model

- **Runtime:** HashiCorp `go-plugin` over gRPC. Each provider is a separate signed binary launched
  as a child process by the worker. Process isolation means a provider crash never crashes the
  worker.
- **Contract (gRPC service `Provider`):**
  - `Capabilities() → Capabilities` — declares supported IOC types, supported operations, version,
    required credentials, rate-limit hints.
  - `Query(QueryRequest) → QueryResponse` — enrich a single IOC.
  - `Health() → HealthStatus` — liveness/readiness.
  - `Shutdown()` — graceful stop.
- **Manifest:** each provider ships a `provider.yaml` declaring id, version, capabilities, rate
  limits, credential requirements, normalization mapper reference, and signing info.
- **Signing:** provider binaries are cosign-signed; the engine verifies the signature and the
  publisher identity before loading. Unsigned providers are rejected in production (configurable in
  dev).

## 7.2 Isolation

- **Process isolation:** each provider runs in its own process; resource limits (CPU/memory/IO) via
  cgroups in Kubernetes.
- **Network isolation:** providers run with egress allowlists (network policies) to their declared
  endpoints only; no broad egress.
- **Credential isolation:** credentials are injected at process start from Vault; the provider
  never sees other providers' credentials.
- **Tenant isolation:** provider instances are per-tenant for credentials/rate limits where
  required; shared instances are used where credentials are platform-wide.

## 7.3 Hot-Swap and Auto-Discovery

- **Auto-discovery:** on startup and on a watch event, the engine scans a configured plugin
  directory (or a private registry) for provider manifests; new/updated providers are loaded
  without worker restart.
- **Hot-swap:** registering a new version of a provider triggers a rolling reload: new requests use
  the new version; in-flight requests finish on the old version; the old version is drained and
  shut down.
- **Versioning:** multiple versions of a provider can coexist; routing policy selects the version
  (e.g., canary 10% → 100%).

## 7.4 Capability Detection

- `Capabilities()` returns the set of IOC types a provider can enrich and the operations it
  supports (reputation, whois, ssl, geo, malware, etc.).
- The engine builds a routing table: IOC type × operation → providers. Tenant policy filters the
  set per request.

## 7.5 Provider Health

- **Liveness:** `Health()` polled periodically; failed probes increment a failure counter.
- **Readiness:** a provider is "ready" when healthy and not rate-limited or circuit-open.
- **Circuit breaker:** per provider, opens after N consecutive failures or sustained error rate;
  half-open probing before close.
- **Health metrics:** `provider_query_duration_seconds`, `provider_errors_total`,
  `provider_circuit_open`, `provider_rate_limited_total` — consumed by the Provider Health Agent.

## 7.6 Rate Limiting

- **Per-provider token bucket** in Redis (distributed). Bucket size and refill rate from the
  provider manifest (or overridden by tenant policy).
- **Per-tenant sub-limits** where a provider credential is shared across tenants.
- **Respect `Retry-After`** headers from providers; back off accordingly.
- **Global concurrency cap** per provider (bulkhead) to avoid overwhelming a source.

## 7.7 Retries

- **Policy:** exponential backoff with jitter; max 3 retries for transient errors (5xx, timeouts,
  429); no retry for 4xx (except 429).
- **Idempotency:** provider queries are read-only and naturally idempotent.
- **Wrapped** by `failsafe-go` (retry + circuit breaker + timeout + bulkhead composition).

## 7.8 Normalization Hooks

- Each provider manifest references a **normalization mapper** (a declarative mapping from the
  provider's JSON fields to the universal schema, plus optional Go/Python custom mapper for complex
  cases). See [Normalization Engine](./08-normalization-engine.md).

## 7.9 Caching

- **Provider response cache** in Redis, keyed by `provider_id|ioc_canonical|version`, with a
  per-provider TTL (from manifest) and a staleness policy per IOC type.
- **Cache invalidation:** on provider config change, on TTL expiry, and on explicit admin
  invalidation.
- **Cache-first:** workers serve from cache when fresh; otherwise call the provider and store.

## 7.10 Credential Management

- Credentials stored in Vault; referenced by the manifest via a Vault path (never the secret value).
- The engine fetches credentials at provider start via the Vault agent / Kubernetes auth.
- Rotation: Vault dynamic secrets where supported; otherwise admin-triggered rotation with rolling
  provider reload.

## 7.11 Provider Lifecycle States

```
Discovered → Verified → Loaded → Ready → (Degraded ↔ Ready) → Draining → Stopped
                                  ↘ CircuitOpen
```

## 7.12 Example Provider Catalogue (illustrative, not exhaustive)

| Provider | IOC types | Notes |
|---|---|---|
| VirusTotal (v3) | all | API key; rate-limited |
| AbuseIPDB | IPv4/IPv6 | abuse confidence score |
| GreyNoise | IPv4/IPv6 | classifier + tags |
| Shodan | IPv4/IPv6 | banners, ports, certs |
| URLhaus | URLs, domains | malicious URL feed |
| ThreatFox | all | abuse.ch |
| AlienVault OTX | all | pulses |
| MalwareBazaar | hashes | abuse.ch |
| MISP (self-hosted) | all | TAXII/MISP API |
| STIX/TAXII feeds | all | generic TAXII 2.1 client |
| WHOIS (RDAP) | domains, IPs | registration data |
| Certificate transparency | domains, IPs | cert → domain mapping |
| ASN/IPinfo/RIPE | IPs | ASN, geo |
| DNS resolvers | domains | passive DNS |
| Internal telemetry | all | customer-private |

Community providers are Apache-2.0; commercial providers are optional plugins shipped under their
respective terms.

---

Next: [Normalization Engine](./08-normalization-engine.md)
