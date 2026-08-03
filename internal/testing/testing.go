package testutil

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/project-t/projectt/internal/constants"
	libctx "github.com/project-t/projectt/internal/context"
	"github.com/project-t/projectt/internal/json"
	"github.com/project-t/projectt/internal/uuid"
)

// testLogger wraps a testing.TB so that slog output is routed to the test's
// own log buffer. This keeps log noise visible during debugging but avoids
// polluting stderr when tests pass.
type testLogger struct {
	tb testing.TB
}

// Write implements io.Writer. Each write is forwarded to testing.TB.Log after
// trimming trailing whitespace.
func (l *testLogger) Write(p []byte) (int, error) {
	msg := strings.TrimSpace(string(p))
	if msg != "" {
		l.tb.Log(msg)
	}
	return len(p), nil
}

// NewTestLogger returns a *slog.Logger that writes to the test's own log
// output via tb.Log. The logger uses a text handler at Debug level so that
// all log entries are captured. When tb is nil, the logger discards all
// output.
func NewTestLogger(tb testing.TB) *slog.Logger {
	if tb == nil {
		return slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	w := &testLogger{tb: tb}
	handler := slog.NewTextHandler(w, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	})
	return slog.New(handler)
}

// NewTestServer starts an httptest.Server wrapping the given handler and
// registers t.Cleanup to close it when the test finishes. The server uses
// httptest.NewServer so it listens on an ephemeral port on localhost.
func NewTestServer(t *testing.T, handler http.Handler) *httptest.Server {
	t.Helper()
	if handler == nil {
		t.Fatal("NewTestServer: handler must not be nil")
	}
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return server
}

// NewTestContext returns a context pre-populated with a trace ID, request ID,
// and tenant ID for testing. The IDs are freshly generated UUIDs except for
// the tenant ID, which is a fixed test value ("test-tenant").
func NewTestContext() context.Context {
	ctx := context.Background()
	ctx = libctx.WithTraceID(ctx, uuid.New())
	ctx = libctx.WithRequestID(ctx, uuid.New())
	ctx = libctx.WithTenantID(ctx, "test-tenant")
	return ctx
}

// AssertJSONBody decodes got as JSON and compares it to want. It uses
// encoding/json's semantic comparison (map key ordering is ignored, and
// numbers are compared by value). The comparison is performed by re-encoding
// both values and comparing the resulting JSON strings, which handles nested
// structures and arrays correctly.
func AssertJSONBody(t *testing.T, want any, got []byte) {
	t.Helper()
	var decoded any
	if err := json.Decode(got, &decoded); err != nil {
		t.Fatalf("AssertJSONBody: failed to decode response body: %v\nbody: %s", err, string(got))
	}

	wantBytes, err := json.Encode(want)
	if err != nil {
		t.Fatalf("AssertJSONBody: failed to encode want: %v", err)
	}
	var wantDecoded any
	if err := json.Decode(wantBytes, &wantDecoded); err != nil {
		t.Fatalf("AssertJSONBody: failed to decode want: %v", err)
	}

	gotBytes, err := json.Encode(decoded)
	if err != nil {
		t.Fatalf("AssertJSONBody: failed to re-encode got: %v", err)
	}
	wantReBytes, err := json.Encode(wantDecoded)
	if err != nil {
		t.Fatalf("AssertJSONBody: failed to re-encode want: %v", err)
	}

	if !bytes.Equal(gotBytes, wantReBytes) {
		t.Errorf("AssertJSONBody: body mismatch\nwant: %s\ngot:  %s", string(wantReBytes), string(gotBytes))
	}
}

// AssertStatus checks that the HTTP status code got matches want. It reports
// a test error (not fatal) on mismatch so that callers can perform additional
// assertions on the response.
func AssertStatus(t *testing.T, got, want int) {
	t.Helper()
	if got != want {
		t.Errorf("AssertStatus: status code = %d, want %d", got, want)
	}
}

// AssertError checks that err is not nil and that its message contains the
// given substring. The substring check is case-sensitive. When contains is
// empty, only the non-nil check is performed.
func AssertError(t *testing.T, err error, contains string) {
	t.Helper()
	if err == nil {
		t.Fatal("AssertError: expected non-nil error, got nil")
	}
	if contains == "" {
		return
	}
	if !strings.Contains(err.Error(), contains) {
		t.Errorf("AssertError: error message %q does not contain %q", err.Error(), contains)
	}
}

// LoadFixture reads a test fixture from the testdata/ directory relative to
// the calling test file. The name should include the file extension (e.g.
// "response.json"). It calls t.Fatal on any I/O error.
func LoadFixture(t *testing.T, name string) []byte {
	t.Helper()
	path := filepath.Join("testdata", name)
	data, err := os.ReadFile(path) //nolint:gosec // G304: path is constructed from a controlled testdata directory, not user input
	if err != nil {
		t.Fatalf("LoadFixture: failed to read %s: %v", path, err)
	}
	return data
}

// AssertHeader checks that the response recorder has the given header value.
// It reports a test error if the header is missing or does not match.
func AssertHeader(t *testing.T, rec *httptest.ResponseRecorder, key, want string) {
	t.Helper()
	got := rec.Header().Get(key)
	if got != want {
		t.Errorf("AssertHeader: %s = %q, want %q", key, got, want)
	}
}

// AssertContextValue checks that the context contains the expected value for
// the given key accessor function. The accessor function should be one of the
// context package's typed accessors (e.g. context.RequestID).
//
//nolint:revive // context-as-argument: test helpers conventionally take *testing.T first
func AssertContextValue(t *testing.T, ctx context.Context, accessor func(context.Context) string, want string) {
	t.Helper()
	got := accessor(ctx)
	if got != want {
		t.Errorf("AssertContextValue: value = %q, want %q", got, want)
	}
}

// AssertContentType checks that the response recorder's Content-Type header
// matches the expected value.
func AssertContentType(t *testing.T, rec *httptest.ResponseRecorder, want string) {
	t.Helper()
	got := rec.Header().Get(constants.HeaderContentType)
	if got != want {
		t.Errorf("AssertContentType: Content-Type = %q, want %q", got, want)
	}
}
