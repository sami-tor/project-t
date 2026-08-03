package provider

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	liberrors "github.com/project-t/projectt/internal/errors"
)

// Manifest is the parsed contents of a provider provider.yaml descriptor. It
// declares the provider identity, entry point, capabilities, rate limits,
// credential requirements, and signing metadata so that the Manager can load
// and supervise the provider without executing it.
type Manifest struct {
	// ID is the unique, stable identifier for the provider (for example,
	// "abuseipdb"). It must be non-empty and unique across all loaded
	// providers.
	ID string `yaml:"id"`

	// Version is the semantic version of the provider plugin.
	Version string `yaml:"version"`

	// Binary is the path (relative to the manifest or absolute) to the
	// provider executable binary.
	Binary string `yaml:"binary"`

	// Capabilities declares the IOC types and operations the provider
	// supports, plus its self-declared rate limits.
	Capabilities ManifestCapabilities `yaml:"capabilities"`

	// RateLimits declares the provider rate-limit policy. When non-zero
	// these values override the per-type defaults.
	RateLimits ManifestRateLimits `yaml:"rate_limits"`

	// CredentialRequirements lists the environment variables or secret keys
	// that the provider needs to operate. The Manager verifies that these are
	// present before starting the provider.
	CredentialRequirements []CredentialRequirement `yaml:"credential_requirements"`

	// Signing describes the signature metadata used to verify the provider
	// binary authenticity before execution.
	Signing SigningInfo `yaml:"signing"`
}

// ManifestCapabilities is the capabilities section of a manifest.
type ManifestCapabilities struct {
	// SupportedTypes lists the IOC types the provider accepts.
	SupportedTypes []IOCType `yaml:"supported_types"`

	// Operations lists the enrichment operations the provider performs.
	Operations []Operation `yaml:"operations"`
}

// ManifestRateLimits is the rate-limits section of a manifest.
type ManifestRateLimits struct {
	// RPS is the sustained requests-per-second limit.
	RPS int `yaml:"rps"`

	// Burst is the maximum burst capacity.
	Burst int `yaml:"burst"`
}

// CredentialRequirement describes a single credential that a provider needs.
type CredentialRequirement struct {
	// Name is the environment variable or secret key name.
	Name string `yaml:"name"`

	// EnvVar is the environment variable to read. When set, the Manager
	// checks that it is present in the process environment.
	EnvVar string `yaml:"env_var"`

	// Required indicates whether the credential is mandatory. Optional
	// credentials may be absent; the provider is expected to handle that
	// case gracefully.
	Required bool `yaml:"required"`

	// Description is a human-readable explanation of the credential.
	Description string `yaml:"description"`
}

// SigningInfo describes the signature metadata for verifying a provider
// binary authenticity.
type SigningInfo struct {
	// PublicKey is the PEM-encoded public key used to verify the signature.
	PublicKey string `yaml:"public_key"`

	// Signature is the hex-encoded signature of the binary.
	Signature string `yaml:"signature"`

	// Algorithm is the signature algorithm (for example, "ed25519").
	Algorithm string `yaml:"algorithm"`
}

// ParseManifest reads and parses a provider.yaml file at the given path. It
// returns the parsed Manifest or an error if the file cannot be read or
// decoded. The path is supplied by the caller (typically the Manager) and is
// not constructed from untrusted user input.
//
//nolint:gosec // G304: path is provided by the Manager, not untrusted user input.
func ParseManifest(path string) (*Manifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, liberrors.Wrap(liberrors.CodeInvalidInput, "read manifest", err)
	}

	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, liberrors.Wrap(liberrors.CodeValidationFailed, "parse manifest yaml", err)
	}

	if err := m.Validate(); err != nil {
		return nil, err
	}

	return &m, nil
}

// ParseManifestFromBytes parses a manifest from raw YAML bytes. It is
// intended for tests and in-memory loaders that already have the manifest
// contents.
func ParseManifestFromBytes(data []byte) (*Manifest, error) {
	var m Manifest
	if err := yaml.Unmarshal(data, &m); err != nil {
		return nil, liberrors.Wrap(liberrors.CodeValidationFailed, "parse manifest yaml", err)
	}
	if err := m.Validate(); err != nil {
		return nil, err
	}
	return &m, nil
}

// Validate checks that the manifest has all required fields and that their
// values are well-formed. It returns a typed error describing the first
// validation failure, or nil when the manifest is valid.
func (m *Manifest) Validate() error {
	if strings.TrimSpace(m.ID) == "" {
		return liberrors.New(liberrors.CodeValidationFailed, "manifest: id is required")
	}
	if strings.TrimSpace(m.Version) == "" {
		return liberrors.New(liberrors.CodeValidationFailed, "manifest: version is required")
	}
	if strings.TrimSpace(m.Binary) == "" {
		return liberrors.New(liberrors.CodeValidationFailed, "manifest: binary is required")
	}
	if m.RateLimits.RPS < 0 {
		return liberrors.New(liberrors.CodeValidationFailed, fmt.Sprintf("manifest %q: rate_limits.rps must be non-negative", m.ID))
	}
	if m.RateLimits.Burst < 0 {
		return liberrors.New(liberrors.CodeValidationFailed, fmt.Sprintf("manifest %q: rate_limits.burst must be non-negative", m.ID))
	}
	for i, cr := range m.CredentialRequirements {
		if strings.TrimSpace(cr.Name) == "" {
			return liberrors.New(
				liberrors.CodeValidationFailed,
				fmt.Sprintf("manifest %q: credential_requirements[%d].name is required", m.ID, i),
			)
		}
	}
	return nil
}

// ToCapabilities converts the manifest capability and rate-limit sections
// into a Capabilities value suitable for the Provider interface.
func (m *Manifest) ToCapabilities() Capabilities {
	return Capabilities{
		ID:             m.ID,
		Version:        m.Version,
		SupportedTypes: m.Capabilities.SupportedTypes,
		Operations:     m.Capabilities.Operations,
		RateLimitRPS:   m.RateLimits.RPS,
		RateLimitBurst: m.RateLimits.Burst,
	}
}
