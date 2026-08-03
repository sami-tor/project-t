package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// PostgresTestContainer wraps a testcontainers Postgres instance for
// integration testing. It provides the connection URL and a cleanup function.
type PostgresTestContainer struct {
	URL       string
	Container testcontainers.Container
}

// StartPostgresTestContainer starts a Postgres container with the required
// extensions for testing. It skips the test if TESTCONTAINERS is not set
// or if Docker is not available. The container is automatically terminated
// when the test ends.
//
// The migrations are NOT applied automatically; call RunMigrations with
// the returned URL to set up the schema.
func StartPostgresTestContainer(t *testing.T) *PostgresTestContainer {
	t.Helper()

	if os.Getenv("TESTCONTAINERS") == "" {
		t.Skip("skipping integration test; set TESTCONTAINERS=1 to enable")
	}

	ctx := context.Background()

	req := testcontainers.ContainerRequest{
		Image:        "timescale/timescaledb:2.17.2-pg16",
		ExposedPorts: []string{"5432/tcp"},
		Env: map[string]string{
			"POSTGRES_USER":     "projectt",
			"POSTGRES_PASSWORD": "projectt",
			"POSTGRES_DB":       "projectt",
		},
		WaitingFor: wait.ForLog("database system is ready to accept connections").
			WithOccurrence(2).
			WithStartupTimeout(60 * time.Second),
		// Migrations are applied via RunMigrations after the container starts,
		// not via init scripts, to keep the test self-contained.
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("Failed to start Postgres container: %v", err)
	}

	t.Cleanup(func() {
		_ = container.Terminate(context.Background())
	})

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("Failed to get container host: %v", err)
	}

	port, err := container.MappedPort(ctx, "5432")
	if err != nil {
		t.Fatalf("Failed to get container port: %v", err)
	}

	url := fmt.Sprintf("postgres://projectt:projectt@%s:%s/projectt?sslmode=disable", host, port.Port())

	return &PostgresTestContainer{
		URL:       url,
		Container: container,
	}
}

// findMigrationsDir locates the migrations directory relative to the test
// file. It walks up from the test file's directory to find infra/db/migrations.
func findMigrationsDir(t *testing.T) string {
	t.Helper()

	// Start from the current directory and walk up to find infra/db/migrations.
	dir, err := os.Getwd()
	if err != nil {
		t.Fatalf("Failed to get working directory: %v", err)
	}

	for i := 0; i < 10; i++ {
		candidate := filepath.Join(dir, "infra", "db", "migrations")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	t.Fatal("Could not find infra/db/migrations directory")
	return ""
}
