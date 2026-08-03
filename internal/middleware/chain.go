package middleware

import "net/http"

// Middleware is a function that wraps an http.Handler, adding cross-cutting
// behaviour such as logging, recovery, or metrics.
type Middleware func(http.Handler) http.Handler

// Chain composes the given middlewares around the handler h. Middlewares are
// applied in order: the first middleware in the list becomes the outermost
// wrapper (its code runs first on the request path and last on the response
// path). When no middlewares are provided, h is returned unchanged.
//
// Example: Chain(h, A, B, C) produces A(B(C(h))), so a request flows through
// A → B → C → h, and the response flows back through h → C → B → A.
func Chain(h http.Handler, middlewares ...Middleware) http.Handler {
	for i := len(middlewares) - 1; i >= 0; i-- {
		h = middlewares[i](h)
	}
	return h
}
