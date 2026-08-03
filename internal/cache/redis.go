package cache

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisCache is a Cache implementation backed by Redis. It uses the go-redis
// client for connection management and supports TTL-based expiry natively.
// It is safe for concurrent use by multiple goroutines.
type RedisCache struct {
	client     *redis.Client
	defaultTTL time.Duration
	keyPrefix  string
}

// Compile-time interface check.
var _ Cache = (*RedisCache)(nil)

// RedisConfig holds the configuration for a Redis cache client.
type RedisConfig struct {
	// Addr is the Redis server address (host:port).
	Addr string
	// Password is the Redis password (empty for no auth).
	Password string
	// DB is the Redis database number (0-15).
	DB int
	// DefaultTTL is the TTL applied by Set when the caller passes a zero
	// ttl. A zero or negative value means entries never expire.
	DefaultTTL time.Duration
	// KeyPrefix is prepended to all keys to namespace the cache.
	// When empty, no prefix is applied.
	KeyPrefix string
	// PoolSize is the maximum number of socket connections.
	// Default is 10 * runtime.NumCPU.
	PoolSize int
	// MinIdleConns is the minimum number of idle connections.
	MinIdleConns int
}

// DefaultRedisConfig returns the recommended RedisConfig for a Project-T
// service: localhost:6379, no password, DB 0, 5 minute default TTL, and
// no key prefix.
func DefaultRedisConfig() RedisConfig {
	return RedisConfig{
		Addr:       "localhost:6379",
		DefaultTTL: 5 * time.Minute,
	}
}

// NewRedisCache creates a RedisCache from the given configuration.
func NewRedisCache(cfg *RedisConfig) (*RedisCache, error) {
	if cfg.Addr == "" {
		return nil, errors.New("cache: Redis config Addr is required")
	}

	opts := &redis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		PoolSize:     cfg.PoolSize,
		MinIdleConns: cfg.MinIdleConns,
	}

	client := redis.NewClient(opts)

	return &RedisCache{
		client:     client,
		defaultTTL: cfg.DefaultTTL,
		keyPrefix:  cfg.KeyPrefix,
	}, nil
}

// Get returns the value for key and true when present. It returns nil and
// false when the key is missing, and a non-nil error on Redis failures.
func (r *RedisCache) Get(ctx context.Context, key string) (value []byte, found bool, err error) {
	val, err := r.client.Get(ctx, r.prefixKey(key)).Bytes()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, false, nil
		}
		return nil, false, fmt.Errorf("cache: redis get: %w", err)
	}
	return val, true, nil
}

// Set stores value under key with the given ttl. A zero ttl applies the
// cache's default TTL.
func (r *RedisCache) Set(ctx context.Context, key string, value []byte, ttl time.Duration) error {
	if ttl <= 0 {
		ttl = r.defaultTTL
	}

	key = r.prefixKey(key)
	var err error
	if ttl > 0 {
		err = r.client.Set(ctx, key, value, ttl).Err()
	} else {
		// No expiry.
		err = r.client.Set(ctx, key, value, 0).Err()
	}
	if err != nil {
		return fmt.Errorf("cache: redis set: %w", err)
	}
	return nil
}

// Delete removes key. It is not an error when the key is absent.
func (r *RedisCache) Delete(ctx context.Context, key string) error {
	if err := r.client.Del(ctx, r.prefixKey(key)).Err(); err != nil {
		return fmt.Errorf("cache: redis delete: %w", err)
	}
	return nil
}

// Has reports whether key is present.
func (r *RedisCache) Has(ctx context.Context, key string) (bool, error) {
	n, err := r.client.Exists(ctx, r.prefixKey(key)).Result()
	if err != nil {
		return false, fmt.Errorf("cache: redis exists: %w", err)
	}
	return n > 0, nil
}

// Ping verifies the connection to Redis is healthy.
func (r *RedisCache) Ping(ctx context.Context) error {
	if err := r.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("cache: redis ping: %w", err)
	}
	return nil
}

// Close releases the Redis connection.
func (r *RedisCache) Close() error {
	return r.client.Close()
}

// prefixKey prepends the key prefix if one is set.
func (r *RedisCache) prefixKey(key string) string {
	if r.keyPrefix == "" {
		return key
	}
	return r.keyPrefix + ":" + key
}

// Client returns the underlying go-redis client. This is intended for
// advanced use cases (e.g., pub/sub, pipelines) that need direct access.
func (r *RedisCache) Client() *redis.Client {
	return r.client
}
