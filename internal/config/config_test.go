package config

import (
	"os"
	"strings"
	"testing"

	"github.com/project-t/projectt/internal/constants"
)

// clearEnv unsets the named environment variable for the duration of the test
// and restores the previous value on cleanup.
func clearEnv(t *testing.T, key string) {
	t.Helper()
	prev, ok := os.LookupEnv(key)
	if err := os.Unsetenv(key); err != nil {
		t.Fatalf("unsetenv %s: %v", key, err)
	}
	t.Cleanup(func() {
		if ok {
			if err := os.Setenv(key, prev); err != nil {
				t.Fatalf("restore %s: %v", key, err)
			}
		}
	})
}

// fieldByName returns the Config field value that corresponds to the given
// environment variable name.
func fieldByName(t *testing.T, c *Config, envKey string) string {
	t.Helper()
	switch envKey {
	case constants.EnvHTTPAddr:
		return c.HTTPAddr
	case constants.EnvLogLevel:
		return c.LogLevel
	case constants.EnvLogFormat:
		return c.LogFormat
	case constants.EnvServiceSlug:
		return c.ServiceSlug
	case constants.EnvEnvironment:
		return c.Environment
	case constants.EnvOTLPEndpoint:
		return c.OTLPEndpoint
	case constants.EnvRedisURL:
		return c.RedisURL
	case constants.EnvDatabaseURL:
		return c.DatabaseURL
	case constants.EnvNATSURL:
		return c.NATSURL
	case constants.EnvTenantID:
		return c.TenantID
	default:
		t.Fatalf("unknown env key %q", envKey)
		return ""
	}
}

func TestLoadDefaults(t *testing.T) {
	tests := []struct {
		name    string
		envKey  string
		wantVal string
	}{
		{"HTTPAddr default", constants.EnvHTTPAddr, constants.DefaultHTTPAddr},
		{"LogLevel default", constants.EnvLogLevel, constants.DefaultLogLevel},
		{"LogFormat default", constants.EnvLogFormat, constants.DefaultLogFormat},
		{"ServiceSlug default", constants.EnvServiceSlug, constants.DefaultServiceSlug},
		{"Environment default", constants.EnvEnvironment, constants.DefaultEnvironment},
		{"OTLPEndpoint default", constants.EnvOTLPEndpoint, constants.DefaultOTLPEndpoint},
		{"RedisURL default", constants.EnvRedisURL, constants.DefaultRedisURL},
		{"DatabaseURL default", constants.EnvDatabaseURL, constants.DefaultDatabaseURL},
		{"NATSURL default", constants.EnvNATSURL, constants.DefaultNATSURL},
		{"TenantID default", constants.EnvTenantID, constants.DefaultTenantID},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			clearEnv(t, tc.envKey)
			cfg := Load()
			got := fieldByName(t, &cfg, tc.envKey)
			if got != tc.wantVal {
				t.Fatalf("field for %s = %q, want %q", tc.envKey, got, tc.wantVal)
			}
		})
	}
}

func TestLoadEnvOverride(t *testing.T) {
	tests := []struct {
		name    string
		envKey  string
		envVal  string
		wantVal string
	}{
		{"HTTPAddr override", constants.EnvHTTPAddr, ":9090", ":9090"},
		{"LogLevel override", constants.EnvLogLevel, "DEBUG", "DEBUG"},
		{"LogFormat override", constants.EnvLogFormat, "text", "text"},
		{"ServiceSlug override", constants.EnvServiceSlug, "gateway", "gateway"},
		{"Environment override", constants.EnvEnvironment, "production", "production"},
		{"OTLPEndpoint override", constants.EnvOTLPEndpoint, "localhost:4317", "localhost:4317"},
		{"RedisURL override", constants.EnvRedisURL, "redis://localhost:6379", "redis://localhost:6379"},
		{"DatabaseURL override", constants.EnvDatabaseURL, "postgres://localhost:5432/db", "postgres://localhost:5432/db"},
		{"NATSURL override", constants.EnvNATSURL, "nats://localhost:4222", "nats://localhost:4222"},
		{"TenantID override", constants.EnvTenantID, "tenant-123", "tenant-123"},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv(tc.envKey, tc.envVal)
			cfg := Load()
			got := fieldByName(t, &cfg, tc.envKey)
			if got != tc.wantVal {
				t.Fatalf("field for %s = %q, want %q", tc.envKey, got, tc.wantVal)
			}
		})
	}
}

