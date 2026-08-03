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

// UserRepo implements UserRepository backed by PostgreSQL.
type UserRepo struct {
	pool *pgxpool.Pool
}

var _ UserRepository = (*UserRepo)(nil)

// Create inserts a new user record into the database.
func (r *UserRepo) Create(ctx context.Context, u *User) error {
	if u.ID == "" {
		return errors.New("repository: user ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO users (id, tenant_id, email, display_name, status, created_at, last_login_at, metadata)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8)`,
		u.ID, u.TenantID, u.Email, u.DisplayName, u.Status, u.CreatedAt, u.LastLoginAt, u.Metadata)
	if err != nil {
		return fmt.Errorf("repository: create user: %w", err)
	}
	return nil
}

// GetByID retrieves a user by its unique identifier.
func (r *UserRepo) GetByID(ctx context.Context, id string) (*User, error) {
	u := &User{}
	var lastLogin sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, email, display_name, status, created_at, last_login_at, metadata
		 FROM users WHERE id = $1`, id).
		Scan(&u.ID, &u.TenantID, &u.Email, &u.DisplayName, &u.Status, &u.CreatedAt, &lastLogin, &u.Metadata)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get user by id: %w", err)
	}
	if lastLogin.Valid {
		u.LastLoginAt = &lastLogin.Time
	}
	return u, nil
}

// GetByEmail retrieves a user by tenant ID and email address.
func (r *UserRepo) GetByEmail(ctx context.Context, tenantID, email string) (*User, error) {
	u := &User{}
	var lastLogin sql.NullTime
	err := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, email, display_name, status, created_at, last_login_at, metadata
		 FROM users WHERE tenant_id = $1 AND email = $2`, tenantID, email).
		Scan(&u.ID, &u.TenantID, &u.Email, &u.DisplayName, &u.Status, &u.CreatedAt, &lastLogin, &u.Metadata)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get user by email: %w", err)
	}
	if lastLogin.Valid {
		u.LastLoginAt = &lastLogin.Time
	}
	return u, nil
}

