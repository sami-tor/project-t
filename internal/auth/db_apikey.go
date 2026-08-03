package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	stderrors "errors"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/crypto"
	"github.com/project-t/projectt/internal/errors"
	"github.com/project-t/projectt/internal/repository"
)

// APIKeyLookupFunc retrieves an API key record by its lookup hash. It returns
// repository.ErrNotFound when the key does not exist. This is the abstraction
// that DBAPIKeyAuthenticator uses to verify keys; it is satisfied by
// repository.APIKeyRepository.GetByHash.
type APIKeyLookupFunc func(ctx context.Context, keyHash string) (*repository.APIKey, error)

// DBAPIKeyAuthenticator validates API keys against a database-backed store.
// It uses a two-layer hashing scheme:
//   - SHA-256 lookup hash stored in key_hash for O(1) indexed lookup.
//   - Argon2id PHC string stored in metadata.argon2_hash for secure
//     verification with salt and memory hardness (per docs §11.2.4).
//
// On successful authentication it updates last_used_at asynchronously.
// It is safe for concurrent use by multiple goroutines.
type DBAPIKeyAuthenticator struct {
	lookup      APIKeyLookupFunc
	updateUsage func(ctx context.Context, id string, at time.Time) error
}

// Compile-time interface check.
var _ Authenticator = (*DBAPIKeyAuthenticator)(nil)

// NewDBAPIKeyAuthenticator creates a DBAPIKeyAuthenticator from an
// APIKeyRepository. The repository must be backed by a real database
// connection.
func NewDBAPIKeyAuthenticator(apiKeyRepo repository.APIKeyRepository) *DBAPIKeyAuthenticator {
	return &DBAPIKeyAuthenticator{
		lookup:      apiKeyRepo.GetByHash,
		updateUsage: apiKeyRepo.UpdateLastUsed,
	}
}

// NewDBAPIKeyAuthenticatorWithFunc creates a DBAPIKeyAuthenticator from
// explicit lookup and update functions. This is useful for testing or when
// wrapping the repository with caching/metrics.
func NewDBAPIKeyAuthenticatorWithFunc(lookup APIKeyLookupFunc, updateUsage func(ctx context.Context, id string, at time.Time) error) *DBAPIKeyAuthenticator {
	return &DBAPIKeyAuthenticator{
		lookup:      lookup,
		updateUsage: updateUsage,
	}
}

// Authenticate extracts the X-API-Key header, computes the SHA-256 lookup
// hash, retrieves the key record from the database, and verifies the raw
// key against the stored Argon2id hash (if present in metadata). On success
// it returns a Principal with the key's tenant, scopes, and auth method.
// It also updates last_used_at asynchronously (best-effort).
func (a *DBAPIKeyAuthenticator) Authenticate(ctx context.Context, r *http.Request) (*Principal, error) {
	rawKey := r.Header.Get(constants.HeaderAPIKey)
	if rawKey == "" {
		return nil, ErrUnauthorized
	}

	lookupHash := defaultKeyHash(rawKey) // SHA-256 for indexed lookup

	apiKey, err := a.lookup(ctx, lookupHash)
	if err != nil {
		if stderrors.Is(err, repository.ErrNotFound) {
			return nil, errors.Wrap(errors.CodeUnauthorized, "auth: invalid api key", ErrUnauthorized)
		}
		return nil, errors.Wrap(errors.CodeUnauthorized, "auth: api key lookup failed", ErrUnauthorized)
	}

	// Verify the raw key against the stored Argon2id hash if one exists
	// in metadata. If no Argon2id hash is stored, the SHA-256 lookup
	// match is sufficient (backward compatible with Phase 3a keys).
	if apiKey.Metadata != nil {
		var meta struct {
			Argon2Hash string `json:"argon2_hash"`
		}
		if err := json.Unmarshal(apiKey.Metadata, &meta); err == nil && meta.Argon2Hash != "" {
			ok, verifyErr := crypto.VerifyPassword(rawKey, meta.Argon2Hash)
			if verifyErr != nil || !ok {
				return nil, errors.Wrap(errors.CodeUnauthorized, "auth: invalid api key", ErrUnauthorized)
			}
		}
	}

	// Build principal from the API key record.
	principal := &Principal{
		TenantID:   apiKey.TenantID,
		APIKeyID:   apiKey.ID,
		AuthMethod: constants.AuthMethodAPIKey,
	}

	// Parse scopes from JSONB.
	if apiKey.Scopes != nil {
		var scopes []string
		if err := json.Unmarshal(apiKey.Scopes, &scopes); err == nil {
			principal.Permissions = scopes
		}
	}

	// Update last_used_at asynchronously (best-effort, don't block auth).
	// Use a short timeout context so the goroutine doesn't outlive the
	// request indefinitely or leak the request context.
	if a.updateUsage != nil {
		go func() { //nolint:gosec // G118: intentional background ctx for fire-and-forget update
			updateCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
			defer cancel()
			_ = a.updateUsage(updateCtx, apiKey.ID, time.Now())
		}()
	}

	return principal, nil
}
