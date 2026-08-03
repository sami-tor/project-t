# 08 — Normalization Engine

The Normalization Engine maps every provider response into **one universal schema**, merges
evidence across providers, deduplicates, assigns source confidence, and writes historical
time-series records. It is the foundation that makes correlation, scoring, and AI analysis
possible.

## 8.1 Universal Schema (NormalizedRecord)

```
NormalizedRecord {
  ioc: {
    type:           enum { ipv4, ipv6, domain, url, email, md5, sha1, sha256 }
    value:          string          // canonical form
    raw:            string          // original input
    canonicalized_at: timestamp
  }
  verdict: {
    label:          enum { benign, suspicious, malicious, unknown }
    severity:       enum { info, low, medium, high, critical }
    confidence:     float [0,1]     // unified confidence (Confidence Agent)
  }
  scores: {
    threat:         float [0,100]
    confidence:     float [0,100]
    reputation:     float [0,100]
    evidence:       float [0,100]
    breakdown:      [ { component, weight, value, evidence[] } ]
  }
  evidence: [ Evidence ]             // merged from all providers
  relationships: [ Edge ]            // from Correlation Engine
  reputation_history: [ Point ]      // from Timescale (summary)
  ai: {
    summary:        string
    recommendations:[ Recommendation ]
    attack_mappings:[ AttackMapping ]
    actors:         [ Actor ]
    campaigns:      [ Campaign ]
    report_markdown:string
    degraded_components: [ string ]
    needs_human_review: bool
  }
  provenance: {
    providers_queried: [ string ]
    providers_succeeded: [ string ]
    providers_failed:   [ { provider, reason } ]
    generated_at:       timestamp
    freshness_ttl:      duration
  }
}
```

### 8.1.1 Evidence unit

```
Evidence {
  id:             uuid
  provider:       string
  provider_version: string
  field:          string               // e.g., "reputation.score", "tags", "geo.cc"
  value:          any (typed)
  observed_at:    timestamp
  source_confidence: float [0,1]
  raw_ref:        s3_uri               // pointer to raw payload in S3
  metadata:       map
}
```

### 8.1.2 Edge (relationship)

```
Edge {
  from:           entity_ref
  to:             entity_ref
  type:           enum { resolves_to, registered_by, hosted_on, cert_seen, member_of_asn,
                          used_by_actor, part_of_campaign, hashes_to, seen_with,
                          maps_to_attack, ... }
  confidence:     float [0,1]
  evidence:       [ evidence_id ]
  first_seen:     timestamp
  last_seen:      timestamp
}
```

## 8.2 Normalization Process

1. **Canonicalization** (Rust parser service):
   - IPs: canonical IPv4/IPv6 form; reject reserved/bogon ranges unless explicitly allowed.
   - Domains: lowercased, Punycode (`xn--`), trailing dot stripped, public-suffix awareness.
   - URLs: scheme lowercased; default port stripped; IDN normalized; path/query preserved; reject
     disallowed schemes (e.g., `file://`, `javascript:`) per policy.
   - Emails: lowercased local part where safe; validate domain.
   - Hashes: lowercase hex; verify length matches algorithm.
2. **Per-provider mapping** (declarative mapper from manifest, optional custom mapper):
   - Map provider fields to universal `Evidence` units with `field`, `value`, `observed_at`.
   - Translate provider-specific verdicts/tags into the universal `verdict.label`/`severity` enum
     via a per-provider mapping table.
3. **Evidence merging**:
   - Same `(field, value)` from multiple providers → merged into one `Evidence` with a
     `provenance[]` list of contributing providers and a merged `source_confidence`.
   - Conflicting values (e.g., one provider says malicious, another benign) → both retained; the
     Confidence Agent and Threat Intel Agent resolve downstream.
4. **Source confidence assignment**:
   - `source_confidence = base_confidence(provider) × recency_factor × agreement_factor`.
   - `base_confidence` is a per-provider policy value (curated, tunable).
   - `recency_factor` decays with age (e.g., half-life 90 days for reputation evidence).
   - `agreement_factor` boosts confidence when multiple independent providers agree.

## 8.3 Deduplication

- **Canonical-key dedup:** evidence keyed by `ioc_canonical + field + value` is deduplicated.
- **Cross-provider dedup:** identical facts from different providers are merged (not dropped),
  preserving provenance.
- **Relationship dedup:** edges keyed by `(from, to, type)` are upserted with merged evidence and
  `last_seen` updates.

## 8.4 Source Confidence Model

| Provider class | Base confidence | Notes |
|---|---|---|
| Authoritative (e.g., registrar RDAP, CT logs, RIPE) | 0.9 | Ground truth for infrastructure facts |
| High-quality commercial CTI | 0.8 | Curated, paid |
| Reputable community feeds (abuse.ch, OTX) | 0.6 | Community-vetted |
| Aggregators (VirusTotal) | 0.5–0.7 | Depends on sub-source; per-field confidence |
| User-generated / community votes | 0.3 | Low base; boosted by agreement |
| Internal telemetry | 0.7 | Customer-specific; high relevance |

These are defaults; tunable via policy and by the Learning Agent (proposals only).

## 8.5 Evidence Merging Rules

- **Facts** (geo, ASN, registrar, certificate): authoritative source wins; others recorded as
  corroboration.
- **Verdicts** (malicious/benign): never overwritten; all retained; resolved by scoring/AI.
- **Tags/categories:** unioned with provenance per tag.
- **Scores:** retained per provider; the platform's own score is computed separately.
- **Timestamps:** `first_seen` = min across providers; `last_seen` = max.

## 8.6 Historical Records (Time-Series)

- Each evidence write also writes a row to a TimescaleDB hypertable keyed by `ioc_canonical +
  field`, enabling reputation trend analysis and the reputation score's historical component.
- Retention: 12 months hot, 24 months cold (S3 parquet), configurable per tenant.

## 8.7 Provenance and Replay

- Every `Evidence` carries `raw_ref` pointing to the original provider payload in S3 (WORM bucket).
- This enables full replay/re-derivation of any normalized record from raw payloads — critical for
  audit, dispute resolution, and re-normalization when mappers change.

## 8.8 Freshness and TTL

- Each IOC type has a default freshness TTL (e.g., IPs 6h, domains 24h, hashes 72h, URLs 12h).
- Stale records are served from cache with a `stale=true` flag while a refresh is triggered
  asynchronously (stale-while-revalidate).

## 8.9 Failure Handling

- A provider mapper error → quarantine the raw payload to S3, emit an `audit.events` record, and
  continue with other providers. The normalized record is still produced from remaining providers.
- Canonicalization failure (invalid IOC) → reject the request with a structured error.

---

Next: [Risk Scoring Engine](./09-risk-scoring-engine.md)
