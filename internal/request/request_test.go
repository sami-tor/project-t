package request

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/project-t/projectt/internal/constants"
)

func TestParseJSONBodyValid(t *testing.T) {
	t.Parallel()
	body := `{"name":"test","value":42}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

	var dst struct {
		Name  string `json:"name"`
		Value int    `json:"value"`
	}
	if err := ParseJSONBody(req, &dst, 1024); err != nil {
		t.Fatalf("ParseJSONBody() error = %v, want nil", err)
	}
	if dst.Name != "test" {
		t.Fatalf("dst.Name = %q, want %q", dst.Name, "test")
	}
	if dst.Value != 42 {
		t.Fatalf("dst.Value = %d, want 42", dst.Value)
	}
}

func TestParseJSONBodyInvalid(t *testing.T) {
	t.Parallel()
	body := `{not valid json`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

	var dst map[string]any
	err := ParseJSONBody(req, &dst, 1024)
	if err == nil {
		t.Fatal("ParseJSONBody() error = nil, want non-nil")
	}
}

func TestParseJSONBodyTooLarge(t *testing.T) {
	t.Parallel()
	body := strings.Repeat("a", 200)
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

	var dst map[string]any
	err := ParseJSONBody(req, &dst, 100)
	if err == nil {
		t.Fatal("ParseJSONBody() error = nil, want non-nil for oversized body")
	}
	if !strings.Contains(err.Error(), "exceeds maximum") {
		t.Fatalf("ParseJSONBody() error = %v, want message containing 'exceeds maximum'", err)
	}
}

func TestParseJSONBodyEmpty(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(""))

	var dst map[string]any
	err := ParseJSONBody(req, &dst, 1024)
	if err == nil {
		t.Fatal("ParseJSONBody() error = nil, want non-nil for empty body")
	}
	if !IsEmptyBodyError(err) {
		t.Fatalf("ParseJSONBody() error = %v, want ErrEmptyBody", err)
	}
}

func TestParseJSONBodyDefaultMaxBytes(t *testing.T) {
	t.Parallel()
	// A small valid body should succeed with maxBytes <= 0 (default).
	body := `{"ok":true}`
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body))

	var dst struct {
		OK bool `json:"ok"`
	}
	if err := ParseJSONBody(req, &dst, 0); err != nil {
		t.Fatalf("ParseJSONBody() error = %v, want nil", err)
	}
	if !dst.OK {
		t.Fatal("dst.OK = false, want true")
	}
}

func TestParseJSONBodyNilRequest(t *testing.T) {
	t.Parallel()
	var dst map[string]any
	err := ParseJSONBody(nil, &dst, 1024)
	if err == nil {
		t.Fatal("ParseJSONBody() error = nil, want non-nil for nil request")
	}
	if !IsNilRequestError(err) {
		t.Fatalf("ParseJSONBody() error = %v, want ErrNilRequest", err)
	}
}

func TestRequestIDFromHeader(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		header  string
		want    string
		wantGen bool
	}{
		{"present", "abc-123", "abc-123", false},
		{"with whitespace", "  abc-123  ", "abc-123", false},
		{"empty generates new", "", "", true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
			if tc.header != "" {
				req.Header.Set(constants.HeaderRequestID, tc.header)
			}
			got := RequestID(req)
			if tc.wantGen {
				if got == "" {
					t.Fatal("RequestID() = empty, want generated UUID")
				}
				return
			}
			if got != tc.want {
				t.Fatalf("RequestID() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestRequestIDGeneratedWhenAbsent(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	id := RequestID(req)
	if id == "" {
		t.Fatal("RequestID() = empty, want generated UUID")
	}
	// Should be a valid UUID format (36 chars with hyphens).
	if len(id) != 36 {
		t.Fatalf("RequestID() length = %d, want 36 (UUID format)", len(id))
	}
}

func TestRequestIDNilRequest(t *testing.T) {
	t.Parallel()
	id := RequestID(nil)
	if id == "" {
		t.Fatal("RequestID(nil) = empty, want generated UUID")
	}
}

func TestEnsureRequestIDFromHeader(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set(constants.HeaderRequestID, "existing-id")

	id, h := EnsureRequestID(req)
	if id != "existing-id" {
		t.Fatalf("id = %q, want %q", id, "existing-id")
	}
	if h != nil {
		t.Fatalf("header = %v, want nil when ID already present", h)
	}
}

func TestEnsureRequestIDGenerated(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	id, h := EnsureRequestID(req)
	if id == "" {
		t.Fatal("id = empty, want generated UUID")
	}
	if h == nil {
		t.Fatal("header = nil, want header with X-Request-ID")
	}
	if got := h.Get(constants.HeaderRequestID); got != id {
		t.Fatalf("header[X-Request-ID] = %q, want %q", got, id)
	}
}

func TestEnsureRequestIDNilRequest(t *testing.T) {
	t.Parallel()
	id, h := EnsureRequestID(nil)
	if id == "" {
		t.Fatal("id = empty, want generated UUID")
	}
	if h == nil {
		t.Fatal("header = nil, want header with X-Request-ID")
	}
	if got := h.Get(constants.HeaderRequestID); got != id {
		t.Fatalf("header[X-Request-ID] = %q, want %q", got, id)
	}
}

func TestClientIP(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		xff        string
		remoteAddr string
		want       string
	}{
		{
			name: "XFF single IP",
			xff:  "203.0.113.5",
			want: "203.0.113.5",
		},
		{
			name: "XFF multiple IPs takes first",
			xff:  "203.0.113.5, 198.51.100.1, 10.0.0.1",
			want: "203.0.113.5",
		},
		{
			name:       "RemoteAddr with port",
			remoteAddr: "192.0.2.1:12345",
			want:       "192.0.2.1",
		},
		{
			name:       "RemoteAddr IPv6 with port",
			remoteAddr: "[2001:db8::1]:8080",
			want:       "2001:db8::1",
		},
		{
			name:       "RemoteAddr without port",
			remoteAddr: "192.0.2.1",
			want:       "192.0.2.1",
		},
		{
			name:       "XFF takes precedence over RemoteAddr",
			xff:        "203.0.113.5",
			remoteAddr: "192.0.2.1:12345",
			want:       "203.0.113.5",
		},
		{
			name: "empty when both absent",
			want: "",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
			if tc.xff != "" {
				req.Header.Set("X-Forwarded-For", tc.xff)
			}
			req.RemoteAddr = tc.remoteAddr
			if got := ClientIP(req); got != tc.want {
				t.Fatalf("ClientIP() = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestClientIPNilRequest(t *testing.T) {
	t.Parallel()
	if got := ClientIP(nil); got != "" {
		t.Fatalf("ClientIP(nil) = %q, want empty", got)
	}
}

func TestPathParamFromPathValue(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.SetPathValue("id", "abc-123")
	if got := PathParam(req, "id"); got != "abc-123" {
		t.Fatalf("PathParam() = %q, want %q", got, "abc-123")
	}
}

func TestPathParamFromContext(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	ctx := WithParams(req.Context(), map[string]string{"slug": "my-slug"})
	req = req.WithContext(ctx)
	if got := PathParam(req, "slug"); got != "my-slug" {
		t.Fatalf("PathParam() = %q, want %q", got, "my-slug")
	}
}

func TestPathParamNotFound(t *testing.T) {
	t.Parallel()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	if got := PathParam(req, "missing"); got != "" {
		t.Fatalf("PathParam() = %q, want empty", got)
	}
}

func TestPathParamNilRequest(t *testing.T) {
	t.Parallel()
	if got := PathParam(nil, "id"); got != "" {
		t.Fatalf("PathParam(nil, id) = %q, want empty", got)
	}
}

func TestWithParams(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	params := map[string]string{"a": "1", "b": "2"}
	ctx = WithParams(ctx, params)
	v := ctx.Value(paramsKey{})
	if v == nil {
		t.Fatal("WithParams did not attach params to context")
	}
	got, ok := v.(map[string]string)
	if !ok {
		t.Fatalf("context value = %T, want map[string]string", v)
	}
	if got["a"] != "1" || got["b"] != "2" {
		t.Fatalf("params = %v, want {a:1, b:2}", got)
	}
}
