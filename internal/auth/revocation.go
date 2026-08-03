package auth

import (
	"context"
	"sync"
	"time"
)

// RevocationChecker checks whether a JWT ID (jti) has been revoked. The
// Redis-backed implementation is stubbed behind this interface in Phase 3a;
// the full implementation is wired in Phase 3b with Redis/Postgres.
type RevocationChecker interface {
	// IsRevoked reports whether the given JTI is in the revocation set.
	// It returns an error if the check itself fails (e.g. Redis is down).
	// A false return with nil error means the JTI is not revoked.
	IsRevoked(ctx context.Context, jti string) (bool, error)
}

// Revoker adds a JTI to the revocation set. Implementations should respect
// the token's expiry so that revoked JTIs are eventually garbage-collected.
type Revoker interface {
	// Revoke adds jti to the revocation set until expiresAt. After
	// expiresAt, the JTI may be removed from the set.
	Revoke(ctx context.Context, jti string, expiresAt time.Time) error
}

// InMemoryRevocationChecker is an in-memory implementation of
// RevocationChecker and Revoker. It is intended for testing and development.
// In production, use the Redis-backed implementation (Phase 3b).
type InMemoryRevocationChecker struct {
	mu      sync.RWMutex
	revoked map[string]time.Time // jti -> expiry
}

// NewInMemoryRevocationChecker creates an empty in-memory revocation checker.
func NewInMemoryRevocationChecker() *InMemoryRevocationChecker {
	return &InMemoryRevocationChecker{
		revoked: make(map[string]time.Time),
	}
}

// IsRevoked reports whether the given JTI is in the revocation set and has
// not expired. Expired entries are lazily cleaned up.
func (r *InMemoryRevocationChecker) IsRevoked(_ context.Context, jti string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	expiry, ok := r.revoked[jti]
	if !ok {
		return false, nil
	}
	return time.Now().Before(expiry), nil
}

// Revoke adds jti to the revocation set until expiresAt.
func (r *InMemoryRevocationChecker) Revoke(_ context.Context, jti string, expiresAt time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.revoked[jti] = expiresAt
	return nil
}

// Cleanup removes expired entries from the revocation set. It is safe to call
// periodically to bound memory usage.
func (r *InMemoryRevocationChecker) Cleanup() {
	now := time.Now()
	r.mu.Lock()
	defer r.mu.Unlock()
	for jti, expiry := range r.revoked {
		if !now.Before(expiry) {
			delete(r.revoked, jti)
		}
	}
}

// Size returns the number of entries in the revocation set (including
// expired entries not yet cleaned up).
func (r *InMemoryRevocationChecker) Size() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.revoked)
}

// Compile-time interface checks.
var (
	_ RevocationChecker = (*InMemoryRevocationChecker)(nil)
	_ Revoker           = (*InMemoryRevocationChecker)(nil)
)
