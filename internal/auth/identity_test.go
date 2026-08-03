package auth

import (
	"context"
	"testing"
)

func TestPrincipalFromContext(t *testing.T) {
	t.Parallel()

	t.Run("with principal", func(t *testing.T) {
		t.Parallel()
		p := &Principal{UserID: "user-1", TenantID: "tenant-1"}
		ctx := ContextWithPrincipal(context.Background(), p)
		got := PrincipalFromContext(ctx)
		if got == nil {
			t.Fatal("PrincipalFromContext returned nil")
		}
		if got.UserID != "user-1" {
			t.Errorf("UserID = %q, want %q", got.UserID, "user-1")
		}
	})

	t.Run("without principal", func(t *testing.T) {
		t.Parallel()
		got := PrincipalFromContext(context.Background())
		if got != nil {
			t.Fatalf("PrincipalFromContext returned %v, want nil", got)
		}
	})
}

func TestRequirePrincipal(t *testing.T) {
	t.Parallel()

	t.Run("with principal", func(t *testing.T) {
		t.Parallel()
		p := &Principal{UserID: "user-1"}
		ctx := ContextWithPrincipal(context.Background(), p)
		got, err := RequirePrincipal(ctx)
		if err != nil {
			t.Fatalf("RequirePrincipal() error = %v", err)
		}
		if got == nil || got.UserID != "user-1" {
			t.Fatalf("got = %v, want UserID=user-1", got)
		}
	})

	t.Run("without principal", func(t *testing.T) {
		t.Parallel()
		_, err := RequirePrincipal(context.Background())
		if err == nil {
			t.Fatal("RequirePrincipal() error = nil, want error")
		}
	})
}

func TestHasPermission(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name       string
		principal  *Principal
		permission string
		want       bool
	}{
		{
			name:       "exact match",
			principal:  &Principal{Permissions: []string{"ioc:read"}},
			permission: "ioc:read",
			want:       true,
		},
		{
			name:       "admin wildcard",
			principal:  &Principal{Permissions: []string{"admin:*"}},
			permission: "ioc:read",
			want:       true,
		},
		{
			name:       "no match",
			principal:  &Principal{Permissions: []string{"ioc:read"}},
			permission: "ioc:enrich",
			want:       false,
		},
		{
			name:       "nil principal",
			principal:  nil,
			permission: "ioc:read",
			want:       false,
		},
		{
			name:       "empty permissions",
			principal:  &Principal{Permissions: nil},
			permission: "ioc:read",
			want:       false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := HasPermission(tc.principal, tc.permission)
			if got != tc.want {
				t.Errorf("HasPermission() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHasAnyPermission(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		principal   *Principal
		permissions []string
		want        bool
	}{
		{
			name:        "has one of many",
			principal:   &Principal{Permissions: []string{"ioc:read"}},
			permissions: []string{"ioc:enrich", "ioc:read"},
			want:        true,
		},
		{
			name:        "has none",
			principal:   &Principal{Permissions: []string{"ioc:read"}},
			permissions: []string{"ioc:enrich", "provider:manage"},
			want:        false,
		},
		{
			name:        "admin wildcard",
			principal:   &Principal{Permissions: []string{"admin:*"}},
			permissions: []string{"ioc:enrich"},
			want:        true,
		},
		{
			name:        "nil principal",
			principal:   nil,
			permissions: []string{"ioc:read"},
			want:        false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := HasAnyPermission(tc.principal, tc.permissions...)
			if got != tc.want {
				t.Errorf("HasAnyPermission() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHasAllPermissions(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		principal   *Principal
		permissions []string
		want        bool
	}{
		{
			name:        "has all",
			principal:   &Principal{Permissions: []string{"ioc:read", "ioc:enrich"}},
			permissions: []string{"ioc:read", "ioc:enrich"},
			want:        true,
		},
		{
			name:        "missing one",
			principal:   &Principal{Permissions: []string{"ioc:read"}},
			permissions: []string{"ioc:read", "ioc:enrich"},
			want:        false,
		},
		{
			name:        "admin wildcard grants all",
			principal:   &Principal{Permissions: []string{"admin:*"}},
			permissions: []string{"ioc:read", "ioc:enrich", "provider:manage"},
			want:        true,
		},
		{
			name:        "nil principal",
			principal:   nil,
			permissions: []string{"ioc:read"},
			want:        false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := HasAllPermissions(tc.principal, tc.permissions...)
			if got != tc.want {
				t.Errorf("HasAllPermissions() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestHasRole(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		principal *Principal
		role      string
		want      bool
	}{
		{name: "has role", principal: &Principal{Roles: []string{"analyst"}}, role: "analyst", want: true},
		{name: "no role", principal: &Principal{Roles: []string{"analyst"}}, role: "admin", want: false},
		{name: "nil principal", principal: nil, role: "analyst", want: false},
		{name: "empty roles", principal: &Principal{Roles: nil}, role: "analyst", want: false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := HasRole(tc.principal, tc.role)
			if got != tc.want {
				t.Errorf("HasRole() = %v, want %v", got, tc.want)
			}
		})
	}
}
