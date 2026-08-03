package security

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestDefaultSecurityHeaders(t *testing.T) {
	t.Parallel()
	sh := DefaultSecurityHeaders()

	tests := []struct {
		name string
		got  any
		want any
	}{
		{"ContentSecurityPolicy", sh.ContentSecurityPolicy, "default-src 'self'"},
		{"HSTSMaxAge", sh.HSTSMaxAge, 31536000},
		{"HSTSIncludeSubdomains", sh.HSTSIncludeSubdomains, true},
		{"HSTSPreload", sh.HSTSPreload, true},
		{"XContentTypeOptions", sh.XContentTypeOptions, "nosniff"},
		{"XFrameOptions", sh.XFrameOptions, "DENY"},
		{"ReferrerPolicy", sh.ReferrerPolicy, "strict-origin-when-cross-origin"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if tc.got != tc.want {
				t.Fatalf("%s = %v, want %v", tc.name, tc.got, tc.want)
			}
		})
	}
}

func TestSetHeaders(t *testing.T) {
	t.Parallel()
	sh := DefaultSecurityHeaders()

	rr := httptest.NewRecorder()
	sh.SetHeaders(rr)

	tests := []struct {
		header string
		want   string
	}{
		{"Content-Security-Policy", "default-src 'self'"},
		{"Strict-Transport-Security", "max-age=31536000; includeSubDomains; preload"},
		{"X-Content-Type-Options", "nosniff"},
		{"X-Frame-Options", "DENY"},
		{"Referrer-Policy", "strict-origin-when-cross-origin"},
	}
	for _, tc := range tests {
		t.Run(tc.header, func(t *testing.T) {
			t.Parallel()
			if got := rr.Header().Get(tc.header); got != tc.want {
				t.Fatalf("%s = %q, want %q", tc.header, got, tc.want)
			}
		})
	}
}

func TestSetHeadersSkipsZeroValues(t *testing.T) {
	t.Parallel()
	sh := SecurityHeaders{} // all zero values

	rr := httptest.NewRecorder()
	sh.SetHeaders(rr)

	headers := []string{
		"Content-Security-Policy",
		"Strict-Transport-Security",
		"X-Content-Type-Options",
		"X-Frame-Options",
		"Referrer-Policy",
	}
	for _, header := range headers {
		t.Run(header, func(t *testing.T) {
			t.Parallel()
			if got := rr.Header().Get(header); got != "" {
				t.Fatalf("%s = %q, want empty (zero value should be skipped)", header, got)
			}
		})
	}
}

func TestSetHeadersHSTSWithoutSubdomainsOrPreload(t *testing.T) {
	t.Parallel()
	sh := SecurityHeaders{
		HSTSMaxAge: 3600,
	}

	rr := httptest.NewRecorder()
	sh.SetHeaders(rr)

	if got := rr.Header().Get("Strict-Transport-Security"); got != "max-age=3600" {
		t.Fatalf("Strict-Transport-Security = %q, want %q", got, "max-age=3600")
	}
}

func TestSetHeadersHSTSWithSubdomainsOnly(t *testing.T) {
	t.Parallel()
	sh := SecurityHeaders{
		HSTSMaxAge:            3600,
		HSTSIncludeSubdomains: true,
	}

	rr := httptest.NewRecorder()
	sh.SetHeaders(rr)

	if got := rr.Header().Get("Strict-Transport-Security"); got != "max-age=3600; includeSubDomains" {
		t.Fatalf("Strict-Transport-Security = %q, want %q", got, "max-age=3600; includeSubDomains")
	}
}

func TestApplySetsHeaders(t *testing.T) {
	t.Parallel()
	sh := DefaultSecurityHeaders()

	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	sh.Apply(next).ServeHTTP(rr, req)

	if !called {
		t.Fatal("next handler was not called")
	}
	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
	if got := rr.Header().Get("Content-Security-Policy"); got != "default-src 'self'" {
		t.Fatalf("Content-Security-Policy = %q, want %q", got, "default-src 'self'")
	}
	if got := rr.Header().Get("X-Frame-Options"); got != "DENY" {
		t.Fatalf("X-Frame-Options = %q, want %q", got, "DENY")
	}
}

func TestApplyWithCustomHeaders(t *testing.T) {
	t.Parallel()
	sh := SecurityHeaders{
		ContentSecurityPolicy: "default-src 'none'",
		XFrameOptions:         "SAMEORIGIN",
	}

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	sh.Apply(next).ServeHTTP(rr, req)

	if got := rr.Header().Get("Content-Security-Policy"); got != "default-src 'none'" {
		t.Fatalf("Content-Security-Policy = %q, want %q", got, "default-src 'none'")
	}
	if got := rr.Header().Get("X-Frame-Options"); got != "SAMEORIGIN" {
		t.Fatalf("X-Frame-Options = %q, want %q", got, "SAMEORIGIN")
	}
}

func TestApplyPreservesHeadersSetByHandler(t *testing.T) {
	t.Parallel()
	sh := DefaultSecurityHeaders()

	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("X-Custom", "custom-value")
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	sh.Apply(next).ServeHTTP(rr, req)

	if got := rr.Header().Get("X-Custom"); got != "custom-value" {
		t.Fatalf("X-Custom = %q, want %q", got, "custom-value")
	}
	if got := rr.Header().Get("Content-Security-Policy"); got != "default-src 'self'" {
		t.Fatalf("Content-Security-Policy = %q, want %q", got, "default-src 'self'")
	}
}
