package auth

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/project-t/projectt/internal/constants"
)

// JSONWebKey represents a single key in a JWKS (JSON Web Key Set) document.
// Only RSA keys (kty="RSA") are supported, as required by RS256 JWT
// verification per docs §12.3.
type JSONWebKey struct {
	// Kty is the key type ("RSA").
	Kty string `json:"kty"`
	// Kid is the key ID used to match the JOSE header "kid" field.
	Kid string `json:"kid"`
	// Alg is the algorithm ("RS256").
	Alg string `json:"alg"`
	// Use is the intended use ("sig" for signature).
	Use string `json:"use"`
	// N is the RSA public key modulus (base64url-encoded).
	N string `json:"n"`
	// E is the RSA public key exponent (base64url-encoded).
	E string `json:"e"`
}

// JWKS is a set of JSON Web Keys indexed by key ID.
type JWKS struct {
	// Keys is the list of keys in the set.
	Keys []JSONWebKey `json:"keys"`
}

// KeyProvider is the interface for looking up RSA public keys by key ID.
// Implementations include the JWKSClient (which fetches from an OIDC issuer)
// and any test doubles.
type KeyProvider interface {
	// GetKey returns the RSA public key for the given key ID. It returns
	// an error if the key is not found or cannot be retrieved.
	GetKey(ctx context.Context, kid string) (*RSAPublicKey, error)
}

// RSAPublicKey holds the parsed RSA public key material needed for signature
// verification. It is a minimal representation that avoids importing
// crypto/rsa in the interface, keeping the package boundary clean.
type RSAPublicKey struct {
	// N is the RSA modulus as a big-endian byte slice.
	N []byte
	// E is the RSA public exponent.
	E int
}

// JWKSClient fetches and caches a JWKS document from an OIDC issuer's
// well-known endpoint. It refreshes the cache periodically based on a TTL
// and supports key rotation by re-fetching when an unknown kid is
// encountered. It is safe for concurrent use by multiple goroutines.
type JWKSClient struct {
	jwksURL    string
	httpClient *http.Client
	ttl        time.Duration

	mu        sync.RWMutex
	cached    map[string]*RSAPublicKey
	expiresAt time.Time
}

// NewJWKSClient creates a JWKSClient that fetches keys from jwksURL. The
// cache TTL controls how often the full JWKS is re-fetched. When ttl is zero,
// DefaultJWKSCacheTTLSec is used.
func NewJWKSClient(jwksURL string, ttl time.Duration) *JWKSClient {
	if ttl <= 0 {
		ttl = time.Duration(constants.DefaultJWKSCacheTTLSec) * time.Second
	}
	return &JWKSClient{
		jwksURL:    jwksURL,
		httpClient: &http.Client{Timeout: 10 * time.Second},
		ttl:        ttl,
		cached:     make(map[string]*RSAPublicKey),
	}
}

// GetKey returns the RSA public key for the given key ID. It serves from the
// cache when fresh; otherwise it re-fetches the JWKS. If the kid is not in
// the refreshed JWKS, it returns an error. This supports key rotation: when
// a new key is added to the JWKS, the next GetKey for that kid triggers a
// refresh.
func (c *JWKSClient) GetKey(ctx context.Context, kid string) (*RSAPublicKey, error) {
	// Fast path: serve from cache if fresh.
	c.mu.RLock()
	if time.Now().Before(c.expiresAt) {
		if key, ok := c.cached[kid]; ok {
			c.mu.RUnlock()
			return key, nil
		}
	}
	c.mu.RUnlock()

	// Slow path: refresh the JWKS.
	if err := c.refresh(ctx); err != nil {
		// If refresh fails but we have a stale cache, try serving from it
		// (per docs §4.2: "continue serving unexpired cached JWKS until TTL").
		c.mu.RLock()
		if key, ok := c.cached[kid]; ok {
			c.mu.RUnlock()
			return key, nil
		}
		c.mu.RUnlock()
		return nil, fmt.Errorf("jwks: refresh failed and key %q not in stale cache: %w", kid, err)
	}

	c.mu.RLock()
	defer c.mu.RUnlock()
	key, ok := c.cached[kid]
	if !ok {
		return nil, fmt.Errorf("jwks: key %q not found in JWKS", kid)
	}
	return key, nil
}

// refresh fetches the JWKS document and updates the cache. It holds the write
// lock for the duration of the network call to prevent thundering herd.
func (c *JWKSClient) refresh(ctx context.Context) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.jwksURL, http.NoBody) //nolint:gosec // G704: jwksURL is from trusted config, not user input
	if err != nil {
		return fmt.Errorf("jwks: create request: %w", err)
	}

	resp, err := c.httpClient.Do(req) //nolint:gosec // G704: URL is from trusted config
	if err != nil {
		return fmt.Errorf("jwks: fetch: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("jwks: unexpected status %d from %s", resp.StatusCode, c.jwksURL)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20)) // 1 MB limit
	if err != nil {
		return fmt.Errorf("jwks: read body: %w", err)
	}

	var jwks JWKS
	if err := json.Unmarshal(body, &jwks); err != nil {
		return fmt.Errorf("jwks: parse: %w", err)
	}

	newCache := make(map[string]*RSAPublicKey, len(jwks.Keys))
	for _, jwk := range jwks.Keys {
		if jwk.Kty != "RSA" {
			continue
		}
		n, err := base64.RawURLEncoding.DecodeString(jwk.N)
		if err != nil {
			continue // skip malformed keys
		}
		eBytes, err := base64.RawURLEncoding.DecodeString(jwk.E)
		if err != nil {
			continue
		}
		e := 0
		for _, b := range eBytes {
			e = e<<8 | int(b)
		}
		newCache[jwk.Kid] = &RSAPublicKey{N: n, E: e}
	}

	if len(newCache) == 0 {
		return errors.New("jwks: no valid RSA keys in JWKS")
	}

	c.cached = newCache
	c.expiresAt = time.Now().Add(c.ttl)
	return nil
}

// CacheSize returns the number of keys currently in the cache.
func (c *JWKSClient) CacheSize() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return len(c.cached)
}

// Compile-time interface check.
var _ KeyProvider = (*JWKSClient)(nil)
