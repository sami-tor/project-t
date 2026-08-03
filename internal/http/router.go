package httpserver

import (
	"net/http"
)

// Router is a thin wrapper around http.ServeMux that provides convenience
// methods for registering handlers by HTTP method. It uses Go 1.22+ pattern
// routing (e.g. "GET /users/{id}").
type Router struct {
	mux *http.ServeMux
}

// NewRouter creates a Router backed by a new http.ServeMux.
func NewRouter() *Router {
	return &Router{
		mux: http.NewServeMux(),
	}
}

// Handle registers a handler for the given HTTP method and pattern. The
// pattern follows Go 1.22+ ServeMux syntax: "METHOD /path/{param}". When
// method is empty, the pattern is registered without a method prefix (matching
// all methods).
func (r *Router) Handle(method, pattern string, handler http.HandlerFunc) {
	if method == "" {
		r.mux.HandleFunc(pattern, handler)
		return
	}
	r.mux.HandleFunc(method+" "+pattern, handler)
}

// Get registers a handler for GET requests matching the given pattern.
func (r *Router) Get(pattern string, handler http.HandlerFunc) {
	r.Handle(http.MethodGet, pattern, handler)
}

// Post registers a handler for POST requests matching the given pattern.
func (r *Router) Post(pattern string, handler http.HandlerFunc) {
	r.Handle(http.MethodPost, pattern, handler)
}

// Put registers a handler for PUT requests matching the given pattern.
func (r *Router) Put(pattern string, handler http.HandlerFunc) {
	r.Handle(http.MethodPut, pattern, handler)
}

// Delete registers a handler for DELETE requests matching the given pattern.
func (r *Router) Delete(pattern string, handler http.HandlerFunc) {
	r.Handle(http.MethodDelete, pattern, handler)
}

// Patch registers a handler for PATCH requests matching the given pattern.
func (r *Router) Patch(pattern string, handler http.HandlerFunc) {
	r.Handle(http.MethodPatch, pattern, handler)
}

// ServeHTTP dispatches the request to the registered handler that matches the
// request's method and path.
func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	r.mux.ServeHTTP(w, req)
}

// Mux returns the underlying *http.ServeMux for advanced registration or
// inspection.
func (r *Router) Mux() *http.ServeMux {
	return r.mux
}
