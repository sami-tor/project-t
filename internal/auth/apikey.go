package auth

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"sync"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/errors"
)

// APIKeyAuthenticator validates API keys carried in the X-API-Key header
// against a pre-registered set of hashed keys. Keys are stored as SHA-256
// digests so that a compromise of the authenticator does not reveal raw
// credentials. It is safe for concurrent use by multiple goroutines.
type APIKeyAuthenticator struct {
	mu     sync.RWMutex
	keys   map[string]*Principal
	hasher func(string) string
}

// NewAPIKeyAuthenticator creates an empty APIKeyAuthenticator using the
// default SHA-256 key hasher.
func NewAPIKeyAuthenticator() *APIKeyAuthenticator {
	return &APIKeyAuthenticator{
		keys:   make(map[string]*Principal),
		hasher: defaultKeyHash,
	}
}

// AddKey registers key with the given principal. The raw key is hashed before
// storage; the caller's slice is not retained. If a key was previously
// registered it is replaced.
func (a *APIKeyAuthenticator) AddKey(key string, principal *Principal) {
	h := a.hasher(key)
	p := *principal // copy so later caller mutation does not affect storage
	a.mu.Lock()
	defer a.mu.Unlock()
	a.keys[h] = &p
}

// Authenticate extracts the X-API-Key header, looks up the matching principal
// by hashed key, and returns it. It returns ErrUnauthorized when the header is
// missing or the key is unknown.
func (a *APIKeyAuthenticator) Authenticate(ctx context.Context, r *http.Request) (*Principal, error) {
	_ = ctx // context reserved for future tracing/policy hooks

	key := r.Header.Get(constants.HeaderAPIKey)
	if key == "" {
		return nil, ErrUnauthorized
	}

	h := a.hasher(key)
	a.mu.RLock()
	stored, ok := a.keys[h]
	a.mu.RUnlock()
	if !ok {
		return nil, errors.Wrap(errors.CodeUnauthorized, "auth: unknown api key", ErrUnauthorized)
	}

	p := *stored // return a copy so callers cannot mutate stored state
	return &p, nil
}

// defaultKeyHash returns the hex-encoded SHA-256 digest of key.
func defaultKeyHash(key string) string {
	sum := sha256.Sum256([]byte(key))
	return hex.EncodeToString(sum[:])
}
