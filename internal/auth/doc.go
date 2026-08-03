// Package auth provides authentication and authorization primitives for
// Project-T services.
//
// # Authentication
//
// It defines a Principal type representing an authenticated caller and an
// Authenticator interface that extracts and validates credentials from an
// HTTP request. Three implementations are provided:
//
//   - JWTAuthenticator validates HMAC-SHA-256 (HS256) signed JSON Web Tokens.
//     Intended for testing and development.
//   - RS256Authenticator validates RSA-SHA-256 (RS256) signed JSON Web Tokens
//     using a KeyProvider (typically JWKSClient) to fetch the issuer's public
//     keys. This is the production authenticator per docs §12.3.
//   - APIKeyAuthenticator validates API keys carried in the X-API-Key header
//     against a pre-registered set of hashed keys.
//
// # JWKS and OIDC
//
// JWKSClient fetches and caches a JWKS (JSON Web Key Set) document from an
// OIDC issuer's well-known endpoint, with TTL-based cache refresh and support
// for key rotation. OIDCClient fetches the OIDC discovery document
// (RFC 8414) and provides helpers to construct JWKS and OAuth2 URLs.
//
// # OAuth2 PKCE
//
// The oauth2.go file implements the OAuth2 PKCE (Proof Key for Code Exchange,
// RFC 7636) authorization code flow for user authentication via an OIDC IdP
// per docs §13.2.
//
// # Revocation
//
// RevocationChecker is an interface for checking whether a JWT ID (jti) has
// been revoked. The Redis-backed implementation is stubbed behind this
// interface in Phase 3a; the full implementation is wired in Phase 3b.
//
// # Authorization
//
// OPAClient is the interface for the OPA/Rego authorization sidecar client.
// HTTPOPAClient makes HTTP calls to the OPA REST API with fail-closed/fail-open
// behaviour per docs §4.2. DefaultDenyOPAClient is the fail-closed
// implementation used when no OPA sidecar is configured (docs §13.1).
//
// RBACModel implements the role-based access control model per docs §13.2:
// roles → permissions, with role inheritance (hierarchy) and the admin:*
// wildcard.
//
// # Middleware
//
// Authentication and Authorization middleware functions integrate with the
// internal/middleware chain. The middleware chain order per docs §4.2 is:
// TLS → request ID → access log → authN → authZ (OPA) → rate limit → size
// limit → validation → routing → timeout → response.
//
// # Audit
//
// AuditLogger is the interface for tamper-evident audit logging per docs
// §13.8. Events carry request_id, trace_id, actor, and tenant_id for
// correlation, and are chained via SHA-256 hashes for tamper detection.
//
// # Architecture
//
// This is a Layer 3 package that depends on internal/constants, internal/context,
// internal/errors, internal/middleware, and internal/response. It must not
// import any higher-layer package.
package auth
