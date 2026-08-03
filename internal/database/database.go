package database

import (
	"context"
	"errors"
	"time"
)

// DB is the database abstraction used across Project-T services. Service
// code depends on this interface rather than a concrete driver. The
// Postgres implementation is provided by NewPostgres.
type DB interface {
	// Ping verifies the connection to the database is still healthy.
	Ping(ctx context.Context) error
	// Close releases all resources held by the connection pool.
	Close() error
	// Stats returns pool statistics.
	Stats() Stats
	// Exec executes a query without returning any rows. Parameters are
	// passed as arguments to the query string (parameterized queries only;
	// no string concatenation per docs §13.6).
	Exec(ctx context.Context, query string, args ...any) (CommandTag, error)
	// Query executes a query that returns rows. The caller must call
	// Rows.Close() when done.
	Query(ctx context.Context, query string, args ...any) (Rows, error)
	// QueryRow executes a query that is expected to return at most one row.
	QueryRow(ctx context.Context, query string, args ...any) Row
}

// CommandTag is the result of an Exec operation (e.g., rows affected).
type CommandTag struct {
	RowsAffected int64
}

// Row represents a single row from a query. It wraps the underlying driver's
// row scanner.
type Row interface {
	// Scan decodes the row's columns into the given destinations.
	Scan(dest ...any) error
}

// Rows represents a set of rows from a query. The caller must call Close().
type Rows interface {
	// Next advances to the next row. It returns false when there are no
	// more rows or an error occurred.
	Next() bool
	// Scan decodes the current row's columns into the given destinations.
	Scan(dest ...any) error
	// Close releases the resources associated with the rows.
	Close() error
	// Err returns any error that occurred during iteration.
	Err() error
}

// Stats describes the state of the connection pool.
type Stats struct {
	// OpenConnections is the total number of open connections.
	OpenConnections int
	// InUse is the number of connections currently in use.
	InUse int
	// Idle is the number of idle connections waiting to be reused.
	Idle int
	// WaitCount is the total number of connections waited for.
	WaitCount int64
	// WaitDuration is the total time blocked waiting for a connection.
	WaitDuration time.Duration
}

// Config holds the configuration for a database connection pool.
type Config struct {
	// URL is the data-source name (connection string) for the database.
	URL string
	// MaxOpenConns is the maximum number of open connections.
	MaxOpenConns int
	// MaxIdleConns is the maximum number of idle connections.
	MaxIdleConns int
	// ConnMaxLifetime is the maximum lifetime of a connection.
	ConnMaxLifetime time.Duration
	// ConnMaxIdleTime is the maximum idle time before a connection is closed.
	ConnMaxIdleTime time.Duration
}

// DefaultConfig returns the recommended Config for a Project-T service:
// 25 max open connections, 5 max idle connections, a 30 minute maximum
// connection lifetime, and a 5 minute maximum idle time. The URL is empty
// and must be supplied by the caller.
func DefaultConfig() Config {
	return Config{
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 30 * time.Minute,
		ConnMaxIdleTime: 5 * time.Minute,
	}
}

// New creates a DB from the given configuration using the Postgres driver.
// It is a convenience wrapper around NewPostgres. When cfg.URL is empty,
// it returns an error.
func New(cfg Config) (DB, error) {
	if cfg.URL == "" {
		return nil, errors.New("database: config URL is required")
	}
	return NewPostgres(context.Background(), cfg)
}
