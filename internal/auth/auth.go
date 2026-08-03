package auth

import (
	"context"
	"net/http"

	"github.com/project-t/projectt/internal/errors"
)

// ErrUnauthorized is returned when a request carries no valid credentials.
// Callers may test for it with errors.Is.
var ErrUnauthorized = errors.New(errors.CodeUnauthorized, "auth: unauthorized")

// ErrForbidden is returned when an authenticated principal lacks the
// permissions required for an operation. Callers may test for it with
// errors.Is.
var ErrForbidden = errors.New(errors.CodeForbidden, "auth: forbidden")

// Principal represents an authenticated caller. It carries the identity
// attributes needed by downstream authorization and audit logic.
type Principal struct {
	// UserID is the stable identifier of the user. It may be empty for
	// service-to-service callers authenticated solely by API key.
	UserID string
	// TenantID is the tenant the caller belongs to. It may be empty for
	// platform-level service accounts.
	TenantID string
	// Roles is the set of role names granted to the caller.
	Roles []string
	// Permissions is the set of permission names granted to the caller.
	Permissions []string
	// APIKeyID is the identifier of the API key used to authenticate, when
	// applicable. It is empty for JWT-authenticated callers.
	APIKeyID string
	// AuthMethod records how the caller was authenticated (jwt, api_key,
	// oauth2, mtls). Used for audit logging and metrics.
	AuthMethod string
	// JTI is the JWT ID when the caller was authenticated via JWT. It is
	// empty for API key or mTLS callers. Used for revocation tracking.
	JTI string
	// Issuer is the token issuer (iss claim) when authenticated via JWT or
	// OAuth2. Empty for API key callers.
	Issuer string
	// Audience is the intended audience (aud claim) when authenticated via
	// JWT or OAuth2. Empty for API key callers.
	Audience string
	// ExpiresAt is the Unix timestamp at which the credential expires. Zero
	// means no expiry (e.g. long-lived API keys without expiration).
	ExpiresAt int64
}

// Authenticator extracts and validates credentials from an HTTP request and
// returns the authenticated Principal on success.
type Authenticator interface {
	// Authenticate validates the credentials carried by r and returns the
	// authenticated Principal. It returns ErrUnauthorized (or a wrapping
	// error) when the request is not authenticated.
	Authenticate(ctx context.Context, r *http.Request) (*Principal, error)
}

// Compile-time interface checks.
var (
	_ Authenticator = (*JWTAuthenticator)(nil)
	_ Authenticator = (*RS256Authenticator)(nil)
	_ Authenticator = (*APIKeyAuthenticator)(nil)
)