// Update modifies the display name, status, and metadata of an existing user.
func (r *UserRepo) Update(ctx context.Context, u *User) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE users SET display_name = $2, status = $3, metadata = $4 WHERE id = $1`,
		u.ID, u.DisplayName, u.Status, u.Metadata)
	if err != nil {
		return fmt.Errorf("repository: update user: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// UpdateLastLogin sets the last login timestamp for the specified user.
func (r *UserRepo) UpdateLastLogin(ctx context.Context, id string, at time.Time) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE users SET last_login_at = $2 WHERE id = $1`, id, at)
	if err != nil {
		return fmt.Errorf("repository: update last login: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ListByTenant returns a paginated list of non-deleted users for the given tenant.
func (r *UserRepo) ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*User, error) {
	if limit <= 0 || limit > 100 {
		limit = 100
	}
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, email, display_name, status, created_at, last_login_at, metadata
		 FROM users WHERE tenant_id = $1 AND status != 'deleted'
		 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("repository: list users: %w", err)
	}
	defer rows.Close()

	var users []*User
	for rows.Next() {
		u := &User{}
		var lastLogin sql.NullTime
		if err := rows.Scan(&u.ID, &u.TenantID, &u.Email, &u.DisplayName, &u.Status, &u.CreatedAt, &lastLogin, &u.Metadata); err != nil {
			return nil, fmt.Errorf("repository: scan user: %w", err)
		}
		if lastLogin.Valid {
			u.LastLoginAt = &lastLogin.Time
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate users: %w", err)
	}
	return users, nil
}

// RoleRepo implements RoleRepository backed by PostgreSQL.
type RoleRepo struct {
	pool *pgxpool.Pool
}

var _ RoleRepository = (*RoleRepo)(nil)

// Create inserts a new role record into the database.
func (r *RoleRepo) Create(ctx context.Context, role *Role) error {
	if role.ID == "" {
		return errors.New("repository: role ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO roles (id, name, permissions, system, created_at)
		 VALUES ($1, $2, $3, $4, $5)`,
		role.ID, role.Name, role.Permissions, role.System, role.CreatedAt)
	if err != nil {
		return fmt.Errorf("repository: create role: %w", err)
	}
	return nil
}

// GetByID retrieves a role by its unique identifier.
func (r *RoleRepo) GetByID(ctx context.Context, id string) (*Role, error) {
	role := &Role{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, permissions, system, created_at FROM roles WHERE id = $1`, id).
		Scan(&role.ID, &role.Name, &role.Permissions, &role.System, &role.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get role by id: %w", err)
	}
	return role, nil
}

// GetByName retrieves a role by its name.
func (r *RoleRepo) GetByName(ctx context.Context, name string) (*Role, error) {
	role := &Role{}
	err := r.pool.QueryRow(ctx,
		`SELECT id, name, permissions, system, created_at FROM roles WHERE name = $1`, name).
		Scan(&role.ID, &role.Name, &role.Permissions, &role.System, &role.CreatedAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, fmt.Errorf("repository: get role by name: %w", err)
	}
	return role, nil
}

// List returns all roles ordered by name.
func (r *RoleRepo) List(ctx context.Context) ([]*Role, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, name, permissions, system, created_at FROM roles ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("repository: list roles: %w", err)
	}
	defer rows.Close()

	var roles []*Role
	for rows.Next() {
		role := &Role{}
		if err := rows.Scan(&role.ID, &role.Name, &role.Permissions, &role.System, &role.CreatedAt); err != nil {
			return nil, fmt.Errorf("repository: scan role: %w", err)
		}
		roles = append(roles, role)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate roles: %w", err)
	}
	return roles, nil
}

// RoleBindingRepo implements RoleBindingRepository backed by PostgreSQL.
type RoleBindingRepo struct {
	pool *pgxpool.Pool
}

var _ RoleBindingRepository = (*RoleBindingRepo)(nil)

// Create inserts a new role binding, ignoring duplicates.
func (r *RoleBindingRepo) Create(ctx context.Context, b *RoleBinding) error {
	_, err := r.pool.Exec(ctx,
		`INSERT INTO role_bindings (user_id, role_id, tenant_id, scope, created_at)
		 VALUES ($1, $2, $3, $4, $5)
		 ON CONFLICT (user_id, role_id, tenant_id) DO NOTHING`,
		b.UserID, b.RoleID, b.TenantID, b.Scope, b.CreatedAt)
	if err != nil {
		return fmt.Errorf("repository: create role binding: %w", err)
	}
	return nil
}

// Delete removes a role binding for the given user, role, and tenant.
func (r *RoleBindingRepo) Delete(ctx context.Context, userID, roleID, tenantID string) error {
	tag, err := r.pool.Exec(ctx,
		`DELETE FROM role_bindings WHERE user_id = $1 AND role_id = $2 AND tenant_id = $3`,
		userID, roleID, tenantID)
	if err != nil {
		return fmt.Errorf("repository: delete role binding: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ListByUser returns all role bindings for the specified user.
func (r *RoleBindingRepo) ListByUser(ctx context.Context, userID string) ([]*RoleBinding, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT user_id, role_id, tenant_id, scope, created_at
		 FROM role_bindings WHERE user_id = $1 ORDER BY created_at`, userID)
	if err != nil {
		return nil, fmt.Errorf("repository: list role bindings by user: %w", err)
	}
	defer rows.Close()

	var bindings []*RoleBinding
	for rows.Next() {
		b := &RoleBinding{}
		if err := rows.Scan(&b.UserID, &b.RoleID, &b.TenantID, &b.Scope, &b.CreatedAt); err != nil {
			return nil, fmt.Errorf("repository: scan role binding: %w", err)
		}
		bindings = append(bindings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate role bindings: %w", err)
	}
	return bindings, nil
}

// ListByTenant returns all role bindings for the specified tenant.
func (r *RoleBindingRepo) ListByTenant(ctx context.Context, tenantID string) ([]*RoleBinding, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT user_id, role_id, tenant_id, scope, created_at
		 FROM role_bindings WHERE tenant_id = $1 ORDER BY created_at`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("repository: list role bindings by tenant: %w", err)
	}
	defer rows.Close()

	var bindings []*RoleBinding
	for rows.Next() {
		b := &RoleBinding{}
		if err := rows.Scan(&b.UserID, &b.RoleID, &b.TenantID, &b.Scope, &b.CreatedAt); err != nil {
			return nil, fmt.Errorf("repository: scan role binding: %w", err)
		}
		bindings = append(bindings, b)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate role bindings: %w", err)
	}
	return bindings, nil
}

// APIKeyRepo implements APIKeyRepository backed by PostgreSQL.
type APIKeyRepo struct {
	pool *pgxpool.Pool
}

var _ APIKeyRepository = (*APIKeyRepo)(nil)

// Create inserts a new API key record into the database.
func (r *APIKeyRepo) Create(ctx context.Context, k *APIKey) error {
	if k.ID == "" {
		return errors.New("repository: API key ID is required")
	}
	_, err := r.pool.Exec(ctx,
		`INSERT INTO api_keys (id, tenant_id, name, key_hash, scopes, created_at, expires_at, last_used_at, revoked_at, metadata)
		 VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		k.ID, k.TenantID, k.Name, k.KeyHash, k.Scopes, k.CreatedAt, k.ExpiresAt, k.LastUsedAt, k.RevokedAt, k.Metadata)
	if err != nil {
		return fmt.Errorf("repository: create api key: %w", err)
	}
	return nil
}

// GetByHash retrieves a valid, non-revoked API key by its hash.
func (r *APIKeyRepo) GetByHash(ctx context.Context, keyHash string) (*APIKey, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, name, key_hash, scopes, created_at, expires_at, last_used_at, revoked_at, metadata
		 FROM api_keys WHERE key_hash = $1 AND revoked_at IS NULL
		 AND (expires_at IS NULL OR expires_at > now())`, keyHash)
	k, err := scanAPIKey(row)
	if err != nil {
		return nil, fmt.Errorf("repository: get api key by hash: %w", err)
	}
	return k, nil
}

// GetByID retrieves an API key by its unique identifier.
func (r *APIKeyRepo) GetByID(ctx context.Context, id string) (*APIKey, error) {
	row := r.pool.QueryRow(ctx,
		`SELECT id, tenant_id, name, key_hash, scopes, created_at, expires_at, last_used_at, revoked_at, metadata
		 FROM api_keys WHERE id = $1`, id)
	k, err := scanAPIKey(row)
	if err != nil {
		return nil, fmt.Errorf("repository: get api key by id: %w", err)
	}
	return k, nil
}

// scanAPIKey scans a single API key row from a pgx.Row.
func scanAPIKey(row pgx.Row) (*APIKey, error) {
	k := &APIKey{}
	var expiresAt, lastUsedAt, revokedAt sql.NullTime
	err := row.Scan(&k.ID, &k.TenantID, &k.Name, &k.KeyHash, &k.Scopes, &k.CreatedAt, &expiresAt, &lastUsedAt, &revokedAt, &k.Metadata)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	if expiresAt.Valid {
		k.ExpiresAt = &expiresAt.Time
	}
	if lastUsedAt.Valid {
		k.LastUsedAt = &lastUsedAt.Time
	}
	if revokedAt.Valid {
		k.RevokedAt = &revokedAt.Time
	}
	return k, nil
}

// UpdateLastUsed sets the last used timestamp for the specified API key.
func (r *APIKeyRepo) UpdateLastUsed(ctx context.Context, id string, at time.Time) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE api_keys SET last_used_at = $2 WHERE id = $1`, id, at)
	if err != nil {
		return fmt.Errorf("repository: update api key last used: %w", err)
	}
	return nil
}

// Revoke marks an API key as revoked at the given timestamp.
func (r *APIKeyRepo) Revoke(ctx context.Context, id string, at time.Time) error {
	tag, err := r.pool.Exec(ctx,
		`UPDATE api_keys SET revoked_at = $2 WHERE id = $1 AND revoked_at IS NULL`, id, at)
	if err != nil {
		return fmt.Errorf("repository: revoke api key: %w", err)
	}
	if tag.RowsAffected() == 0 {
		return ErrNotFound
	}
	return nil
}

// ListByTenant returns all API keys for the specified tenant.
func (r *APIKeyRepo) ListByTenant(ctx context.Context, tenantID string) ([]*APIKey, error) {
	rows, err := r.pool.Query(ctx,
		`SELECT id, tenant_id, name, key_hash, scopes, created_at, expires_at, last_used_at, revoked_at, metadata
		 FROM api_keys WHERE tenant_id = $1 ORDER BY created_at DESC`, tenantID)
	if err != nil {
		return nil, fmt.Errorf("repository: list api keys: %w", err)
	}
	defer rows.Close()

	var keys []*APIKey
	for rows.Next() {
		k := &APIKey{}
		var expiresAt, lastUsedAt, revokedAt sql.NullTime
		if err := rows.Scan(&k.ID, &k.TenantID, &k.Name, &k.KeyHash, &k.Scopes, &k.CreatedAt, &expiresAt, &lastUsedAt, &revokedAt, &k.Metadata); err != nil {
			return nil, fmt.Errorf("repository: scan api key: %w", err)
		}
		if expiresAt.Valid {
			k.ExpiresAt = &expiresAt.Time
		}
		if lastUsedAt.Valid {
			k.LastUsedAt = &lastUsedAt.Time
		}
		if revokedAt.Valid {
			k.RevokedAt = &revokedAt.Time
		}
		keys = append(keys, k)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("repository: iterate api keys: %w", err)
	}
	return keys, nil
}
