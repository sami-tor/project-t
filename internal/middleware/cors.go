package middleware

import (
	"github.com/project-t/projectt/internal/security"
)

// CORS returns a Middleware that applies the given CORS configuration by
// delegating to security.CORSConfig.Apply.
func CORS(cfg *security.CORSConfig) Middleware {
	return cfg.Apply
}
