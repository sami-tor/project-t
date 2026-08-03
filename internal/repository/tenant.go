package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/project-t/projectt/internal/database"
)

// ErrNotFound is returned when a repository query finds no row.
// Callers should use errors.Is to check for this error.
var ErrNotFound = errors.New("repository: not found")

// PostgresRepos is a concrete set of repository implementations backed by
// PostgreSQL. It is created via NewPostgresRepos and provides access to all
// repositories through a single struct. All repositories share the same
// connection pool.
type PostgresRepos struct {
	pool     *pgxpool.Pool
	Tenant   *TenantRepo
	User     *UserRepo
	Role     *RoleRepo
	Binding  *RoleBindingRepo
	APIKey   *APIKeyRepo
	IOC      *IOCRepo
	Evidence *EvidenceRepo
	Entity   *EntityRepo
	Edge     *EdgeRepo
	Audit    *AuditEventRepo
	Job      *JobRepo
	AI       *AIConclusionRepo
	Feedback *FeedbackRepo
	Config   *ConfigRepo
	Policy   *PolicyRepo
}

// NewPostgresRepos creates a PostgresRepos from a database.DB. The DB must
// be a *PostgresDB (from database.NewPostgres); otherwise an error is
// returned.
func NewPostgresRepos(db database.DB) (*PostgresRepos, error) {
	pdb, ok := db.(*database.PostgresDB)
	if !ok {
		return nil, errors.New("repository: db must be a *database.PostgresDB")
	}
	pool := pdb.Pool()
	return &PostgresRepos{
		pool:     pool,
		Tenant:   &TenantRepo{pool: pool},
		User:     &UserRepo{pool: pool},
		Role:     &RoleRepo{pool: pool},
		Binding:  &RoleBindingRepo{pool: pool},
		APIKey:   &APIKeyRepo{pool: pool},
		IOC:      &IOCRepo{pool: pool},
		Evidence: &EvidenceRepo{pool: pool},
		Entity:   &EntityRepo{pool: pool},
		Edge:     &EdgeRepo{pool: pool},
		Audit:    &AuditEventRepo{pool: pool},
		Job:      &JobRepo{pool: pool},
		AI:       &AIConclusionRepo{pool: pool},
		Feedback: &FeedbackRepo{pool: pool},
		Config:   &ConfigRepo{pool: pool},
		Policy:   &PolicyRepo{pool: pool},
	}, nil
}

// TenantRepo implements TenantRepository backed by PostgreSQL.
type TenantRepo struct {
	pool *pgxpool.Pool
}

// Compile-time interface check.
var _ TenantRepository = (*TenantRepo)(nil)

// Create inserts a new tenant.
func (r *TenantRepo) Create(ctx context.Context, t *Tenant) error {
	if t.ID == "" {
		return errors.New("repository: tenant ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO tenants (id, slug, name, plan, settings, created_at)
		 VALUES ($1, $2, $3, $4, $5, $6)`,
		t.ID, t.Slug, t.Name, t.Plan, t.Settings, t.CreatedAt)
	if err != nil {
		return fmt.Errorf("repository: create tenant: %w", err)
	}
	return nil
}

// GetByID retrieves a tenant by ID.
func (r *TenantRepo) GetByID(ctx context.Context, id string) (*Tenant, error) {
	t := &Tenant{}
	var deletedAt sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, slug, name, plan, settings, created_at, deleted_at
		 FROM tenants WHERE id = $1`, id).
		Scan(&t.ID, &t.Slug, &t.Name, &t.Plan, &t.Settings, &t.CreatedAt, &deletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get tenant by id: %w", err)
	}
	if deletedAt.Valid {
		t.DeletedAt = &deletedAt.Time
	}
	return t, nil
}

// GetBySlug retrieves a tenant by slug.
func (r *TenantRepo) GetBySlug(ctx context.Context, slug string) (*Tenant, error) {
	t := &Tenant{}
	var deletedAt sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, slug, name, plan, settings, created_at, deleted_at
		 FROM tenants WHERE slug = $1 AND deleted_at IS NULL`, slug).
		Scan(&t.ID, &t.Slug, &t.Name, &t.Plan, &t.Settings, &t.CreatedAt, &deletedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get tenant by slug: %w", err)
	}
	if deletedAt.Valid {
		t.DeletedAt = &deletedAt.Time
	}
	return t, nil
}

// Update updates a tenant's name, plan, and settings.
func (r *TenantRepo) Update(ctx context.Context, t *Tenant) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE tenants SET name = $2, plan = $3, settings = $4 WHERE id = $1`,
		t.ID, t.Name, t.Plan, t.Settings)
	if err != nil {
		return fmt.Errorf("repository: update tenant: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// SoftDelete marks a tenant as deleted by setting deleted_at.
func (r *TenantRepo) SoftDelete(ctx context.Context, id string) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE tenants SET deleted_at = $2 WHERE id = $1 AND deleted_at IS NULL`,
		id, time.Now())
	if err != nil {
		return fmt.Errorf("repository: soft delete tenant: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// List retrieves a paginated list of active tenants.
func (r *TenantRepo) List(ctx context.Context, limit, offset int) ([]*Tenant, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, slug, name, plan, settings, created_at, deleted_at
		 FROM tenants WHERE deleted_at IS NULL
		 ORDER BY created_at DESC LIMIT $1 OFFSET $2`,
		limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list tenants: %w", err)
	}
	defer rows.Close()

	var tenants []*Tenant
	for rows.Next() {
		t := &Tenant{}
		var deletedAt sql.NullTime
		if err := rows.Scan(&t.ID, &t.Slug, &t.Name, &t.Plan, &t.Settings, &t.CreatedAt, &deletedAt); err != nil {
			return nil, fmt.Errorf("repository: scan tenant: %w", err)
		}
		if deletedAt.Valid {
			t.DeletedAt = &deletedAt.Time
		}
		tenants = append(tenants, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate tenants: %w", err)
	}
	return tenants, nil
}
