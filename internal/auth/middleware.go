package auth

import (
	"context"
	"log/slog"
	"net/http"

	libctx "github.com/project-t/projectt/internal/context"
	"github.com/project-t/projectt/internal/middleware"
	"github.com/project-t/projectt/internal/response"
)

// Authentication returns a middleware.Middleware that authenticates each
// request using the given Authenticator. On success, the Principal is stored
// in the request context for downstream handlers and authorization. On
// failure, a 401 Unauthorized response is written.
//
// The authenticator may be a *JWTAuthenticator (HS256, for testing),
// *RS256Authenticator (RS256 via JWKS, for production), or
// *APIKeyAuthenticator.
func Authentication(authenticator Authenticator) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, err := authenticator.Authenticate(r.Context(), r)
			if err != nil {
				response.WriteError(w, ErrUnauthorized)
				return
			}
			// Propagate the principal to downstream handlers.
			ctx := ContextWithPrincipal(r.Context(), p)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// AuthenticationWithAudit is like Authentication but also emits audit events
// for both successful and failed authentication attempts.
func AuthenticationWithAudit(authenticator Authenticator, auditLogger AuditLogger) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p, err := authenticator.Authenticate(r.Context(), r)
			if err != nil {
				// Emit audit event for failed auth.
				if auditLogger != nil {
					event := NewAuditEvent(
						AuditAuthFailure,
						"",
						libctx.TenantID(r.Context()),
						libctx.RequestID(r.Context()),
						libctx.TraceID(r.Context()),
						"authenticate",
						r.URL.Path,
						"failure",
					)
					event.Reason = err.Error()
					_ = auditLogger.Log(r.Context(), &event)
				}
				response.WriteError(w, ErrUnauthorized)
				return
			}

			// Emit audit event for successful auth.
			if auditLogger != nil {
				event := NewAuditEvent(
					AuditAuthSuccess,
					p.UserID,
					p.TenantID,
					libctx.RequestID(r.Context()),
					libctx.TraceID(r.Context()),
					"authenticate",
					r.URL.Path,
					"success",
				)
				event.Metadata = map[string]any{
					"auth_method": p.AuthMethod,
				}
				_ = auditLogger.Log(r.Context(), &event)
			}

			ctx := ContextWithPrincipal(r.Context(), p)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// Authorization returns a middleware.Middleware that authorizes each
// request using the given OPAClient. The principal must have been set in
// the context by Authentication middleware. On denial, a 403 Forbidden
// response is written.
//
// The action and resource are derived from the request: action is the
// required permission (e.g. "ioc:read"), and resource is the request path.
// Callers can override these by providing a custom ActionResolver.
func Authorization(opa OPAClient, action string) middleware.Middleware {
	return AuthorizationWithResolver(opa, defaultActionResolver(action))
}

// ActionResolver derives the authorization action and resource from the
// request. This allows callers to map URL paths to permissions.
type ActionResolver func(r *http.Request) (action, resource string)

// AuthorizationWithResolver is like Authorization but uses a custom
// ActionResolver to determine the action and resource for each request.
func AuthorizationWithResolver(opa OPAClient, resolver ActionResolver) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFromContext(r.Context())
			if p == nil {
				response.WriteError(w, ErrUnauthorized)
				return
			}

			action, resource := resolver(r)
			input := AuthorizationInput{
				Principal: p,
				Action:    action,
				Resource:  resource,
				Context: map[string]any{
					"method": r.Method,
					"path":   r.URL.Path,
				},
			}

			allowed, err := opa.IsAllowed(r.Context(), input)
			if err != nil {
				// Log the error but continue with the decision (which may
				// be a fallback decision from the OPA client).
				slog.Warn("opa authorization error", "error", err, "action", action, "resource", resource)
			}

			if !allowed {
				response.WriteError(w, ErrForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// AuthorizationWithAudit is like Authorization but also emits audit events
// for authorization decisions.
func AuthorizationWithAudit(opa OPAClient, action string, auditLogger AuditLogger) middleware.Middleware {
	resolver := defaultActionResolver(action)
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFromContext(r.Context())
			if p == nil {
				response.WriteError(w, ErrUnauthorized)
				return
			}

			action, resource := resolver(r)
			input := AuthorizationInput{
				Principal: p,
				Action:    action,
				Resource:  resource,
				Context: map[string]any{
					"method": r.Method,
					"path":   r.URL.Path,
				},
			}

			allowed, err := opa.IsAllowed(r.Context(), input)
			if err != nil {
				slog.Warn("opa authorization error", "error", err, "action", action, "resource", resource)
			}

			eventType := AuditAuthzAllow
			result := "success"
			if !allowed {
				eventType = AuditAuthzDeny
				result = "denied"
			}

			if auditLogger != nil {
				event := NewAuditEvent(
					eventType,
					p.UserID,
					p.TenantID,
					libctx.RequestID(r.Context()),
					libctx.TraceID(r.Context()),
					action,
					resource,
					result,
				)
				_ = auditLogger.Log(r.Context(), &event)
			}

			if !allowed {
				response.WriteError(w, ErrForbidden)
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// RequirePermission returns a middleware.Middleware that checks whether the
// principal has the given permission using the simple RBAC check (no OPA).
// This is a lightweight alternative to the full OPA-based authorization and
// is suitable for simple cases. For ABAC or contextual rules, use
// Authorization with an OPAClient.
func RequirePermission(permission string) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFromContext(r.Context())
			if p == nil {
				response.WriteError(w, ErrUnauthorized)
				return
			}
			if !HasPermission(p, permission) {
				response.WriteError(w, ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// RequirePermissionWithModel is like RequirePermission but uses the RBAC
// model to expand role-based permissions.
func RequirePermissionWithModel(model *RBACModel, permission string) middleware.Middleware {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			p := PrincipalFromContext(r.Context())
			if p == nil {
				response.WriteError(w, ErrUnauthorized)
				return
			}
			if !HasPermissionWithModel(model, p, permission) {
				response.WriteError(w, ErrForbidden)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// defaultActionResolver returns an ActionResolver that uses the given action
// for all requests and the request path as the resource.
func defaultActionResolver(action string) ActionResolver {
	return func(r *http.Request) (string, string) {
		return action, r.URL.Path
	}
}

// EnsurePrincipal is a helper for handlers that need the principal from the
// context. It returns the principal and a boolean indicating whether it was
// found. When not found, it has already written a 401 response.
func EnsurePrincipal(w http.ResponseWriter, r *http.Request) (*Principal, bool) {
	p := PrincipalFromContext(r.Context())
	if p == nil {
		response.WriteError(w, ErrUnauthorized)
		return nil, false
	}
	return p, true
}

// EnsureContext is a helper that returns the request context with the
// principal set, for use in tests.
func EnsureContext(ctx context.Context, p *Principal) context.Context {
	return ContextWithPrincipal(ctx, p)
}
