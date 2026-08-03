-- +migrate Up
-- Row-Level Security (RLS) policies for tenant isolation.
-- Per docs §11.7: "Row-level isolation with tenant_id on every table +
-- RLS policies enforced at the Postgres level (defense in depth; app also
-- enforces)."
--
-- The application sets the tenant_id via session variables:
--   SET app.tenant_id = '<uuid>';
-- RLS policies use this variable to filter rows. When the variable is not
-- set (e.g., during migrations), the policy allows all rows (superuser bypass).
--
-- KB tables (actors, campaigns, malware_families, victims) are global
-- (shared) and do NOT have RLS policies per docs §11.7: "Shared KB tables
-- (ATT&CK, actor/campaign) are global with opt-in tenant overrides."

-- Helper function to get the current tenant_id from session variables.
-- Returns NULL when not set, which allows superuser/migration access.
CREATE OR REPLACE FUNCTION app_current_tenant_id() RETURNS uuid AS $$
BEGIN
    RETURN NULLIF(current_setting('app.tenant_id', true), '')::uuid;
END;
$$ LANGUAGE plpgsql STABLE;

-- Enable RLS on all tenant-scoped tables and create policies.
-- Pattern: enable RLS, then create a policy that allows access only when
-- tenant_id matches the session variable (or when the variable is NULL,
-- which means migration/superuser access).

-- tenants: special case - the tenant_id IS the id column.
ALTER TABLE tenants ENABLE ROW LEVEL SECURITY;
CREATE POLICY tenants_isolation ON tenants
    USING (app_current_tenant_id() IS NULL OR id = app_current_tenant_id());

-- users
ALTER TABLE users ENABLE ROW LEVEL SECURITY;
CREATE POLICY users_isolation ON users
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- roles: global table (system roles), no RLS needed.

-- role_bindings
ALTER TABLE role_bindings ENABLE ROW LEVEL SECURITY;
CREATE POLICY role_bindings_isolation ON role_bindings
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- api_keys
ALTER TABLE api_keys ENABLE ROW LEVEL SECURITY;
CREATE POLICY api_keys_isolation ON api_keys
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- ioc
ALTER TABLE ioc ENABLE ROW LEVEL SECURITY;
CREATE POLICY ioc_isolation ON ioc
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- evidence
ALTER TABLE evidence ENABLE ROW LEVEL SECURITY;
CREATE POLICY evidence_isolation ON evidence
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- reputation_history
ALTER TABLE reputation_history ENABLE ROW LEVEL SECURITY;
CREATE POLICY reputation_history_isolation ON reputation_history
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- entities
ALTER TABLE entities ENABLE ROW LEVEL SECURITY;
CREATE POLICY entities_isolation ON entities
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- edges
ALTER TABLE edges ENABLE ROW LEVEL SECURITY;
CREATE POLICY edges_isolation ON edges
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- proposed_edges
ALTER TABLE proposed_edges ENABLE ROW LEVEL SECURITY;
CREATE POLICY proposed_edges_isolation ON proposed_edges
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- clusters
ALTER TABLE clusters ENABLE ROW LEVEL SECURITY;
CREATE POLICY clusters_isolation ON clusters
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- jobs
ALTER TABLE jobs ENABLE ROW LEVEL SECURITY;
CREATE POLICY jobs_isolation ON jobs
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- job_items (no tenant_id column directly; isolated via join with jobs)
-- job_items does not have tenant_id, so we do not enable RLS on it directly.
-- Tenant isolation for job_items is enforced at the application layer via
-- the job_id FK to jobs.

-- ai_conclusions
ALTER TABLE ai_conclusions ENABLE ROW LEVEL SECURITY;
CREATE POLICY ai_conclusions_isolation ON ai_conclusions
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- ai_reports
ALTER TABLE ai_reports ENABLE ROW LEVEL SECURITY;
CREATE POLICY ai_reports_isolation ON ai_reports
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- attack_mappings
ALTER TABLE attack_mappings ENABLE ROW LEVEL SECURITY;
CREATE POLICY attack_mappings_isolation ON attack_mappings
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- vector_memory
ALTER TABLE vector_memory ENABLE ROW LEVEL SECURITY;
CREATE POLICY vector_memory_isolation ON vector_memory
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- audit_events
ALTER TABLE audit_events ENABLE ROW LEVEL SECURITY;
CREATE POLICY audit_events_isolation ON audit_events
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- feedback
ALTER TABLE feedback ENABLE ROW LEVEL SECURITY;
CREATE POLICY feedback_isolation ON feedback
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id());

-- configs
ALTER TABLE configs ENABLE ROW LEVEL SECURITY;
CREATE POLICY configs_isolation ON configs
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id() OR tenant_id IS NULL);

-- policies
ALTER TABLE policies ENABLE ROW LEVEL SECURITY;
CREATE POLICY policies_isolation ON policies
    USING (app_current_tenant_id() IS NULL OR tenant_id = app_current_tenant_id() OR tenant_id IS NULL);

-- +migrate Down
DROP FUNCTION IF EXISTS app_current_tenant_id();

-- Disable RLS on all tables.
ALTER TABLE tenants DISABLE ROW LEVEL SECURITY;
ALTER TABLE users DISABLE ROW LEVEL SECURITY;
ALTER TABLE role_bindings DISABLE ROW LEVEL SECURITY;
ALTER TABLE api_keys DISABLE ROW LEVEL SECURITY;
ALTER TABLE ioc DISABLE ROW LEVEL SECURITY;
ALTER TABLE evidence DISABLE ROW LEVEL SECURITY;
ALTER TABLE reputation_history DISABLE ROW LEVEL SECURITY;
ALTER TABLE entities DISABLE ROW LEVEL SECURITY;
ALTER TABLE edges DISABLE ROW LEVEL SECURITY;
ALTER TABLE proposed_edges DISABLE ROW LEVEL SECURITY;
ALTER TABLE clusters DISABLE ROW LEVEL SECURITY;
ALTER TABLE jobs DISABLE ROW LEVEL SECURITY;
ALTER TABLE ai_conclusions DISABLE ROW LEVEL SECURITY;
ALTER TABLE ai_reports DISABLE ROW LEVEL SECURITY;
ALTER TABLE attack_mappings DISABLE ROW LEVEL SECURITY;
ALTER TABLE vector_memory DISABLE ROW LEVEL SECURITY;
ALTER TABLE audit_events DISABLE ROW LEVEL SECURITY;
ALTER TABLE feedback DISABLE ROW LEVEL SECURITY;
ALTER TABLE configs DISABLE ROW LEVEL SECURITY;
ALTER TABLE policies DISABLE ROW LEVEL SECURITY;
