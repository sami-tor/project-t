package auth

import (
	"context"
	"testing"
	"time"
)

func TestInMemoryRevocationChecker(t *testing.T) {
	t.Parallel()
	rc := NewInMemoryRevocationChecker()

	// Initially nothing is revoked.
	revoked, err := rc.IsRevoked(context.Background(), "jti-1")
	if err != nil {
		t.Fatalf("IsRevoked() error = %v", err)
	}
	if revoked {
		t.Fatal("IsRevoked() = true, want false for new checker")
	}

	// Revoke a JTI.
	if err := rc.Revoke(context.Background(), "jti-1", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}

	// Now it should be revoked.
	revoked, err = rc.IsRevoked(context.Background(), "jti-1")
	if err != nil {
		t.Fatalf("IsRevoked() error = %v", err)
	}
	if !revoked {
		t.Fatal("IsRevoked() = false, want true after Revoke")
	}

	// Other JTIs should not be revoked.
	revoked, err = rc.IsRevoked(context.Background(), "jti-2")
	if err != nil {
		t.Fatalf("IsRevoked() error = %v", err)
	}
	if revoked {
		t.Fatal("IsRevoked() = true for unrevoked JTI")
	}
}

func TestInMemoryRevocationCheckerExpiry(t *testing.T) {
	t.Parallel()
	rc := NewInMemoryRevocationChecker()

	// Revoke with a past expiry.
	if err := rc.Revoke(context.Background(), "expired-jti", time.Now().Add(-time.Hour)); err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}

	// Should not be considered revoked (expiry has passed).
	revoked, _ := rc.IsRevoked(context.Background(), "expired-jti")
	if revoked {
		t.Fatal("IsRevoked() = true for expired revocation")
	}
}

func TestInMemoryRevocationCheckerCleanup(t *testing.T) {
	t.Parallel()
	rc := NewInMemoryRevocationChecker()

	// Add an expired and a valid entry.
	_ = rc.Revoke(context.Background(), "expired", time.Now().Add(-time.Hour))
	_ = rc.Revoke(context.Background(), "valid", time.Now().Add(time.Hour))

	if rc.Size() != 2 {
		t.Fatalf("Size = %d, want 2", rc.Size())
	}

	rc.Cleanup()

	if rc.Size() != 1 {
		t.Fatalf("Size after cleanup = %d, want 1", rc.Size())
	}
}
