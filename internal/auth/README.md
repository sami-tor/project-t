# internal/auth

Authentication and authorization primitives for Project-T services.

## Purpose

Provides authentication (JWT RS256 via JWKS, JWT HS256 for testing, API keys),
authorization (OPA/Rego sidecar client, RBAC model), OAuth2 PKCE flow support,
JTI revocation checking, and tamper-evident audit logging.

## Architecture

Layer 3 package — depends on `internal/constants`, `internal/context`,
`internal/errors`, `internal/middleware`, and `internal/response`. No
higher-layer dependencies.

## Components

### Authentication

- **RS256Authenticator** — Production JWT verifier (RS256) via JWKS. Validates
  signature, issuer, audience, expiry, and JTI revocation.
- **JWTAuthenticator** — HS256 JWT verifier for testing and development.
- **APIKeyAuthenticator** — API key verifier (Argon2id hash verification wired
  in Phase 3b).

### JWKS & OIDC

- **JWKSClient** — Fetches and caches JWKS with TTL-based refresh and key
  rotation support.
- **OIDCClient** — Fetches OIDC discovery document (RFC 8414) and provides
  helpers for JWKS and OAuth2 URLs.

### OAuth2 PKCE

- **GeneratePKCEVerifier** / **PKCEVerifier.Challenge** — PKCE code verifier
  and challenge generation (S256 method, RFC 7636).
- **OAuth2Config.AuthorizationURL** / **ExchangeCode** — Authorization code
  flow with PKCE.

### Revocation

- **RevocationChecker** interface — JTI revocation check (Redis-backed impl
  in Phase 3b).
- **InMemoryRevocationChecker** — In-memory implementation for testing.

### Authorization

- **OPAClient** interface — OPA/Rego sidecar client.
- **HTTPOPAClient** — HTTP-based OPA client with fail-closed/fail-open per
  docs §4.2.
- **DefaultDenyOPAClient** — Default-deny implementation (docs §13.1).
- **RBACModel** — Role-based access control with role inheritance and
  admin:* wildcard (docs §13.2).

### Middleware

- **Authentication** / **AuthenticationWithAudit** — AuthN middleware.
- **Authorization** / **AuthorizationWithAudit** — AuthZ middleware via OPA.
- **RequirePermission** / **RequirePermissionWithModel** — Simple RBAC
  permission check middleware.

### Audit

- **AuditLogger** interface — Tamper-evident audit logging with hash chain
  (docs §13.8). Full persistence in Phase 16.
- **InMemoryAuditLogger** — In-memory implementation with hash chain
  verification.

## Usage

### RS256 JWT Authentication

```go
import "github.com/project-t/projectt/internal/auth"

jwksClient := auth.NewJWKSClient("https://idp.example.com/jwks", 15*time.Minute)
revoker := auth.NewInMemoryRevocationChecker()

authn := auth.NewRS256Authenticator(auth.RS256Config{
    KeyProvider:       jwksClient,
    RevocationChecker: revoker,
    Issuer:            "https://idp.example.com",
    Audience:          "projectt-gateway",
})
```

### Middleware Chain

```go
import (
    "github.com/project-t/projectt/internal/auth"
    "github.com/project-t/projectt/internal/middleware"
)

handler := middleware.Chain(
    myHandler,
    middleware.RequestID(),
    middleware.Logging(logger),
    auth.Authentication(authn),
    auth.Authorization(opaClient, "ioc:read"),
)
```

### RBAC

```go
model := auth.DefaultRBACModel()
p := &auth.Principal{Roles: []string{"analyst"}}
if auth.HasPermissionWithModel(model, p, "ioc:read") {
    // allowed
}
```

## JWT Format (RS256)

Tokens use the compact serialization `header.payload.signature`:

- Header: `{"alg":"RS256","typ":"JWT","kid":"<key-id>"}`
- Payload: registered claims (`iss`, `aud`, `sub`, `iat`, `exp`, `jti`) plus
  `tenant_id`, `roles`, and `permissions`.
- Signature: RSASSA-PKCS1-v1_5 over `header.payload` using SHA-256.

Validation checks the algorithm, signature, issuer, audience, expiry, and
JTI revocation.
