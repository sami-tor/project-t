# internal/security

HTTP security middleware for Project-T services.

## Purpose

Provides two middleware components that harden HTTP responses:

### Security Headers

- `SecurityHeaders` struct holds CSP, HSTS, X-Content-Type-Options,
  X-Frame-Options, and Referrer-Policy configuration.
- `DefaultSecurityHeaders` returns production-safe defaults.
- `SetHeaders` writes the configured headers to a `ResponseWriter`.
- `Apply` returns an `http.Handler` middleware that sets headers on every
  response.

### CORS

- `CORSConfig` holds allowed origins, methods, headers, exposed headers,
  credentials flag, and max age.
- `DefaultCORSConfig` returns a restrictive configuration (no wildcard origins,
  no credentials).
- `Apply` returns an `http.Handler` middleware that handles preflight (OPTIONS)
  requests and sets CORS headers on actual requests from allowed origins.

## Architecture

Layer 2 package — depends on the standard library. No higher-layer
dependencies.

## Usage

```go
import (
    "net/http"

    "github.com/project-t/projectt/internal/security"
)

// Security headers
sh := security.DefaultSecurityHeaders()
handler := sh.Apply(myHandler)

// CORS
cors := security.DefaultCORSConfig()
cors.AllowedOrigins = []string{"https://app.example.com"}
handler = cors.Apply(handler)
```
