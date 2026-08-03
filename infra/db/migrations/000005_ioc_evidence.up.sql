-- +migrate Up
-- IOC table: authoritative IOC registry.
-- Partitioned by type (declarative partitioning) per docs §11.2.5 and §11.4.
CREATE TABLE ioc (
    id                  uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id           uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    type                text        NOT NULL,
    value               text        NOT NULL,
    raw                 text        NOT NULL DEFAULT '',
    first_seen          timestamptz NOT NULL DEFAULT now(),
    last_seen           timestamptz NOT NULL DEFAULT now(),
    current_verdict     text        NOT NULL DEFAULT 'unknown'
                        CHECK (current_verdict IN ('clean', 'suspicious', 'malicious', 'unknown')),
    current_threat      int         NOT NULL DEFAULT 0
                        CHECK (current_threat >= 0 AND current_threat <= 100),
    current_confidence  int         NOT NULL DEFAULT 0
                        CHECK (current_confidence >= 0 AND current_confidence <= 100),
    current_reputation  int         NOT NULL DEFAULT 0
                        CHECK (current_reputation >= -100 AND current_reputation <= 100),
    current_evidence    int         NOT NULL DEFAULT 0
                        CHECK (current_evidence >= 0 AND current_evidence <= 100),
    ai_summary          text        NOT NULL DEFAULT '',
    needs_human_review  boolean     NOT NULL DEFAULT false,
    metadata            jsonb       NOT NULL DEFAULT '{}'::jsonb,
    updated_at          timestamptz NOT NULL DEFAULT now(),
    UNIQUE (tenant_id, type, value)
) PARTITION BY LIST (type);

-- Create partitions for common IOC types.
CREATE TABLE ioc_ip PARTITION OF ioc FOR VALUES IN ('ipv4', 'ipv6');
CREATE TABLE ioc_domain PARTITION OF ioc FOR VALUES IN ('domain');
CREATE TABLE ioc_url PARTITION OF ioc FOR VALUES IN ('url');
CREATE TABLE ioc_hash PARTITION OF ioc FOR VALUES IN ('md5', 'sha1', 'sha256', 'sha512');
CREATE TABLE ioc_email PARTITION OF ioc FOR VALUES IN ('email');
CREATE TABLE ioc_default PARTITION OF ioc DEFAULT;

-- Indexes (applied per partition in PostgreSQL).
CREATE INDEX ioc_tenant_last_seen_idx ON ioc (tenant_id, last_seen DESC);
CREATE INDEX ioc_tenant_verdict_idx ON ioc (tenant_id, current_verdict);
CREATE INDEX ioc_metadata_gin_idx ON ioc USING gin (metadata);

-- Evidence table: metadata for each evidence unit.
-- Timescale hypertable on observed_at per docs §11.2.6.
CREATE TABLE evidence (
    id                uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    ioc_id            uuid        NOT NULL,
    tenant_id         uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    provider          text        NOT NULL,
    provider_version  text        NOT NULL DEFAULT '',
    field             text        NOT NULL,
    value             jsonb       NOT NULL DEFAULT '{}'::jsonb,
    observed_at       timestamptz NOT NULL DEFAULT now(),
    source_confidence real        NOT NULL DEFAULT 0.0
                      CHECK (source_confidence >= 0.0 AND source_confidence <= 1.0),
    raw_ref           text        NOT NULL DEFAULT '',
    metadata          jsonb       NOT NULL DEFAULT '{}'::jsonb
);

-- Timescale hypertable (if extension available).
-- Chunk interval: 1 week per docs §11.2.6.
-- The IF NOT EXISTS guard prevents errors if the table is already a hypertable.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        PERFORM create_hypertable('evidence', 'observed_at', chunk_time_interval => interval '1 week', if_not_exists => true);
    END IF;
END $$;

CREATE INDEX evidence_ioc_observed_idx ON evidence (ioc_id, observed_at DESC);
CREATE INDEX evidence_tenant_provider_observed_idx ON evidence (tenant_id, provider, observed_at DESC);
CREATE INDEX evidence_value_gin_idx ON evidence USING gin (value);

-- Reputation history table: Timescale hypertable for reputation trend per IOC.
-- Per docs §11.2.7.
CREATE TABLE reputation_history (
    ioc_id        uuid        NOT NULL,
    tenant_id     uuid        NOT NULL,
    bucket        timestamptz NOT NULL,
    threat        int         NOT NULL DEFAULT 0,
    confidence    int         NOT NULL DEFAULT 0,
    reputation    int         NOT NULL DEFAULT 0,
    evidence      int         NOT NULL DEFAULT 0,
    sample_count  int         NOT NULL DEFAULT 0,
    PRIMARY KEY (ioc_id, bucket)
);

-- Timescale hypertable.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        PERFORM create_hypertable('reputation_history', 'bucket', chunk_time_interval => interval '1 month', if_not_exists => true);
    END IF;
END $$;

CREATE INDEX reputation_history_tenant_bucket_idx ON reputation_history (tenant_id, bucket DESC);

-- Continuous aggregates for daily/weekly/monthly rollups (if TimescaleDB available).
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        -- Daily rollup.
        PERFORM create_materialized_view(
            'reputation_history_daily',
            'SELECT ioc_id, tenant_id, time_bucket(''1 day'', bucket) AS day, avg(threat) AS avg_threat, avg(confidence) AS avg_confidence, avg(reputation) AS avg_reputation, sum(sample_count) AS total_samples FROM reputation_history GROUP BY ioc_id, tenant_id, time_bucket(''1 day'', bucket)',
            'bucket',
            refresh_policy => true
        );
    END IF;
END $$;

-- +migrate Down
DROP TABLE IF EXISTS reputation_history_daily;
DROP TABLE IF EXISTS reputation_history;
DROP TABLE IF EXISTS evidence;
DROP TABLE IF EXISTS ioc;
