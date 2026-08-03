package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// AuditEventRepo implements AuditEventRepository backed by PostgreSQL.
// Events are append-only per docs §11.8.
type AuditEventRepo struct {
	pool *pgxpool.Pool
}

var _ AuditEventRepository = (*AuditEventRepo)(nil)

// Append inserts a new append-only audit event record into the database.
func (r *AuditEventRepo) Append(ctx context.Context, e *AuditEvent) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO audit_events (tenant_id, actor, action, target, payload, ts, prev_hash, hash, request_id, trace_id)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		e.TenantID, e.Actor, e.Action, e.Target, e.Payload, e.Timestamp, e.PrevHash, e.Hash, e.RequestID, e.TraceID)
	if err != nil {
		return fmt.Errorf("repository: append audit event: %w", err)
	}
	return nil
}

// ListByTenant returns a paginated list of audit events for the given tenant.
func (r *AuditEventRepo) ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*AuditEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, actor, action, target, payload, ts, prev_hash, hash, request_id, trace_id
		 FROM audit_events WHERE tenant_id = $1
		 ORDER BY ts DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list audit events by tenant: %w", err)
	}
	defer rows.Close()

	return scanAuditEvents(rows)
}

// ListByAction returns a paginated list of audit events filtered by action.
func (r *AuditEventRepo) ListByAction(ctx context.Context, action string, limit, offset int) ([]*AuditEvent, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, actor, action, target, payload, ts, prev_hash, hash, request_id, trace_id
		 FROM audit_events WHERE action = $1
		 ORDER BY ts DESC LIMIT $2 OFFSET $3`,
		action, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list audit events by action: %w", err)
	}
	defer rows.Close()

	return scanAuditEvents(rows)
}

func scanAuditEvents(rows pgx.Rows) ([]*AuditEvent, error) {
	var events []*AuditEvent
	for rows.Next() {
		e := &AuditEvent{}
		var tenantID sql.NullString
		if err := rows.Scan(&e.ID, &tenantID, &e.Actor, &e.Action, &e.Target, &e.Payload, &e.Timestamp, &e.PrevHash, &e.Hash, &e.RequestID, &e.TraceID); err != nil {
			return nil, fmt.Errorf("repository: scan audit event: %w", err)
		}
		if tenantID.Valid {
			tid := tenantID.String
			e.TenantID = &tid
		}
		events = append(events, e)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate audit events: %w", err)
	}
	return events, nil
}

// JobRepo implements JobRepository backed by PostgreSQL.
type JobRepo struct {
	pool *pgxpool.Pool
}

var _ JobRepository = (*JobRepo)(nil)

// Create inserts a new job record into the database.
func (r *JobRepo) Create(ctx context.Context, j *Job) error {
	if j.ID == "" {
		return errors.New("repository: job ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO jobs (id, tenant_id, type, status, total, completed, failed, created_at, started_at, finished_at, options, result_ref)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12)`,
		j.ID, j.TenantID, j.Type, j.Status, j.Total, j.Completed, j.Failed, j.CreatedAt, j.StartedAt, j.FinishedAt, j.Options, j.ResultRef)
	if err != nil {
		return fmt.Errorf("repository: create job: %w", err)
	}
	return nil
}

// GetByID retrieves a job by its unique identifier.
func (r *JobRepo) GetByID(ctx context.Context, id string) (*Job, error) {
	j := &Job{}
	var startedAt, finishedAt sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, type, status, total, completed, failed, created_at, started_at, finished_at, options, result_ref
		 FROM jobs WHERE id = $1`, id).
		Scan(&j.ID, &j.TenantID, &j.Type, &j.Status, &j.Total, &j.Completed, &j.Failed, &j.CreatedAt, &startedAt, &finishedAt, &j.Options, &j.ResultRef)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get job by id: %w", err)
	}
	if startedAt.Valid {
		j.StartedAt = &startedAt.Time
	}
	if finishedAt.Valid {
		j.FinishedAt = &finishedAt.Time
	}
	return j, nil
}

// UpdateStatus updates the status of a job, setting timestamps as appropriate.
func (r *JobRepo) UpdateStatus(ctx context.Context, id, status string) error {
	var startedAt, finishedAt interface{}
	now := time.Now()
	if status == "running" {
		startedAt = now
	}
	if status == "completed" || status == "failed" || status == "cancelled" {
		finishedAt = now
	}
	tag, err := r.pool.Exec(ctx,
		`UPDATE jobs SET status = $2, started_at = COALESCE($3, started_at), finished_at = COALESCE($4, finished_at) WHERE id = $1`,
		id, status, startedAt, finishedAt)
	if err != nil {
		return fmt.Errorf("repository: update job status: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateProgress updates the completed and failed counts for a job.
func (r *JobRepo) UpdateProgress(ctx context.Context, id string, completed, failed int) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE jobs SET completed = $2, failed = $3 WHERE id = $1`,
		id, completed, failed)
	if err != nil {
		return fmt.Errorf("repository: update job progress: %w", err)
	}
	return nil
}

