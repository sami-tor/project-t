package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/project-t/projectt/internal/constants"
	"github.com/project-t/projectt/internal/repository"
)

// TestEndToEndAuthFlow demonstrates the complete Phase 3b auth flow:
//  1. Create a user with a role binding in the DB (via mocks).
//  2. Create an API key via the API key service (Argon2id hashed).
//  3. Authenticate with the API key via the DB-backed authenticator.
//  4. Enrich the principal with RBAC roles/permissions from the DB.
//  5. Check authorization with the RBAC model.
//
// This test uses mock repositories (no real DB needed) to verify the
// wiring of all Phase 3b components.
func TestEndToEndAuthFlow(t *testing.T) {
	t.Parallel()

	// --- Setup: create mock repos ---
	apiKeyRepo := newMockAPIKeyRepo()
	roleRepo := &mockRoleRepo{
		roles: map[string]*repository.Role{
			"role-analyst": {ID: "role-analyst", Name: "analyst", Permissions: mustJSON([]string{constants.PermissionIOCRead, constants.PermissionIOCEnrich})},
		},
	}
	bindingRepo := &mockBindingRepo{
		bindings: []*repository.RoleBinding{},
	}

	// --- Step 1: Create an API key via the service ---
	keySvc := NewAPIKeyService(apiKeyRepo)
	keyResult, err := keySvc.Create(context.Background(), "tenant-1", "e2e-key", []string{constants.PermissionIOCRead}, nil)
	if err != nil {
		t.Fatalf("Step 1: Create API key: %v", err)
	}
	t.Logf("Step 1: Created API key %s (raw: %s...)", keyResult.ID, keyResult.RawKey[:12])

	// --- Step 2: Authenticate with the API key ---
	authenticator := NewDBAPIKeyAuthenticator(apiKeyRepo)
	req := newRequestWithAPIKey(keyResult.RawKey)
	principal, err := authenticator.Authenticate(context.Background(), req)
	if err != nil {
		t.Fatalf("Step 2: Authenticate: %v", err)
	}
	t.Logf("Step 2: Authenticated as tenant=%s, apiKey=%s, perms=%v", principal.TenantID, principal.APIKeyID, principal.Permissions)

	// --- Step 3: Check authorization with RBAC model ---
	rbacModel := DefaultRBACModel()
	if !HasPermissionWithModel(rbacModel, principal, constants.PermissionIOCRead) {
		t.Error("Step 3: principal should have ioc:read permission")
	}
	t.Logf("Step 3: Authorized for ioc:read")

	// --- Step 4: Simulate a user login with JWT and enrich with DB roles ---
	// Create a user and bind them to the analyst role.
	bindingRepo.bindings = append(bindingRepo.bindings, &repository.RoleBinding{
		UserID:    "user-1",
		RoleID:    "role-analyst",
		TenantID:  "tenant-1",
		CreatedAt: time.Now(),
	})

	jwtPrincipal := &Principal{
		UserID:     "user-1",
		TenantID:   "tenant-1",
		AuthMethod: constants.AuthMethodJWT,
		JTI:        "jti-test-1",
	}

	loader := NewRBACLoader(roleRepo, bindingRepo)
	if err := loader.EnrichPrincipal(context.Background(), jwtPrincipal); err != nil {
		t.Fatalf("Step 4: EnrichPrincipal: %v", err)
	}
	t.Logf("Step 4: Enriched JWT principal with roles=%v, perms=%v", jwtPrincipal.Roles, jwtPrincipal.Permissions)

	// --- Step 5: Check JWT principal authorization ---
	if !HasPermissionWithModel(rbacModel, jwtPrincipal, constants.PermissionIOCRead) {
		t.Error("Step 5: JWT principal should have ioc:read permission")
	}
	if !HasPermissionWithModel(rbacModel, jwtPrincipal, constants.PermissionIOCEnrich) {
		t.Error("Step 5: JWT principal should have ioc:enrich permission (from analyst role)")
	}
	t.Logf("Step 5: JWT principal authorized for ioc:read and ioc:enrich")

	// --- Step 6: Verify API key revocation ---
	if err := keySvc.Revoke(context.Background(), keyResult.ID); err != nil {
		t.Fatalf("Step 6: Revoke: %v", err)
	}
	_, err = authenticator.Authenticate(context.Background(), newRequestWithAPIKey(keyResult.RawKey))
	if err == nil {
		t.Error("Step 6: Authenticate after revoke should fail")
	}
	t.Logf("Step 6: Revoked key correctly rejected")
}

// mustJSON marshals v to JSON or panics on error.
func mustJSON(v any) []byte {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}

// Ensure http/httptest imports are used.
var _ = httptest.NewRequest
var _ = http.MethodGet
