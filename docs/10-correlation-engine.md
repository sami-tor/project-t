# 10 — Correlation Engine

The Correlation Engine discovers and persists **relationships** across IOCs and the broader threat
landscape: infrastructure (IP, ASN, cert, WHOIS, registrar), identity (email), files (hashes),
actors, campaigns, malware, victims, and MITRE ATT&CK. It builds a **threat knowledge graph** that
powers pivoting, clustering, and AI analysis.

## 10.1 Graph Model

- **Nodes (entities):** `ioc`, `ip`, `domain`, `url`, `email`, `hash`, `asn`, `registrar`,
  `certificate`, `whois_record`, `actor`, `campaign`, `malware_family`, `victim`, `attack_technique`.
- **Edges (relationships):** typed, weighted by confidence, with `first_seen`/`last_seen` and
  evidence references.
- **Storage:** Postgres (authoritative) + Apache AGE (Cypher traversal) + OpenSearch (search &
  aggregation). The graph is the source of truth in Postgres; AGE and OpenSearch are projections.

## 10.2 Relationship Types

| Edge type | From → To | Discovery source |
|---|---|---|
| `resolves_to` | domain → ip | passive DNS providers |
| `registered_by` | domain → email/org | WHOIS/RDAP |
| `hosted_on` | ip/domain → asn | IPinfo/RIPE/Shodan |
| `member_of_asn` | ip → asn | geo/ASN providers |
| `cert_seen` | domain/ip → certificate | CT logs, Shodan |
| `cert_fingerprint` | certificate → hash | CT logs |
| `uses_registrar` | domain → registrar | RDAP |
| `whois_history` | domain → whois_record | RDAP history |
| `hashes_to` | file → hash | file analysis |
| `seen_with` | ioc → ioc | co-occurrence in feeds/campaigns |
| `used_by_actor` | ioc/infra → actor | actor KB + AI inference |
| `part_of_campaign` | ioc → campaign | campaign KB + clustering |
| `malware_family` | hash/ioc → malware_family | malware DBs |
| `targets_victim` | campaign/actor → victim | threat reports |
| `maps_to_attack` | ioc/campaign/actor → attack_technique | ATT&CK KB + AI |
| `similar_to` | ioc → ioc | vector similarity (proposed, not auto-stored) |

## 10.3 Discovery Process (per enrichment)

1. **Extract deterministic edges** from normalized evidence (e.g., domain→IP from DNS evidence,
   domain→registrar from WHOIS, ip→ASN from geo evidence, hash→malware from malware tags).
2. **Resolve and upsert nodes** (canonicalized) and edges (idempotent upsert by `(from,to,type)`).
3. **Update `first_seen`/`last_seen`** and merge evidence references.
4. **Run graph-based inference** (bounded, 1–2 hops):
   - Shared infrastructure clustering: domains sharing IP/cert/WHOIS/email → `seen_with` cluster.
   - ASN clustering: IPs in the same ASN with shared certs → cluster.
   - Cert pivot: a cert seen on multiple domains → links them.
5. **KB linkage:** match against actor/campaign/ATT&CK/malware KBs (structured memory) and create
   `used_by_actor`/`part_of_campaign`/`maps_to_attack`/`malware_family` edges with confidence.
6. **AI proposals:** the IOC Relationship Agent may propose additional `similar_to` edges from
   vector similarity; these are **suggestions** stored in a `proposed_edges` table pending analyst
   or policy approval — never auto-stored in the authoritative graph.
7. **Emit `correlation.updated`** with the delta for downstream consumers (search index, AI).

## 10.4 Confidence per Edge

`edge_confidence = source_confidence × corroboration_factor × recency_factor`

- `corroboration_factor` increases with the number of independent providers/evidence supporting the
  edge.
- `recency_factor` decays with `last_seen` age.

## 10.5 Clustering

- **Infrastructure clusters:** connected components over `resolves_to`/`cert_seen`/`registered_by`
  edges, weighted by confidence. Cluster IDs are stable (hash of canonical member set).
- **Actor/campaign clusters:** derived from KB linkage + temporal/infrastructural clustering by the
  Campaign Agent (proposals only in v1).
- Cluster membership is materialized in a `cluster_membership` table for fast pivot queries.

## 10.6 Traversal API

- 1-hop, k-hop, and shortest-path queries via the Search & Graph API (AGE Cypher + OpenSearch).
- Results filtered by RBAC, tenant, edge type, confidence threshold, and time window.
- Bounded depth (default max 3 hops) and node cap (default 1000) to prevent runaway traversals.

## 10.7 Pivoting

Analysts pivot from an IOC to:
- All domains on the same IP/cert/ASN.
- All IOCs by the same actor/campaign.
- All IOCs mapping to the same ATT&CK techniques.
- All hashes in the same malware family.
- Similar IOCs via vector search (semantic pivot).

## 10.8 Performance

- Hot traversal paths served from OpenSearch nested docs / AGE indexes.
- Graph partitioning by IOC type and time window for large graphs.
- Materialized cluster membership for O(1) cluster lookups.
- Traversal timeouts and node caps enforced; partial results returned with `truncated=true`.

## 10.9 Failure Handling

- Extractor errors → log + continue; never block enrichment.
- Graph store unavailable → queue edge writes for replay; enrichment still returns (correlation
  marked `correlation_degraded=true`).
- KB unavailable → skip KB linkage; AI agents handle absence.

## 10.10 Data Quality

- Edges are immutable once written (append-only semantics); updates create new versions with
  `valid_from`/`valid_to` to support temporal queries (e.g., "what did this domain resolve to in
  March?").
- Stale edges are not deleted; they are superseded by newer evidence and excluded from default
  queries by `last_seen` cutoff.

---

Next: [Database Design](./11-database-design.md)
