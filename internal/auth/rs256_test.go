package auth

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"encoding/base64"
	"encoding/json"
	"math/big"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// generateTestRSAKey generates a 2048-bit RSA key for testing.
func generateTestRSAKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("generate RSA key: %v", err)
	}
	return key
}

// jwkFromPrivateKey creates a JSONWebKey from an RSA private key.
func jwkFromPrivateKey(t *testing.T, key *rsa.PrivateKey, kid string) JSONWebKey {
	t.Helper()
	return JSONWebKey{
		Kty: "RSA",
		Kid: kid,
		Alg: "RS256",
		Use: "sig",
		N:   base64.RawURLEncoding.EncodeToString(key.N.Bytes()),
		E:   base64.RawURLEncoding.EncodeToString(big.NewInt(int64(key.E)).Bytes()),
	}
}

// signRS256 creates a compact RS256-signed JWT for testing.
func signRS256(t *testing.T, key *rsa.PrivateKey, kid string, claims *rs256Claims) string {
	t.Helper()
	header := rs256Header{Alg: rs256Algorithm, Typ: "JWT", Kid: kid}
	headerJSON, err := json.Marshal(header)
	if err != nil {
		t.Fatalf("marshal header: %v", err)
	}
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		t.Fatalf("marshal payload: %v", err)
	}
	headerB64 := base64.RawURLEncoding.EncodeToString(headerJSON)
	payloadB64 := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingInput := headerB64 + "." + payloadB64
	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hashSHA256([]byte(signingInput)))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	sigB64 := base64.RawURLEncoding.EncodeToString(sig)
	return signingInput + "." + sigB64
}

// jwksServer creates a test HTTP server that serves a JWKS document and
// returns its URL. The server is automatically closed via t.Cleanup.
func jwksServer(t *testing.T, keys []JSONWebKey) string {
	t.Helper()
	jwks := JWKS{Keys: keys}
	jwksJSON, err := json.Marshal(jwks)
	if err != nil {
		t.Fatalf("marshal jwks: %v", err)
	}
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write(jwksJSON)
	}))
	t.Cleanup(srv.Close)
	return srv.URL
}

func TestRS256AuthenticatorValidToken(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	jwk := jwkFromPrivateKey(t, key, "test-kid-1")

	jwksURL := jwksServer(t, []JSONWebKey{jwk})
	client := NewJWKSClient(jwksURL, time.Minute)

	authn := NewRS256Authenticator(RS256Config{
		KeyProvider: client,
		Issuer:      "test-issuer",
		Audience:    "test-audience",
	})

	now := time.Now().Unix()
	token := signRS256(t, key, "test-kid-1", &rs256Claims{
		Iss:         "test-issuer",
		Aud:         "test-audience",
		Sub:         "user-123",
		Iat:         now,
		Exp:         now + 3600,
		JTI:         "jti-abc",
		TenantID:    "tenant-xyz",
		Roles:       []string{"analyst"},
		Permissions: []string{"ioc:read"},
	})

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set("Authorization", "Bearer "+token)

	p, err := authn.Authenticate(context.Background(), req)
	if err != nil {
		t.Fatalf("Authenticate() error = %v, want nil", err)
	}
	if p.UserID != "user-123" {
		t.Errorf("UserID = %q, want %q", p.UserID, "user-123")
	}
	if p.TenantID != "tenant-xyz" {
		t.Errorf("TenantID = %q, want %q", p.TenantID, "tenant-xyz")
	}
	if p.JTI != "jti-abc" {
		t.Errorf("JTI = %q, want %q", p.JTI, "jti-abc")
	}
	if p.AuthMethod != "jwt" {
		t.Errorf("AuthMethod = %q, want %q", p.AuthMethod, "jwt")
	}
	if len(p.Roles) != 1 || p.Roles[0] != "analyst" {
		t.Errorf("Roles = %v, want [analyst]", p.Roles)
	}
}

func TestRS256AuthenticatorExpiredToken(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	jwk := jwkFromPrivateKey(t, key, "test-kid-2")
	jwksURL := jwksServer(t, []JSONWebKey{jwk})
	client := NewJWKSClient(jwksURL, time.Minute)

	authn := NewRS256Authenticator(RS256Config{
		KeyProvider: client,
		Issuer:      "test-issuer",
		Audience:    "test-audience",
	})

	now := time.Now().Unix()
	token := signRS256(t, key, "test-kid-2", &rs256Claims{
		Iss: "test-issuer",
		Aud: "test-audience",
		Sub: "user-123",
		Iat: now - 7200,
		Exp: now - 3600,
	})

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set("Authorization", "Bearer "+token)

	if _, err := authn.Authenticate(context.Background(), req); err == nil {
		t.Fatal("Authenticate() error = nil, want error for expired token")
	}
}

