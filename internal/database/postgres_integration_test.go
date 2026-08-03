package database

import (
	"context"
	"testing"
	"time"
)

// TestPostgresMigrations is an integration test that:
// 1. Starts a Postgres container with testcontainers-go.
// 2. Runs all migrations against it.
// 3. Verifies the migration version.
// 4. Creates a PostgresDB and pings it.
//
// This test is skipped unless TESTCONTAINERS=1 is set in the environment.
func TestPostgresMigrations(t *testing.T) {
	tc := StartPostgresTestContainer(t)

	// Run migrations.
	cfg := MigrateConfig{
		DatabaseURL: tc.URL,
		SourcePath:  findMigrationsDir(t),
	}
	if err := RunMigrations(cfg); err != nil {
		t.Fatalf("RunMigrations() error = %v", err)
	}

	// Verify migration status.
	status, err := GetMigrationStatus(cfg)
	if err != nil {
		t.Fatalf("GetMigrationStatus() error = %v", err)
	}
	if status.Dirty {
		t.Errorf("Migration status is dirty")
	}
	if status.Version == 0 {
		t.Errorf("Migration version = 0, want > 0")
	}
	t.Logf("Migration version: %d (dirty: %v)", status.Version, status.Dirty)

	// Create a PostgresDB and ping it.
	dbCfg := DefaultConfig()
	dbCfg.URL = tc.URL
	db, err := NewPostgres(context.Background(), dbCfg)
	if err != nil {
		t.Fatalf("NewPostgres() error = %v", err)
	}
	defer func() { _ = db.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.Ping(ctx); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}

	// Verify basic query works.
	var result int
	if err := db.QueryRow(ctx, "SELECT 1").Scan(&result); err != nil {
		t.Fatalf("QueryRow() error = %v", err)
	}
	if result != 1 {
		t.Errorf("QueryRow() result = %d, want 1", result)
	}
}

// TestPostgresTenantIsolation is an integration test that verifies RLS
// policies enforce tenant isolation.
//
// This test is skipped unless TESTCONTAINERS=1 is set in the environment.
func TestPostgresTenantIsolation(t *testing.T) {
	tc := StartPostgresTestContainer(t)

	// Run migrations.
	cfg := MigrateConfig{
		DatabaseURL: tc.URL,
		SourcePath:  findMigrationsDir(t),
	}
	if err := RunMigrations(cfg); err != nil {
		t.Fatalf("RunMigrations() error = %v", err)
	}

	// Create a PostgresDB.
	dbCfg := DefaultConfig()
	dbCfg.URL = tc.URL
	db, err := NewPostgres(context.Background(), dbCfg)
	if err != nil {
		t.Fatalf("NewPostgres() error = %v", err)
	}
	defer func() { _ = db.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Insert two tenants.
	tenant1 := "11111111-1111-1111-1111-111111111111"
	tenant2 := "22222222-2222-2222-2222-222222222222"

	_, err = db.Exec(ctx,
		`INSERT INTO tenants (id, slug, name, plan) VALUES ($1, 'tenant-1', 'Tenant 1', 'free')`,
		tenant1)
	if err != nil {
		t.Fatalf("Insert tenant 1: %v", err)
	}

	_, err = db.Exec(ctx,
		`INSERT INTO tenants (id, slug, name, plan) VALUES ($1, 'tenant-2', 'Tenant 2', 'free')`,
		tenant2)
	if err != nil {
		t.Fatalf("Insert tenant 2: %v", err)
	}

	// Insert an IOC for tenant 1.
	_, err = db.Exec(ctx,
		`INSERT INTO ioc (id, tenant_id, type, value) VALUES ($1, $2, 'domain', 'evil.example.com')`,
		"33333333-3333-3333-3333-333333333333", tenant1)
	if err != nil {
		t.Fatalf("Insert IOC for tenant 1: %v", err)
	}

	// Without setting tenant context, we should see all IOCs (superuser bypass).
	rows, err := db.Query(ctx, `SELECT id FROM ioc`)
	if err != nil {
		t.Fatalf("Query all IOCs: %v", err)
	}
	count := 0
	for rows.Next() {
		count++
	}
	_ = rows.Close()
	if count != 1 {
		t.Errorf("Without tenant context: found %d IOCs, want 1", count)
	}

	// With tenant 2 context, we should see 0 IOCs.
	err = db.WithTenant(ctx, tenant2, func(ctx context.Context) error {
		rows, err := db.Query(ctx, `SELECT id FROM ioc`)
		if err != nil {
			return err
		}
		count := 0
		for rows.Next() {
			count++
		}
		_ = rows.Close()
		if count != 0 {
			t.Errorf("With tenant 2 context: found %d IOCs, want 0", count)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WithTenant tenant 2: %v", err)
	}

	// With tenant 1 context, we should see 1 IOC.
	err = db.WithTenant(ctx, tenant1, func(ctx context.Context) error {
		rows, err := db.Query(ctx, `SELECT id FROM ioc`)
		if err != nil {
			return err
		}
		count := 0
		for rows.Next() {
			count++
		}
		_ = rows.Close()
		if count != 1 {
			t.Errorf("With tenant 1 context: found %d IOCs, want 1", count)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("WithTenant tenant 1: %v", err)
	}
}
