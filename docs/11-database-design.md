# 11 — Database Design

This document defines the complete data model: tables, indexes, relationships, partitioning,
retention, backup, and archival. The platform uses **PostgreSQL 16 + TimescaleDB** as the
authoritative store, **OpenSearch** as a search/graph projection, **Redis** for caches/queues, and
**S3-compatible** object storage for blobs.

## 11.1 Storage Topology

| Store | Role |
|---|---|
| PostgreSQL (primary) | Authoritative OLTP: IOCs, evidence metadata, relationships, jobs, tenants, users, roles, audit, AI conclusions, configs. |
| TimescaleDB (Postgres ext) | Hypertables for evidence history and reputation trends. |
| Apache AGE (Postgres ext) | Graph traversal (Cypher) over relationships. |
| pgvector (Postgres ext) | Vector memory for the AI layer. |
| OpenSearch | Search/graph projection: IOC search, evidence search, relationship aggregation, reports. |
| Redis | Caches, rate-limit tokens, in-flight dedup, short-term AI context, pub/sub. |
| S3 (object) | Raw provider payloads, reports, SBOMs, exports, audit WORM logs, AI artifacts. |

## 11.2 Core Tables (PostgreSQL)

### 11.2.1 `tenants`
```
id uuid pk, slug text unique, name text, plan text, created_at timestamptz,
settings jsonb, deleted_at timestamptz
```

### 11.2.2 `users`
```
id uuid pk, tenant_id uuid fk, email citext unique, display_name text,
status text, created_at timestamptz, last_login_at timestamptz, metadata jsonb
```

### 11.2.3 `roles` / `role_bindings`
```
roles: id uuid pk, name text, permissions jsonb, system bool
role_bindings: user_id uuid fk, role_id uuid fk, tenant_id uuid fk, scope jsonb
```

### 11.2.4 `api_keys`
```
id uuid pk, tenant_id uuid fk, name text, key_hash text, scopes jsonb,
created_at timestamptz, expires_at timestamptz, last_used_at timestamptz, revoked_at timestamptz
```
Index on `key_hash`. Hash = Argon2id.

### 11.2.5 `ioc`
Authoritative IOC registry. Partitioned by `type` (declarative partitioning).
```
id uuid pk, tenant_id uuid fk, type text, value text (canonical),
raw text, first_seen timestamptz, last_seen timestamptz,
current_verdict text, current_threat int, current_confidence int,
current_reputation int, current_evidence int,
ai_summary text, needs_human_review bool,
metadata jsonb, updated_at timestamptz,
unique (tenant_id, type, value)
```
Indexes: `(tenant_id, type, value)` unique; `(tenant_id, last_seen)`; `(tenant_id, current_verdict)`;
GIN on `metadata`.

### 11.2.6 `evidence`
Metadata for each evidence unit. Timescale hypertable on `observed_at`, partitioned by time.
```
id uuid pk, ioc_id uuid fk, tenant_id uuid fk, provider text, provider_version text,
field text, value jsonb, observed_at timestamptz, source_confidence real,
raw_ref text (s3 uri), metadata jsonb
```
Hypertable chunk interval: 1 week. Indexes: `(ioc_id, observed_at desc)`; `(tenant_id, provider,
observed_at)`; GIN on `value`.

### 11.2.7 `reputation_history`
Timescale hypertable for reputation trend per IOC.
```
ioc_id uuid, tenant_id uuid, bucket timestamptz, threat int, confidence int,
reputation int, evidence int, sample_count int
```
Continuous aggregates: daily/weekly/monthly rollups for fast trend queries.

### 11.2.8 `entities` (graph nodes other than IOCs)
```
id uuid pk, tenant_id uuid fk, kind text (ip/domain/cert/asn/registrar/email/hash/
   actor/campaign/malware_family/victim/attack_technique),
value text (canonical), label text, metadata jsonb, first_seen timestamptz, last_seen timestamptz,
unique (tenant_id, kind, value)
```

### 11.2.9 `edges` (relationships)
Append-only with `valid_from`/`valid_to` for temporal queries. Partitioned by `type`.
```
id uuid pk, tenant_id uuid fk, from_kind text, from_value text, to_kind text, to_value text,
type text, confidence real, first_seen timestamptz, last_seen timestamptz,
valid_from timestamptz, valid_to timestamptz, evidence_ids uuid[], metadata jsonb
```
Indexes: `(tenant_id, from_kind, from_value, type)`; `(tenant_id, to_kind, to_value, type)`;
`(tenant_id, last_seen)`. AGE projection over this table for Cypher traversal.

### 11.2.10 `proposed_edges`
AI-proposed edges pending approval.
```
id uuid pk, tenant_id uuid fk, from_kind, from_value, to_kind, to_value, type, confidence,
evidence_ids uuid[], proposed_by text (agent id), status text (pending/approved/rejected),
created_at timestamptz, reviewed_by uuid, reviewed_at timestamptz
```

### 11.2.11 `clusters` / `cluster_membership`
```
clusters: id uuid pk, tenant_id uuid fk, kind text, signature text, created_at timestamptz,
   metadata jsonb
cluster_membership: cluster_id uuid fk, entity_kind text, entity_value text,
   joined_at timestamptz, confidence real
```

### 11.2.12 `providers` / `provider_versions`
```
providers: id text pk, name text, publisher text, capabilities jsonb, current_version text,
   status text, config jsonb, credential_vault_path text, rate_limit jsonb, created_at timestamptz
provider_versions: provider_id text fk, version text, manifest jsonb, signature_status text,
   loaded_at timestamptz
```

