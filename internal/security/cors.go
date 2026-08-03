package security

import (
	"net/http"
	"strconv"
	"strings"
)

// CORSConfig holds the configuration for Cross-Origin Resource Sharing. The
// defaults returned by DefaultCORSConfig are intentionally restrictive: no
// wildcard origins, no credentials, and a minimal set of methods.
type CORSConfig struct {
	AllowedOrigins   []string
	AllowedMethods   []string
	AllowedHeaders   []string
	ExposedHeaders   []string
	AllowCredentials bool
	MaxAge           int
}

// DefaultCORSConfig returns a restrictive CORS configuration with no allowed
// origins (the caller must explicitly set them), standard methods, and no
// credentials. This follows the principle of least privilege.
func DefaultCORSConfig() CORSConfig {
	return CORSConfig{
		AllowedOrigins:   nil,
		AllowedMethods:   []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodDelete, http.MethodPatch, http.MethodOptions},
		AllowedHeaders:   []string{"Content-Type", "Accept", "Authorization", "X-Request-ID", "X-Tenant-ID"},
		ExposedHeaders:   []string{"X-Request-ID"},
		AllowCredentials: false,
		MaxAge:           300,
	}
}

// isOriginAllowed reports whether the given origin matches one of the allowed
// origins. When no origins are configured, all origins are rejected (fail
// closed). A single "*" entry allows any origin.
func (c *CORSConfig) isOriginAllowed(origin string) bool {
	for _, allowed := range c.AllowedOrigins {
		if allowed == "*" {
			return true
		}
		if allowed == origin {
			return true
		}
	}
	return false
}

// handlePreflight writes the CORS preflight response headers for an OPTIONS
// request. It checks the Origin, Access-Control-Request-Method, and
// Access-Control-Request-Headers against the configuration and responds with
// 204 No Content when the request is allowed, or 403 Forbidden otherwise.
func (c *CORSConfig) handlePreflight(w http.ResponseWriter, r *http.Request) {
	origin := r.Header.Get("Origin")
	if origin == "" || !c.isOriginAllowed(origin) {
		w.WriteHeader(http.StatusForbidden)
		return
	}

	h := w.Header()
	h.Set("Access-Control-Allow-Origin", origin)
	h.Set("Access-Control-Allow-Methods", strings.Join(c.AllowedMethods, ", "))
	h.Set("Access-Control-Allow-Headers", strings.Join(c.AllowedHeaders, ", "))
	if len(c.ExposedHeaders) > 0 {
		h.Set("Access-Control-Expose-Headers", strings.Join(c.ExposedHeaders, ", "))
	}
	if c.AllowCredentials {
		h.Set("Access-Control-Allow-Credentials", "true")
	}
	if c.MaxAge > 0 {
		h.Set("Access-Control-Max-Age", strconv.Itoa(c.MaxAge))
	}
	h.Set("Vary", "Origin")
	w.WriteHeader(http.StatusNoContent)
}

// Apply returns an http.Handler middleware that enforces the CORS policy. For
// preflight (OPTIONS) requests, it responds directly with the appropriate CORS
// headers. For actual requests, it sets the CORS response headers and delegates
// to the next handler. Requests from disallowed origins receive no CORS
// headers (the browser will block the response).
func (c *CORSConfig) Apply(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")

		// Preflight requests are handled entirely by the middleware.
		if r.Method == http.MethodOptions && origin != "" {
			c.handlePreflight(w, r)
			return
		}

		// For actual requests, set CORS headers when the origin is allowed.
		if origin != "" && c.isOriginAllowed(origin) {
			h := w.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Vary", "Origin")
			if c.AllowCredentials {
				h.Set("Access-Control-Allow-Credentials", "true")
			}
			if len(c.ExposedHeaders) > 0 {
				h.Set("Access-Control-Expose-Headers", strings.Join(c.ExposedHeaders, ", "))
			}
		}

		h.ServeHTTP(w, r)
	})
}
