-- +migrate Up
-- Providers table: registered provider plugins.
-- Per docs §11.2.12.
CREATE TABLE providers (
    id                    text        PRIMARY KEY,
    name                  text        NOT NULL,
    publisher             text        NOT NULL DEFAULT '',
    capabilities          jsonb       NOT NULL DEFAULT '{}'::jsonb,
    current_version       text        NOT NULL DEFAULT '',
    status                text        NOT NULL DEFAULT 'registered'
                          CHECK (status IN ('registered', 'active', 'degraded', 'disabled')),
    config                jsonb       NOT NULL DEFAULT '{}'::jsonb,
    credential_vault_path text        NOT NULL DEFAULT '',
    rate_limit            jsonb       NOT NULL DEFAULT '{}'::jsonb,
    created_at            timestamptz NOT NULL DEFAULT now()
);

-- Provider versions table: version history for each provider.
-- Per docs §11.2.12.
CREATE TABLE provider_versions (
    provider_id      text        NOT NULL REFERENCES providers(id) ON DELETE CASCADE,
    version          text        NOT NULL,
    manifest         jsonb       NOT NULL DEFAULT '{}'::jsonb,
    signature_status text        NOT NULL DEFAULT 'unverified'
                     CHECK (signature_status IN ('verified', 'unverified', 'failed')),
    loaded_at        timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (provider_id, version)
);

-- Provider health table: Timescale hypertable for health metrics.
-- Per docs §11.2.13.
CREATE TABLE provider_health (
    provider_id      text        NOT NULL,
    bucket           timestamptz NOT NULL,
    success_rate     real        NOT NULL DEFAULT 0.0
                     CHECK (success_rate >= 0.0 AND success_rate <= 1.0),
    p95_latency_ms   int         NOT NULL DEFAULT 0,
    error_count      int         NOT NULL DEFAULT 0,
    agreement_rate   real        NOT NULL DEFAULT 0.0
                     CHECK (agreement_rate >= 0.0 AND agreement_rate <= 1.0),
    status           text        NOT NULL DEFAULT 'unknown'
                     CHECK (status IN ('healthy', 'degraded', 'down', 'unknown')),
    PRIMARY KEY (provider_id, bucket)
);

-- Timescale hypertable.
DO $$
BEGIN
    IF EXISTS (SELECT 1 FROM pg_extension WHERE extname = 'timescaledb') THEN
        PERFORM create_hypertable('provider_health', 'bucket', chunk_time_interval => interval '1 day', if_not_exists => true);
    END IF;
END $$;

-- Jobs table: enrichment and bulk job tracking.
-- Per docs §11.2.14.
CREATE TABLE jobs (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id   uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    type        text        NOT NULL,
    status      text        NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending', 'running', 'completed', 'failed', 'cancelled')),
    total       int         NOT NULL DEFAULT 0,
    completed   int         NOT NULL DEFAULT 0,
    failed      int         NOT NULL DEFAULT 0,
    created_at  timestamptz NOT NULL DEFAULT now(),
    started_at  timestamptz,
    finished_at timestamptz,
    options     jsonb       NOT NULL DEFAULT '{}'::jsonb,
    result_ref  text        NOT NULL DEFAULT ''
);

CREATE INDEX jobs_tenant_status_created_idx ON jobs (tenant_id, status, created_at DESC);

-- Job items table: per-IOC items within a job.
-- Per docs §11.2.14.
CREATE TABLE job_items (
    job_id      uuid        NOT NULL REFERENCES jobs(id) ON DELETE CASCADE,
    ioc_type    text        NOT NULL,
    ioc_value   text        NOT NULL,
    status      text        NOT NULL DEFAULT 'pending'
                CHECK (status IN ('pending', 'running', 'completed', 'failed')),
    error       text        NOT NULL DEFAULT '',
    attempt     int         NOT NULL DEFAULT 0,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (job_id, ioc_type, ioc_value)
);

CREATE INDEX job_items_job_status_idx ON job_items (job_id, status);

-- +migrate Down
DROP TABLE IF EXISTS job_items;
DROP TABLE IF EXISTS jobs;
DROP TABLE IF EXISTS provider_health;
DROP TABLE IF EXISTS provider_versions;
DROP TABLE IF EXISTS providers;