// ListByTenant returns a paginated list of jobs for the given tenant.
func (r *JobRepo) ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*Job, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, type, status, total, completed, failed, created_at, started_at, finished_at, options, result_ref
		 FROM jobs WHERE tenant_id = $1
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list jobs: %w", err)
	}
	defer rows.Close()

	var jobs []*Job
	for rows.Next() {
		j := &Job{}
		var startedAt, finishedAt sql.NullTime
		if err := rows.Scan(&j.ID, &j.TenantID, &j.Type, &j.Status, &j.Total, &j.Completed, &j.Failed, &j.CreatedAt, &startedAt, &finishedAt, &j.Options, &j.ResultRef); err != nil {
			return nil, fmt.Errorf("repository: scan job: %w", err)
		}
		if startedAt.Valid {
			j.StartedAt = &startedAt.Time
		}
		if finishedAt.Valid {
			j.FinishedAt = &finishedAt.Time
		}
		jobs = append(jobs, j)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate jobs: %w", err)
	}
	return jobs, nil
}

// AIConclusionRepo implements AIConclusionRepository backed by PostgreSQL.
type AIConclusionRepo struct {
	pool *pgxpool.Pool
}

var _ AIConclusionRepository = (*AIConclusionRepo)(nil)

// Create inserts a new AI conclusion record into the database.
func (r *AIConclusionRepo) Create(ctx context.Context, c *AIConclusion) error {
	if c.ID == "" {
		return errors.New("repository: AI conclusion ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO ai_conclusions (id, ioc_id, tenant_id, agent_id, agent_version, output, confidence, tokens, latency_ms, degraded, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)`,
		c.ID, c.IOCID, c.TenantID, c.AgentID, c.AgentVersion, c.Output, c.Confidence, c.Tokens, c.LatencyMS, c.Degraded, c.CreatedAt)
	if err != nil {
		return fmt.Errorf("repository: create ai conclusion: %w", err)
	}
	return nil
}

// GetByIOC returns a paginated list of AI conclusions for the specified IOC.
func (r *AIConclusionRepo) GetByIOC(ctx context.Context, iocID string, limit, offset int) ([]*AIConclusion, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, ioc_id, tenant_id, agent_id, agent_version, output, confidence, tokens, latency_ms, degraded, created_at
		 FROM ai_conclusions WHERE ioc_id = $1
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		iocID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list ai conclusions: %w", err)
	}
	defer rows.Close()

	var conclusions []*AIConclusion
	for rows.Next() {
		c := &AIConclusion{}
		if err := rows.Scan(&c.ID, &c.IOCID, &c.TenantID, &c.AgentID, &c.AgentVersion, &c.Output, &c.Confidence, &c.Tokens, &c.LatencyMS, &c.Degraded, &c.CreatedAt); err != nil {
			return nil, fmt.Errorf("repository: scan ai conclusion: %w", err)
		}
		conclusions = append(conclusions, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate ai conclusions: %w", err)
	}
	return conclusions, nil
}

// FeedbackRepo implements FeedbackRepository backed by PostgreSQL.
type FeedbackRepo struct {
	pool *pgxpool.Pool
}

var _ FeedbackRepository = (*FeedbackRepo)(nil)

// Create inserts a new feedback record into the database.
func (r *FeedbackRepo) Create(ctx context.Context, f *Feedback) error {
	if f.ID == "" {
		return errors.New("repository: feedback ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO feedback (id, ioc_id, tenant_id, user_id, kind, payload, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		f.ID, f.IOCID, f.TenantID, f.UserID, f.Kind, f.Payload, f.CreatedAt)
	if err != nil {
		return fmt.Errorf("repository: create feedback: %w", err)
	}
	return nil
}

// GetByIOC returns a paginated list of feedback records for the specified IOC.
func (r *FeedbackRepo) GetByIOC(ctx context.Context, iocID string, limit, offset int) ([]*Feedback, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, ioc_id, tenant_id, user_id, kind, payload, created_at
		 FROM feedback WHERE ioc_id = $1
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		iocID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list feedback: %w", err)
	}
	defer rows.Close()

	var feedbacks []*Feedback
	for rows.Next() {
		f := &Feedback{}
		if err := rows.Scan(&f.ID, &f.IOCID, &f.TenantID, &f.UserID, &f.Kind, &f.Payload, &f.CreatedAt); err != nil {
			return nil, fmt.Errorf("repository: scan feedback: %w", err)
		}
		feedbacks = append(feedbacks, f)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate feedback: %w", err)
	}
	return feedbacks, nil
}

// ConfigRepo implements ConfigRepository backed by PostgreSQL.
type ConfigRepo struct {
	pool *pgxpool.Pool
}

var _ ConfigRepository = (*ConfigRepo)(nil)

// Get retrieves a configuration entry by tenant ID and key.
func (r *ConfigRepo) Get(ctx context.Context, tenantID, key string) (*Config, error) {
	c := &Config{}
	var tenantIDCol sql.NullString
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, key, value, version, updated_at, updated_by
		 FROM configs WHERE tenant_id = $1 AND key = $2`, tenantID, key).
		Scan(&c.ID, &tenantIDCol, &c.Key, &c.Value, &c.Version, &c.UpdatedAt, &c.UpdatedBy)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get config: %w", err)
	}
	if tenantIDCol.Valid {
		tid := tenantIDCol.String
		c.TenantID = &tid
	}
	return c, nil
}

// Set inserts or updates a configuration entry, incrementing the version on conflict.
func (r *ConfigRepo) Set(ctx context.Context, cfg *Config) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO configs (id, tenant_id, key, value, version, updated_at, updated_by)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (tenant_id, key) DO UPDATE SET
		    value = EXCLUDED.value,
		    version = configs.version + 1,
		    updated_at = EXCLUDED.updated_at,
		    updated_by = EXCLUDED.updated_by`,
		cfg.ID, cfg.TenantID, cfg.Key, cfg.Value, cfg.Version, cfg.UpdatedAt, cfg.UpdatedBy)
	if err != nil {
		return fmt.Errorf("repository: set config: %w", err)
	}
	return nil
}

// ListByTenant returns all configuration entries for the given tenant.
//
//nolint:dupl // structural similarity to PolicyRepo.ListByTenant; different types
func (r *ConfigRepo) ListByTenant(ctx context.Context, tenantID string) ([]*Config, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, key, value, version, updated_at, updated_by
		 FROM configs WHERE tenant_id = $1 ORDER BY key`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("repository: list configs: %w", err)
	}
	defer rows.Close()

	var configs []*Config
	for rows.Next() {
		c := &Config{}
		var tenantIDCol sql.NullString
		if err := rows.Scan(&c.ID, &tenantIDCol, &c.Key, &c.Value, &c.Version, &c.UpdatedAt, &c.UpdatedBy); err != nil {
			return nil, fmt.Errorf("repository: scan config: %w", err)
		}
		if tenantIDCol.Valid {
			tid := tenantIDCol.String
			c.TenantID = &tid
		}
		configs = append(configs, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate configs: %w", err)
	}
	return configs, nil
}

// PolicyRepo implements PolicyRepository backed by PostgreSQL.
type PolicyRepo struct {
	pool *pgxpool.Pool
}

var _ PolicyRepository = (*PolicyRepo)(nil)

// Get retrieves a policy by its unique identifier.
func (r *PolicyRepo) Get(ctx context.Context, id string) (*Policy, error) {
	p := &Policy{}
	var tenantID sql.NullString
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, name, rego, version, enabled, updated_at
		 FROM policies WHERE id = $1`, id).
		Scan(&p.ID, &tenantID, &p.Name, &p.Rego, &p.Version, &p.Enabled, &p.UpdatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get policy: %w", err)
	}
	if tenantID.Valid {
		tid := tenantID.String
		p.TenantID = &tid
	}
	return p, nil
}