func TestRS256AuthenticatorWrongIssuer(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	jwk := jwkFromPrivateKey(t, key, "test-kid-3")
	jwksURL := jwksServer(t, []JSONWebKey{jwk})
	client := NewJWKSClient(jwksURL, time.Minute)

	authn := NewRS256Authenticator(RS256Config{
		KeyProvider: client,
		Issuer:      "expected-issuer",
		Audience:    "test-audience",
	})

	now := time.Now().Unix()
	token := signRS256(t, key, "test-kid-3", &rs256Claims{
		Iss: "wrong-issuer",
		Aud: "test-audience",
		Sub: "user-123",
		Iat: now,
		Exp: now + 3600,
	})

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set("Authorization", "Bearer "+token)

	if _, err := authn.Authenticate(context.Background(), req); err == nil {
		t.Fatal("Authenticate() error = nil, want error for wrong issuer")
	}
}

func TestRS256AuthenticatorRevokedJTI(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	jwk := jwkFromPrivateKey(t, key, "test-kid-4")
	jwksURL := jwksServer(t, []JSONWebKey{jwk})
	client := NewJWKSClient(jwksURL, time.Minute)

	revoker := NewInMemoryRevocationChecker()
	authn := NewRS256Authenticator(RS256Config{
		KeyProvider:       client,
		RevocationChecker: revoker,
		Issuer:            "test-issuer",
		Audience:          "test-audience",
	})

	now := time.Now().Unix()
	token := signRS256(t, key, "test-kid-4", &rs256Claims{
		Iss: "test-issuer",
		Aud: "test-audience",
		Sub: "user-123",
		Iat: now,
		Exp: now + 3600,
		JTI: "revoked-jti",
	})

	// Revoke the JTI.
	if err := revoker.Revoke(context.Background(), "revoked-jti", time.Now().Add(time.Hour)); err != nil {
		t.Fatalf("Revoke() error = %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set("Authorization", "Bearer "+token)

	if _, err := authn.Authenticate(context.Background(), req); err == nil {
		t.Fatal("Authenticate() error = nil, want error for revoked JTI")
	}
}

func TestRS256AuthenticatorNoHeader(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	jwk := jwkFromPrivateKey(t, key, "test-kid-5")
	jwksURL := jwksServer(t, []JSONWebKey{jwk})
	client := NewJWKSClient(jwksURL, time.Minute)

	authn := NewRS256Authenticator(RS256Config{
		KeyProvider: client,
		Issuer:      "test-issuer",
		Audience:    "test-audience",
	})

	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	if _, err := authn.Authenticate(context.Background(), req); err == nil {
		t.Fatal("Authenticate() error = nil, want error for missing header")
	}
}

func TestJWKSClientCaching(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	jwk := jwkFromPrivateKey(t, key, "cache-kid")
	jwksURL := jwksServer(t, []JSONWebKey{jwk})

	client := NewJWKSClient(jwksURL, time.Minute)

	// First call fetches from server.
	pubKey, err := client.GetKey(context.Background(), "cache-kid")
	if err != nil {
		t.Fatalf("GetKey() error = %v", err)
	}
	if pubKey == nil {
		t.Fatal("GetKey() returned nil key")
	}
	if client.CacheSize() != 1 {
		t.Errorf("CacheSize = %d, want 1", client.CacheSize())
	}

	// Second call serves from cache.
	pubKey2, err := client.GetKey(context.Background(), "cache-kid")
	if err != nil {
		t.Fatalf("GetKey() second call error = %v", err)
	}
	if pubKey2 == nil {
		t.Fatal("GetKey() second call returned nil key")
	}
}

func TestJWKSClientKeyNotFound(t *testing.T) {
	t.Parallel()
	key := generateTestRSAKey(t)
	jwk := jwkFromPrivateKey(t, key, "exists-kid")
	jwksURL := jwksServer(t, []JSONWebKey{jwk})

	client := NewJWKSClient(jwksURL, time.Minute)

	if _, err := client.GetKey(context.Background(), "nonexistent-kid"); err == nil {
		t.Fatal("GetKey() error = nil, want error for unknown kid")
	}
}
