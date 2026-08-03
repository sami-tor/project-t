package auth

import (
	"context"
	"encoding/json"

	"github.com/project-t/projectt/internal/repository"
)

// RBACLoader loads RBAC data (roles, bindings, permissions) from the
// database. It is used to populate a Principal with roles and permissions
// based on the user's role bindings in the database.
type RBACLoader struct {
	roleRepo    repository.RoleRepository
	bindingRepo repository.RoleBindingRepository
}

// NewRBACLoader creates an RBACLoader from the given repositories.
func NewRBACLoader(roleRepo repository.RoleRepository, bindingRepo repository.RoleBindingRepository) *RBACLoader {
	return &RBACLoader{
		roleRepo:    roleRepo,
		bindingRepo: bindingRepo,
	}
}

// LoadRolesForUser loads the role names and permissions for the given user
// from the database. It returns a slice of role names and a slice of
// permission names (expanded from the roles' permission sets).
//
// The user's tenant_id is used to filter role bindings. The roles themselves
// are global (not tenant-scoped) per docs §11.7.
func (l *RBACLoader) LoadRolesForUser(ctx context.Context, userID, tenantID string) (roles, permissions []string, err error) {
	bindings, err := l.bindingRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, nil, err
	}

	permSet := make(map[string]bool)
	for _, b := range bindings {
		// Only include bindings for the user's tenant.
		if b.TenantID != tenantID {
			continue
		}
		roles = append(roles, b.RoleID)

		// Load the role to get its permissions.
		role, err := l.roleRepo.GetByID(ctx, b.RoleID)
		if err != nil {
			continue // skip missing roles
		}

		// Parse permissions from JSONB.
		var rolePerms []string
		if role.Permissions != nil {
			if jsonErr := json.Unmarshal(role.Permissions, &rolePerms); jsonErr == nil {
				for _, p := range rolePerms {
					if !permSet[p] {
						permSet[p] = true
						permissions = append(permissions, p)
					}
				}
			}
		}

		// Parse scope from binding for additional permissions.
		var scopePerms []string
		if b.Scope != nil {
			if jsonErr := json.Unmarshal(b.Scope, &scopePerms); jsonErr == nil {
				for _, p := range scopePerms {
					if !permSet[p] {
						permSet[p] = true
						permissions = append(permissions, p)
					}
				}
			}
		}
	}

	return roles, permissions, nil
}

// EnrichPrincipal loads the user's roles and permissions from the database
// and populates the Principal's Roles and Permissions fields. If the
// Principal already has permissions (e.g., from API key scopes), they are
// merged with the DB-loaded permissions.
func (l *RBACLoader) EnrichPrincipal(ctx context.Context, p *Principal) error {
	if p == nil || p.UserID == "" {
		return nil
	}

	roles, perms, err := l.LoadRolesForUser(ctx, p.UserID, p.TenantID)
	if err != nil {
		return err
	}

	// Merge roles.
	p.Roles = append(p.Roles, roles...)

	// Merge permissions (dedup).
	permSet := make(map[string]bool)
	for _, perm := range p.Permissions {
		permSet[perm] = true
	}
	for _, perm := range perms {
		if !permSet[perm] {
			permSet[perm] = true
			p.Permissions = append(p.Permissions, perm)
		}
	}

	return nil
}
