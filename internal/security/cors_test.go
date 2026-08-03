package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDefaultCORSConfig(t *testing.T) {
	t.Parallel()
	cfg := DefaultCORSConfig()

	if len(cfg.AllowedOrigins) != 0 {
		t.Fatalf("AllowedOrigins = %v, want empty (fail closed by default)", cfg.AllowedOrigins)
	}
	if cfg.AllowCredentials {
		t.Fatal("AllowCredentials = true, want false (restrictive default)")
	}
	if cfg.MaxAge != 300 {
		t.Fatalf("MaxAge = %d, want 300", cfg.MaxAge)
	}

	wantMethods := []string{
		http.MethodGet, http.MethodPost, http.MethodPut,
		http.MethodDelete, http.MethodPatch, http.MethodOptions,
	}
	if len(cfg.AllowedMethods) != len(wantMethods) {
		t.Fatalf("len(AllowedMethods) = %d, want %d", len(cfg.AllowedMethods), len(wantMethods))
	}
	for i, m := range wantMethods {
		if cfg.AllowedMethods[i] != m {
			t.Fatalf("AllowedMethods[%d] = %q, want %q", i, cfg.AllowedMethods[i], m)
		}
	}
}

func TestIsOriginAllowed(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		origins []string
		origin  string
		want    bool
	}{
		{"no origins configured (fail closed)", nil, "https://example.com", false},
		{"exact match", []string{"https://example.com"}, "https://example.com", true},
		{"no match", []string{"https://example.com"}, "https://evil.com", false},
		{"wildcard allows any", []string{"*"}, "https://anything.com", true},
		{"one of multiple", []string{"https://a.com", "https://b.com"}, "https://b.com", true},
		{"empty origin", []string{"https://example.com"}, "", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			cfg := CORSConfig{AllowedOrigins: tc.origins}
			if got := cfg.isOriginAllowed(tc.origin); got != tc.want {
				t.Fatalf("isOriginAllowed(%q) = %v, want %v", tc.origin, got, tc.want)
			}
		})
	}
}

func TestApplySimpleRequest(t *testing.T) {
	t.Parallel()
	cfg := DefaultCORSConfig()
	cfg.AllowedOrigins = []string{"https://example.com"}

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/data", http.NoBody)
	req.Header.Set("Origin", "https://example.com")
	cfg.Apply(next).ServeHTTP(rr, req)

	if !called {
		t.Fatal("next handler was not called for simple request")
	}
	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "https://example.com" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "https://example.com")
	}
	if got := rr.Header().Get("Vary"); got != "Origin" {
		t.Fatalf("Vary = %q, want %q", got, "Origin")
	}
}

func TestApplySimpleRequestNoOrigin(t *testing.T) {
	t.Parallel()
	cfg := DefaultCORSConfig()
	cfg.AllowedOrigins = []string{"https://example.com"}

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/data", http.NoBody)
	// No Origin header — not a CORS request.
	cfg.Apply(next).ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want empty (no origin sent)", got)
	}
}

func TestApplyPreflightAllowed(t *testing.T) {
	t.Parallel()
	cfg := DefaultCORSConfig()
	cfg.AllowedOrigins = []string{"https://example.com"}

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("next handler should not be called for preflight")
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/data", http.NoBody)
	req.Header.Set("Origin", "https://example.com")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	cfg.Apply(next).ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", got, http.StatusNoContent)
	}
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "https://example.com" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "https://example.com")
	}
	if got := rr.Header().Get("Access-Control-Allow-Methods"); got == "" {
		t.Fatal("Access-Control-Allow-Methods = empty, want non-empty")
	}
	if got := rr.Header().Get("Access-Control-Allow-Headers"); got == "" {
		t.Fatal("Access-Control-Allow-Headers = empty, want non-empty")
	}
	if got := rr.Header().Get("Access-Control-Max-Age"); got != "300" {
		t.Fatalf("Access-Control-Max-Age = %q, want %q", got, "300")
	}
	if got := rr.Header().Get("Vary"); got != "Origin" {
		t.Fatalf("Vary = %q, want %q", got, "Origin")
	}
}

func TestApplyPreflightDisallowedOrigin(t *testing.T) {
	t.Parallel()
	cfg := DefaultCORSConfig()
	cfg.AllowedOrigins = []string{"https://example.com"}

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		t.Fatal("next handler should not be called for preflight")
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/data", http.NoBody)
	req.Header.Set("Origin", "https://evil.com")
	req.Header.Set("Access-Control-Request-Method", http.MethodPost)
	cfg.Apply(next).ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusForbidden {
		t.Fatalf("status = %d, want %d (disallowed origin)", got, http.StatusForbidden)
	}
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want empty (disallowed)", got)
	}
}

func TestApplyPreflightNoOrigin(t *testing.T) {
	t.Parallel()
	cfg := DefaultCORSConfig()
	cfg.AllowedOrigins = []string{"https://example.com"}

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// OPTIONS without Origin is not a CORS preflight; delegate to handler.
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodOptions, "/data", http.NoBody)
	cfg.Apply(next).ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d (non-CORS OPTIONS)", got, http.StatusOK)
	}
}

func TestApplyDisallowedOriginSimpleRequest(t *testing.T) {
	t.Parallel()
	cfg := DefaultCORSConfig()
	cfg.AllowedOrigins = []string{"https://example.com"}

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/data", http.NoBody)
	req.Header.Set("Origin", "https://evil.com")
	cfg.Apply(next).ServeHTTP(rr, req)

	// The handler is still called, but no CORS headers are set.
	if !called {
		t.Fatal("next handler was not called")
	}
	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want empty (disallowed origin)", got)
	}
}

func TestApplyWithCredentials(t *testing.T) {
	t.Parallel()
	cfg := DefaultCORSConfig()
	cfg.AllowedOrigins = []string{"https://example.com"}
	cfg.AllowCredentials = true

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	// Test simple request with credentials.
	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/data", http.NoBody)
	req.Header.Set("Origin", "https://example.com")
	cfg.Apply(next).ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("Access-Control-Allow-Credentials = %q, want %q", got, "true")
	}

	// Test preflight with credentials.
	rr2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodOptions, "/data", http.NoBody)
	req2.Header.Set("Origin", "https://example.com")
	req2.Header.Set("Access-Control-Request-Method", http.MethodPost)
	cfg.Apply(next).ServeHTTP(rr2, req2)

	if got := rr2.Header().Get("Access-Control-Allow-Credentials"); got != "true" {
		t.Fatalf("preflight Access-Control-Allow-Credentials = %q, want %q", got, "true")
	}
}

func TestApplyWithExposedHeaders(t *testing.T) {
	t.Parallel()
	cfg := DefaultCORSConfig()
	cfg.AllowedOrigins = []string{"https://example.com"}

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/data", http.NoBody)
	req.Header.Set("Origin", "https://example.com")
	cfg.Apply(next).ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Expose-Headers"); got == "" {
		t.Fatal("Access-Control-Expose-Headers = empty, want non-empty")
	}
}

func TestApplyWildcardOrigin(t *testing.T) {
	t.Parallel()
	cfg := DefaultCORSConfig()
	cfg.AllowedOrigins = []string{"*"}

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/data", http.NoBody)
	req.Header.Set("Origin", "https://anything.com")
	cfg.Apply(next).ServeHTTP(rr, req)

	if got := rr.Header().Get("Access-Control-Allow-Origin"); got != "https://anything.com" {
		t.Fatalf("Access-Control-Allow-Origin = %q, want %q", got, "https://anything.com")
	}
}
