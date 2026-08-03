# 13 — Security Architecture

Project-T is designed for enterprise deployment with **Zero Trust**, **least privilege**, and
**defense in depth** as foundational principles. This document covers identity, network, supply
chain, application, data, and operational security — plus threat modeling and disaster recovery.

> Scope note: This document covers **defensive, production-grade** security engineering. It does
> not include techniques for concealing infrastructure or evading scanning.

## 13.1 Zero Trust & Least Privilege

- **Never trust, always verify:** no implicit trust based on network location. Every request is
  authenticated, authorized, and encrypted.
- **Least privilege:** every service, token, secret, and identity has the minimum scope required.
- **Default deny:** OPA policies default to deny; explicit allow rules grant access.
- **Just-in-time access:** admin access is time-bound and audited (break-glass with review).

## 13.2 Identity & Access Management

- **Users:** OIDC (PKCE) via enterprise IdP (Keycloak self-host, or Okta/Azure AD/Google for
  enterprise). SAML bridge for legacy IdPs.
- **API clients:** API keys (Argon2id-hashed, scoped, rotatable, expiring) or mTLS (enterprise).
- **Service-to-service:** mTLS via Linkerd with SPIFFE/SPIRE workload identities; no long-lived
  shared secrets.
- **RBAC:** roles → permissions; bindings → user/tenant/scope. Permissions are granular
  (`ioc:read`, `ioc:enrich`, `provider:manage`, `agent:manage`, `policy:manage`, `audit:read`,
  `admin:*`).
