package database

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // postgres driver for migrate
	_ "github.com/golang-migrate/migrate/v4/source/file"       // file source for migrate
)

// MigrateConfig holds the configuration for running database migrations.
type MigrateConfig struct {
	// DatabaseURL is the Postgres connection string for the migration.
	// It should point to the database to migrate, not the pool.
	DatabaseURL string
	// SourcePath is the path to the migrations directory.
	// Typically "infra/db/migrations" relative to the repo root.
	SourcePath string
}

// RunMigrations applies all pending up migrations from the given source
// path to the database specified by DatabaseURL. It uses golang-migrate
// with the file source and postgres database drivers.
//
// Migrations are forward-only per docs §11.2 and AGENTS.md. Down migrations
// exist for completeness but are not run in production.
func RunMigrations(cfg MigrateConfig) error {
	if cfg.DatabaseURL == "" {
		return errors.New("database: migrate config DatabaseURL is required")
	}
	if cfg.SourcePath == "" {
		return errors.New("database: migrate config SourcePath is required")
	}

	absPath, err := filepath.Abs(cfg.SourcePath)
	if err != nil {
		return fmt.Errorf("database: resolve migration path: %w", err)
	}

	if _, err := os.Stat(absPath); err != nil {
		return fmt.Errorf("database: migration path %q does not exist: %w", absPath, err)
	}

	m, err := migrate.New("file://"+absPath, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("database: create migrate instance: %w", err)
	}
	defer func() { _, _ = m.Close() }()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("database: run migrations: %w", err)
	}

	return nil
}

// MigrationStatus returns the current migration version and whether the
// database is clean (no dirty state).
type MigrationStatus struct {
	Version uint
	Dirty   bool
}

// GetMigrationStatus returns the current migration version and dirty state.
func GetMigrationStatus(cfg MigrateConfig) (*MigrationStatus, error) {
	if cfg.DatabaseURL == "" {
		return nil, errors.New("database: migrate config DatabaseURL is required")
	}
	if cfg.SourcePath == "" {
		return nil, errors.New("database: migrate config SourcePath is required")
	}

	absPath, err := filepath.Abs(cfg.SourcePath)
	if err != nil {
		return nil, fmt.Errorf("database: resolve migration path: %w", err)
	}

	m, err := migrate.New("file://"+absPath, cfg.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("database: create migrate instance: %w", err)
	}
	defer func() { _, _ = m.Close() }()

	version, dirty, err := m.Version()
	if err != nil {
		if errors.Is(err, migrate.ErrNilVersion) {
			return &MigrationStatus{Version: 0, Dirty: false}, nil
		}
		return nil, fmt.Errorf("database: get migration version: %w", err)
	}

	return &MigrationStatus{Version: version, Dirty: dirty}, nil
}
