package middleware

import (
	"github.com/project-t/projectt/internal/security"
)

// SecurityHeaders returns a Middleware that applies the given security headers
// configuration by delegating to security.SecurityHeaders.Apply.
func SecurityHeaders(cfg *security.SecurityHeaders) Middleware {
	return cfg.Apply
}
