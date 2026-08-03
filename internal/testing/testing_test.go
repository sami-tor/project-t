package testutil

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/project-t/projectt/internal/constants"
	libctx "github.com/project-t/projectt/internal/context"
)

func TestNewTestLogger(t *testing.T) {
	t.Parallel()
	logger := NewTestLogger(t)
	if logger == nil {
		t.Fatal("NewTestLogger returned nil")
	}
	logger.Info("test log message", "key", "value")
}

func TestNewTestLogger_NilTB(t *testing.T) {
	t.Parallel()
	logger := NewTestLogger(nil)
	if logger == nil {
		t.Fatal("NewTestLogger(nil) returned nil")
	}
	logger.Info("discarded message")
}

func TestNewTestServer(t *testing.T) {
	t.Parallel()
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("hello"))
	})
	server := NewTestServer(t, handler)

	resp, err := http.Get(server.URL)
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want %d", resp.StatusCode, http.StatusOK)
	}
}

func TestNewTestServer_CleanupRegistered(t *testing.T) {
	t.Parallel()
	handler := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	server := NewTestServer(t, handler)

	resp, err := http.Get(server.URL)
	if err != nil {
		t.Fatalf("GET failed: %v", err)
	}
	_ = resp.Body.Close()

	// After the test finishes, t.Cleanup will close the server.
	// We verify the server is functional during the test.
	if server.URL == "" {
		t.Fatal("server URL is empty")
	}
}

func TestNewTestContext(t *testing.T) {
	t.Parallel()
	ctx := NewTestContext()

	tests := []struct {
		name     string
		accessor func(context.Context) string
		want     string
	}{
		{
			name:     "trace_id is set",
			accessor: libctx.TraceID,
			want:     "",
		},
		{
			name:     "request_id is set",
			accessor: libctx.RequestID,
			want:     "",
		},
		{
			name:     "tenant_id is test-tenant",
			accessor: libctx.TenantID,
			want:     "test-tenant",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.accessor(ctx)
			if tt.want != "" {
				if got != tt.want {
					t.Errorf("got %q, want %q", got, tt.want)
				}
			} else {
				if got == "" {
					t.Error("expected non-empty value, got empty string")
				}
			}
		})
	}
}

func TestAssertJSONBody_Match(t *testing.T) {
	t.Parallel()
	want := map[string]any{"status": "ok", "code": float64(200)}
	got := []byte(`{"status":"ok","code":200}`)
	AssertJSONBody(t, want, got)
}

func TestAssertJSONBody_NestedMatch(t *testing.T) {
	t.Parallel()
	want := map[string]any{"data": map[string]any{"id": float64(1)}}
	got := []byte(`{"data":{"id":1}}`)
	AssertJSONBody(t, want, got)
}

func TestAssertJSONBody_ArrayMatch(t *testing.T) {
	t.Parallel()
	want := []any{float64(1), float64(2), float64(3)}
	got := []byte(`[1,2,3]`)
	AssertJSONBody(t, want, got)
}

func TestAssertStatus_Match(t *testing.T) {
	t.Parallel()
	AssertStatus(t, http.StatusOK, http.StatusOK)
	AssertStatus(t, http.StatusNotFound, http.StatusNotFound)
}

func TestAssertError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		err      error
		contains string
	}{
		{
			name:     "error contains substring",
			err:      errors.New("connection refused"),
			contains: "refused",
		},
		{
			name:     "empty contains only checks non-nil",
			err:      errors.New("any error"),
			contains: "",
		},
		{
			name:     "exact match",
			err:      errors.New("not found"),
			contains: "not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			AssertError(t, tt.err, tt.contains)
		})
	}
}

func TestLoadFixture(t *testing.T) {
	t.Parallel()
	data := LoadFixture(t, "sample.json")
	if len(data) == 0 {
		t.Fatal("LoadFixture returned empty data")
	}
	if !strings.Contains(string(data), "test-fixture") {
		t.Errorf("fixture content does not contain expected key: %s", string(data))
	}
}

func TestAssertHeader_Match(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	rec.Header().Set("X-Custom", "value")
	AssertHeader(t, rec, "X-Custom", "value")
}

func TestAssertContentType_Match(t *testing.T) {
	t.Parallel()
	rec := httptest.NewRecorder()
	rec.Header().Set(constants.HeaderContentType, constants.ContentTypeJSON)
	AssertContentType(t, rec, constants.ContentTypeJSON)
}

func TestAssertContextValue_Match(t *testing.T) {
	t.Parallel()
	ctx := libctx.WithRequestID(context.Background(), "req-123")
	AssertContextValue(t, ctx, libctx.RequestID, "req-123")
}

func TestAssertContextValue_TraceID(t *testing.T) {
	t.Parallel()
	ctx := libctx.WithTraceID(context.Background(), "trace-abc")
	AssertContextValue(t, ctx, libctx.TraceID, "trace-abc")
}

func TestAssertContextValue_TenantID(t *testing.T) {
	t.Parallel()
	ctx := libctx.WithTenantID(context.Background(), "tenant-xyz")
	AssertContextValue(t, ctx, libctx.TenantID, "tenant-xyz")
}
