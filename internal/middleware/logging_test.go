package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestLoggingCallsNext(t *testing.T) {
	t.Parallel()
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/test", http.NoBody)
	Logging(logger)(next).ServeHTTP(rr, req)

	if !called {
		t.Fatal("next handler was not called")
	}
	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
}

func TestLoggingWritesLogEntry(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/api/items", http.NoBody)
	Logging(logger)(next).ServeHTTP(rr, req)

	logOutput := buf.String()
	if logOutput == "" {
		t.Fatal("log output is empty, want non-empty")
	}
	if !bytes.Contains(buf.Bytes(), []byte("http request")) {
		t.Fatalf("log output does not contain 'http request': %q", logOutput)
	}
	if !bytes.Contains(buf.Bytes(), []byte("method=POST")) {
		t.Fatalf("log output does not contain method=POST: %q", logOutput)
	}
	if !bytes.Contains(buf.Bytes(), []byte("path=/api/items")) {
		t.Fatalf("log output does not contain path=/api/items: %q", logOutput)
	}
	if !bytes.Contains(buf.Bytes(), []byte("status=201")) {
		t.Fatalf("log output does not contain status=201: %q", logOutput)
	}
}

func TestLoggingWithNilLogger(t *testing.T) {
	t.Parallel()
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	Logging(nil)(next).ServeHTTP(rr, req)

	if !called {
		t.Fatal("next handler was not called even with nil logger")
	}
	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
}

func TestLoggingRecordsDuration(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	Logging(logger)(next).ServeHTTP(rr, req)

	if !bytes.Contains(buf.Bytes(), []byte("duration_ms=")) {
		t.Fatalf("log output does not contain duration_ms: %q", buf.String())
	}
}

func TestLoggingRecordsRequestID(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)

	// Chain RequestID before Logging so the request ID is in the context.
	handler := Chain(next, RequestID(), Logging(logger))
	handler.ServeHTTP(rr, req)

	if !bytes.Contains(buf.Bytes(), []byte("request_id=")) {
		t.Fatalf("log output does not contain request_id: %q", buf.String())
	}
}

func TestLoggingDefaultStatus(t *testing.T) {
	t.Parallel()
	// Handler that does not call WriteHeader — status defaults to 200.
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {})

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	Logging(logger)(next).ServeHTTP(rr, req)

	if !bytes.Contains(buf.Bytes(), []byte("status=200")) {
		t.Fatalf("log output does not contain status=200: %q", buf.String())
	}
}
