package auth

import (
	"context"

	libctx "github.com/project-t/projectt/internal/context"
)

// PrincipalFromContext retrieves the *Principal stored in ctx by
// authentication middleware. It returns nil when no principal is set (i.e.
// the request was not authenticated or the middleware did not run).
//
// The principal is stored via libctx.WithPrincipal, which uses an unexported
// key type to avoid collisions. This helper performs the type assertion so
// callers do not need to import the context package's raw value API.
func PrincipalFromContext(ctx context.Context) *Principal {
	v := libctx.PrincipalValue(ctx)
	if v == nil {
		return nil
	}
	p, ok := v.(*Principal)
	if !ok {
		return nil
	}
	return p
}

// RequirePrincipal retrieves the *Principal from ctx and returns
// ErrUnauthorized if none is present. It is a convenience for handlers that
// require authentication.
func RequirePrincipal(ctx context.Context) (*Principal, error) {
	p := PrincipalFromContext(ctx)
	if p == nil {
		return nil, ErrUnauthorized
	}
	return p, nil
}

// HasPermission reports whether the principal holds the given permission.
// The admin:* permission is a wildcard that grants all permissions. A nil
// principal has no permissions.
func HasPermission(p *Principal, permission string) bool {
	if p == nil {
		return false
	}
	for _, perm := range p.Permissions {
		if perm == permission {
			return true
		}
		// admin:* is a wildcard that grants all permissions.
		if perm == "admin:*" {
			return true
		}
	}
	return false
}

// HasAnyPermission reports whether the principal holds at least one of the
// given permissions. The admin:* wildcard grants all. A nil principal has no
// permissions.
func HasAnyPermission(p *Principal, permissions ...string) bool {
	if p == nil {
		return false
	}
	for _, want := range permissions {
		if HasPermission(p, want) {
			return true
		}
	}
	return false
}

// HasAllPermissions reports whether the principal holds every one of the
// given permissions. The admin:* wildcard grants all. A nil principal has no
// permissions.
func HasAllPermissions(p *Principal, permissions ...string) bool {
	if p == nil {
		return false
	}
	for _, want := range permissions {
		if !HasPermission(p, want) {
			return false
		}
	}
	return true
}

// HasRole reports whether the principal holds the given role. A nil principal
// has no roles.
func HasRole(p *Principal, role string) bool {
	if p == nil {
		return false
	}
	for _, r := range p.Roles {
		if r == role {
			return true
		}
	}
	return false
}

// ContextWithPrincipal stores p in ctx and returns the resulting context.
// It is intended for use by authentication middleware.
func ContextWithPrincipal(ctx context.Context, p *Principal) context.Context {
	return libctx.WithPrincipal(ctx, p)
}
