# 19 — Testing Strategy

Project-T applies layered testing across the stack, with explicit strategies for providers and AI
agents — the two areas where naive testing fails.

## 19.1 Test Pyramid

```
        ┌─────────────┐
        │   E2E /     │  few, slow, high-confidence (Playwright, k6, prod-like)
        │  Load / Sec │
        ├─────────────┤
        │ Integration │  service + real deps via testcontainers
        ├─────────────┤
        │   Contract  │  Pact (consumer-driven) + buf breaking checks
        ├─────────────┤
        │    Unit     │  many, fast, deterministic
        └─────────────┘
```

## 19.2 Unit Tests

- **Go:** `testify` + table-driven tests; pure functions for normalization, scoring, correlation
  extractors, canonicalization. Target ≥ 80% line coverage on core engines.
- **Python:** `pytest` + `pytest-asyncio`; agent I/O schema tests with Pydantic; deterministic
  agent logic (classification, validation, confidence) fully unit-tested.
- **Rust:** `cargo test` for parsers with property-based tests (`proptest`) for canonicalization.
- **TS:** Vitest for UI components and BFF resolvers.

## 19.3 Integration Tests

- **testcontainers-go** spins real Postgres+Timescale+AGE+pgvector, Redis, NATS, OpenSearch, MinIO
  per test run.
- Worker integration tests: end-to-enrichment with mock providers, real normalization/scoring/
  correlation/persistence.
- AI integration tests: orchestrator with mocked Model Gateway and real memory stores.

## 19.4 Contract Tests

- **Pact** consumer-driven contracts between gateway ↔ internal services and BFF ↔ gateway.
- **buf breaking-change** checks prevent incompatible proto changes.
- **OpenAPI diff** checks prevent incompatible REST changes within a major version.

## 19.5 Load & Performance Tests

- **k6** scripts in `test/load/`: single-IOC latency, bulk throughput, search/graph traversal,
  AI orchestrator concurrency.
- Nightly CI run; performance regression alerts on p95/p99 and throughput.
- Pre-release soak tests (1h sustained) against staging.

## 19.6 Security Tests

- **SAST:** `gosec`, `bandit`, `gitleaks`, Semgrep.
- **SCA:** `govulncheck`, `pip-audit`, `cargo-audit`, Grype (image + lockfile).
- **DAST:** OWASP ZAP baseline scan against staging; nuclei templates for known issues.
- **Container:** Trivy image scan in CI and admission; Kyverno policies enforce.
- **Secrets:** `gitleaks` on every PR; pre-commit hook.
- **Threat-model validation:** periodic red-team exercises against staging (enterprise).

## 19.7 Regression Tests

- **Golden set** of IOCs with expected normalized records, scores, correlations, and AI conclusions
  (in `test/golden/`).
- Every PR runs the golden set; diffs require review and golden update with rationale.
- Scoring/normalization changes are validated against the golden set before merge.

## 19.8 Provider Mocking

- **Mock provider** (`providers/_mock/`) implements the provider gRPC contract with canned
  responses, latency injection, and failure injection.
- **Record/replay:** a recorder captures real provider responses (sanitized) into fixtures for
  deterministic replay in CI (no live provider calls in CI).
- **Provider conformance suite:** every provider must pass a conformance test (capabilities,
  query, health, normalization mapper output) before being listed.

## 19.9 AI Agent Testing

- **Unit:** each agent's deterministic logic and Pydantic schemas.
- **Eval harness:** `promptfoo` + custom harness over the golden set; metrics: verdict accuracy,
  ATT&CK mapping precision/recall, hallucination rate (uncited claims), schema validity,
  confidence calibration.
- **Regression:** nightly eval; PRs that change prompts run eval and report deltas.
- **Red-team prompts:** a curated set of adversarial IOC values (prompt-injection attempts) to
  verify the QA Agent rejects injection and the system stays grounded.
- **Model swap tests:** eval runs against local + hosted models to verify abstraction.
- **Drift monitoring:** agent confidence and verdict distributions tracked over time.

## 19.10 Test Data & Privacy

- Fixtures use synthetic IOCs and sanitized provider payloads; no real PII in fixtures.
- A `fixtures/scrub` tool redacts PII from recorded payloads before committing.

## 19.11 CI Gates

- PR required: lint, unit, integration, contract, security (SAST/SCA/secrets), golden set, eval
  delta (if prompts changed), docs lint.
- Release required: load, soak, DAST, image signing + SBOM, breaking-change checks.

## 19.12 Environments

- **dev:** local Compose; ephemeral per developer.
- **staging:** shared cloud env; prod-like; load/DAST/soak targets.
- **prod:** signed images only; canary/blue-green.

## 19.13 Test Reporting

- JUnit XML from Go/Python; Allure or GitHub Actions test reports; coverage uploaded to Codecov
  (or self-hosted).
- Eval results dashboarded in Grafana + Langfuse.

---

Next: [Roadmap](./20-roadmap.md)
