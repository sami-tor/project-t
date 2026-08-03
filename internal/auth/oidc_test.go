package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestOIDCClientDiscover(t *testing.T) {
	t.Parallel()

	doc := OIDCDiscoveryDocument{
		Issuer:                           "http://test-idp",
		JwksURI:                          "http://test-idp/jwks",
		AuthorizationEndpoint:            "http://test-idp/authorize",
		TokenEndpoint:                    "http://test-idp/token",
		IDTokenSigningAlgValuesSupported: []string{"RS256"},
		ScopesSupported:                  []string{"openid", "profile"},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(doc)
	}))
	t.Cleanup(srv.Close)

	// Override the issuer to match the test server URL.
	doc.Issuer = srv.URL
	srv.Config.Handler = http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(doc)
	})

	client := NewOIDCClient(srv.URL, time.Minute)
	got, err := client.Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	if got.Issuer != srv.URL {
		t.Errorf("Issuer = %q, want %q", got.Issuer, srv.URL)
	}
	if got.JwksURI != "http://test-idp/jwks" {
		t.Errorf("JwksURI = %q, want %q", got.JwksURI, "http://test-idp/jwks")
	}
}

func TestOIDCClientDiscoverCaching(t *testing.T) {
	t.Parallel()

	callCount := 0
	doc := OIDCDiscoveryDocument{
		Issuer:                           "",
		JwksURI:                          "http://test-idp/jwks",
		IDTokenSigningAlgValuesSupported: []string{"RS256"},
	}

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		callCount++
		doc.Issuer = srv.URL
		_ = json.NewEncoder(w).Encode(doc)
	}))
	t.Cleanup(srv.Close)

	client := NewOIDCClient(srv.URL, time.Minute)

	// First call fetches.
	_, err := client.Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	if callCount != 1 {
		t.Fatalf("callCount = %d, want 1 after first call", callCount)
	}

	// Second call serves from cache.
	_, err = client.Discover(context.Background())
	if err != nil {
		t.Fatalf("Discover() second call error = %v", err)
	}
	if callCount != 1 {
		t.Fatalf("callCount = %d, want 1 (cached)", callCount)
	}
}

func TestOIDCClientDiscoverIssuerMismatch(t *testing.T) {
	t.Parallel()

	doc := OIDCDiscoveryDocument{
		Issuer:                           "http://wrong-issuer",
		JwksURI:                          "http://wrong/jwks",
		IDTokenSigningAlgValuesSupported: []string{"RS256"},
	}

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(doc)
	}))
	t.Cleanup(srv.Close)

	client := NewOIDCClient(srv.URL, time.Minute)
	if _, err := client.Discover(context.Background()); err == nil {
		t.Fatal("Discover() error = nil, want error for issuer mismatch")
	}
}

func TestOIDCClientDiscoverNoRS256(t *testing.T) {
	t.Parallel()

	doc := OIDCDiscoveryDocument{
		Issuer:                           "",
		JwksURI:                          "http://test/jwks",
		IDTokenSigningAlgValuesSupported: []string{"HS256"}, // no RS256
	}

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		doc.Issuer = srv.URL
		_ = json.NewEncoder(w).Encode(doc)
	}))
	t.Cleanup(srv.Close)

	client := NewOIDCClient(srv.URL, time.Minute)
	if _, err := client.Discover(context.Background()); err == nil {
		t.Fatal("Discover() error = nil, want error for no RS256 support")
	}
}

func TestOIDCClientJWKSURL(t *testing.T) {
	t.Parallel()

	doc := OIDCDiscoveryDocument{
		Issuer:                           "",
		JwksURI:                          "http://test/jwks",
		IDTokenSigningAlgValuesSupported: []string{"RS256"},
	}

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		doc.Issuer = srv.URL
		_ = json.NewEncoder(w).Encode(doc)
	}))
	t.Cleanup(srv.Close)

	client := NewOIDCClient(srv.URL, time.Minute)
	url, err := client.JWKSURL(context.Background())
	if err != nil {
		t.Fatalf("JWKSURL() error = %v", err)
	}
	if url != "http://test/jwks" {
		t.Errorf("JWKSURL() = %q, want %q", url, "http://test/jwks")
	}
}

func TestOIDCClientIssuer(t *testing.T) {
	t.Parallel()
	client := NewOIDCClient("http://idp.example.com/", time.Minute)
	if got := client.Issuer(); got != "http://idp.example.com" {
		t.Errorf("Issuer() = %q, want %q (trailing slash removed)", got, "http://idp.example.com")
	}
}
