-- +migrate Up
-- Users table: authenticated users belonging to a tenant.
-- Per docs §11.2.2.
CREATE TABLE users (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id     uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    email         citext      NOT NULL,
    display_name  text        NOT NULL DEFAULT '',
    status        text        NOT NULL DEFAULT 'active'
                    CHECK (status IN ('active', 'suspended', 'deleted')),
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_login_at timestamptz,
    metadata      jsonb       NOT NULL DEFAULT '{}'::jsonb,
    UNIQUE (tenant_id, email)
);

CREATE INDEX users_tenant_idx ON users (tenant_id);
CREATE INDEX users_tenant_status_idx ON users (tenant_id, status) WHERE status = 'active';

-- Roles table: named roles with a set of permissions (JSONB array).
-- Per docs §11.2.3.
CREATE TABLE roles (
    id          uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    name        text        NOT NULL,
    permissions jsonb       NOT NULL DEFAULT '[]'::jsonb,
    system      boolean     NOT NULL DEFAULT false,
    created_at  timestamptz NOT NULL DEFAULT now(),
    UNIQUE (name)
);

-- Role bindings: maps users to roles within a tenant and scope.
-- Per docs §11.2.3.
CREATE TABLE role_bindings (
    user_id    uuid        NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    role_id    uuid        NOT NULL REFERENCES roles(id) ON DELETE CASCADE,
    tenant_id  uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    scope      jsonb       NOT NULL DEFAULT '{}'::jsonb,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (user_id, role_id, tenant_id)
);

CREATE INDEX role_bindings_tenant_idx ON role_bindings (tenant_id);
CREATE INDEX role_bindings_user_idx ON role_bindings (user_id);

-- API keys table: Argon2id-hashed, scoped, rotatable, expiring.
-- Per docs §11.2.4.
CREATE TABLE api_keys (
    id           uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id    uuid        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    name         text        NOT NULL,
    key_hash     text        NOT NULL,
    scopes       jsonb       NOT NULL DEFAULT '[]'::jsonb,
    created_at   timestamptz NOT NULL DEFAULT now(),
    expires_at   timestamptz,
    last_used_at timestamptz,
    revoked_at   timestamptz
);

-- Index on key_hash for fast lookup during authentication.
CREATE INDEX api_keys_key_hash_idx ON api_keys (key_hash);
CREATE INDEX api_keys_tenant_idx ON api_keys (tenant_id);
CREATE INDEX api_keys_active_idx ON api_keys (tenant_id, key_hash)
    WHERE revoked_at IS NULL AND (expires_at IS NULL OR expires_at > now());

-- +migrate Down
DROP TABLE IF EXISTS api_keys;
DROP TABLE IF EXISTS role_bindings;
DROP TABLE IF EXISTS roles;
DROP TABLE IF EXISTS users;
