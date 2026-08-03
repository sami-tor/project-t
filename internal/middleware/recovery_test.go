package middleware

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestRecoveryNoPanic(t *testing.T) {
	t.Parallel()
	called := false
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	Recovery(logger)(next).ServeHTTP(rr, req)

	if !called {
		t.Fatal("next handler was not called")
	}
	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
	if got := rr.Body.String(); got != "ok" {
		t.Fatalf("body = %q, want %q", got, "ok")
	}
}

func TestRecoveryPanic(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		panic("something went wrong")
	})

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	Recovery(logger)(next).ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", got, http.StatusInternalServerError)
	}
	if !bytes.Contains(buf.Bytes(), []byte("panic recovered")) {
		t.Fatalf("log output does not contain 'panic recovered': %q", buf.String())
	}
	if !bytes.Contains(buf.Bytes(), []byte("something went wrong")) {
		t.Fatalf("log output does not contain panic message: %q", buf.String())
	}
}

func TestRecoveryPanicWithNilLogger(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		panic("test panic")
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	Recovery(nil)(next).ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d (panic should still be recovered)", got, http.StatusInternalServerError)
	}
}

func TestRecoveryLogsStack(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		panic("with stack")
	})

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	Recovery(logger)(next).ServeHTTP(rr, req)

	if !bytes.Contains(buf.Bytes(), []byte("stack=")) {
		t.Fatalf("log output does not contain stack trace: %q", buf.String())
	}
}

func TestRecoveryLogsRequestDetails(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {
		panic("boom")
	})

	var buf bytes.Buffer
	logger := slog.New(slog.NewTextHandler(&buf, nil))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodDelete, "/items/42", http.NoBody)
	Recovery(logger)(next).ServeHTTP(rr, req)

	if !bytes.Contains(buf.Bytes(), []byte("method=DELETE")) {
		t.Fatalf("log output does not contain method: %q", buf.String())
	}
	if !bytes.Contains(buf.Bytes(), []byte("path=/items/42")) {
		t.Fatalf("log output does not contain path: %q", buf.String())
	}
}
