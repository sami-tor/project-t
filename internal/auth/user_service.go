package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"

	"github.com/project-t/projectt/internal/repository"
)

// UserService provides operations for managing users: creation, retrieval,
// and updates. It wraps the UserRepository with business logic.
type UserService struct {
	userRepo repository.UserRepository
}

// NewUserService creates a UserService from a UserRepository.
func NewUserService(userRepo repository.UserRepository) *UserService {
	return &UserService{userRepo: userRepo}
}

// CreateUser creates a new user record in the database.
func (s *UserService) CreateUser(ctx context.Context, tenantID, email, displayName string, metadata []byte) (*repository.User, error) {
	now := time.Now()
	user := &repository.User{
		ID:          uuid.NewString(),
		TenantID:    tenantID,
		Email:       email,
		DisplayName: displayName,
		Status:      "active",
		CreatedAt:   now,
		Metadata:    metadata,
	}
	if err := s.userRepo.Create(ctx, user); err != nil {
		return nil, fmt.Errorf("auth: create user: %w", err)
	}
	return user, nil
}

// GetUser retrieves a user by ID.
func (s *UserService) GetUser(ctx context.Context, id string) (*repository.User, error) {
	user, err := s.userRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("auth: get user: %w", err)
	}
	return user, nil
}

// GetUserByEmail retrieves a user by email within a tenant.
func (s *UserService) GetUserByEmail(ctx context.Context, tenantID, email string) (*repository.User, error) {
	user, err := s.userRepo.GetByEmail(ctx, tenantID, email)
	if err != nil {
		return nil, fmt.Errorf("auth: get user by email: %w", err)
	}
	return user, nil
}

// UpdateLastLogin updates the user's last login timestamp.
func (s *UserService) UpdateLastLogin(ctx context.Context, id string) error {
	if err := s.userRepo.UpdateLastLogin(ctx, id, time.Now()); err != nil {
		return fmt.Errorf("auth: update last login: %w", err)
	}
	return nil
}

// RoleService provides operations for managing roles.
type RoleService struct {
	roleRepo repository.RoleRepository
}

// NewRoleService creates a RoleService from a RoleRepository.
func NewRoleService(roleRepo repository.RoleRepository) *RoleService {
	return &RoleService{roleRepo: roleRepo}
}

// CreateRole creates a new role with the given permissions.
func (s *RoleService) CreateRole(ctx context.Context, name string, permissions []string, system bool) (*repository.Role, error) {
	permsJSON, err := json.Marshal(permissions)
	if err != nil {
		return nil, fmt.Errorf("auth: marshal permissions: %w", err)
	}
	role := &repository.Role{
		ID:          uuid.NewString(),
		Name:        name,
		Permissions: permsJSON,
		System:      system,
		CreatedAt:   time.Now(),
	}
	if err := s.roleRepo.Create(ctx, role); err != nil {
		return nil, fmt.Errorf("auth: create role: %w", err)
	}
	return role, nil
}

// GetRole retrieves a role by ID.
func (s *RoleService) GetRole(ctx context.Context, id string) (*repository.Role, error) {
	role, err := s.roleRepo.GetByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("auth: get role: %w", err)
	}
	return role, nil
}

// GetRoleByName retrieves a role by name.
func (s *RoleService) GetRoleByName(ctx context.Context, name string) (*repository.Role, error) {
	role, err := s.roleRepo.GetByName(ctx, name)
	if err != nil {
		return nil, fmt.Errorf("auth: get role by name: %w", err)
	}
	return role, nil
}

// RoleBindingService provides operations for managing role bindings.
type RoleBindingService struct {
	bindingRepo repository.RoleBindingRepository
}

// NewRoleBindingService creates a RoleBindingService from a RoleBindingRepository.
func NewRoleBindingService(bindingRepo repository.RoleBindingRepository) *RoleBindingService {
	return &RoleBindingService{bindingRepo: bindingRepo}
}

// BindRole binds a user to a role within a tenant with an optional scope.
func (s *RoleBindingService) BindRole(ctx context.Context, userID, roleID, tenantID string, scope []byte) error {
	binding := &repository.RoleBinding{
		UserID:    userID,
		RoleID:    roleID,
		TenantID:  tenantID,
		Scope:     scope,
		CreatedAt: time.Now(),
	}
	if err := s.bindingRepo.Create(ctx, binding); err != nil {
		return fmt.Errorf("auth: bind role: %w", err)
	}
	return nil
}

// UnbindRole removes a role binding.
func (s *RoleBindingService) UnbindRole(ctx context.Context, userID, roleID, tenantID string) error {
	if err := s.bindingRepo.Delete(ctx, userID, roleID, tenantID); err != nil {
		return fmt.Errorf("auth: unbind role: %w", err)
	}
	return nil
}

// ListUserBindings returns all role bindings for a user.
func (s *RoleBindingService) ListUserBindings(ctx context.Context, userID string) ([]*repository.RoleBinding, error) {
	bindings, err := s.bindingRepo.ListByUser(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("auth: list user bindings: %w", err)
	}
	return bindings, nil
}