// Upsert inserts a new policy or updates an existing one, incrementing the version on conflict.
func (r *PolicyRepo) Upsert(ctx context.Context, p *Policy) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO policies (id, tenant_id, name, rego, version, enabled, updated_at)
		 VALUES ($1, $2, $3, $4, $5, $6, $7)
		 ON CONFLICT (id) DO UPDATE SET
		    name = EXCLUDED.name,
		    rego = EXCLUDED.rego,
		    version = policies.version + 1,
		    enabled = EXCLUDED.enabled,
		    updated_at = EXCLUDED.updated_at`,
		p.ID, p.TenantID, p.Name, p.Rego, p.Version, p.Enabled, p.UpdatedAt)
	if err != nil {
		return fmt.Errorf("repository: upsert policy: %w", err)
	}
	return nil
}

// ListByTenant returns all policies for the given tenant, including global policies.
//
//nolint:dupl // structural similarity to ConfigRepo.ListByTenant; different types
func (r *PolicyRepo) ListByTenant(ctx context.Context, tenantID string) ([]*Policy, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, name, rego, version, enabled, updated_at
		 FROM policies WHERE tenant_id = $1 OR tenant_id IS NULL ORDER BY name`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("repository: list policies: %w", err)
	}
	defer rows.Close()

	var policies []*Policy
	for rows.Next() {
		p := &Policy{}
		var tenantIDCol sql.NullString
		if err := rows.Scan(&p.ID, &tenantIDCol, &p.Name, &p.Rego, &p.Version, &p.Enabled, &p.UpdatedAt); err != nil {
			return nil, fmt.Errorf("repository: scan policy: %w", err)
		}
		if tenantIDCol.Valid {
			tid := tenantIDCol.String
			p.TenantID = &tid
		}
		policies = append(policies, p)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate policies: %w", err)
	}
	return policies, nil
}
