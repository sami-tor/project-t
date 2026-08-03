package auth

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/project-t/projectt/internal/constants"
)

// jwtAlgorithm is the signing algorithm supported by JWTAuthenticator.
const jwtAlgorithm = "HS256"

// jwtHeader is the fixed JOSE header for all tokens issued by JWTAuthenticator.
type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

// jwtRegisteredClaims carries the registered claim names used by
// JWTAuthenticator alongside the Project-T specific claims.
type jwtRegisteredClaims struct {
	Iss         string   `json:"iss"`
	Aud         string   `json:"aud"`
	Sub         string   `json:"sub"`
	Iat         int64    `json:"iat"`
	Exp         int64    `json:"exp"`
	Roles       []string `json:"roles,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
	TenantID    string   `json:"tenant_id,omitempty"`
}

// Claims is the set of assertions carried by a JWT issued by
// JWTAuthenticator. Subject, TenantID, Roles, and Permissions populate the
// Principal on successful authentication; IssuedAt and ExpiresAt control
// token validity.
type Claims struct {
	// Subject is the principal identifier (maps to the JWT "sub" claim and
	// to Principal.UserID).
	Subject string
	// TenantID is the tenant identifier (maps to Principal.TenantID).
	TenantID string
	// Roles is the set of role names granted by the token.
	Roles []string
	// Permissions is the set of permission names granted by the token.
	Permissions []string
	// IssuedAt is the Unix timestamp at which the token was issued.
	IssuedAt int64
	// ExpiresAt is the Unix timestamp at which the token expires.
	ExpiresAt int64
}

// JWTAuthenticator validates HMAC-SHA-256 signed JSON Web Tokens carried in
// the Authorization Bearer header. It is safe for concurrent use by multiple
// goroutines.
type JWTAuthenticator struct {
	secret   []byte
	issuer   string
	audience string
}

// NewJWTAuthenticator creates a JWTAuthenticator that validates tokens signed
// with the given HMAC-SHA-256 secret, issued by issuer, and intended for
// audience. The secret is copied so later mutation of the caller's slice does
// not affect the authenticator.
func NewJWTAuthenticator(secret []byte, issuer, audience string) *JWTAuthenticator {
	copied := make([]byte, len(secret))
	copy(copied, secret)
	return &JWTAuthenticator{
		secret:   copied,
		issuer:   issuer,
		audience: audience,
	}
}

// Authenticate extracts the Bearer token from the Authorization header,
// validates its signature, issuer, audience, and expiry, and returns the
// authenticated Principal. It returns ErrUnauthorized when the header is
// missing or malformed, and a wrapping ErrUnauthorized when the token fails
// validation.
func (j *JWTAuthenticator) Authenticate(ctx context.Context, r *http.Request) (*Principal, error) {
	_ = ctx // context reserved for future tracing/policy hooks

	token, err := extractBearerToken(r)
	if err != nil {
		return nil, err
	}

	claims, err := j.parseAndValidate(token)
	if err != nil {
		return nil, fmt.Errorf("%w: %s", ErrUnauthorized, err)
	}

	return &Principal{
		UserID:      claims.Sub,
		TenantID:    claims.TenantID,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
	}, nil
}

// GenerateToken signs the given Claims with HMAC-SHA-256 and returns the
// compact serialization (header.payload.signature). It is primarily intended
// for use in tests but may also be used by token-issuing services.
func (j *JWTAuthenticator) GenerateToken(claims Claims) (string, error) { //nolint:gocritic // hugeParam: Claims is passed by value per the documented API contract.
	header := jwtHeader{Alg: jwtAlgorithm, Typ: "JWT"}
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", fmt.Errorf("auth: marshal header: %w", err)
	}

	reg := jwtRegisteredClaims{
		Iss:         j.issuer,
		Aud:         j.audience,
		Sub:         claims.Subject,
		Iat:         claims.IssuedAt,
		Exp:         claims.ExpiresAt,
		Roles:       claims.Roles,
		Permissions: claims.Permissions,
		TenantID:    claims.TenantID,
	}
	payloadJSON, err := json.Marshal(reg)
	if err != nil {
		return "", fmt.Errorf("auth: marshal payload: %w", err)
	}

	headerB64 := base64.RawURLEncoding.EncodeToString(headerJSON)
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := headerB64 + "." + payloadB64

	mac := hmac.New(sha256.New, j.secret)
	mac.Write([]byte(signingInput))
	sigB64 := base64.RawURLEncoding.EncodeToString(mac.Sum(nil))

	return signingInput + "." + sigB64, nil
}

// parseAndValidate decodes the compact JWT, verifies the signature with a
// constant-time comparison, and checks the issuer, audience, and expiry.
func (j *JWTAuthenticator) parseAndValidate(token string) (*jwtRegisteredClaims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, errors.New("auth: token must have three parts")
	}

	headerJSON, err := base64.RawURLEncoding.DecodeString(parts[0])
	if err != nil {
		return nil, fmt.Errorf("auth: decode header: %w", err)
	}
	var header jwtHeader
	if err := json.Unmarshal(headerJSON, &header); err != nil {
		return nil, fmt.Errorf("auth: unmarshal header: %w", err)
	}
	if header.Alg != jwtAlgorithm {
		return nil, fmt.Errorf("auth: unexpected algorithm %q", header.Alg)
	}

	payloadJSON, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return nil, fmt.Errorf("auth: decode payload: %w", err)
	}
	var claims jwtRegisteredClaims
	if err := json.Unmarshal(payloadJSON, &claims); err != nil {
		return nil, fmt.Errorf("auth: unmarshal payload: %w", err)
	}

	signingInput := parts[0] + "." + parts[1]
	sig, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return nil, fmt.Errorf("auth: decode signature: %w", err)
	}
	mac := hmac.New(sha256.New, j.secret)
	mac.Write([]byte(signingInput))
	if !hmac.Equal(mac.Sum(nil), sig) {
		return nil, errors.New("auth: signature mismatch")
	}

	if claims.Iss != j.issuer {
		return nil, fmt.Errorf("auth: issuer %q does not match %q", claims.Iss, j.issuer)
	}
	if claims.Aud != j.audience {
		return nil, fmt.Errorf("auth: audience %q does not match %q", claims.Aud, j.audience)
	}

	now := time.Now().Unix()
	if claims.Exp <= 0 {
		return nil, errors.New("auth: missing expiry")
	}
	if now >= claims.Exp {
		return nil, errors.New("auth: token expired")
	}

	return &claims, nil
}

// extractBearerToken reads the Authorization header and returns the bearer
// token portion. It returns ErrUnauthorized when the header is missing or not
// in the "Bearer <token>" form.
func extractBearerToken(r *http.Request) (string, error) {
	h := r.Header.Get(constants.HeaderAuthorization)
	if h == "" {
		return "", ErrUnauthorized
	}
	const prefix = "Bearer "
	if len(h) < len(prefix) || !strings.EqualFold(h[:len(prefix)], prefix) {
		return "", ErrUnauthorized
	}
	token := strings.TrimSpace(h[len(prefix):])
	if token == "" {
		return "", ErrUnauthorized
	}
	return token, nil
}
