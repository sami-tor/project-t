package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/crypto"
	"github.com/project-t/projectt/internal/repository"
)

// mockAPIKeyLookup implements APIKeyLookupFunc for testing.
func mockAPIKeyLookup(key *repository.APIKey, err error) APIKeyLookupFunc {
	return func(_ context.Context, _ string) (*repository.APIKey, error) {
		return key, err
	}
}

func TestDBAPIKeyAuthenticator_MissingHeader(t *testing.T) {
	t.Parallel()
	a := NewDBAPIKeyAuthenticatorWithFunc(
		func(_ context.Context, _ string) (*repository.APIKey, error) { return nil, repository.ErrNotFound },
		nil,
	)
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	_, err := a.Authenticate(context.Background(), req)
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Authenticate() error = %v, want ErrUnauthorized", err)
	}
}

func TestDBAPIKeyAuthenticator_NotFound(t *testing.T) {
	t.Parallel()
	a := NewDBAPIKeyAuthenticatorWithFunc(
		func(_ context.Context, _ string) (*repository.APIKey, error) { return nil, repository.ErrNotFound },
		nil,
	)
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set(constants.HeaderAPIKey, "test-key")
	_, err := a.Authenticate(context.Background(), req)
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Authenticate() error = %v, want ErrUnauthorized", err)
	}
}

func TestDBAPIKeyAuthenticator_SuccessNoArgon2(t *testing.T) {
	t.Parallel()
	scopes, _ := json.Marshal([]string{"ioc:read", "ioc:enrich"})
	apiKey := &repository.APIKey{
		ID:       "key-1",
		TenantID: "tenant-1",
		Scopes:   scopes,
	}
	a := NewDBAPIKeyAuthenticatorWithFunc(
		mockAPIKeyLookup(apiKey, nil),
		nil,
	)
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set(constants.HeaderAPIKey, "test-key")
	p, err := a.Authenticate(context.Background(), req)
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if p.TenantID != "tenant-1" {
		t.Errorf("TenantID = %q, want %q", p.TenantID, "tenant-1")
	}
	if p.APIKeyID != "key-1" {
		t.Errorf("APIKeyID = %q, want %q", p.APIKeyID, "key-1")
	}
	if p.AuthMethod != constants.AuthMethodAPIKey {
		t.Errorf("AuthMethod = %q, want %q", p.AuthMethod, constants.AuthMethodAPIKey)
	}
	if len(p.Permissions) != 2 {
		t.Errorf("Permissions len = %d, want 2", len(p.Permissions))
	}
}

func TestDBAPIKeyAuthenticator_SuccessWithArgon2(t *testing.T) {
	t.Parallel()
	rawKey := "super-secret-key"
	hash, err := crypto.HashPassword(rawKey, nil)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	meta, _ := json.Marshal(map[string]string{"argon2_hash": hash})
	scopes, _ := json.Marshal([]string{"ioc:read"})
	apiKey := &repository.APIKey{
		ID:       "key-2",
		TenantID: "tenant-2",
		Scopes:   scopes,
		Metadata: meta,
	}
	a := NewDBAPIKeyAuthenticatorWithFunc(
		mockAPIKeyLookup(apiKey, nil),
		nil,
	)
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set(constants.HeaderAPIKey, rawKey)
	p, err := a.Authenticate(context.Background(), req)
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if p.TenantID != "tenant-2" {
		t.Errorf("TenantID = %q, want %q", p.TenantID, "tenant-2")
	}
}

func TestDBAPIKeyAuthenticator_WrongKeyWithArgon2(t *testing.T) {
	t.Parallel()
	hash, err := crypto.HashPassword("correct-key", nil)
	if err != nil {
		t.Fatalf("HashPassword() error = %v", err)
	}
	meta, _ := json.Marshal(map[string]string{"argon2_hash": hash})
	apiKey := &repository.APIKey{
		ID:       "key-3",
		TenantID: "tenant-3",
		Metadata: meta,
	}
	a := NewDBAPIKeyAuthenticatorWithFunc(
		mockAPIKeyLookup(apiKey, nil),
		nil,
	)
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set(constants.HeaderAPIKey, "wrong-key")
	_, err = a.Authenticate(context.Background(), req)
	if !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("Authenticate() error = %v, want ErrUnauthorized", err)
	}
}
