// Package config implements a 12-factor configuration loader that reads
// settings from environment variables and applies sensible defaults.
//
// It uses os.LookupEnv (rather than os.Getenv) so that an explicitly empty
// environment value is preserved and distinguished from an unset variable.
//
// Architecture: this is a Layer 1 package that depends only on the Layer 0
// constants package and the standard library.
package config

import (
	"fmt"
	"net/url"
	"os"
	"strings"

	"github.com/project-t/projectt/internal/constants"
)

// Config holds runtime configuration loaded from the environment. All fields
// are populated by Load (or LoadFromEnv) and are safe for concurrent reads
// after construction.
type Config struct {
	HTTPAddr     string
	LogLevel     string
	LogFormat    string
	ServiceSlug  string
	Environment  string
	OTLPEndpoint string
	RedisURL     string
	DatabaseURL  string
	NATSURL      string
	TenantID     string
}

// Load reads configuration from environment variables using the names defined
// in the constants package and applies defaults for any variable that is
// unset. An explicitly empty value is preserved.
func Load() Config {
	return LoadFromEnv()
}

// LoadFromEnv reads configuration from environment variables. It is an alias
// for Load, provided for naming clarity at call sites that want to make the
// source of the configuration explicit.
func LoadFromEnv() Config {
	return Config{
		HTTPAddr:     envOrDefault(constants.EnvHTTPAddr, constants.DefaultHTTPAddr),
		LogLevel:     envOrDefault(constants.EnvLogLevel, constants.DefaultLogLevel),
		LogFormat:    envOrDefault(constants.EnvLogFormat, constants.DefaultLogFormat),
		ServiceSlug:  envOrDefault(constants.EnvServiceSlug, constants.DefaultServiceSlug),
		Environment:  envOrDefault(constants.EnvEnvironment, constants.DefaultEnvironment),
		OTLPEndpoint: envOrDefault(constants.EnvOTLPEndpoint, constants.DefaultOTLPEndpoint),
		RedisURL:     envOrDefault(constants.EnvRedisURL, constants.DefaultRedisURL),
		DatabaseURL:  envOrDefault(constants.EnvDatabaseURL, constants.DefaultDatabaseURL),
		NATSURL:      envOrDefault(constants.EnvNATSURL, constants.DefaultNATSURL),
		TenantID:     envOrDefault(constants.EnvTenantID, constants.DefaultTenantID),
	}
}

// envOrDefault returns the value of the named environment variable if it is
// set (even when empty), otherwise it returns the supplied default.
func envOrDefault(key, def string) string {
	if v, ok := os.LookupEnv(key); ok {
		return v
	}
	return def
}

// IsProduction reports whether the configured environment is production.
func (c Config) IsProduction() bool { //nolint:gocritic // hugeParam: value receiver per API contract
	return c.Environment == constants.EnvProduction
}

// IsDevelopment reports whether the configured environment is development.
func (c Config) IsDevelopment() bool { //nolint:gocritic // hugeParam: value receiver per API contract
	return c.Environment == constants.EnvDevelopment
}

// IsStaging reports whether the configured environment is staging.
func (c Config) IsStaging() bool { //nolint:gocritic // hugeParam: value receiver per API contract
	return c.Environment == constants.EnvStaging
}

// String returns a log-safe representation of the configuration. Passwords
// embedded in the DatabaseURL and RedisURL connection strings are redacted
// so that the output is safe to write to logs.
func (c Config) String() string {
	return fmt.Sprintf(
		"Config{HTTPAddr:%s LogLevel:%s LogFormat:%s ServiceSlug:%s Environment:%s OTLPEndpoint:%s RedisURL:%s DatabaseURL:%s NATSURL:%s TenantID:%s}",
		c.HTTPAddr,
		c.LogLevel,
		c.LogFormat,
		c.ServiceSlug,
		c.Environment,
		c.OTLPEndpoint,
		redactURL(c.RedisURL),
		redactURL(c.DatabaseURL),
		c.NATSURL,
		c.TenantID,
	)
}

// redactURL returns a copy of the given URL with any password replaced by
// "***". URLs that cannot be parsed are returned unchanged so that malformed
// values are still visible (without their password, which cannot be reliably
// located) in diagnostic output. The replacement is performed on the raw
// string so that the literal "***" is preserved rather than percent-encoded.
func redactURL(raw string) string {
	if raw == "" {
		return ""
	}
	u, err := url.Parse(raw)
	if err != nil || u.User == nil {
		return raw
	}
	password, hasPassword := u.User.Password()
	if !hasPassword {
		return raw
	}
	return strings.Replace(raw, password, "***", 1)
}

// Compile-time check that Config satisfies the fmt.Stringer interface.
var _ fmt.Stringer = Config{}
