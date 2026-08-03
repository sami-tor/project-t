// Package security provides HTTP security middleware for Project-T services,
// including security headers (CSP, HSTS, X-Content-Type-Options, etc.) and
// CORS (Cross-Origin Resource Sharing) configuration.
//
// The defaults are intentionally restrictive: no wildcard origins, no
// credentials by default, and strict content security and transport policies.
//
// Architecture: this is a Layer 2 package that depends on the standard library
// and the internal constants package. It must not import any higher-layer
// package.
package security
