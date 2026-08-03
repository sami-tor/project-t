# 09 — Risk Scoring Engine

The Risk Scoring Engine computes a **transparent, evidence-backed** risk assessment for every IOC.
It is **deterministic by design**; the AI Risk Scoring Agent may refine within bounded deltas but
never replaces the deterministic score. Every score is decomposable into its contributing evidence
so analysts (and downstream automations) can trust and audit it.

## 9.1 Score Dimensions

| Score | Range | Meaning |
|---|---|---|
| **Threat score** | 0–100 | Likelihood the IOC is malicious / harmful. |
| **Confidence score** | 0–100 | How confident the platform is in the threat score. |
| **Reputation score** | 0–100 | Historical reputation (trend + stability). |
| **Evidence score** | 0–100 | Quantity, quality, and agreement of underlying evidence. |

All four are returned together with a full `breakdown[]` of components, weights, and cited evidence
IDs.

## 9.2 Threat Score

`threat = clamp(0, 100, Σ (w_i · v_i))` normalized, where `v_i` is a normalized evidence signal and
`w_i` is its policy weight.

### 9.2.1 Evidence signals (examples)

| Signal | Source | Normalized value |
|---|---|---|
| Provider verdicts (malicious) | providers | fraction of malicious verdicts weighted by source confidence |
| Provider reputation scores | providers | normalized 0–1 |
| Community votes / reports | providers | normalized with low base confidence |
| Detection ratio (AV-style) | providers | detections/total |
| Tags indicating malware/phishing/C2 | providers | count weighted by tag severity |
| Relationship to known-malicious infra | correlation | fraction of malicious neighbors (1-hop) |
| Relationship to known actor/campaign | correlation | step function by attribution confidence |
| ATT&CK technique coverage | AI/correlation | technique count weighted by severity |
| First/last seen recency | evidence | recency factor |
| Sinkhole/CDN/cloud/benign signals | FP agent | negative contributions |

### 9.2.2 Weights

- Default weights are defined in policy (`scoring_weights.yaml`) and are tunable per tenant.
- Weights are normalized so `Σ w_i = 1` within the active signal set.
- Example default weights (illustrative):
  - Provider malicious verdicts: 0.30
  - Relationship to malicious infra: 0.20
  - Actor/campaign linkage: 0.15
  - Detection ratio: 0.10
  - Tags: 0.10
  - Recency: 0.05
  - FP signals (negative): 0.10

## 9.3 Confidence Score

`confidence = clamp(0, 100, 100 · (coverage · agreement · recency · source_quality))`

- **Coverage:** fraction of expected evidence dimensions present.
- **Agreement:** 1 − normalized variance across provider verdicts.
- **Recency:** mean recency factor of evidence.
- **Source quality:** mean `source_confidence` of contributing providers.

Low confidence never lowers the threat score; it lowers trust in the score (and gates auto-actions).

## 9.4 Reputation Score

`reputation = f(history)` over the Timescale evidence history:

- Trend slope of threat score over time.
- Stability (variance) of verdicts over time.
- Longevity (how long the IOC has been observed).
- Recency of last malicious observation.

A historically malicious IOC that has been benign for 12 months trends downward; a newly observed
IOC with no history gets a neutral reputation with low confidence.

## 9.5 Evidence Score

`evidence = clamp(0, 100, 100 · (quantity_norm · quality_norm · diversity_norm))`

- **Quantity:** number of evidence units (log-scaled, capped).
- **Quality:** mean `source_confidence`.
- **Diversity:** number of independent provider classes contributing (reduces single-source bias).

## 9.6 Verdict Mapping

The deterministic verdict is derived from the threat score and confidence:

| Threat | Confidence | Verdict |
|---|---|---|
| ≥ 80 | ≥ 60 | malicious |
| 60–80 | ≥ 60 | malicious (low confidence) |
| 30–60 | any | suspicious |
| < 30 | ≥ 60 | benign |
| < 30 | < 60 | unknown |
| any | < 40 | unknown |

The AI Threat Intel Agent may adjust the verdict label within policy (e.g., `malicious → suspicious`
when the FP Agent finds strong benign signals), with a cited rationale.

## 9.7 False Positive Reduction

- **Allowlists:** CDN/cloud/sinkhole IP ranges, known-benign domains (e.g., `google.com`),
  internal corporate ranges (tenant-configurable). Allowlist hits apply negative weight and can
  cap the threat score (e.g., cap at 20 for CDN IPs).
- **Shared hosting / dynamic DNS:** down-weight domain reputation when on shared/dynamic
  infrastructure.
- **Reputation poisoning detection:** detect anomalous spikes in community votes and down-weight.
- **Sinkhole detection:** sinkholed IPs are labeled as `sinkhole` (defensive), not malicious.
- **FP Agent override:** the FP Agent can reduce `threat` by up to 30 points with cited reasons.

## 9.8 Machine Learning Possibilities

The deterministic model is the system of record. ML is **additive and gated**:

- **Calibration model:** learns a mapping from deterministic scores to observed outcomes (using
  analyst feedback as labels) to produce a calibrated score displayed alongside the deterministic
  one. Never replaces the deterministic score.
- **Anomaly detection:** unsupervised models over feature vectors to flag novel infrastructure
  clusters for review.
- **Embedding-based similarity:** vector similarity for "similar to known-malicious" signals fed as
  an evidence signal (with low weight until validated).
- **Learning Agent proposals:** weight adjustments proposed via the Learning Agent, evaluated
  against the golden set, and promoted only after human approval.

All ML models are versioned, evaluated, and monitored for drift; explanations are always available
via the deterministic breakdown.

## 9.9 Explainability

Every response includes:

- The four scores.
- A `breakdown[]` listing every contributing signal, its weight, its value, and the evidence IDs
  that produced it.
- The AI summary and reasoning trace (cited evidence).
- The deterministic verdict and any AI adjustment with rationale.

An analyst can always answer "why is this score X?" from the response alone.

## 9.10 Policy and Tunability

- Weights, verdict thresholds, allowlists, and FP caps are policy (OPA + config), versioned in git.
- Per-tenant overrides are supported (enterprise edition).
- Changes are reviewed via PR and validated against the golden set in CI.

## 9.11 Failure Handling

- Missing evidence dimensions → lower confidence, never fail.
- Scoring engine exception → return `unknown` verdict with `scoring_degraded=true`; never crash the
  worker.

---

Next: [Correlation Engine](./10-correlation-engine.md)
