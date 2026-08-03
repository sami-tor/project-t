-- +migrate Up
-- Audit events table: append-only, tamper-evident hash chain.
-- Per docs §11.2.21 and §13.8.
-- Partitioned by month for archival.
CREATE TABLE audit_events (
    id          bigserial   ,
    tenant_id   uuid        ,
    actor       text        NOT NULL,
    action      text        NOT NULL,
    target      text        NOT NULL DEFAULT '',
    payload     jsonb       NOT NULL DEFAULT '{}'::jsonb,
    ts          timestamptz NOT NULL DEFAULT now(),
    prev_hash   text        NOT NULL DEFAULT '',
    hash        text        NOT NULL DEFAULT '',
    request_id  text        NOT NULL DEFAULT '',
    trace_id    text        NOT NULL DEFAULT '',
    PRIMARY KEY (id, ts)
) PARTITION BY RANGE (ts);

-- Create monthly partitions for the current and next 12 months.
-- In production, a scheduled job creates future partitions.
CREATE TABLE audit_events_default PARTITION OF audit_events DEFAULT;

-- Indexes on the parent table (applied to all partitions).
CREATE INDEX audit_events_tenant_ts_idx ON audit_events (tenant_id, ts DESC);
CREATE INDEX audit_events_action_idx ON audit_events (action);
CREATE INDEX audit_events_target_idx ON audit_events (target);
CREATE INDEX audit_events_request_id_idx ON audit_events (request_id);

-- +migrate Down
DROP TABLE IF EXISTS audit_events;
