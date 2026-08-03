package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisRevocationChecker is a Redis-backed implementation of RevocationChecker
// and Revoker. It stores revoked JTIs in a Redis set with TTL matching the
// token's expiry, so revoked JTIs are automatically garbage-collected after
// the token would have expired anyway.
//
// The key format is "jti:revoked:<jti>" with a value of "1". The TTL is set
// to the duration until expiresAt, ensuring the key is removed after the
// token is no longer valid.
//
// It is safe for concurrent use by multiple goroutines.
type RedisRevocationChecker struct {
	client    *redis.Client
	keyPrefix string
}

// Compile-time interface checks.
var (
	_ RevocationChecker = (*RedisRevocationChecker)(nil)
	_ Revoker           = (*RedisRevocationChecker)(nil)
)

// NewRedisRevocationChecker creates a RedisRevocationChecker from a go-redis
// client. The keyPrefix is prepended to all Redis keys (default: "projectt").
func NewRedisRevocationChecker(client *redis.Client, keyPrefix string) *RedisRevocationChecker {
	if keyPrefix == "" {
		keyPrefix = "projectt"
	}
	return &RedisRevocationChecker{
		client:    client,
		keyPrefix: keyPrefix,
	}
}

// IsRevoked reports whether the given JTI is in the Redis revocation set.
// It returns false (not revoked) when the key is missing, and an error only
// when Redis itself fails.
func (r *RedisRevocationChecker) IsRevoked(ctx context.Context, jti string) (bool, error) {
	n, err := r.client.Exists(ctx, r.key(jti)).Result()
	if err != nil {
		return false, fmt.Errorf("auth: redis revocation check: %w", err)
	}
	return n > 0, nil
}

// Revoke adds jti to the Redis revocation set until expiresAt. After
// expiresAt, the key automatically expires and is removed by Redis.
func (r *RedisRevocationChecker) Revoke(ctx context.Context, jti string, expiresAt time.Time) error {
	ttl := time.Until(expiresAt)
	if ttl <= 0 {
		// Token already expired; no need to revoke.
		return nil
	}
	if err := r.client.Set(ctx, r.key(jti), "1", ttl).Err(); err != nil {
		return fmt.Errorf("auth: redis revoke jti: %w", err)
	}
	return nil
}

// key returns the Redis key for the given JTI.
func (r *RedisRevocationChecker) key(jti string) string {
	return r.keyPrefix + ":jti:revoked:" + jti
}
