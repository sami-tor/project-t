package auth

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/project-t/projectt/internal/crypto"
	"github.com/project-t/projectt/internal/repository"
)

// APIKeyService provides operations for managing API keys: creation, revocation,
// and rotation. It handles key generation, Argon2id hashing, and database
// persistence. The raw key is returned only at creation time and is never
// stored or logged.
type APIKeyService struct {
	repo repository.APIKeyRepository
}

// NewAPIKeyService creates an APIKeyService from an APIKeyRepository.
func NewAPIKeyService(repo repository.APIKeyRepository) *APIKeyService {
	return &APIKeyService{repo: repo}
}

// APIKeyResult is the result of creating or rotating an API key. The RawKey
// is the full API key string that should be returned to the caller exactly
// once. It is never stored or logged.
type APIKeyResult struct {
	ID        string
	RawKey    string
	Name      string
	Scopes    []string
	CreatedAt time.Time
	ExpiresAt *time.Time
}

// Create generates a new API key, hashes it with Argon2id, and stores it in
// the database. The raw key is returned in the result and is never stored.
// The key format is "ptk_<hex>" where <hex> is 32 random bytes hex-encoded.
func (s *APIKeyService) Create(ctx context.Context, tenantID, name string, scopes []string, expiresAt *time.Time) (*APIKeyResult, error) {
	rawKey, err := generateAPIKey()
	if err != nil {
		return nil, fmt.Errorf("auth: generate api key: %w", err)
	}

	// Compute SHA-256 lookup hash.
	lookupHash := defaultKeyHash(rawKey)

	// Compute Argon2id hash for secure verification.
	argon2Hash, err := crypto.HashPassword(rawKey, nil)
	if err != nil {
		return nil, fmt.Errorf("auth: hash api key: %w", err)
	}

	// Store Argon2id hash in metadata.
	metadata, err := json.Marshal(map[string]string{"argon2_hash": argon2Hash})
	if err != nil {
		return nil, fmt.Errorf("auth: marshal metadata: %w", err)
	}

	scopesJSON, err := json.Marshal(scopes)
	if err != nil {
		return nil, fmt.Errorf("auth: marshal scopes: %w", err)
	}

	keyID := uuid.NewString()
	now := time.Now()

	apiKey := &repository.APIKey{
		ID:        keyID,
		TenantID:  tenantID,
		Name:      name,
		KeyHash:   lookupHash,
		Scopes:    scopesJSON,
		CreatedAt: now,
		ExpiresAt: expiresAt,
		Metadata:  metadata,
	}

	if err := s.repo.Create(ctx, apiKey); err != nil {
		return nil, fmt.Errorf("auth: persist api key: %w", err)
	}

	return &APIKeyResult{
		ID:        keyID,
		RawKey:    rawKey,
		Name:      name,
		Scopes:    scopes,
		CreatedAt: now,
		ExpiresAt: expiresAt,
	}, nil
}

// Revoke marks an API key as revoked by setting revoked_at. The key cannot
// be used for authentication after revocation.
func (s *APIKeyService) Revoke(ctx context.Context, id string) error {
	if err := s.repo.Revoke(ctx, id, time.Now()); err != nil {
		return fmt.Errorf("auth: revoke api key: %w", err)
	}
	return nil
}

// Rotate revokes the old key and creates a new one with the same name, scopes,
// and tenant. The new raw key is returned. The old key is immediately revoked.
func (s *APIKeyService) Rotate(ctx context.Context, oldKeyID, tenantID, name string, scopes []string, expiresAt *time.Time) (*APIKeyResult, error) {
	// Revoke the old key.
	if err := s.repo.Revoke(ctx, oldKeyID, time.Now()); err != nil {
		return nil, fmt.Errorf("auth: revoke old key during rotation: %w", err)
	}

	// Create a new key with the same parameters.
	return s.Create(ctx, tenantID, name, scopes, expiresAt)
}

// generateAPIKey generates a random API key string in the format
// "ptk_<64hex>" where <64hex> is 32 random bytes hex-encoded.
func generateAPIKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return "ptk_" + hex.EncodeToString(b), nil
}
