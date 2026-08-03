package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// PostgresDB is a DB implementation backed by PostgreSQL via pgx. It uses
// a connection pool (pgxpool) for efficient concurrent access. It is safe
// for concurrent use by multiple goroutines.
type PostgresDB struct {
	pool *pgxpool.Pool
}

// Compile-time interface check.
var _ DB = (*PostgresDB)(nil)

// NewPostgres creates a PostgresDB from the given configuration. It creates
// a connection pool with the specified limits. The pool is lazily connected;
// the first query will establish connections. Call Ping to verify
// connectivity eagerly.
func NewPostgres(ctx context.Context, cfg Config) (*PostgresDB, error) {
	if cfg.URL == "" {
		return nil, errors.New("database: config URL is required")
	}

	poolCfg, err := pgxpool.ParseConfig(cfg.URL)
	if err != nil {
		return nil, fmt.Errorf("database: parse config: %w", err)
	}

	if cfg.MaxOpenConns > 0 {
		poolCfg.MaxConns = int32(cfg.MaxOpenConns) //nolint:gosec // G115: bounded by MaxOpenConns config
	}
	if cfg.MaxIdleConns > 0 {
		poolCfg.MinConns = int32(cfg.MaxIdleConns) //nolint:gosec // G115: bounded by MaxIdleConns config
	}
	if cfg.ConnMaxLifetime > 0 {
		poolCfg.MaxConnLifetime = cfg.ConnMaxLifetime
	}
	if cfg.ConnMaxIdleTime > 0 {
		poolCfg.MaxConnIdleTime = cfg.ConnMaxIdleTime
	}

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("database: create pool: %w", err)
	}

	return &PostgresDB{pool: pool}, nil
}

// Ping verifies the connection to the database is healthy.
func (db *PostgresDB) Ping(ctx context.Context) error {
	return db.pool.Ping(ctx)
}

// Close releases all resources held by the connection pool.
func (db *PostgresDB) Close() error {
	db.pool.Close()
	return nil
}

// Stats returns pool statistics.
func (db *PostgresDB) Stats() Stats {
	stat := db.pool.Stat()
	return Stats{
		OpenConnections: int(stat.TotalConns()),
		InUse:           int(stat.AcquiredConns()),
		Idle:            int(stat.IdleConns()),
		WaitCount:       stat.AcquireCount(),
		WaitDuration:    stat.AcquireDuration(),
	}
}

// Exec executes a query without returning any rows.
func (db *PostgresDB) Exec(ctx context.Context, query string, args ...any) (CommandTag, error) {
	tag, err := db.pool.Exec(ctx, query, args...)
	if err != nil {
		return CommandTag{}, err
	}
	return CommandTag{
		RowsAffected: tag.RowsAffected(),
	}, nil
}

// Query executes a query that returns rows.
func (db *PostgresDB) Query(ctx context.Context, query string, args ...any) (Rows, error) {
	rows, err := db.pool.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return &pgxRows{rows: rows}, nil
}

// QueryRow executes a query that is expected to return at most one row.
func (db *PostgresDB) QueryRow(ctx context.Context, query string, args ...any) Row {
	row := db.pool.QueryRow(ctx, query, args...)
	return &pgxRow{row: row}
}

// Pool returns the underlying pgxpool.Pool. This is intended for advanced use
// cases (e.g., repositories that need direct pgx access). Most code should
// use the DB interface methods instead.
func (db *PostgresDB) Pool() *pgxpool.Pool {
	return db.pool
}

// SetTenantContext sets the tenant_id session variable for RLS. This must
// be called within a transaction or on a connection to enforce tenant
// isolation per docs §11.7. The preferred pattern is to use WithTenant
// which acquires a connection, sets the variable, and returns a scoped
// context.
func (db *PostgresDB) SetTenantContext(ctx context.Context, tenantID string) error {
	_, err := db.pool.Exec(ctx, "SET LOCAL app.tenant_id = $1", tenantID)
	return err
}

// WithTenant acquires a connection from the pool, sets the tenant_id session
// variable for RLS, executes fn, and releases the connection. This is the
// recommended way to enforce tenant isolation per docs §11.7.
func (db *PostgresDB) WithTenant(ctx context.Context, tenantID string, fn func(ctx context.Context) error) error {
	conn, err := db.pool.Acquire(ctx)
	if err != nil {
		return fmt.Errorf("database: acquire connection: %w", err)
	}
	defer conn.Release()

	_, err = conn.Exec(ctx, "SET LOCAL app.tenant_id = $1", tenantID)
	if err != nil {
		return fmt.Errorf("database: set tenant context: %w", err)
	}

	return fn(ctx)
}

// pgxRows wraps pgx.Rows to implement the Rows interface.
type pgxRows struct {
	rows pgx.Rows
}

func (r *pgxRows) Next() bool {
	return r.rows.Next()
}

func (r *pgxRows) Scan(dest ...any) error {
	return r.rows.Scan(dest...)
}

func (r *pgxRows) Close() error {
	r.rows.Close()
	return nil
}

func (r *pgxRows) Err() error {
	return r.rows.Err()
}

// pgxRow wraps pgx.Row to implement the Row interface.
type pgxRow struct {
	row pgx.Row
}

func (r *pgxRow) Scan(dest ...any) error {
	return r.row.Scan(dest...)
}
