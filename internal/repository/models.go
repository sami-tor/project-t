package repository

import (
	"time"
)

// Tenant represents a row in the tenants table.
// Per docs §11.2.1.
type Tenant struct {
	ID        string
	Slug      string
	Name      string
	Plan      string
	Settings  []byte // JSONB
	CreatedAt time.Time
	DeletedAt *time.Time
}

// User represents a row in the users table.
// Per docs §11.2.2.
type User struct {
	ID          string
	TenantID    string
	Email       string
	DisplayName string
	Status      string
	CreatedAt   time.Time
	LastLoginAt *time.Time
	Metadata    []byte // JSONB
}

// Role represents a row in the roles table.
// Per docs §11.2.3.
type Role struct {
	ID          string
	Name        string
	Permissions []byte // JSONB array of permission strings
	System      bool
	CreatedAt   time.Time
}

// RoleBinding represents a row in the role_bindings table.
// Per docs §11.2.3.
type RoleBinding struct {
	UserID    string
	RoleID    string
	TenantID  string
	Scope     []byte // JSONB
	CreatedAt time.Time
}

// APIKey represents a row in the api_keys table.
// Per docs §11.2.4. KeyHash is the SHA-256 lookup hash; the Argon2id PHC
// string is stored in Metadata.argon2_hash for secure verification.
type APIKey struct {
	ID         string
	TenantID   string
	Name       string
	KeyHash    string
	Scopes     []byte // JSONB array of scope strings
	CreatedAt  time.Time
	ExpiresAt  *time.Time
	LastUsedAt *time.Time
	RevokedAt  *time.Time
	Metadata   []byte // JSONB (stores argon2_hash for verification)
}

// IOC represents a row in the ioc table.
// Per docs §11.2.5.
type IOC struct {
	ID                string
	TenantID          string
	Type              string
	Value             string
	Raw               string
	FirstSeen         time.Time
	LastSeen          time.Time
	CurrentVerdict    string
	CurrentThreat     int
	CurrentConfidence int
	CurrentReputation int
	CurrentEvidence   int
	AISummary         string
	NeedsHumanReview  bool
	Metadata          []byte // JSONB
	UpdatedAt         time.Time
}

// Evidence represents a row in the evidence table.
// Per docs §11.2.6.
type Evidence struct {
	ID               string
	IOCID            string
	TenantID         string
	Provider         string
	ProviderVersion  string
	Field            string
	Value            []byte // JSONB
	ObservedAt       time.Time
	SourceConfidence float64
	RawRef           string
	Metadata         []byte // JSONB
}

// ReputationHistory represents a row in the reputation_history table.
// Per docs §11.2.7.
type ReputationHistory struct {
	IOCID       string
	TenantID    string
	Bucket      time.Time
	Threat      int
	Confidence  int
	Reputation  int
	Evidence    int
	SampleCount int
}

// Entity represents a row in the entities table.
// Per docs §11.2.8.
type Entity struct {
	ID        string
	TenantID  string
	Kind      string
	Value     string
	Label     string
	Metadata  []byte // JSONB
	FirstSeen time.Time
	LastSeen  time.Time
}

// Edge represents a row in the edges table.
// Per docs §11.2.9.
type Edge struct {
	ID          string
	TenantID    string
	FromKind    string
	FromValue   string
	ToKind      string
	ToValue     string
	Type        string
	Confidence  float64
	FirstSeen   time.Time
	LastSeen    time.Time
	ValidFrom   time.Time
	ValidTo     *time.Time
	EvidenceIDs []string // uuid[]
	Metadata    []byte   // JSONB
}

// ProposedEdge represents a row in the proposed_edges table.
// Per docs §11.2.10.
type ProposedEdge struct {
	ID          string
	TenantID    string
	FromKind    string
	FromValue   string
	ToKind      string
	ToValue     string
	Type        string
	Confidence  float64
	EvidenceIDs []string
	ProposedBy  string
	Status      string
	CreatedAt   time.Time
	ReviewedBy  *string
	ReviewedAt  *time.Time
}

// Cluster represents a row in the clusters table.
// Per docs §11.2.11.
type Cluster struct {
	ID        string
	TenantID  string
	Kind      string
	Signature string
	CreatedAt time.Time
	Metadata  []byte // JSONB
}

// ClusterMembership represents a row in the cluster_membership table.
// Per docs §11.2.11.
type ClusterMembership struct {
	ClusterID   string
	EntityKind  string
	EntityValue string
	JoinedAt    time.Time
	Confidence  float64
}

// Provider represents a row in the providers table.
// Per docs §11.2.12.
type Provider struct {
	ID                  string
	Name                string
	Publisher           string
	Capabilities        []byte // JSONB
	CurrentVersion      string
	Status              string
	Config              []byte // JSONB
	CredentialVaultPath string
	RateLimit           []byte // JSONB
	CreatedAt           time.Time
}

// Job represents a row in the jobs table.
// Per docs §11.2.14.
type Job struct {
	ID         string
	TenantID   string
	Type       string
	Status     string
	Total      int
	Completed  int
	Failed     int
	CreatedAt  time.Time
	StartedAt  *time.Time
	FinishedAt *time.Time
	Options    []byte // JSONB
	ResultRef  string
}

// JobItem represents a row in the job_items table.
// Per docs §11.2.14.
type JobItem struct {
	JobID     string
	IOCType   string
	IOCValue  string
	Status    string
	Error     string
	Attempt   int
	UpdatedAt time.Time
}

// AuditEvent represents a row in the audit_events table.
// Per docs §11.2.21.
type AuditEvent struct {
	ID        int64
	TenantID  *string
	Actor     string
	Action    string
	Target    string
	Payload   []byte // JSONB
	Timestamp time.Time
	PrevHash  string
	Hash      string
	RequestID string
	TraceID   string
}

// AIConclusion represents a row in the ai_conclusions table.
// Per docs §11.2.15.
type AIConclusion struct {
	ID           string
	IOCID        string
	TenantID     string
	AgentID      string
	AgentVersion string
	Output       []byte // JSONB
	Confidence   float64
	Tokens       int
	LatencyMS    int
	Degraded     bool
	CreatedAt    time.Time
}

// Feedback represents a row in the feedback table.
// Per docs §11.2.19.
type Feedback struct {
	ID        string
	IOCID     string
	TenantID  string
	UserID    string
	Kind      string
	Payload   []byte // JSONB
	CreatedAt time.Time
}

// Config represents a row in the configs table.
// Per docs §11.2.22.
type Config struct {
	ID        string
	TenantID  *string
	Key       string
	Value     []byte // JSONB
	Version   int
	UpdatedAt time.Time
	UpdatedBy string
}

// Policy represents a row in the policies table.
// Per docs §11.2.22.
type Policy struct {
	ID        string
	TenantID  *string
	Name      string
	Rego      string
	Version   int
	Enabled   bool
	UpdatedAt time.Time
}
