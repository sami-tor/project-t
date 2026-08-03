package cache

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// startRedisTestContainer starts a Redis container for integration testing.
// It skips the test if TESTCONTAINERS is not set.
func startRedisTestContainer(t *testing.T) string {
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

	t.Cleanup(func() {
		_ = container.Terminate(context.Background())
	})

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

// TestRedisCacheIntegration tests the RedisCache against a real Redis instance.
func TestRedisCacheIntegration(t *testing.T) {
	addr := startRedisTestContainer(t)

	cfg := RedisConfig{
		Addr:       addr,
		DefaultTTL: 1 * time.Second,
	}

	rc, err := NewRedisCache(&cfg)
	if err != nil {
		t.Fatalf("NewRedisCache() error = %v", err)
	}
	defer func() { _ = rc.Close() }()

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	// Ping.
	if err := rc.Ping(ctx); err != nil {
		t.Fatalf("Ping() error = %v", err)
	}

	// Set and Get.
	if err := rc.Set(ctx, "key1", []byte("value1"), 0); err != nil {
		t.Fatalf("Set() error = %v", err)
	}

	val, ok, err := rc.Get(ctx, "key1")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if !ok {
		t.Fatal("Get() ok = false, want true")
	}
	if string(val) != "value1" {
		t.Errorf("Get() val = %q, want %q", string(val), "value1")
	}

	// Has.
	has, err := rc.Has(ctx, "key1")
	if err != nil {
		t.Fatalf("Has() error = %v", err)
	}
	if !has {
		t.Error("Has() = false, want true")
	}

	// Delete.
	if err := rc.Delete(ctx, "key1"); err != nil {
		t.Fatalf("Delete() error = %v", err)
	}

	has, err = rc.Has(ctx, "key1")
	if err != nil {
		t.Fatalf("Has() after delete error = %v", err)
	}
	if has {
		t.Error("Has() after delete = true, want false")
	}

	// TTL expiry.
	if err := rc.Set(ctx, "key2", []byte("value2"), 100*time.Millisecond); err != nil {
		t.Fatalf("Set() with TTL error = %v", err)
	}

	time.Sleep(200 * time.Millisecond)

	_, ok, err = rc.Get(ctx, "key2")
	if err != nil {
		t.Fatalf("Get() after TTL error = %v", err)
	}
	if ok {
		t.Error("Get() after TTL ok = true, want false (expired)")
	}

	// Key prefix.
	prefixedCfg := RedisConfig{
		Addr:       addr,
		DefaultTTL: 5 * time.Second,
		KeyPrefix:  "test",
	}
	prefixedRC, err := NewRedisCache(&prefixedCfg)
	if err != nil {
		t.Fatalf("NewRedisCache() with prefix error = %v", err)
	}
	defer func() { _ = prefixedRC.Close() }()

	if err := prefixedRC.Set(ctx, "key3", []byte("value3"), 0); err != nil {
		t.Fatalf("Set() with prefix error = %v", err)
	}

	// Should not be visible without prefix.
	_, ok, err = rc.Get(ctx, "key3")
	if err != nil {
		t.Fatalf("Get() without prefix error = %v", err)
	}
	if ok {
		t.Error("Get() without prefix ok = true, want false (prefixed key)")
	}

	// Should be visible with prefix.
	val, ok, err = prefixedRC.Get(ctx, "key3")
	if err != nil {
		t.Fatalf("Get() with prefix error = %v", err)
	}
	if !ok {
		t.Fatal("Get() with prefix ok = false, want true")
	}
	if string(val) != "value3" {
		t.Errorf("Get() with prefix val = %q, want %q", string(val), "value3")
	}
}
