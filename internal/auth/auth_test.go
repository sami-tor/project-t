package auth

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// nowUnix returns the current Unix timestamp, safe for use in tests.
func nowUnix() int64 {
	return time.Now().Unix()
}

// newRequest creates an HTTP request with the given header set.
func newRequest(t *testing.T, header, value string) *http.Request {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	if header != "" {
		req.Header.Set(header, value)
	}
	return req
}

func TestJWTAuthenticatorValidToken(t *testing.T) {
	t.Parallel()
	authn := NewJWTAuthenticator([]byte("test-secret-32-bytes-long-xxxxx"), "test-issuer", "test-audience")

	now := nowUnix()
	token, err := authn.GenerateToken(Claims{
		Subject:     "user-123",
		TenantID:    "tenant-abc",
		Roles:       []string{"analyst"},
		Permissions: []string{"ioc:read"},
		IssuedAt:    now,
		ExpiresAt:   now + 3600,
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v, want nil", err)
	}

	p, err := authn.Authenticate(context.Background(), newRequest(t, "Authorization", "Bearer "+token))
	if err != nil {
		t.Fatalf("Authenticate() error = %v, want nil", err)
	}
	if p.UserID != "user-123" {
		t.Fatalf("UserID = %q, want %q", p.UserID, "user-123")
	}
	if p.TenantID != "tenant-abc" {
		t.Fatalf("TenantID = %q, want %q", p.TenantID, "tenant-abc")
	}
	if len(p.Roles) != 1 || p.Roles[0] != "analyst" {
		t.Fatalf("Roles = %v, want [analyst]", p.Roles)
	}
	if len(p.Permissions) != 1 || p.Permissions[0] != "ioc:read" {
		t.Fatalf("Permissions = %v, want [ioc:read]", p.Permissions)
	}
}

func TestJWTAuthenticatorExpired(t *testing.T) {
	t.Parallel()
	authn := NewJWTAuthenticator([]byte("test-secret-32-bytes-long-xxxxx"), "test-issuer", "test-audience")

	now := nowUnix()
	token, err := authn.GenerateToken(Claims{
		Subject:   "user-123",
		IssuedAt:  now - 7200,
		ExpiresAt: now - 3600,
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v, want nil", err)
	}

	if _, err := authn.Authenticate(context.Background(), newRequest(t, "Authorization", "Bearer "+token)); err == nil {
		t.Fatal("Authenticate() error = nil, want error for expired token")
	}
}

func TestJWTAuthenticatorWrongIssuer(t *testing.T) {
	t.Parallel()
	issuer := NewJWTAuthenticator([]byte("test-secret-32-bytes-long-xxxxx"), "test-issuer", "test-audience")
	other := NewJWTAuthenticator([]byte("test-secret-32-bytes-long-xxxxx"), "other-issuer", "test-audience")

	now := nowUnix()
	token, err := other.GenerateToken(Claims{
		Subject:   "user-123",
		IssuedAt:  now,
		ExpiresAt: now + 3600,
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v, want nil", err)
	}

	if _, err := issuer.Authenticate(context.Background(), newRequest(t, "Authorization", "Bearer "+token)); err == nil {
		t.Fatal("Authenticate() error = nil, want error for wrong issuer")
	}
}

func TestJWTAuthenticatorWrongAudience(t *testing.T) {
	t.Parallel()
	authn := NewJWTAuthenticator([]byte("test-secret-32-bytes-long-xxxxx"), "test-issuer", "test-audience")
	other := NewJWTAuthenticator([]byte("test-secret-32-bytes-long-xxxxx"), "test-issuer", "other-audience")

	now := nowUnix()
	token, err := other.GenerateToken(Claims{
		Subject:   "user-123",
		IssuedAt:  now,
		ExpiresAt: now + 3600,
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v, want nil", err)
	}

	if _, err := authn.Authenticate(context.Background(), newRequest(t, "Authorization", "Bearer "+token)); err == nil {
		t.Fatal("Authenticate() error = nil, want error for wrong audience")
	}
}

func TestJWTAuthenticatorWrongSecret(t *testing.T) {
	t.Parallel()
	authn := NewJWTAuthenticator([]byte("test-secret-32-bytes-long-xxxxx"), "test-issuer", "test-audience")
	other := NewJWTAuthenticator([]byte("a-different-secret-32-bytes-long-yy"), "test-issuer", "test-audience")

	now := nowUnix()
	token, err := other.GenerateToken(Claims{
		Subject:   "user-123",
		IssuedAt:  now,
		ExpiresAt: now + 3600,
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v, want nil", err)
	}

	if _, err := authn.Authenticate(context.Background(), newRequest(t, "Authorization", "Bearer "+token)); err == nil {
		t.Fatal("Authenticate() error = nil, want error for wrong secret")
	}
}

func TestJWTAuthenticatorNoHeader(t *testing.T) {
	t.Parallel()
	authn := NewJWTAuthenticator([]byte("test-secret-32-bytes-long-xxxxx"), "test-issuer", "test-audience")

	_, err := authn.Authenticate(context.Background(), newRequest(t, "", ""))
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Authenticate() error = %v, want ErrUnauthorized", err)
	}
}

func TestJWTAuthenticatorMalformedHeader(t *testing.T) {
	t.Parallel()
	authn := NewJWTAuthenticator([]byte("test-secret-32-bytes-long-xxxxx"), "test-issuer", "test-audience")

	tests := []struct {
		name  string
		value string
	}{
		{"not bearer", "Basic dXNlcjpwYXNz"},
		{"bearer no token", "Bearer "},
		{"bearer empty", "Bearer"},
		{"token no dots", "justastring"},
		{"token two parts", "a.b"},
		{"token four parts", "a.b.c.d"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if _, err := authn.Authenticate(context.Background(), newRequest(t, "Authorization", tc.value)); err == nil {
				t.Fatalf("Authenticate() error = nil, want error for %s", tc.name)
			}
		})
	}
}

func TestJWTAuthenticatorCaseInsensitiveBearerPrefix(t *testing.T) {
	t.Parallel()
	authn := NewJWTAuthenticator([]byte("test-secret-32-bytes-long-xxxxx"), "test-issuer", "test-audience")

	now := nowUnix()
	token, err := authn.GenerateToken(Claims{
		Subject:   "user-123",
		IssuedAt:  now,
		ExpiresAt: now + 3600,
	})
	if err != nil {
		t.Fatalf("GenerateToken() error = %v, want nil", err)
	}

	if _, err := authn.Authenticate(context.Background(), newRequest(t, "Authorization", "bearer "+token)); err != nil {
		t.Fatalf("Authenticate() with lowercase bearer error = %v, want nil", err)
	}
}

func TestAPIKeyAuthenticatorValid(t *testing.T) {
	t.Parallel()
	authn := NewAPIKeyAuthenticator()
	want := &Principal{
		UserID:   "svc-1",
		TenantID: "tenant-abc",
		Roles:    []string{"service"},
	}
	authn.AddKey("sk-test-key-123", want)

	p, err := authn.Authenticate(context.Background(), newRequest(t, "X-API-Key", "sk-test-key-123"))
	if err != nil {
		t.Fatalf("Authenticate() error = %v, want nil", err)
	}
	if p.UserID != want.UserID {
		t.Fatalf("UserID = %q, want %q", p.UserID, want.UserID)
	}
	if p.TenantID != want.TenantID {
		t.Fatalf("TenantID = %q, want %q", p.TenantID, want.TenantID)
	}
}

func TestAPIKeyAuthenticatorInvalid(t *testing.T) {
	t.Parallel()
	authn := NewAPIKeyAuthenticator()
	authn.AddKey("sk-test-key-123", &Principal{UserID: "svc-1"})

	_, err := authn.Authenticate(context.Background(), newRequest(t, "X-API-Key", "sk-wrong-key"))
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Authenticate() error = %v, want ErrUnauthorized", err)
	}
}

func TestAPIKeyAuthenticatorNoHeader(t *testing.T) {
	t.Parallel()
	authn := NewAPIKeyAuthenticator()
	authn.AddKey("sk-test-key-123", &Principal{UserID: "svc-1"})

	_, err := authn.Authenticate(context.Background(), newRequest(t, "", ""))
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Authenticate() error = %v, want ErrUnauthorized", err)
	}
}

func TestAPIKeyAuthenticatorReturnsCopy(t *testing.T) {
	t.Parallel()
	authn := NewAPIKeyAuthenticator()
	authn.AddKey("sk-test-key-123", &Principal{UserID: "svc-1"})

	p, err := authn.Authenticate(context.Background(), newRequest(t, "X-API-Key", "sk-test-key-123"))
	if err != nil {
		t.Fatalf("Authenticate() error = %v, want nil", err)
	}
	p.UserID = "mutated"
	p2, err := authn.Authenticate(context.Background(), newRequest(t, "X-API-Key", "sk-test-key-123"))
	if err != nil {
		t.Fatalf("second Authenticate() error = %v, want nil", err)
	}
	if p2.UserID != "svc-1" {
		t.Fatalf("stored UserID = %q, want %q (caller mutation should not affect storage)", p2.UserID, "svc-1")
	}
}

func TestSentinelErrors(t *testing.T) {
	t.Parallel()
	if !errors.Is(ErrUnauthorized, ErrUnauthorized) {
		t.Fatal("ErrUnauthorized should match itself")
	}
	if !errors.Is(ErrForbidden, ErrForbidden) {
		t.Fatal("ErrForbidden should match itself")
	}
	if errors.Is(ErrUnauthorized, ErrForbidden) {
		t.Fatal("ErrUnauthorized should not match ErrForbidden")
	}
}
