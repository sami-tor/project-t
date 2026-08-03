package cache

import (
	"context"
	"time"
)

// Cache is a minimal key/value cache with TTL-based expiry. All methods are
// safe for concurrent use by implementations.
type Cache interface {
	// Get returns the value for key and true when present and unexpired.
	// It returns nil and false when the key is missing or expired, and a
	// non-nil error only on implementation-level failures.
	Get(ctx context.Context, key string) ([]byte, bool, error)
	// Set stores value under key with the given ttl. A zero ttl uses the
	// cache's default TTL.
	Set(ctx context.Context, key string, value []byte, ttl time.Duration) error
	// Delete removes key. It is not an error when the key is absent.
	Delete(ctx context.Context, key string) error
	// Has reports whether key is present and unexpired.
	Has(ctx context.Context, key string) (bool, error)
}

// Options configures a Cache implementation.
type Options struct {
	// MaxEntries is the maximum number of entries before eviction occurs.
	// A zero or negative value disables the bound (unbounded growth).
	MaxEntries int
	// DefaultTTL is the TTL applied by Set when the caller passes a zero
	// ttl. A zero or negative value means entries never expire.
	DefaultTTL time.Duration
}

// DefaultOptions returns the recommended Options for a general-purpose
// cache: 10 000 entries and a 5 minute default TTL.
func DefaultOptions() Options {
	return Options{
		MaxEntries: 10000,
		DefaultTTL: 5 * time.Minute,
	}
}

// Compile-time interface checks.
var (
	_ Cache = (*MemoryCache)(nil)
)