- **ABAC:** OPA/Rego policies for contextual rules (e.g., "analysts may not export during
  incident freeze").
- **Multi-tenancy:** tenant isolation enforced at app + Postgres RLS + vector index scope.

## 13.3 Secrets Management

- **HashiCorp Vault** (or cloud KMS + External Secrets Operator) as the single source of secrets.
- No secrets in env, images, Helm values, or git. CI redacts secrets from logs.
- **Dynamic secrets** where supported (DB credentials, cloud STS).
- **Rotation:** automated for dynamic; admin-triggered with rolling reload for static.
- **Audit:** Vault audit log captured into the platform audit pipeline.

## 13.4 Network Security

- **mTLS everywhere** between services (Linkerd, automatic).
- **Private service networking:** DB, OpenSearch, Redis, S3 accessed via private endpoints; no
  public exposure.
- **Network segmentation:** Kubernetes NetworkPolicies restrict egress per namespace; providers
  have per-provider egress allowlists.
- **Reverse proxy / ingress:** TLS termination, WAF integration (Cloudflare/AWS WAF/Azure Front
  Door) optional in front of the gateway.
- **Egress control:** providers may only egress to their declared endpoints; default deny egress
  for workers except to providers, data stores, and the AI layer.

## 13.5 Container & Supply Chain Security

- **Base images:** distroless/scratch; pinned by digest.
- **Image signing:** Sigstore `cosign` keyless signing (OIDC-based) with Rekor transparency log.
- **Admission control:** Kyverno/OPA Gatekeeper verifies signatures, requires SBOM, enforces CVE
  policy at deploy time.
- **SBOM:** Syft generates CycloneDX + SPDX per image; stored in S3 and in the image attestation.
- **Dependency scanning:** `govulncheck`, `pip-audit`, `cargo-audit`, Grype in CI and admission.
- **License compliance:** `go-licenses`, `pip-licenses`, `cargo-deny` enforce an allowlist.
- **Reproducible builds:** `ko` (Go), `uv` (Python), pinned lockfiles, build provenance attested.
- **Provenance:** SLSA Level 3 target; build provenance attested via Sigstore.

## 13.6 Application Security

- **Input validation:** every IOC validated (type, format, length) at the gateway and in workers.
  Rust parsers handle untrusted input with memory safety.
- **Output encoding:** JSON responses encoded by the framework; no manual string building.
- **SQL injection prevention:** parameterized queries / ORM only; no string concatenation. RLS as
  backstop.
- **Command injection prevention:** no shell invocation from request data; providers execute
  isolated binaries with bounded args.
- **SSRF prevention:** providers' egress is allowlisted; the platform does not fetch user-supplied
  URLs (IOCs are queried via providers, not fetched directly). Any URL-fetch feature (future) uses
  an allowlisted fetcher with metadata-only mode by default.
- **XXE prevention:** no XML parsing of untrusted input; where XML is unavoidable, external entity
  resolution disabled.
- **Deserialization:** no unsafe deserialization; typed schemas (Pydantic, protobuf).
- **Request size limits:** 1 MB default (10 MB bulk); enforced at gateway.
- **Timeouts:** per-endpoint and per-provider timeouts; never unbounded.
- **Retries:** bounded, with backoff and jitter; idempotent.
- **Circuit breakers:** per provider and per downstream (failsafe-go).
- **Rate limiting:** per identity and per tenant (Redis token bucket).
- **CSRF:** stateless JWT + SameSite cookies for the UI; no cookie-based API auth for programmatic
  clients.
- **CORS:** strict allowlist per tenant; no wildcard in production.
- **Content Security Policy, HSTS, X-Content-Type-Options** on the UI.

## 13.7 Data Security

- **Encryption in transit:** TLS 1.2+ externally; mTLS internally.
- **Encryption at rest:** Postgres TDE / cloud-managed encryption; S3 SSE-KMS; Redis TLS + at-rest
  encryption; backups encrypted.
- **Key management:** KMS-managed keys with rotation; envelope encryption for S3 objects.
- **PII minimization:** WHOIS email/registrant data treated as PII; access logged; retention per
  policy.
- **Data classification:** TLP-aware (TLP:CLEAR/AMBER/RED/GREEN) on reports and exports.

## 13.8 Audit Logging

- **Tamper-resistant:** append-only `audit_events` table with a hash chain (`prev_hash`, `hash`);
  replicated to a WORM S3 bucket (object lock).
- **Scope:** all auth decisions, privileged actions, data access, config/policy changes, provider
  changes, AI agent approvals, exports.
- **Correlation:** every record carries `request_id`, `trace_id`, `actor`, `tenant_id`.
- **Retention:** 24 months hot, 7 years cold (compliance).
- **Integrity verification:** periodic chain verification job.

## 13.9 Secure Configuration

- **Defaults secure:** no default credentials, no admin/admin, auth required by default.
- **Config as code:** policies, provider configs, scoring weights in git; reviewed via PR.
- **Drift detection:** OPA/Kyverno + Argo CD detect config drift.
- **Hardening:** containers run as non-root, read-only root filesystem, dropped capabilities,
  seccomp profiles, AppArmor/SELinux where supported.

## 13.10 Health, Readiness, Liveness

- `/healthz` (liveness) and `/readyz` (readiness) on every service; used by Kubernetes.
- Readiness gates on DB/Redis/NATS connectivity; liveness independent of downstreams to avoid
  cascading restarts.

## 13.11 Threat Modeling

Per-component STRIDE-based threat modeling maintained in `docs/security/threat-model/`:

| Component | Key threats | Mitigations |
|---|---|---|
| Gateway | credential stuffing, token theft, DoS | rate limit, mTLS, short-lived JWT, JTI revocation, WAF |
| Workers | provider compromise, malicious plugin | process isolation, signed plugins, egress allowlist, cgroups |
| Provider plugins | credential exfiltration, SSRF | Vault injection, per-provider egress, no shared creds |
| AI layer | prompt injection, hallucination, data exfiltration via model | grounding-only context, QA agent, output schema validation, no egress, red-team evals |
| DB | SQLi, tenant bleed | parameterized queries, RLS, tenant_id everywhere |
| Object storage | bucket public exposure | private buckets, SSE-KMS, pre-signed URLs, bucket policies |
| Audit | tampering | hash chain, WORM object lock, verification job |
| Supply chain | malicious deps, image tampering | SBOM, signing, admission control, dependency scanning |

### 13.11.1 AI-specific threats (detailed)

- **Prompt injection via IOC values:** IOC strings (`value`) are treated as untrusted data, never
  as instructions; the prompt template structures them as quoted data fields. The QA Agent rejects
  outputs that deviate from the grounded evidence.
- **Hallucinated ATT&CK/actor/campaign mappings:** all mappings validated against the KB; unknown
  IDs rejected.
- **Model data exfiltration:** the AI layer has no internet egress; models are local or via a
  vetted proxy; hosted-model usage is policy-gated and tenant-opt-in.
- **Adversarial feedback poisoning:** analyst feedback is reviewed; the Learning Agent only
  proposes changes, never auto-applies; changes pass eval before promotion.

## 13.12 Disaster Recovery & Business Continuity

- **RPO ≤ 15 min** (WAL streaming); **RTO ≤ 4 h** (enterprise) via standby promotion + IaC rebuild.
- **Multi-AZ** deployment; **multi-region** (enterprise) for DR.
- **Backups:** WAL + daily base + weekly logical; cross-region replication; quarterly restore
  drills.
- **Runbooks:** documented incident response, provider outage, DB failover, ransomware recovery.
- **Business continuity:** degraded modes (cache-first, partial providers) keep the platform
  usable during partial outages.

## 13.13 Incident Response Considerations

- Alerts on: auth anomalies, rate-limit storms, provider mass-failure, audit chain break, image
  signature failure, SBOM/CVE policy violation.
- Forensic readiness: full request traces (Tempo), structured logs (Loki), raw provider payloads
  (S3 WORM), audit chain.
- Incident roles: on-call, incident commander, comms; defined in `docs/security/incident-response.md`.

## 13.14 Compliance Hooks (enterprise)

- SOC 2 / ISO 27001 / NIST CSF mapping documented; control evidence generated from audit + config
  as code. (Project-T provides the hooks; certification is the operator's responsibility.)

---

Next: [Performance Architecture](./14-performance-architecture.md)
