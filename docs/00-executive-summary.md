# 00 — Executive Summary

## 0.1 Problem

Modern Security Operations Centers (SOCs), threat intelligence teams, threat hunters, and incident
responders are overwhelmed by volume and fragmentation:

- **IOC volume.** A single incident can surface hundreds to thousands of IOCs across hashes,
  domains, IPs, URLs, and emails. Manual enrichment across 10–30 disjointed sources is infeasible.
- **Source fragmentation.** Intelligence is scattered across VirusTotal, AbuseIPDB, GreyNoise,
  Shodan, URLhaus, ThreatFox, AlienVault OTX, Mandiant, Recorded Future, commercial feeds, ISACs,
  internal telemetry, and many more. Each has a different schema, rate limit, confidence model,
  freshness cadence, and access method.
- **Normalization debt.** Each source reports "maliciousness" differently (scores, tags, verdicts,
  categories, community votes). Without a universal schema, correlation is impossible.
- **Correlation gap.** IOCs are rarely isolated. A domain resolves to an IP, hosted on an ASN,
  registered via a registrar, with a WHOIS history, behind a certificate, used in a campaign by a
  threat actor using malware mapped to MITRE ATT&CK. Existing tools rarely connect these graphs.
- **Explainability deficit.** Black-box risk scores are not analyst-trustable. Enterprises need
  evidence, source provenance, confidence, and reasoning — not just a number.
- **Scale mismatch.** Batch enrichment of millions of IOCs (e.g., from SIEM backfill or threat feed
  ingestion) requires horizontal scaling that script-based tools cannot provide.
- **Cost & lock-in.** Commercial platforms are expensive and opaque. Open-source alternatives are
  often single-source, single-purpose, or lack enterprise features (SSO, RBAC, audit, HA).

## 0.2 Vision

To become the **definitive open-source CTI and IOC enrichment platform**: a modular, cloud-native,
AI-native system that unifies fragmented intelligence into a single, explainable, correlated, and
risk-scored knowledge graph — comparable in engineering quality to commercial leaders, while
remaining extensible via a first-class plugin ecosystem and safe for enterprise deployment.

## 0.3 Mission

- Aggregate IOCs from any number of public, commercial, and private intelligence sources through a
  uniform provider abstraction.
- Normalize all evidence into one universal schema with explicit source confidence and provenance.
- Correlate IOCs into a threat knowledge graph (infrastructure, actors, campaigns, malware,
  ATT&CK).
- Score risk with a transparent, weighted, evidence-backed algorithm — never a black box.
- Augment analysts with a multi-agent AI system that classifies, correlates, summarizes, maps to
  ATT&CK, reduces false positives, and produces analyst-grade reports.
- Operate at enterprise scale (millions of IOCs/day) with high availability, observability, and
  security by design.
- Remain open-source friendly while leaving a clean path to commercial expansion.

## 0.4 Target Users

| User | Primary use |
|---|---|
| SOC analysts | Real-time IOC enrichment during triage and investigation |
| Threat intelligence analysts | Building and maintaining curated intel collections and campaigns |
| Threat hunters | Pivoting across correlated infrastructure and actor clusters |
| Incident responders | Bulk enrichment of IOCs extracted from incidents |
| Detection engineers | Feeding enriched, scored IOCs into SIEM/EDR detection content |
| Fraud & abuse teams | Domain/email/URL reputation for abuse workflows |
| MSSPs / MDRs | Multi-tenant enrichment for downstream customers |
| Researchers & academics | Open dataset and explainable scoring for CTI research |
| Product security teams | Supply-chain and infrastructure risk assessment |

## 0.5 Expected Scale

The platform is designed for the following target envelopes (production cluster, conservative
estimates; see [Performance Architecture](./14-performance-architecture.md)):

| Metric | Target |
|---|---|
| Single IOC enrichment latency (p95, warm cache) | < 400 ms |
| Single IOC enrichment latency (p95, cold, parallel providers) | < 2.5 s |
| Bulk enrichment throughput | ≥ 5,000 IOCs/sec sustained per cluster |
| Daily enrichment capacity | ≥ 100M IOC requests/day |
| Concurrent API clients | ≥ 10,000 |
| Active IOCs in graph | ≥ 500M |
| Evidence records (time-series) | ≥ 5B retained 12 months |
| Providers integrated | 50+ (community + commercial) |
| Availability (SLO) | 99.9% (community), 99.95% (enterprise) |

## 0.6 Business Value

- **Faster mean-time-to-detect (MTTD) and mean-time-to-respond (MTTR)** by collapsing enrichment
  from minutes of manual pivoting to sub-second automated correlation.
- **Analyst leverage.** One analyst performs the work of many by relying on AI summarization,
  correlation, and false-positive reduction.
- **Cost reduction.** Open-source core reduces dependency on expensive commercial seats; commercial
  providers are integrated as optional plugins, preserving existing investments.
- **Decision quality.** Explainable, evidence-backed scoring reduces false positives and increases
  trust in automated actions (e.g., blocklist generation).
- **Defensibility.** A correlated graph of infrastructure, actors, and campaigns is a durable
  organizational asset that compounds in value over time.

## 0.7 Commercial Potential

Project-T is architected for a credible open-core commercial trajectory:

- **Open core.** Engine, providers, normalization, scoring, correlation, and the AI layer remain
  Apache-2.0. The community edition is fully production-usable.
- **Enterprise edition (future).** Multi-tenancy, SSO/SAML, advanced RBAC, audit export, SLA
  support, additional commercial provider adapters, on-prem air-gapped deployment, and premium
  AI models.
- **Cloud SaaS (future).** Hosted multi-tenant SaaS with usage-based pricing, identical API surface
  to the open-source edition — enabling hybrid and on-prem-to-cloud migration without lock-in.
- **Marketplace.** A provider and AI-agent plugin marketplace with revenue share, enabling
  third-party commercial intelligence vendors to distribute adapters.
- **Professional services.** Implementation, custom provider development, and managed detection
  integrations.

## 0.8 Future Expansion

- **STIX 2.1 / TAXII 2.1** production and consumption for intel sharing communities.
- **Detection-as-code** generation from enriched IOCs (Sigma, YARA, Suricata, Snort).
- **Auto-blocklist** publishing to firewalls, proxies, EDR, and SIEM.
- **Threat actor & campaign authoring** workbench with timeline and TTP mapping.
- **Vector search** over the threat graph for semantic "similar infrastructure" queries.
- **Streaming enrichment** via Kafka/Redpanda connectors for real-time pipelines.
- **Federated enrichment** across Project-T instances (peer-to-peer intel sharing with consent).
- **Mobile & edge analysts** via a thin web frontend and offline-capable report export.

---

Next: [System Objectives](./01-system-objectives.md)
