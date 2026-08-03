package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

// orderMiddleware returns a Middleware that appends name to the order slice
// before calling the next handler. It is used to verify the execution order of
// chained middlewares.
func orderMiddleware(order *[]string, name string) Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			*order = append(*order, name+"-before")
			next.ServeHTTP(w, r)
			*order = append(*order, name+"-after")
		})
	}
}

func TestChainEmpty(t *testing.T) {
	t.Parallel()
	called := false
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		called = true
		w.WriteHeader(http.StatusOK)
	})

	chained := Chain(h)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	chained.ServeHTTP(rr, req)

	if !called {
		t.Fatal("handler was not called")
	}
	if got := rr.Code; got != http.StatusOK {
		t.Fatalf("status = %d, want %d", got, http.StatusOK)
	}
}

func TestChainOrder(t *testing.T) {
	t.Parallel()
	var order []string

	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		order = append(order, "handler")
		w.WriteHeader(http.StatusOK)
	})

	// Chain(h, A, B, C) → A(B(C(h)))
	// Request path: A-before → B-before → C-before → handler
	// Response path: handler → C-after → B-after → A-after
	chained := Chain(h,
		orderMiddleware(&order, "A"),
		orderMiddleware(&order, "B"),
		orderMiddleware(&order, "C"),
	)

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	chained.ServeHTTP(rr, req)

	want := []string{
		"A-before", "B-before", "C-before",
		"handler",
		"C-after", "B-after", "A-after",
	}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i, v := range want {
		if order[i] != v {
			t.Fatalf("order[%d] = %q, want %q (full order: %v)", i, order[i], v, order)
		}
	}
}

func TestChainSingleMiddleware(t *testing.T) {
	t.Parallel()
	var order []string

	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		order = append(order, "handler")
		w.WriteHeader(http.StatusOK)
	})

	chained := Chain(h, orderMiddleware(&order, "X"))

	rr := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", http.NoBody)
	chained.ServeHTTP(rr, req)

	want := []string{"X-before", "handler", "X-after"}
	if len(order) != len(want) {
		t.Fatalf("order = %v, want %v", order, want)
	}
	for i, v := range want {
		if order[i] != v {
			t.Fatalf("order[%d] = %q, want %q", i, order[i], v)
		}
	}
}

func TestChainReturnsHandler(t *testing.T) {
	t.Parallel()
	h := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})

	chained := Chain(h, orderMiddleware(&[]string{}, "A"))
	if chained == nil {
		t.Fatal("Chain() = nil, want non-nil")
	}
}