func TestLoadExplicitEmptyPreserved(t *testing.T) {
	// An explicitly empty environment variable must be preserved rather than
	// replaced with the default.
	t.Setenv(constants.EnvHTTPAddr, "")
	cfg := Load()
	if cfg.HTTPAddr != "" {
		t.Fatalf("HTTPAddr = %q, want empty (explicit empty preserved)", cfg.HTTPAddr)
	}
}

func TestLoadFromEnvAlias(t *testing.T) {
	clearEnv(t, constants.EnvHTTPAddr)
	a := Load()
	b := LoadFromEnv()
	if a != b {
		t.Fatalf("Load() != LoadFromEnv():\n  Load()       = %+v\n  LoadFromEnv() = %+v", a, b)
	}
}

func TestIsProduction(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want bool
	}{
		{"production", constants.EnvProduction, true},
		{"development", constants.EnvDevelopment, false},
		{"staging", constants.EnvStaging, false},
		{"unknown", "test", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{Environment: tc.env}
			if got := cfg.IsProduction(); got != tc.want {
				t.Fatalf("IsProduction() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestIsDevelopment(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want bool
	}{
		{"development", constants.EnvDevelopment, true},
		{"production", constants.EnvProduction, false},
		{"staging", constants.EnvStaging, false},
		{"unknown", "test", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{Environment: tc.env}
			if got := cfg.IsDevelopment(); got != tc.want {
				t.Fatalf("IsDevelopment() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestIsStaging(t *testing.T) {
	tests := []struct {
		name string
		env  string
		want bool
	}{
		{"staging", constants.EnvStaging, true},
		{"production", constants.EnvProduction, false},
		{"development", constants.EnvDevelopment, false},
		{"unknown", "test", false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			cfg := Config{Environment: tc.env}
			if got := cfg.IsStaging(); got != tc.want {
				t.Fatalf("IsStaging() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestStringRedaction(t *testing.T) {
	tests := []struct {
		name       string
		cfg        Config
		wantSubstr string
		badSubstr  string
	}{
		{
			name: "postgres password redacted",
			cfg: Config{
				DatabaseURL: "postgres://user:secret@host:5432/db",
			},
			wantSubstr: "postgres://user:***@host:5432/db",
			badSubstr:  "secret",
		},
		{
			name: "redis password redacted",
			cfg: Config{
				RedisURL: "redis://:p4ss@localhost:6379/0",
			},
			wantSubstr: "redis://:***@localhost:6379/0",
			badSubstr:  "p4ss",
		},
		{
			name:       "url without password unchanged",
			cfg:        Config{DatabaseURL: "postgres://user@host:5432/db"},
			wantSubstr: "postgres://user@host:5432/db",
			badSubstr:  "***",
		},
		{
			name:       "empty url stays empty",
			cfg:        Config{DatabaseURL: ""},
			wantSubstr: "DatabaseURL:",
			badSubstr:  "***",
		},
		{
			name:       "malformed url unchanged",
			cfg:        Config{DatabaseURL: "not a url :///"},
			wantSubstr: "not a url",
			badSubstr:  "***",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out := tc.cfg.String()
			if !strings.Contains(out, tc.wantSubstr) {
				t.Fatalf("String() = %q, want to contain %q", out, tc.wantSubstr)
			}
			if tc.badSubstr != "" && strings.Contains(out, tc.badSubstr) {
				t.Fatalf("String() = %q, must not contain %q", out, tc.badSubstr)
			}
		})
	}
}

func TestStringContainsAllFields(t *testing.T) {
	cfg := Config{
		HTTPAddr:     ":8080",
		LogLevel:     "INFO",
		LogFormat:    "json",
		ServiceSlug:  "gateway",
		Environment:  "development",
		OTLPEndpoint: "localhost:4317",
		RedisURL:     "redis://localhost:6379",
		DatabaseURL:  "postgres://localhost:5432/db",
		NATSURL:      "nats://localhost:4222",
		TenantID:     "tenant-1",
	}
	out := cfg.String()
	for _, want := range []string{
		"HTTPAddr::8080",
		"LogLevel:INFO",
		"LogFormat:json",
		"ServiceSlug:gateway",
		"Environment:development",
		"OTLPEndpoint:localhost:4317",
		"RedisURL:redis://localhost:6379",
		"DatabaseURL:postgres://localhost:5432/db",
		"NATSURL:nats://localhost:4222",
		"TenantID:tenant-1",
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("String() = %q, want to contain %q", out, want)
		}
	}
}
