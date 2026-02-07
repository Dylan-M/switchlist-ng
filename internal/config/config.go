package config

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

type LoggingConfig struct {
	Level              string `yaml:"level"`
	File               string `yaml:"file"`
	JSON               bool   `yaml:"json"`
	MaxBackups         int    `yaml:"max_backups"`  // number of old log files to keep (default 9)
	MaxAgeDays         int    `yaml:"max_age_days"` // max age in days before rotation (0 = disable)
}

type OTelConfig struct {
	Enabled     bool   `yaml:"enabled"`
	OTLPAddress string `yaml:"otlp_address"`
	ServiceName string `yaml:"service_name"`
}

type ServerConfig struct {
	Port    int  `yaml:"port"`
	Metrics bool `yaml:"metrics"`
}

// SecretConfig defines secret source for a single value.
// Either EnvVar (environment variable name) or FilePath (path to file) should be set.
// If both are set, EnvVar takes precedence.
type SecretConfig struct {
	EnvVar   string `yaml:"env_var"`   // environment variable name (e.g., "DB_PASSWORD")
	FilePath string `yaml:"file_path"` // file path (e.g., "/run/secrets/db_password" or "~/.secrets/api_key")
}

// Resolve returns the secret value or error.
// Resolution order: EnvVar > FilePath > empty string.
func (s *SecretConfig) Resolve() (string, error) {
	// Try environment variable first
	if s.EnvVar != "" {
		if val, ok := os.LookupEnv(s.EnvVar); ok {
			return val, nil
		}
	}

	// Try file path
	if s.FilePath != "" {
		// Support tilde expansion for home directory
		path := s.FilePath
		if strings.HasPrefix(path, "~") {
			home, err := os.UserHomeDir()
			if err != nil {
				return "", fmt.Errorf("failed to expand home directory: %w", err)
			}
			path = strings.Replace(path, "~", home, 1)
		}

		data, err := os.ReadFile(path)
		if err != nil {
			return "", fmt.Errorf("failed to read secret from file %q: %w", s.FilePath, err)
		}
		return strings.TrimSpace(string(data)), nil
	}

	// If neither set, return empty (caller should check)
	return "", nil
}

// DatabaseConfig defines database connection settings including optional secrets.
type DatabaseConfig struct {
	File     string       `yaml:"file"`      // SQLite file path
	Password *SecretConfig `yaml:"password"` // optional database password (for future use with other DB engines)
}

// SecretsConfig defines all secret handling for the application.
type SecretsConfig struct {
	Database *DatabaseConfig `yaml:"database"`
}

type Config struct {
	Logging LoggingConfig `yaml:"logging"`
	OTel    OTelConfig    `yaml:"otel"`
	Server  ServerConfig  `yaml:"server"`
	Secrets SecretsConfig `yaml:"secrets"`
	// LoadedAt is set at load time
	LoadedAt time.Time `yaml:"-"`
}

// Load reads YAML config from path (if empty, attempts ./config.yml), returns defaults when missing.
// After loading, secrets are available via cfg.Secrets.
func Load(path string) (*Config, error) {
	if path == "" {
		path = "./config.yml"
	}
	cfg := &Config{
		Logging: LoggingConfig{Level: "info", JSON: false, MaxBackups: 9, MaxAgeDays: 0},
		OTel:    OTelConfig{Enabled: false, OTLPAddress: ""},
		Server:  ServerConfig{Port: 7713, Metrics: false},
		Secrets: SecretsConfig{
			Database: &DatabaseConfig{
				File:     "./switchlist.db",
				Password: nil, // optional
			},
		},
	}
	b, err := os.ReadFile(path)
	if err != nil {
		// no config file; return defaults
		cfg.LoadedAt = time.Now()
		return cfg, nil
	}
	if err := yaml.Unmarshal(b, cfg); err != nil {
		return nil, err
	}
	cfg.LoadedAt = time.Now()
	return cfg, nil
}
