package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

// OIDCDiscoveryDocument represents the OpenID Connect discovery document
// (RFC 8414 §3) as returned by the issuer's /.well-known/openid-configuration
// endpoint. Only the fields used by Project-T are captured.
type OIDCDiscoveryDocument struct {
	// Issuer is the issuer identifier URL.
	Issuer string `json:"issuer"`
	// JwksURI is the URL of the issuer's JWKS endpoint.
	JwksURI string `json:"jwks_uri"`
	// AuthorizationEndpoint is the URL for the authorization endpoint
	// (used in the OAuth2 PKCE flow).
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	// TokenEndpoint is the URL for the token endpoint.
	TokenEndpoint string `json:"token_endpoint"`
	// UserInfoEndpoint is the URL for the userinfo endpoint.
	UserInfoEndpoint string `json:"userinfo_endpoint"`
	// RevocationEndpoint is the URL for token revocation.
	RevocationEndpoint string `json:"revocation_endpoint"`
	// EndSessionEndpoint is the URL for end-session (logout).
	EndSessionEndpoint string `json:"end_session_endpoint"`
	// ScopesSupported is the list of supported scopes.
	ScopesSupported []string `json:"scopes_supported"`
	// ResponseTypesSupported is the list of supported response types.
	ResponseTypesSupported []string `json:"response_types_supported"`
	// IDTokenSigningAlgValuesSupported lists supported ID token signing
	// algorithms. Must include "RS256".
	IDTokenSigningAlgValuesSupported []string `json:"id_token_signing_alg_values_supported"`
}

// OIDCClient fetches and caches the OIDC discovery document from an issuer.
// It provides helpers to construct the JWKS URL and OAuth2 authorization
// URLs. It is safe for concurrent use by multiple goroutines.
type OIDCClient struct {
	issuer     string
	httpClient *http.Client
	ttl        time.Duration

	docMu     sync.RWMutex
	cachedDoc *OIDCDiscoveryDocument
	expiresAt time.Time
}

// NewOIDCClient creates an OIDCClient for the given issuer URL. The issuer
// should be the base URL (e.g. "https://idp.example.com"). The client will
// fetch the discovery document from
// "{issuer}/.well-known/openid-configuration". When ttl is zero,
// DefaultJWKSCacheTTLSec is used.
func NewOIDCClient(issuer string, ttl time.Duration) *OIDCClient {
	if ttl <= 0 {
		ttl = time.Duration(900) * time.Second
	}
	return &OIDCClient{
		issuer:     strings.TrimRight(issuer, "/"),
		httpClient: &http.Client{Timeout: 10 * time.Second},
		ttl:        ttl,
	}
}

// Discover returns the OIDC discovery document, fetching it if not cached.
// Subsequent calls within the TTL return the cached document.
func (c *OIDCClient) Discover(ctx context.Context) (*OIDCDiscoveryDocument, error) {
	c.docMu.RLock()
	if c.cachedDoc != nil && time.Now().Before(c.expiresAt) {
		doc := c.cachedDoc
		c.docMu.RUnlock()
		return doc, nil
	}
	c.docMu.RUnlock()

	c.docMu.Lock()
	defer c.docMu.Unlock()

	// Double-check after acquiring write lock.
	if c.cachedDoc != nil && time.Now().Before(c.expiresAt) {
		return c.cachedDoc, nil
	}

	url := c.issuer + "/.well-known/openid-configuration"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, http.NoBody)
	if err != nil {
		return nil, fmt.Errorf("oidc: create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("oidc: fetch discovery: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oidc: discovery returned status %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("oidc: read body: %w", err)
	}

	var doc OIDCDiscoveryDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("oidc: parse: %w", err)
	}

	if doc.Issuer != c.issuer {
		return nil, fmt.Errorf("oidc: issuer mismatch: discovery says %q, expected %q", doc.Issuer, c.issuer)
	}

	// Verify RS256 is supported.
	rs256Supported := false
	for _, alg := range doc.IDTokenSigningAlgValuesSupported {
		if alg == "RS256" {
			rs256Supported = true
			break
		}
	}
	if !rs256Supported {
		return nil, fmt.Errorf("oidc: issuer %q does not support RS256", c.issuer)
	}

	c.cachedDoc = &doc
	c.expiresAt = time.Now().Add(c.ttl)
	return &doc, nil
}

// JWKSURL returns the JWKS endpoint URL from the discovery document. It
// fetches the document if not cached.
func (c *OIDCClient) JWKSURL(ctx context.Context) (string, error) {
	doc, err := c.Discover(ctx)
	if err != nil {
		return "", err
	}
	return doc.JwksURI, nil
}

// AuthorizationURL returns the authorization endpoint URL from the discovery
// document. It fetches the document if not cached.
func (c *OIDCClient) AuthorizationURL(ctx context.Context) (string, error) {
	doc, err := c.Discover(ctx)
	if err != nil {
		return "", err
	}
	return doc.AuthorizationEndpoint, nil
}

// TokenEndpoint returns the token endpoint URL from the discovery document.
func (c *OIDCClient) TokenEndpoint(ctx context.Context) (string, error) {
	doc, err := c.Discover(ctx)
	if err != nil {
		return "", err
	}
	return doc.TokenEndpoint, nil
}

// Issuer returns the issuer URL.
func (c *OIDCClient) Issuer() string {
	return c.issuer
}
