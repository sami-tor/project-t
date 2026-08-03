-- +migrate Up
-- Tenants table: top-level organizational unit for multi-tenancy.
-- Every other table has a tenant_id FK to this table.
-- Per docs §11.2.1.
CREATE TABLE tenants (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    slug        text        NOT NULL UNIQUE,
    name        text        NOT NULL,
    plan        text        NOT NULL DEFAULT 'free',
    settings    jsonb       NOT NULL DEFAULT '{}'::jsonb,
    created_at  timestamptz NOT NULL DEFAULT now(),
    deleted_at  timestamptz
);

-- Partial index for active tenants (deleted_at IS NULL).
CREATE INDEX tenants_active_idx ON tenants (slug) WHERE deleted_at IS NULL;

-- +migrate Down
DROP TABLE IF EXISTS tenants;
