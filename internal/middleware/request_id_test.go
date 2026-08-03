package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/context"
)

func TestRequestIDFromHeader(t *testing.T) {
	t.Parallel()
	var capturedID string
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		capturedID = context.RequestID(r.Context())
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set(constants.HeaderRequestID, "test-id-123")
	RequestID()(next).ServeHTTP(rr, req)

	if capturedID != "test-id-123" {
		t.Fatalf("request ID in context = %q, want %q", capturedID, "test-id-123")
	}
	if got := rr.Header().Get(constants.HeaderRequestID); got != "test-id-123" {
		t.Fatalf("X-Request-ID header = %q, want %q", got, "test-id-123")
	}
}

func TestRequestIDGenerated(t *testing.T) {
	t.Parallel()
	var capturedID string
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		capturedID = context.RequestID(r.Context())
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	RequestID()(next).ServeHTTP(rr, req)

	if capturedID == "" {
		t.Fatal("request ID in context is empty, want a generated UUID")
	}
	if got := rr.Header().Get(constants.HeaderRequestID); got != capturedID {
		t.Fatalf("X-Request-ID header = %q, want %q (should match context)", got, capturedID)
	}
}

func TestRequestIDHeaderSet(t *testing.T) {
	t.Parallel()
	next := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	RequestID()(next).ServeHTTP(rr, req)

	if got := rr.Header().Get(constants.HeaderRequestID); got == "" {
		t.Fatal("X-Request-ID header is empty, want non-empty")
	}
}

func TestRequestIDContextSet(t *testing.T) {
	t.Parallel()
	var ctxHasID bool
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		ctxHasID = context.RequestID(r.Context()) != ""
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	RequestID()(next).ServeHTTP(rr, req)

	if !ctxHasID {
		t.Fatal("request context does not have request ID, want it set")
	}
}

func TestRequestIDEmptyHeaderGeneratesNew(t *testing.T) {
	t.Parallel()
	var capturedID string
	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		capturedID = context.RequestID(r.Context())
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	req.Header.Set(constants.HeaderRequestID, "")
	RequestID()(next).ServeHTTP(rr, req)

	if capturedID == "" {
		t.Fatal("request ID is empty, want a generated UUID when header is empty")
	}
}

func TestRequestIDUniqueAcrossRequests(t *testing.T) {
	t.Parallel()
	ids := make(map[string]bool)

	next := http.HandlerFunc(func(_ http.ResponseWriter, r *http.Request) {
		id := context.RequestID(r.Context())
		ids[id] = true
	})

	for i := 0; i < 10; i++ {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
		RequestID()(next).ServeHTTP(rr, req)
	}

	if len(ids) != 10 {
		t.Fatalf("got %d unique request IDs, want 10", len(ids))
	}
}
