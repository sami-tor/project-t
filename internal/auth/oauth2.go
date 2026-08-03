package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// PKCEVerifier is the code verifier used in the OAuth2 PKCE (Proof Key for
// Code Exchange, RFC 7636) flow. It is a high-entropy random string.
type PKCEVerifier string

// PKCEChallenge is the code challenge derived from the verifier via S256.
type PKCEChallenge string

// PKCEMethod is the method used to derive the challenge from the verifier.
// Project-T uses S256 (SHA-256) per RFC 7636 §4.2.
const PKCEMethod = "S256"

// GeneratePKCEVerifier generates a random PKCE code verifier of the given
// length (43-128 characters per RFC 7636 §4.1). When length is zero, 64 is
// used. The verifier is base64url-encoded without padding.
func GeneratePKCEVerifier(length int) (PKCEVerifier, error) {
	if length == 0 {
		length = 64
	}
	if length < 43 || length > 128 {
		return "", fmt.Errorf("oauth2: PKCE verifier length must be 43-128, got %d", length)
	}
	bytes := make([]byte, length)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("oauth2: generate PKCE verifier: %w", err)
	}
	return PKCEVerifier(base64.RawURLEncoding.EncodeToString(bytes)), nil
}

// Challenge derives the S256 code challenge from the verifier.
func (v PKCEVerifier) Challenge() PKCEChallenge {
	h := sha256.Sum256([]byte(v))
	return PKCEChallenge(base64.RawURLEncoding.EncodeToString(h[:]))
}

// String returns the verifier as a string.
func (v PKCEVerifier) String() string {
	return string(v)
}

// String returns the challenge as a string.
func (c PKCEChallenge) String() string {
	return string(c)
}

// OAuth2Config holds the configuration for the OAuth2 PKCE authorization
// code flow per docs §13.2.
type OAuth2Config struct {
	// ClientID is the OAuth2 client ID registered with the IdP.
	ClientID string
	// ClientSecret is the OAuth2 client secret. For PKCE flows, this may
	// be empty (public client).
	ClientSecret string
	// RedirectURL is the callback URL registered with the IdP.
	RedirectURL string
	// Scopes is the list of OAuth2 scopes to request.
	Scopes []string
	// AuthURL is the authorization endpoint URL (from OIDC discovery).
	AuthURL string
	// TokenURL is the token endpoint URL (from OIDC discovery).
	TokenURL string
}

// AuthorizationURL builds the authorization endpoint URL with PKCE
// parameters for the authorization code flow. The state parameter should be
// a random string that the caller stores and verifies on callback.
func (cfg *OAuth2Config) AuthorizationURL(verifier PKCEVerifier, state string) (string, error) {
	if cfg.AuthURL == "" {
		return "", errors.New("oauth2: AuthURL is required")
	}
	if cfg.ClientID == "" {
		return "", errors.New("oauth2: ClientID is required")
	}

	params := url.Values{}
	params.Set("response_type", "code")
	params.Set("client_id", cfg.ClientID)
	params.Set("redirect_uri", cfg.RedirectURL)
	params.Set("scope", strings.Join(cfg.Scopes, " "))
	params.Set("state", state)
	params.Set("code_challenge", verifier.Challenge().String())
	params.Set("code_challenge_method", PKCEMethod)

	sep := "?"
	if strings.Contains(cfg.AuthURL, "?") {
		sep = "&"
	}
	return cfg.AuthURL + sep + params.Encode(), nil
}

// TokenExchangeRequest holds the parameters for exchanging an authorization
// code for an access token.
type TokenExchangeRequest struct {
	// Code is the authorization code received from the IdP.
	Code string
	// Verifier is the PKCE code verifier used when generating the
	// authorization URL.
	Verifier PKCEVerifier
	// State is the state value that was sent in the authorization request.
	// It is not sent to the token endpoint but is verified by the caller
	// against the state received in the callback.
	State string
}

// TokenResponse is the response from the token endpoint.
type TokenResponse struct {
	// AccessToken is the OAuth2 access token (JWT RS256).
	AccessToken string `json:"access_token"`
	// TokenType is the token type (usually "Bearer").
	TokenType string `json:"token_type"`
	// ExpiresIn is the token lifetime in seconds.
	ExpiresIn int64 `json:"expires_in"`
	// RefreshToken is the opaque refresh token.
	RefreshToken string `json:"refresh_token,omitempty"`
	// IDToken is the OIDC ID token (JWT).
	IDToken string `json:"id_token,omitempty"`
	// Scope is the granted scope.
	Scope string `json:"scope,omitempty"`
}

// ExchangeCode exchanges an authorization code for an access token using the
// PKCE flow. It POSTs to the token endpoint with the code and verifier.
func (cfg *OAuth2Config) ExchangeCode(ctx context.Context, req TokenExchangeRequest) (*TokenResponse, error) {
	if cfg.TokenURL == "" {
		return nil, errors.New("oauth2: TokenURL is required")
	}
	if req.Code == "" {
		return nil, errors.New("oauth2: code is required")
	}
	if req.Verifier == "" {
		return nil, errors.New("oauth2: verifier is required")
	}

	form := url.Values{}
	form.Set("grant_type", "authorization_code")
	form.Set("code", req.Code)
	form.Set("redirect_uri", cfg.RedirectURL)
	form.Set("client_id", cfg.ClientID)
	form.Set("code_verifier", req.Verifier.String())
	if cfg.ClientSecret != "" {
		form.Set("client_secret", cfg.ClientSecret)
	}

	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, cfg.TokenURL, strings.NewReader(form.Encode()))
	if err != nil {
		return nil, fmt.Errorf("oauth2: create token request: %w", err)
	}
	httpReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("oauth2: token exchange failed: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("oauth2: read token response: %w", err)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("oauth2: token endpoint returned status %d: %s", resp.StatusCode, string(body))
	}

	var tokenResp TokenResponse
	if err := parseJSON(body, &tokenResp); err != nil {
		return nil, fmt.Errorf("oauth2: parse token response: %w", err)
	}

	if tokenResp.AccessToken == "" {
		return nil, errors.New("oauth2: token response missing access_token")
	}

	return &tokenResp, nil
}

// GenerateState generates a random state parameter for the OAuth2 flow.
// The state should be stored by the caller and verified on callback to
// prevent CSRF attacks.
func GenerateState() (string, error) {
	bytes := make([]byte, 32)
	if _, err := rand.Read(bytes); err != nil {
		return "", fmt.Errorf("oauth2: generate state: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(bytes), nil
}

// VerifyState reports whether the state received in the callback matches the
// state sent in the authorization request. This prevents CSRF attacks per
// OAuth2 security best practices.
func VerifyState(sent, received string) bool {
	return sent != "" && sent == received
}

// parseJSON is a small helper to decode JSON without repeating the
// encoding/json import in every call site.
func parseJSON(data []byte, v any) error {
	return json.Unmarshal(data, v)
}
