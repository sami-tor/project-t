-- +migrate Up
-- Entities table: graph nodes other than IOCs.
-- Per docs §11.2.8.
CREATE TABLE entities (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind        text        NOT NULL
                CHECK (kind IN ('ip', 'domain', 'cert', 'asn', 'registrar', 'email', 'hash',
                                'actor', 'campaign', 'malware_family', 'victim', 'attack_technique')),
    value       text        NOT NULL,
    label       text        NOT NULL DEFAULT '',
    metadata    jsonb       NOT NULL DEFAULT '{}'::jsonb,
    first_seen  timestamptz NOT NULL DEFAULT now(),
    last_seen   timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, kind, value)
);

CREATE INDEX entities_tenant_kind_value_idx ON entities (tenant_id, kind, value);
CREATE INDEX entities_tenant_last_seen_idx ON entities (tenant_id, last_seen DESC);

-- Edges table: relationships between entities.
-- Append-only with valid_from/valid_to for temporal queries.
-- Partitioned by type per docs §11.2.9 and §11.4.
CREATE TABLE edges (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    from_kind     text        NOT NULL,
    from_value    text        NOT NULL,
    to_kind       text        NOT NULL,
    to_value      text        NOT NULL,
    type          text        NOT NULL,
    confidence    real        NOT NULL DEFAULT 0.0
                  CHECK (confidence >= 0.0 AND confidence <= 1.0),
    first_seen    timestamptz NOT NULL DEFAULT now(),
    last_seen     timestamptz NOT NULL DEFAULT now(),
    valid_from    timestamptz NOT NULL DEFAULT now(),
    valid_to      timestamptz,
    evidence_ids  uuid[]      NOT NULL DEFAULT '{}',
    metadata      jsonb       NOT NULL DEFAULT '{}'::jsonb
) PARTITION BY LIST (type);

-- Common edge type partitions.
CREATE TABLE edges_resolves_to PARTITION OF edges FOR VALUES IN ('resolves_to');
CREATE TABLE edges_registered_by PARTITION OF edges FOR VALUES IN ('registered_by');
CREATE TABLE edges_hosted_on PARTITION OF edges FOR VALUES IN ('hosted_on');
CREATE TABLE edges_member_of_asn PARTITION OF edges FOR VALUES IN ('member_of_asn');
CREATE TABLE edges_cert_seen PARTITION OF edges FOR VALUES IN ('cert_seen');
CREATE TABLE edges_uses_registrar PARTITION OF edges FOR VALUES IN ('uses_registrar');
CREATE TABLE edges_hashes_to PARTITION OF edges FOR VALUES IN ('hashes_to');
CREATE TABLE edges_malware_family PARTITION OF edges FOR VALUES IN ('malware_family');
CREATE TABLE edges_seen_with PARTITION OF edges FOR VALUES IN ('seen_with');
CREATE TABLE edges_default PARTITION OF edges DEFAULT;

CREATE INDEX edges_tenant_from_idx ON edges (tenant_id, from_kind, from_value, type);
CREATE INDEX edges_tenant_to_idx ON edges (tenant_id, to_kind, to_value, type);
CREATE INDEX edges_tenant_last_seen_idx ON edges (tenant_id, last_seen DESC);

-- Proposed edges table: AI-proposed edges pending approval.
-- Per docs §11.2.10.
CREATE TABLE proposed_edges (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    from_kind     text        NOT NULL,
    from_value    text        NOT NULL,
    to_kind       text        NOT NULL,
    to_value      text        NOT NULL,
    type          text        NOT NULL,
    confidence    real        NOT NULL DEFAULT 0.0
                  CHECK (confidence >= 0.0 AND confidence <= 1.0),
    evidence_ids  uuid[]      NOT NULL DEFAULT '{}',
    proposed_by   text        NOT NULL,
    status        text        NOT NULL DEFAULT 'pending'
                  CHECK (status IN ('pending', 'approved', 'rejected')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    reviewed_by   uuid,
    reviewed_at   timestamptz
);

CREATE INDEX proposed_edges_tenant_status_idx ON proposed_edges (tenant_id, status, created_at DESC);

-- Clusters table: groups of related entities.
-- Per docs §11.2.11.
CREATE TABLE clusters (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    kind        text        NOT NULL,
    signature   text        NOT NULL,
    created_at  timestamptz NOT NULL DEFAULT now(),
    metadata    jsonb       NOT NULL DEFAULT '{}'::jsonb
);

CREATE INDEX clusters_tenant_kind_idx ON clusters (tenant_id, kind);

-- Cluster membership table: maps entities to clusters.
-- Per docs §11.2.11.
CREATE TABLE cluster_membership (
    cluster_id    uuid        NOT NULL REFERENCES clusters(id) ON DELETE CASCADE,
    entity_kind   text        NOT NULL,
    entity_value  text        NOT NULL,
    joined_at     timestamptz NOT NULL DEFAULT now(),
    confidence    real        NOT NULL DEFAULT 0.0
                  CHECK (confidence >= 0.0 AND confidence <= 1.0),
    PRIMARY KEY (cluster_id, entity_kind, entity_value)
);

CREATE INDEX cluster_membership_entity_idx ON cluster_membership (entity_kind, entity_value);

-- +migrate Down
DROP TABLE IF EXISTS cluster_membership;
DROP TABLE IF EXISTS clusters;
DROP TABLE IF EXISTS proposed_edges;
DROP TABLE IF EXISTS edges;
DROP TABLE IF EXISTS entities;
