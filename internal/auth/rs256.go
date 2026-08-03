package auth

import (
	"context"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"github.com/project-t/projectt/internal/constants"
)

// rs256Algorithm is the signing algorithm supported by RS256Authenticator.
const rs256Algorithm = "RS256"

// rs256Header is the JOSE header for RS256-signed tokens.
type rs256Header struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
	Kid string `json:"kid"`
}

// rs256Claims carries the registered and custom claims verified by
// RS256Authenticator.
type rs256Claims struct {
	Iss         string   `json:"iss"`
	Aud         string   `json:"aud"`
	Sub         string   `json:"sub"`
	Iat         int64    `json:"iat"`
	Exp         int64    `json:"exp"`
	JTI         string   `json:"jti,omitempty"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	TenantID    string   `json:"tenant_id,omitempty"`
}

// RS256Authenticator validates RS256-signed JSON Web Tokens using a
// KeyProvider (typically a JWKSClient) to fetch the issuer's public keys.
// It supports JTI revocation checking via a RevocationChecker and enforces
// issuer and audience validation. It is safe for concurrent use by multiple
// goroutines.
type RS256Authenticator struct {
	keys     KeyProvider
	revoker  RevocationChecker
	issuer   string
	audience string
	clock    func() time.Time
}

// RS256Config holds the configuration for an RS256Authenticator.
type RS256Config struct {
	// KeyProvider supplies the RSA public keys for signature verification.
	// Typically a *JWKSClient pointed at the OIDC issuer's JWKS endpoint.
	KeyProvider KeyProvider
	// RevocationChecker checks whether a JWT ID (jti) has been revoked.
	// May be nil to disable revocation checking (not recommended for
	// production).
	RevocationChecker RevocationChecker
	// Issuer is the expected issuer (iss) claim. Tokens with a different
	// issuer are rejected.
	Issuer string
	// Audience is the expected audience (aud) claim. Tokens with a
	// different audience are rejected.
	Audience string
	// Clock is used for expiry checks. Defaults to time.Now when nil.
	Clock func() time.Time
}

// NewRS256Authenticator creates an RS256Authenticator from the given config.
// When cfg.Clock is nil, time.Now is used. When cfg.RevocationChecker is nil,
// revocation checking is skipped.
func NewRS256Authenticator(cfg RS256Config) *RS256Authenticator {
	clock := cfg.Clock
	if clock == nil {
		clock = time.Now
	}
	return &RS256Authenticator{
		keys:     cfg.KeyProvider,
		revoker:  cfg.RevocationChecker,
		issuer:   cfg.Issuer,
		audience: cfg.Audience,
		clock:    clock,
	}
}

// Authenticate extracts the Bearer token from the Authorization header,
// validates its RS256 signature via the KeyProvider, checks issuer, audience,
// expiry, and JTI revocation, and returns the authenticated Principal.
func (a *RS256Authenticator) Authenticate(ctx context.Context, r *http.Request) (*Principal, error) {
	token, err := extractBearerToken(r)
	if err != nil {
		return nil, err
	}

	claims, err := a.parseAndValidate(ctx, token)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrUnauthorized, err)
	}

	// Check JTI revocation if a checker is configured.
	if a.revoker != nil && claims.JTI != "" {
		revoked, err := a.revoker.IsRevoked(ctx, claims.JTI)
		if err != nil {
			return nil, fmt.Errorf("%w: revocation check failed: %s", ErrUnauthorized, err)
		}
		if revoked {
			return nil, fmt.Errorf("%w: token revoked", ErrUnauthorized)
		}
	}

	return &Principal{
		UserID:      claims.Sub,
		TenantID:    claims.TenantID,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		AuthMethod:  constants.AuthMethodJWT,
		JTI:         claims.JTI,
		Issuer:      claims.Iss,
		Audience:    claims.Aud,
		ExpiresAt:   claims.Exp,
	}, nil
}

// parseAndValidate decodes the compact JWT, fetches the signing key by kid,
// verifies the RS256 signature, and checks issuer, audience, and expiry.
func (a *RS256Authenticator) parseAndValidate(ctx context.Context, token string) (*rs256Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("auth: token must have three parts")
	}

	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("auth: decode header: %w", err)
	}
	var header rs256Header
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return nil, fmt.Errorf("auth: unmarshal header: %w", err)
	}
	if header.Alg != rs256Algorithm {
		return nil, fmt.Errorf("auth: unexpected algorithm %q, want %q", header.Alg, rs256Algorithm)
	}
	if header.Kid == "" {
		return nil, errors.New("auth: missing kid in header")
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("auth: decode payload: %w", err)
	}
	var claims rs256Claims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return nil, fmt.Errorf("auth: unmarshal payload: %w", err)
	}

	// Fetch the public key by kid.
	pubKey, err := a.keys.GetKey(ctx, header.Kid)
	if err != nil {
		return nil, fmt.Errorf("auth: key lookup: %w", err)
	}

	// Verify the signature.
	signingInput := parts[0] + "." + parts[1]
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, fmt.Errorf("auth: decode signature: %w", err)
	}

	rsaKey := &rsa.PublicKey{
		N: new(big.Int).SetBytes(pubKey.N),
		E: pubKey.E,
	}
	if err := rsa.VerifyPKCS1v15(rsaKey, crypto.SHA256, hashSHA256([]byte(signingInput)), sig); err != nil {
		return nil, fmt.Errorf("auth: signature verification failed: %w", err)
	}

	// Validate claims.
	if claims.Iss != a.issuer {
		return nil, fmt.Errorf("auth: issuer %q does not match %q", claims.Iss, a.issuer)
	}
	if claims.Aud != a.audience {
		return nil, fmt.Errorf("auth: audience %q does not match %q", claims.Aud, a.audience)
	}

	now := a.clock().Unix()
	if claims.Exp <= 0 {
		return nil, errors.New("auth: missing expiry")
	}
	if now >= claims.Exp {
		return nil, errors.New("auth: token expired")
	}

	return &claims, nil
}

// hashSHA256 returns the SHA-256 hash of data.
func hashSHA256(data []byte) []byte {
	h := sha256.Sum256(data)
	return h[:]
}
