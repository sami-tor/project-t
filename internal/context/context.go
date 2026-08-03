package context

import (
	"context"
)

// ctxKey is an unexported type used for all context keys in this package.
// Using an unexported type prevents collisions with keys defined elsewhere.
type ctxKey string

// Context key constants.
const (
	keyTraceID       ctxKey = "trace-id"
	keyRequestID     ctxKey = "request-id"
	keyTenantID      ctxKey = "tenant-id"
	keyUserID        ctxKey = "user-id"
	keyAPIKey        ctxKey = "api-key"
	keyServiceSlug   ctxKey = "service-slug"
	keyCorrelationID ctxKey = "correlation-id"
)

// WithTraceID returns a copy of ctx with the trace ID associated with
// keyTraceID.
func WithTraceID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyTraceID, id)
}

// TraceID returns the trace ID from ctx, or "" if none is set.
func TraceID(ctx context.Context) string {
	v, _ := ctx.Value(keyTraceID).(string)
	return v
}

// WithRequestID returns a copy of ctx with the request ID associated with
// keyRequestID.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyRequestID, id)
}

// RequestID returns the request ID from ctx, or "" if none is set.
func RequestID(ctx context.Context) string {
	v, _ := ctx.Value(keyRequestID).(string)
	return v
}

// WithTenantID returns a copy of ctx with the tenant ID associated with
// keyTenantID.
func WithTenantID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyTenantID, id)
}

// TenantID returns the tenant ID from ctx, or "" if none is set.
func TenantID(ctx context.Context) string {
	v, _ := ctx.Value(keyTenantID).(string)
	return v
}

// WithUserID returns a copy of ctx with the user ID associated with
// keyUserID.
func WithUserID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyUserID, id)
}

// UserID returns the user ID from ctx, or "" if none is set.
func UserID(ctx context.Context) string {
	v, _ := ctx.Value(keyUserID).(string)
	return v
}

// WithAPIKey returns a copy of ctx with the API key associated with
// keyAPIKey.
func WithAPIKey(ctx context.Context, key string) context.Context {
	return context.WithValue(ctx, keyAPIKey, key)
}

// APIKey returns the API key from ctx, or "" if none is set.
func APIKey(ctx context.Context) string {
	v, _ := ctx.Value(keyAPIKey).(string)
	return v
}

// WithCorrelationID returns a copy of ctx with the correlation ID associated
// with keyCorrelationID.
func WithCorrelationID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, keyCorrelationID, id)
}

// CorrelationID returns the correlation ID from ctx, or "" if none is set.
func CorrelationID(ctx context.Context) string {
	v, _ := ctx.Value(keyCorrelationID).(string)
	return v
}

// WithServiceSlug returns a copy of ctx with the service slug associated with
// keyServiceSlug.
func WithServiceSlug(ctx context.Context, slug string) context.Context {
	return context.WithValue(ctx, keyServiceSlug, slug)
}

// ServiceSlug returns the service slug from ctx, or "" if none is set.
func ServiceSlug(ctx context.Context) string {
	v, _ := ctx.Value(keyServiceSlug).(string)
	return v
}

// keyPrincipal is the context key for the authenticated *auth.Principal.
// We use an unexported struct type to avoid collisions and to keep the
// Principal import out of the public context API. The value stored is
// always *auth.Principal; callers should use the auth package's
// PrincipalFromContext helper to retrieve it in a type-safe way.
type principalKey struct{}

// WithPrincipal returns a copy of ctx with the given principal stored. It is
// intended for use by authentication middleware to propagate the authenticated
// identity to downstream handlers. A nil principal clears any previously set
// value.
func WithPrincipal(ctx context.Context, p any) context.Context {
	if p == nil {
		return context.WithValue(ctx, principalKey{}, nil)
	}
	return context.WithValue(ctx, principalKey{}, p)
}

// PrincipalValue returns the raw principal value stored in ctx, or nil if
// none is set. Callers should prefer the typed auth.PrincipalFromContext
// helper, which performs the type assertion and returns a typed pointer.
func PrincipalValue(ctx context.Context) any {
	return ctx.Value(principalKey{})
}
