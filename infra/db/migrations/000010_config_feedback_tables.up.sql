-- +migrate Up
-- Feedback table: analyst feedback for the Learning Agent.
-- Per docs §11.2.19.
CREATE TABLE feedback (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    ioc_id      uuid        NOT NULL,
    tenant_id   uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    user_id     uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    kind        text        NOT NULL
                CHECK (kind IN ('confirm_verdict', 'reject_verdict', 'correction', 'flag')),
    payload     jsonb       NOT NULL DEFAULT '{}'::jsonb,
    created_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX feedback_ioc_idx ON feedback (ioc_id, created_at DESC);
CREATE INDEX feedback_tenant_idx ON feedback (tenant_id);

-- Learning proposals table: proposed changes from the Learning Agent.
-- Per docs §11.2.20.
CREATE TABLE learning_proposals (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    kind        text        NOT NULL
                CHECK (kind IN ('weight', 'prompt', 'allowlist')),
    payload     jsonb       NOT NULL DEFAULT '{}'::jsonb,
    eval_delta  jsonb       NOT NULL DEFAULT '{}'::jsonb,
    status      text        NOT NULL DEFAULT 'proposed'
                CHECK (status IN ('proposed', 'approved', 'applied', 'rejected')),
    created_at  timestamptz NOT NULL DEFAULT now(),
    reviewed_by uuid,
    reviewed_at timestamptz
);

CREATE INDEX learning_proposals_status_idx ON learning_proposals (status, created_at DESC);

-- Configs table: per-tenant configuration overrides.
-- Per docs §11.2.22.
CREATE TABLE configs (
    id          text        PRIMARY KEY,
    tenant_id   uuid        REFERENCES tenants(id) ON DELETE CASCADE,
    key         text        NOT NULL,
    value       jsonb       NOT NULL DEFAULT '{}'::jsonb,
    version     int         NOT NULL DEFAULT 1,
    updated_at  timestamptz NOT NULL DEFAULT now(),
    updated_by  text        NOT NULL DEFAULT '',
    UNIQUE (tenant_id, key)
);

CREATE INDEX configs_tenant_key_idx ON configs (tenant_id, key);

-- Policies table: OPA/Rego policies.
-- Per docs §11.2.22.
CREATE TABLE policies (
    id          text        PRIMARY KEY,
    tenant_id   uuid        REFERENCES tenants(id) ON DELETE CASCADE,
    name        text        NOT NULL,
    rego        text        NOT NULL DEFAULT '',
    version     int         NOT NULL DEFAULT 1,
    enabled     boolean     NOT NULL DEFAULT true,
    updated_at  timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX policies_tenant_idx ON policies (tenant_id);
CREATE INDEX policies_tenant_enabled_idx ON policies (tenant_id, enabled) WHERE enabled = true;

-- +migrate Down
DROP TABLE IF EXISTS policies;
DROP TABLE IF EXISTS configs;
DROP TABLE IF EXISTS learning_proposals;
DROP TABLE IF EXISTS feedback;
