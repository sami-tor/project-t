package auth

import (
	"testing"

	"github.com/project-t/projectt/internal/constants"
)

func TestDefaultRBACModel(t *testing.T) {
	t.Parallel()
	m := DefaultRBACModel()

	tests := []struct {
		role       string
		permission string
		want       bool
	}{
		{"admin", constants.PermissionIOCRead, true},
		{"admin", constants.PermissionAdminAll, true},
		{"admin", "anything", true},
		{"analyst", constants.PermissionIOCRead, true},
		{"analyst", constants.PermissionIOCEnrich, true},
		{"analyst", constants.PermissionExport, true},
		{"analyst", constants.PermissionProviderManage, false},
		{"operator", constants.PermissionIOCRead, true},
		{"operator", constants.PermissionProviderManage, true},
		{"operator", constants.PermissionIOCEnrich, false},
		{"auditor", constants.PermissionAuditRead, true},
		{"auditor", constants.PermissionIOCRead, true},
		{"auditor", constants.PermissionIOCEnrich, false},
		{"service", constants.PermissionIOCRead, true},
		{"service", constants.PermissionIOCEnrich, true},
		{"service", constants.PermissionAuditRead, false},
		{"unknown", constants.PermissionIOCRead, false},
	}

	for _, tc := range tests {
		t.Run(tc.role+"/"+tc.permission, func(t *testing.T) {
			t.Parallel()
			perms := m.PermissionsForRole(tc.role)
			got := false
			for _, p := range perms {
				if p == tc.permission || p == constants.PermissionAdminAll {
					got = true
					break
				}
			}
			if got != tc.want {
				t.Errorf("PermissionsForRole(%q) = %v, want %v for %q", tc.role, perms, tc.want, tc.permission)
			}
		})
	}
}

func TestRBACModelRoleInheritance(t *testing.T) {
	t.Parallel()
	m := NewRBACModel(
		RBACRole{
			Name:        "base",
			Permissions: []string{"ioc:read"},
		},
		RBACRole{
			Name:        "super",
			Permissions: []string{"ioc:enrich"},
			Inherits:    []string{"base"},
		},
	)

	// "super" should inherit "ioc:read" from "base".
	perms := m.PermissionsForRole("super")
	if !containsString(perms, "ioc:read") {
		t.Errorf("super role should inherit ioc:read, got %v", perms)
	}
	if !containsString(perms, "ioc:enrich") {
		t.Errorf("super role should have ioc:enrich, got %v", perms)
	}
}

func TestRBACModelCycleProtection(t *testing.T) {
	t.Parallel()
	m := NewRBACModel(
		RBACRole{
			Name:        "a",
			Permissions: []string{"perm:a"},
			Inherits:    []string{"b"},
		},
		RBACRole{
			Name:        "b",
			Permissions: []string{"perm:b"},
			Inherits:    []string{"a"},
		},
	)

	// Should not infinite loop.
	perms := m.PermissionsForRole("a")
	if !containsString(perms, "perm:a") {
		t.Errorf("role a should have perm:a, got %v", perms)
	}
	if !containsString(perms, "perm:b") {
		t.Errorf("role a should inherit perm:b, got %v", perms)
	}
}

func TestPermissionsForPrincipal(t *testing.T) {
	t.Parallel()
	m := DefaultRBACModel()

	p := &Principal{
		Roles:       []string{"analyst"},
		Permissions: []string{"custom:perm"},
	}

	perms := m.PermissionsForPrincipal(p)
	// Should have custom:perm (direct) + ioc:read, ioc:enrich, export (from analyst role).
	expected := []string{"custom:perm", "ioc:read", "ioc:enrich", "export"}
	for _, e := range expected {
		if !containsString(perms, e) {
			t.Errorf("PermissionsForPrincipal missing %q, got %v", e, perms)
		}
	}
}

func TestPermissionsForPrincipalNil(t *testing.T) {
	t.Parallel()
	m := DefaultRBACModel()
	if perms := m.PermissionsForPrincipal(nil); perms != nil {
		t.Errorf("PermissionsForPrincipal(nil) = %v, want nil", perms)
	}
}

func TestHasPermissionWithModel(t *testing.T) {
	t.Parallel()
	m := DefaultRBACModel()

	tests := []struct {
		name       string
		principal  *Principal
		permission string
		want       bool
	}{
		{
			name:       "role-based permission",
			principal:  &Principal{Roles: []string{"analyst"}},
			permission: "ioc:read",
			want:       true,
		},
		{
			name:       "direct permission",
			principal:  &Principal{Permissions: []string{"custom:perm"}},
			permission: "custom:perm",
			want:       true,
		},
		{
			name:       "admin role wildcard",
			principal:  &Principal{Roles: []string{"admin"}},
			permission: "anything",
			want:       true,
		},
		{
			name:       "no permission",
			principal:  &Principal{Roles: []string{"auditor"}},
			permission: "ioc:enrich",
			want:       false,
		},
		{
			name:       "nil principal",
			principal:  nil,
			permission: "ioc:read",
			want:       false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := HasPermissionWithModel(m, tc.principal, tc.permission)
			if got != tc.want {
				t.Errorf("HasPermissionWithModel() = %v, want %v", got, tc.want)
			}
		})
	}
}
