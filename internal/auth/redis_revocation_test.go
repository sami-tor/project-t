package auth

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

func startRedisForAuth(t *testing.T) string {
	t.Helper()

	if os.Getenv("TESTCONTAINERS") == "" {
		t.Skip("skipping integration test; set TESTCONTAINERS=1 to enable")
	}

	ctx := context.Background()
	req := testcontainers.ContainerRequest{
		Image:        "redis:7.4-alpine",
		ExposedPorts: []string{"6379/tcp"},
		WaitingFor:   wait.ForLog("Ready to accept connections").WithStartupTimeout(30 * time.Second),
	}
	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("Failed to start Redis container: %v", err)
	}
	t.Cleanup(func() { _ = container.Terminate(context.Background()) })

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("Failed to get container host: %v", err)
	}
	port, err := container.MappedPort(ctx, "6379")
	if err != nil {
		t.Fatalf("Failed to get container port: %v", err)
	}
	return host + ":" + port.Port()
}

func TestRedisRevocationChecker(t *testing.T) {
	addr := startRedisForAuth(t)

	client := redis.NewClient(&redis.Options{Addr: addr})
	defer func() { _ = client.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	r := NewRedisRevocationChecker(client, "test")

	// Not revoked initially.
	revoked, err := r.IsRevoked(ctx, "jti-1")
	if err != nil {
		t.Fatalf("IsRevoked() error = %v", err)
	}
	if revoked {
		t.Error("IsRevoked() = true, want false")
	}

	// Revoke with future expiry.
	err = r.Revoke(ctx, "jti-1", time.Now().Add(1*time.Second))
	if err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}

	// Now revoked.
	revoked, err = r.IsRevoked(ctx, "jti-1")
	if err != nil {
		t.Fatalf("IsRevoked() error = %v", err)
	}
	if !revoked {
		t.Error("IsRevoked() = false, want true")
	}

	// Wait for expiry.
	time.Sleep(1100 * time.Millisecond)

	// Auto-expired.
	revoked, err = r.IsRevoked(ctx, "jti-1")
	if err != nil {
		t.Fatalf("IsRevoked() after TTL error = %v", err)
	}
	if revoked {
		t.Error("IsRevoked() after TTL = true, want false (expired)")
	}

	// Revoke with past expiry should be a no-op.
	err = r.Revoke(ctx, "jti-2", time.Now().Add(-1*time.Second))
	if err != nil {
		t.Fatalf("Revoke() past expiry error = %v", err)
	}
	revoked, err = r.IsRevoked(ctx, "jti-2")
	if err != nil {
		t.Fatalf("IsRevoked() after past expiry error = %v", err)
	}
	if revoked {
		t.Error("IsRevoked() after past expiry = true, want false")
	}
}
