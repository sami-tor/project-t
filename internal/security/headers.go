package security

import (
	"net/http"
	"strconv"
	"strings"
)

// SecurityHeaders holds the configuration for HTTP security headers. When
// fields are left zero-valued, the corresponding header is omitted from
// responses. Use DefaultSecurityHeaders for production-safe values.
type SecurityHeaders struct {
	ContentSecurityPolicy string
	HSTSMaxAge            int
	HSTSIncludeSubdomains bool
	HSTSPreload           bool
	XContentTypeOptions   string
	XFrameOptions         string
	ReferrerPolicy        string
}

// DefaultSecurityHeaders returns a SecurityHeaders configuration with
// production-safe defaults:
//
//   - Content-Security-Policy: default-src 'self'
//   - Strict-Transport-Security: max-age=31536000; includeSubDomains; preload
//   - X-Content-Type-Options: nosniff
//   - X-Frame-Options: DENY
//   - Referrer-Policy: strict-origin-when-cross-origin
func DefaultSecurityHeaders() SecurityHeaders {
	return SecurityHeaders{
		ContentSecurityPolicy: "default-src 'self'",
		HSTSMaxAge:            31536000,
		HSTSIncludeSubdomains: true,
		HSTSPreload:           true,
		XContentTypeOptions:   "nosniff",
		XFrameOptions:         "DENY",
		ReferrerPolicy:        "strict-origin-when-cross-origin",
	}
}

// SetHeaders writes the configured security headers to the provided
// ResponseWriter. Headers with zero values are skipped.
func (sh *SecurityHeaders) SetHeaders(w http.ResponseWriter) {
	h := w.Header()

	if sh.ContentSecurityPolicy != "" {
		h.Set("Content-Security-Policy", sh.ContentSecurityPolicy)
	}

	if hsts := sh.formatHSTS(); hsts != "" {
		h.Set("Strict-Transport-Security", hsts)
	}

	if sh.XContentTypeOptions != "" {
		h.Set("X-Content-Type-Options", sh.XContentTypeOptions)
	}

	if sh.XFrameOptions != "" {
		h.Set("X-Frame-Options", sh.XFrameOptions)
	}

	if sh.ReferrerPolicy != "" {
		h.Set("Referrer-Policy", sh.ReferrerPolicy)
	}
}

// Apply returns an http.Handler middleware that sets the configured security
// headers on every response before delegating to the next handler.
func (sh *SecurityHeaders) Apply(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		sh.SetHeaders(w)
		h.ServeHTTP(w, r)
	})
}

// formatHSTS builds the Strict-Transport-Security header value from the
// SecurityHeaders configuration. It is exported for testing convenience via
// SetHeaders, but not called directly by callers.
func (sh *SecurityHeaders) formatHSTS() string {
	if sh.HSTSMaxAge <= 0 {
		return ""
	}
	parts := []string{"max-age=" + strconv.Itoa(sh.HSTSMaxAge)}
	if sh.HSTSIncludeSubdomains {
		parts = append(parts, "includeSubDomains")
	}
	if sh.HSTSPreload {
		parts = append(parts, "preload")
	}
	return strings.Join(parts, "; ")
}
