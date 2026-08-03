package auth

import (
	"github.com/project-t/projectt/internal/constants"
)

// RBACRole defines a role and the permissions it grants. Roles are the
// building block of the RBAC model per docs §13.2: "roles → permissions;
// bindings → user/tenant/scope".
type RBACRole struct {
	// Name is the unique role name (e.g. "analyst", "admin", "service").
	Name string
	// Permissions is the set of permission names granted by this role.
	Permissions []string
	// Inherits is the list of role names this role inherits from. The
	// inheritance is transitive: if role A inherits from B and B inherits
	// from C, A has all permissions from B and C.
	Inherits []string
}

// RBACModel is a role-based access control model that maps role names to
// RBACRole definitions. It supports role inheritance (hierarchy) and
// wildcard permissions (admin:*). It is safe for concurrent read access
// after construction.
type RBACModel struct {
	roles map[string]*RBACRole
}

// NewRBACModel creates an RBACModel from the given role definitions.
// Duplicate role names use the last definition.
func NewRBACModel(roles ...RBACRole) *RBACModel {
	m := &RBACModel{
		roles: make(map[string]*RBACRole, len(roles)),
	}
	for i := range roles {
		r := roles[i]
		m.roles[r.Name] = &r
	}
	return m
}

// DefaultRBACModel returns the default RBAC model per docs §13.2. It defines
// the standard roles and their permissions:
//
//   - admin: all permissions (admin:* wildcard)
//   - analyst: ioc:read, ioc:enrich, export
//   - operator: ioc:read, provider:manage
//   - auditor: ioc:read, audit:read
//   - service: ioc:read, ioc:enrich (for service-to-service callers)
func DefaultRBACModel() *RBACModel {
	return NewRBACModel(
		RBACRole{
			Name:        "admin",
			Permissions: []string{constants.PermissionAdminAll},
		},
		RBACRole{
			Name:        "analyst",
			Permissions: []string{constants.PermissionIOCRead, constants.PermissionIOCEnrich, constants.PermissionExport},
		},
		RBACRole{
			Name:        "operator",
			Permissions: []string{constants.PermissionIOCRead, constants.PermissionProviderManage},
		},
		RBACRole{
			Name:        "auditor",
			Permissions: []string{constants.PermissionIOCRead, constants.PermissionAuditRead},
		},
		RBACRole{
			Name:        "service",
			Permissions: []string{constants.PermissionIOCRead, constants.PermissionIOCEnrich},
		},
	)
}

// PermissionsForRole returns the effective set of permissions for the given
// role, including inherited permissions. Unknown roles return an empty
// slice. The admin:* wildcard is included as-is; callers should use
// HasPermission to check it.
func (m *RBACModel) PermissionsForRole(roleName string) []string {
	seen := make(map[string]bool)
	var result []string
	m.collectPermissions(roleName, seen, &result)
	return result
}

// collectPermissions recursively collects permissions from the role and its
// inherited roles, avoiding cycles.
func (m *RBACModel) collectPermissions(roleName string, seen map[string]bool, result *[]string) {
	if seen[roleName] {
		return // cycle protection
	}
	seen[roleName] = true

	role, ok := m.roles[roleName]
	if !ok {
		return
	}

	for _, perm := range role.Permissions {
		if !containsString(*result, perm) {
			*result = append(*result, perm)
		}
	}

	for _, inherited := range role.Inherits {
		m.collectPermissions(inherited, seen, result)
	}
}

// PermissionsForPrincipal returns the effective set of permissions for the
// given principal, expanding role-based permissions from the RBAC model and
// merging with any directly granted permissions. The admin:* wildcard is
// included as-is.
func (m *RBACModel) PermissionsForPrincipal(p *Principal) []string {
	if p == nil {
		return nil
	}

	seen := make(map[string]bool)
	var result []string

	// Add directly granted permissions.
	for _, perm := range p.Permissions {
		if !seen[perm] {
			seen[perm] = true
			result = append(result, perm)
		}
	}

	// Expand role-based permissions.
	for _, roleName := range p.Roles {
		for _, perm := range m.PermissionsForRole(roleName) {
			if !seen[perm] {
				seen[perm] = true
				result = append(result, perm)
			}
		}
	}

	return result
}

// HasPermissionWithModel reports whether the principal has the given
// permission, considering both directly granted permissions and role-based
// permissions from the RBAC model. The admin:* wildcard grants all.
func HasPermissionWithModel(m *RBACModel, p *Principal, permission string) bool {
	if p == nil {
		return false
	}

	// Check directly granted permissions first (fast path).
	if HasPermission(p, permission) {
		return true
	}

	// Expand roles via the model.
	allPerms := m.PermissionsForPrincipal(p)
	for _, perm := range allPerms {
		if perm == permission || perm == constants.PermissionAdminAll {
			return true
		}
	}
	return false
}

// containsString reports whether s contains v.
func containsString(s []string, v string) bool {
	for _, item := range s {
		if item == v {
			return true
		}
	}
	return false
}
