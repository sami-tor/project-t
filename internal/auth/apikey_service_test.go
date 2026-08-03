package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/repository"
)

// newRequestWithAPIKey creates an HTTP request with the given API key in the
// X-API-Key header.
func newRequestWithAPIKey(key string) *http.Request {
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set(constants.HeaderAPIKey, key)
	return req
}

// mockAPIKeyRepo implements repository.APIKeyRepository for testing.
type mockAPIKeyRepo struct {
	keys    map[string]*repository.APIKey
	revoked map[string]bool
}

func newMockAPIKeyRepo() *mockAPIKeyRepo {
	return &mockAPIKeyRepo{
		keys:    make(map[string]*repository.APIKey),
		revoked: make(map[string]bool),
	}
}

func (m *mockAPIKeyRepo) Create(_ context.Context, k *repository.APIKey) error {
	m.keys[k.ID] = k
	return nil
}
func (m *mockAPIKeyRepo) GetByHash(_ context.Context, hash string) (*repository.APIKey, error) {
	for _, k := range m.keys {
		if k.KeyHash == hash && !m.revoked[k.ID] {
			return k, nil
		}
	}
	return nil, repository.ErrNotFound
}
func (m *mockAPIKeyRepo) GetByID(_ context.Context, id string) (*repository.APIKey, error) {
	k, ok := m.keys[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return k, nil
}
func (m *mockAPIKeyRepo) UpdateLastUsed(_ context.Context, _ string, _ time.Time) error {
	return nil
}
func (m *mockAPIKeyRepo) Revoke(_ context.Context, id string, _ time.Time) error {
	if _, ok := m.keys[id]; !ok {
		return repository.ErrNotFound
	}
	m.revoked[id] = true
	return nil
}
func (m *mockAPIKeyRepo) ListByTenant(_ context.Context, _ string) ([]*repository.APIKey, error) {
	return nil, nil
}

var _ repository.APIKeyRepository = (*mockAPIKeyRepo)(nil)

func TestAPIKeyService_Create(t *testing.T) {
	t.Parallel()
	repo := newMockAPIKeyRepo()
	svc := NewAPIKeyService(repo)

	result, err := svc.Create(context.Background(), "tenant-1", "test-key", []string{"ioc:read"}, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if result.ID == "" {
		t.Error("ID is empty")
	}
	if !strings.HasPrefix(result.RawKey, "ptk_") {
		t.Errorf("RawKey = %q, want prefix %q", result.RawKey, "ptk_")
	}
	if len(result.RawKey) != 68 { // "ptk_" + 64 hex chars
		t.Errorf("RawKey length = %d, want 68", len(result.RawKey))
	}
	if result.Name != "test-key" {
		t.Errorf("Name = %q, want %q", result.Name, "test-key")
	}
	if len(result.Scopes) != 1 || result.Scopes[0] != "ioc:read" {
		t.Errorf("Scopes = %v, want [ioc:read]", result.Scopes)
	}

	// Verify the key was stored.
	stored, ok := repo.keys[result.ID]
	if !ok {
		t.Fatal("key not stored in repo")
	}
	if stored.KeyHash == "" {
		t.Error("stored KeyHash is empty")
	}
	if stored.KeyHash == result.RawKey {
		t.Error("stored KeyHash equals raw key (should be hashed)")
	}

	// Verify metadata contains argon2_hash.
	var meta map[string]string
	if err := json.Unmarshal(stored.Metadata, &meta); err != nil {
		t.Fatalf("metadata is not valid JSON: %v", err)
	}
	if !strings.HasPrefix(meta["argon2_hash"], "$argon2id$") {
		t.Errorf("metadata argon2_hash = %q, want $argon2id$ prefix", meta["argon2_hash"])
	}
}

func TestAPIKeyService_Revoke(t *testing.T) {
	t.Parallel()
	repo := newMockAPIKeyRepo()
	svc := NewAPIKeyService(repo)

	result, err := svc.Create(context.Background(), "tenant-1", "test-key", []string{"ioc:read"}, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	if err := svc.Revoke(context.Background(), result.ID); err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}

	if !repo.revoked[result.ID] {
		t.Error("key was not marked as revoked")
	}
}

func TestAPIKeyService_Rotate(t *testing.T) {
	t.Parallel()
	repo := newMockAPIKeyRepo()
	svc := NewAPIKeyService(repo)

	result, err := svc.Create(context.Background(), "tenant-1", "test-key", []string{"ioc:read"}, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}
	oldID := result.ID
	oldKey := result.RawKey

	// Rotate.
	newResult, err := svc.Rotate(context.Background(), oldID, "tenant-1", "test-key", []string{"ioc:read"}, nil)
	if err != nil {
		t.Fatalf("Rotate() error = %v", err)
	}

	// Old key should be revoked.
	if !repo.revoked[oldID] {
		t.Error("old key was not revoked during rotation")
	}

	// New key should be different.
	if newResult.ID == oldID {
		t.Error("new key ID equals old key ID")
	}
	if newResult.RawKey == oldKey {
		t.Error("new raw key equals old raw key")
	}
}

func TestAPIKeyService_Create_VerifiableWithAuthenticator(t *testing.T) {
	t.Parallel()
	repo := newMockAPIKeyRepo()
	svc := NewAPIKeyService(repo)

	result, err := svc.Create(context.Background(), "tenant-1", "test-key", []string{"ioc:read", "ioc:enrich"}, nil)
	if err != nil {
		t.Fatalf("Create() error = %v", err)
	}

	// Use the DBAPIKeyAuthenticator to verify the key.
	auth := NewDBAPIKeyAuthenticator(repo)

	req := newRequestWithAPIKey(result.RawKey)
	p, err := auth.Authenticate(context.Background(), req)
	if err != nil {
		t.Fatalf("Authenticate() error = %v", err)
	}
	if p.TenantID != "tenant-1" {
		t.Errorf("TenantID = %q, want %q", p.TenantID, "tenant-1")
	}
	if p.APIKeyID != result.ID {
		t.Errorf("APIKeyID = %q, want %q", p.APIKeyID, result.ID)
	}
	if len(p.Permissions) != 2 {
		t.Errorf("Permissions len = %d, want 2", len(p.Permissions))
	}
}
