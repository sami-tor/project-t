package auth

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/project-t/projectt/internal/repository"
)

// mockRoleRepo implements repository.RoleRepository for testing.
type mockRoleRepo struct {
	roles map[string]*repository.Role
}

func (m *mockRoleRepo) Create(_ context.Context, _ *repository.Role) error {
	return nil
}
func (m *mockRoleRepo) GetByID(_ context.Context, id string) (*repository.Role, error) {
	r, ok := m.roles[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	return r, nil
}
func (m *mockRoleRepo) GetByName(_ context.Context, _ string) (*repository.Role, error) {
	return nil, repository.ErrNotFound
}
func (m *mockRoleRepo) List(_ context.Context) ([]*repository.Role, error) {
	return nil, nil
}

// mockBindingRepo implements repository.RoleBindingRepository for testing.
type mockBindingRepo struct {
	bindings []*repository.RoleBinding
}

func (m *mockBindingRepo) Create(_ context.Context, _ *repository.RoleBinding) error {
	return nil
}
func (m *mockBindingRepo) Delete(_ context.Context, _, _, _ string) error { return nil }
func (m *mockBindingRepo) ListByUser(_ context.Context, userID string) ([]*repository.RoleBinding, error) {
	var result []*repository.RoleBinding
	for _, b := range m.bindings {
		if b.UserID == userID {
			result = append(result, b)
		}
	}
	return result, nil
}
func (m *mockBindingRepo) ListByTenant(_ context.Context, _ string) ([]*repository.RoleBinding, error) {
	return nil, nil
}

func TestRBACLoader_LoadRolesForUser(t *testing.T) {
	t.Parallel()

	perms, _ := json.Marshal([]string{"ioc:read", "ioc:enrich"})
	roleRepo := &mockRoleRepo{
		roles: map[string]*repository.Role{
			"role-analyst": {ID: "role-analyst", Name: "analyst", Permissions: perms},
		},
	}
	bindingRepo := &mockBindingRepo{
		bindings: []*repository.RoleBinding{
			{UserID: "user-1", RoleID: "role-analyst", TenantID: "tenant-1"},
			{UserID: "user-1", RoleID: "role-unknown", TenantID: "tenant-1"},
			{UserID: "user-1", RoleID: "role-analyst", TenantID: "tenant-other"},
		},
	}

	loader := NewRBACLoader(roleRepo, bindingRepo)
	roles, permissions, err := loader.LoadRolesForUser(context.Background(), "user-1", "tenant-1")
	if err != nil {
		t.Fatalf("LoadRolesForUser() error = %v", err)
	}

	if len(roles) != 2 {
		t.Errorf("roles len = %d, want 2", len(roles))
	}
	if len(permissions) != 2 {
		t.Errorf("permissions len = %d, want 2", len(permissions))
	}
}

func TestRBACLoader_EnrichPrincipal(t *testing.T) {
	t.Parallel()

	perms, _ := json.Marshal([]string{"ioc:read"})
	roleRepo := &mockRoleRepo{
		roles: map[string]*repository.Role{
			"role-1": {ID: "role-1", Name: "analyst", Permissions: perms},
		},
	}
	bindingRepo := &mockBindingRepo{
		bindings: []*repository.RoleBinding{
			{UserID: "user-1", RoleID: "role-1", TenantID: "tenant-1"},
		},
	}

	loader := NewRBACLoader(roleRepo, bindingRepo)
	p := &Principal{
		UserID:      "user-1",
		TenantID:    "tenant-1",
		Permissions: []string{"export"}, // pre-existing permission
	}

	if err := loader.EnrichPrincipal(context.Background(), p); err != nil {
		t.Fatalf("EnrichPrincipal() error = %v", err)
	}

	if len(p.Roles) != 1 {
		t.Errorf("Roles len = %d, want 1", len(p.Roles))
	}
	// Should have "export" (pre-existing) + "ioc:read" (from role)
	if len(p.Permissions) != 2 {
		t.Errorf("Permissions len = %d, want 2", len(p.Permissions))
	}
}

func TestRBACLoader_EnrichPrincipal_NilPrincipal(t *testing.T) {
	t.Parallel()
	loader := NewRBACLoader(&mockRoleRepo{}, &mockBindingRepo{})
	if err := loader.EnrichPrincipal(context.Background(), nil); err != nil {
		t.Errorf("EnrichPrincipal(nil) error = %v, want nil", err)
	}
}

func TestRBACLoader_EnrichPrincipal_NoUserID(t *testing.T) {
	t.Parallel()
	loader := NewRBACLoader(&mockRoleRepo{}, &mockBindingRepo{})
	p := &Principal{TenantID: "tenant-1"}
	if err := loader.EnrichPrincipal(context.Background(), p); err != nil {
		t.Errorf("EnrichPrincipal(no user ID) error = %v, want nil", err)
	}
}

// Ensure mock repos satisfy interfaces.
var (
	_ repository.RoleRepository        = (*mockRoleRepo)(nil)
	_ repository.RoleBindingRepository = (*mockBindingRepo)(nil)
)

// Ensure errors import is used.
var _ = errors.Is
