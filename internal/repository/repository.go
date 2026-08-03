package repository

import (
	"context"
	"time"
)

// TenantRepository provides access to tenant storage.
type TenantRepository interface {
	Create(ctx context.Context, tenant *Tenant) error
	GetByID(ctx context.Context, id string) (*Tenant, error)
	GetBySlug(ctx context.Context, slug string) (*Tenant, error)
	Update(ctx context.Context, tenant *Tenant) error
	SoftDelete(ctx context.Context, id string) error
	List(ctx context.Context, limit, offset int) ([]*Tenant, error)
}

// UserRepository provides access to user storage.
type UserRepository interface {
	Create(ctx context.Context, user *User) error
	GetByID(ctx context.Context, id string) (*User, error)
	GetByEmail(ctx context.Context, tenantID, email string) (*User, error)
	Update(ctx context.Context, user *User) error
	UpdateLastLogin(ctx context.Context, id string, at time.Time) error
	ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*User, error)
}

// RoleRepository provides access to role storage.
type RoleRepository interface {
	Create(ctx context.Context, role *Role) error
	GetByID(ctx context.Context, id string) (*Role, error)
	GetByName(ctx context.Context, name string) (*Role, error)
	List(ctx context.Context) ([]*Role, error)
}

// RoleBindingRepository provides access to role binding storage.
type RoleBindingRepository interface {
	Create(ctx context.Context, binding *RoleBinding) error
	Delete(ctx context.Context, userID, roleID, tenantID string) error
	ListByUser(ctx context.Context, userID string) ([]*RoleBinding, error)
	ListByTenant(ctx context.Context, tenantID string) ([]*RoleBinding, error)
}

// APIKeyRepository provides access to API key storage.
// Key hashes are stored as Argon2id per docs §11.2.4.
type APIKeyRepository interface {
	Create(ctx context.Context, key *APIKey) error
	GetByHash(ctx context.Context, keyHash string) (*APIKey, error)
	GetByID(ctx context.Context, id string) (*APIKey, error)
	UpdateLastUsed(ctx context.Context, id string, at time.Time) error
	Revoke(ctx context.Context, id string, at time.Time) error
	ListByTenant(ctx context.Context, tenantID string) ([]*APIKey, error)
}

// IOCRepository provides access to IOC storage.
type IOCRepository interface {
	Upsert(ctx context.Context, ioc *IOC) error
	GetByID(ctx context.Context, id string) (*IOC, error)
	GetByTypeValue(ctx context.Context, tenantID, iocType, value string) (*IOC, error)
	UpdateScores(ctx context.Context, id string, threat, confidence, reputation, evidence int, verdict string) error
	ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*IOC, error)
	ListByVerdict(ctx context.Context, tenantID, verdict string, limit, offset int) ([]*IOC, error)
}

// EvidenceRepository provides access to evidence storage.
type EvidenceRepository interface {
	Create(ctx context.Context, evidence *Evidence) error
	GetByIOC(ctx context.Context, iocID string, limit, offset int) ([]*Evidence, error)
	ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*Evidence, error)
}

// EntityRepository provides access to entity storage.
type EntityRepository interface {
	Upsert(ctx context.Context, entity *Entity) error
	GetByID(ctx context.Context, id string) (*Entity, error)
	GetByKindValue(ctx context.Context, tenantID, kind, value string) (*Entity, error)
	ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*Entity, error)
}

// EdgeRepository provides access to edge storage.
type EdgeRepository interface {
	Create(ctx context.Context, edge *Edge) error
	GetByID(ctx context.Context, id string) (*Edge, error)
	ListFromEntity(ctx context.Context, tenantID, kind, value string, limit, offset int) ([]*Edge, error)
	ListToEntity(ctx context.Context, tenantID, kind, value string, limit, offset int) ([]*Edge, error)
}

// AuditEventRepository provides access to audit event storage.
// Events are append-only per docs §11.8.
type AuditEventRepository interface {
	Append(ctx context.Context, event *AuditEvent) error
	ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*AuditEvent, error)
	ListByAction(ctx context.Context, action string, limit, offset int) ([]*AuditEvent, error)
}

// JobRepository provides access to job storage.
type JobRepository interface {
	Create(ctx context.Context, job *Job) error
	GetByID(ctx context.Context, id string) (*Job, error)
	UpdateStatus(ctx context.Context, id, status string) error
	UpdateProgress(ctx context.Context, id string, completed, failed int) error
	ListByTenant(ctx context.Context, tenantID string, limit, offset int) ([]*Job, error)
}

// AIConclusionRepository provides access to AI conclusion storage.
type AIConclusionRepository interface {
	Create(ctx context.Context, conclusion *AIConclusion) error
	GetByIOC(ctx context.Context, iocID string, limit, offset int) ([]*AIConclusion, error)
}

// FeedbackRepository provides access to feedback storage.
type FeedbackRepository interface {
	Create(ctx context.Context, feedback *Feedback) error
	GetByIOC(ctx context.Context, iocID string, limit, offset int) ([]*Feedback, error)
}

// ConfigRepository provides access to config storage.
type ConfigRepository interface {
	Get(ctx context.Context, tenantID, key string) (*Config, error)
	Set(ctx context.Context, cfg *Config) error
	ListByTenant(ctx context.Context, tenantID string) ([]*Config, error)
}

// PolicyRepository provides access to policy storage.
type PolicyRepository interface {
	Get(ctx context.Context, id string) (*Policy, error)
	Upsert(ctx context.Context, policy *Policy) error
	ListByTenant(ctx context.Context, tenantID string) ([]*Policy, error)
}
