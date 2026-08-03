package httpserver

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// stubHandler returns a handler that writes the given status and body.
func stubHandler(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(status)
		_, _ = io.WriteString(w, body)
	}
}

func TestNewRouter(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	if r == nil {
		t.Fatal("NewRouter() = nil, want non-nil")
	}
	if r.Mux() == nil {
		t.Fatal("Mux() = nil, want non-nil")
	}
}

func TestRouterMethods(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		register   func(r *Router)
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{
			name:       "GET",
			register:   func(r *Router) { r.Get("/items", stubHandler(http.StatusOK, "get")) },
			method:     http.MethodGet,
			path:       "/items",
			wantStatus: http.StatusOK,
			wantBody:   "get",
		},
		{
			name:       "POST",
			register:   func(r *Router) { r.Post("/items", stubHandler(http.StatusCreated, "post")) },
			method:     http.MethodPost,
			path:       "/items",
			wantStatus: http.StatusCreated,
			wantBody:   "post",
		},
		{
			name:       "PUT",
			register:   func(r *Router) { r.Put("/items/{id}", stubHandler(http.StatusOK, "put")) },
			method:     http.MethodPut,
			path:       "/items/42",
			wantStatus: http.StatusOK,
			wantBody:   "put",
		},
		{
			name:       "DELETE",
			register:   func(r *Router) { r.Delete("/items/{id}", stubHandler(http.StatusNoContent, "")) },
			method:     http.MethodDelete,
			path:       "/items/42",
			wantStatus: http.StatusNoContent,
			wantBody:   "",
		},
		{
			name:       "PATCH",
			register:   func(r *Router) { r.Patch("/items/{id}", stubHandler(http.StatusOK, "patch")) },
			method:     http.MethodPatch,
			path:       "/items/42",
			wantStatus: http.StatusOK,
			wantBody:   "patch",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			r := NewRouter()
			tc.register(r)

			rr := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, http.NoBody)
			r.ServeHTTP(rr, req)

			if got := rr.Code; got != tc.wantStatus {
				t.Fatalf("status = %d, want %d", got, tc.wantStatus)
			}
			if got := rr.Body.String(); got != tc.wantBody {
				t.Fatalf("body = %q, want %q", got, tc.wantBody)
			}
		})
	}
}

func TestRouterHandleEmptyMethod(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	r.Handle("", "/all", stubHandler(http.StatusOK, "all"))

	// Should match any method.
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut} {
		rr := httptest.NewRecorder()
		req := httptest.NewRequest(method, "/all", http.NoBody)
		r.ServeHTTP(rr, req)
		if got := rr.Code; got != http.StatusOK {
			t.Fatalf("method %s: status = %d, want %d", method, got, http.StatusOK)
		}
	}
}

func TestRouterPatternMatching(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	r.Get("/users/{id}", func(w http.ResponseWriter, req *http.Request) {
		id := req.PathValue("id")
		w.WriteHeader(http.StatusOK)
		_, _ = io.WriteString(w, id)
	})

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/users/abc-123", http.NoBody)
	r.ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
	if got := rr.Body.String(); got != "abc-123" {
		t.Fatalf("body = %q, want %q", got, "abc-123")
	}
}

func TestRouterMethodNotAllowed(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	r.Get("/items", stubHandler(http.StatusOK, "get"))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/items", http.NoBody)
	r.ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", got, http.StatusMethodNotAllowed)
	}
}

func TestRouterNotFound(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	r.Get("/items", stubHandler(http.StatusOK, "get"))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/nonexistent", http.NoBody)
	r.ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", got, http.StatusNotFound)
	}
}

func TestRouterServeHTTP(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	r.Get("/health", stubHandler(http.StatusOK, "healthy"))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/health", http.NoBody)
	r.ServeHTTP(rr, req)

	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
}

func TestRouterMux(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	if r.Mux() == nil {
		t.Fatal("Mux() = nil, want non-nil")
	}
}

func TestRouterMultipleRoutes(t *testing.T) {
	t.Parallel()
	r := NewRouter()
	r.Get("/users", stubHandler(http.StatusOK, "list users"))
	r.Post("/users", stubHandler(http.StatusCreated, "create user"))
	r.Get("/users/{id}", stubHandler(http.StatusOK, "get user"))

	tests := []struct {
		name       string
		method     string
		path       string
		wantStatus int
		wantBody   string
	}{
		{"list users", http.MethodGet, "/users", http.StatusOK, "list users"},
		{"create user", http.MethodPost, "/users", http.StatusCreated, "create user"},
		{"get user", http.MethodGet, "/users/99", http.StatusOK, "get user"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			rr := httptest.NewRecorder()
			req := httptest.NewRequest(tc.method, tc.path, http.NoBody)
			r.ServeHTTP(rr, req)
			if got := rr.Code; got != tc.wantStatus {
				t.Fatalf("status = %d, want %d", got, tc.wantStatus)
			}
			if got := rr.Body.String(); got != tc.wantBody {
				t.Fatalf("body = %q, want %q", got, tc.wantBody)
			}
		})
	}
}