### 11.2.13 `provider_health`
Timescale hypertable.
```
provider_id text, bucket timestamptz, success_rate real, p95_latency_ms int,
error_count int, agreement_rate real, status text
```

### 11.2.14 `jobs` / `job_items`
```
jobs: id uuid pk, tenant_id uuid fk, type text, status text, total int, completed int,
   failed int, created_at timestamptz, started_at timestamptz, finished_at timestamptz,
   options jsonb, result_ref text (s3 uri)
job_items: job_id uuid fk, ioc_type text, ioc_value text, status text, error text,
   attempt int, updated_at timestamptz
```
Index on `(tenant_id, status, created_at)`.

### 11.2.15 `ai_conclusions`
```
id uuid pk, ioc_id uuid fk, tenant_id uuid fk, agent_id text, agent_version text,
output jsonb, confidence real, tokens int, latency_ms int, degraded bool,
created_at timestamptz
```
Index on `(ioc_id, created_at)`; GIN on `output`.

### 11.2.16 `ai_reports`
```
id uuid pk, ioc_id uuid fk, tenant_id uuid fk, report_markdown text, tlp text,
report_ref text (s3 uri for PDF/HTML), created_at timestamptz
```

### 11.2.17 `attack_mappings`
```
id uuid pk, ioc_id uuid fk, tactic text, technique text, subtechnique text,
confidence real, evidence_ids uuid[], source text (agent/correlation), created_at timestamptz
```

### 11.2.18 `actors` / `campaigns` / `malware_families` / `victims`
Curated KB tables (structured memory) with `name`, `aliases[]`, `description`, `metadata`,
`first_seen`, `last_seen`, `tlp`. Versioned with `valid_from`/`valid_to`.

### 11.2.19 `feedback`
Analyst feedback for the Learning Agent.
```
id uuid pk, ioc_id uuid fk, tenant_id uuid fk, user_id uuid fk, kind text
   (confirm_verdict/reject_verdict/correction/flag), payload jsonb, created_at timestamptz
```

### 11.2.20 `learning_proposals`
```
id uuid pk, kind text (weight/prompt/allowlist), payload jsonb, eval_delta jsonb,
status text (proposed/approved/applied/rejected), created_at, reviewed_by, reviewed_at
```

### 11.2.21 `audit_events`
Append-only, hashed-chain. See Security Architecture.
```
id bigserial pk, tenant_id uuid, actor text, action text, target text, payload jsonb,
ts timestamptz, prev_hash text, hash text, request_id text
```
Index on `(tenant_id, ts)`; `(action)`; `(target)`.

### 11.2.22 `configs` / `policies`
```
configs: id text pk, tenant_id uuid, key text, value jsonb, version int, updated_at, updated_by
policies: id text pk, tenant_id uuid, name text, rego text, version int, enabled bool
```

### 11.2.23 `vector_memory` (pgvector)
```
id uuid pk, tenant_id uuid, kind text (ioc/cluster/actor/attack/technique),
ref_id uuid, embedding vector(<dim>), metadata jsonb, created_at timestamptz
```
HNSW index on `embedding` (per tenant via partial indexes or tenant-scoped tables at scale).

## 11.3 Indexing Strategy

- Unique business keys enforced (tenant + canonical value).
- Time-series indexes on `(ioc_id, observed_at desc)` for evidence/history.
- GIN on JSONB columns used in filters (`metadata`, `value`).
- Partial indexes for hot queries (e.g., `WHERE deleted_at IS NULL`).
- AGE indexes for graph traversal; OpenSearch for full-text and aggregations.

## 11.4 Partitioning

- `ioc` by `type` (declarative partitioning) — isolates large hash/domain tables.
- `evidence`, `reputation_history`, `provider_health` as Timescale hypertables by time.
- `edges` by `type`.
- `audit_events` by month (declarative) for archival.

## 11.5 Retention & Archival

| Data | Hot retention | Cold archival |
|---|---|---|
| IOC metadata | indefinite | n/a |
| Evidence (raw in S3) | indefinite (WORM) | tier to S3 Glacier after 12 months |
| Evidence metadata (Postgres) | 12 months | export to S3 parquet, drop after 24 months |
| Reputation history | 24 months | monthly rollups retained indefinitely |
| Audit events | 24 months hot | 7 years cold (compliance) |
| AI conclusions | 12 months | parquet export, drop after 24 months |
| Provider health | 90 days | monthly rollups retained 24 months |
| Jobs | 90 days | export on completion to S3 |

Archival is scheduled by the Scheduler; exports are atomic (temp object + rename on S3).

## 11.6 Backup & Recovery

- **WAL streaming** to a standby + S3 archive for PITR.
- **Base backups** daily to S3 with cross-region replication.
- **Logical exports** (pg_dump) weekly for cross-cloud portability.
- **RPO** ≤ 15 min (WAL); **RTO** ≤ 4 h (enterprise) via standby promotion.
- **Restore drills** quarterly (automated in CI/staging).

## 11.7 Multi-Tenancy

- **Row-level isolation** with `tenant_id` on every table + RLS policies enforced at the Postgres
  level (defense in depth; app also enforces).
- **Tenant-scoped vector indexes** (partial indexes or per-tenant tables at scale).
- **Shared KB tables** (ATT&CK, actor/campaign) are global with opt-in tenant overrides.

## 11.8 Data Integrity

- Foreign keys where referential; UUIDs for distributed generation.
- Append-only for evidence, edges, audit (no in-place updates; new versions supersede).
- Check constraints for enums and ranges (e.g., confidence in [0,1]).
- Idempotent writes keyed by request ID to support at-least-once delivery.

---

Next: [API Design](./12-api-design.md)
