package config

import (
    "os"
    "time"

    "gopkg.in/yaml.v3"
)

type LoggingConfig struct {
    Level string `yaml:"level"`
    File  string `yaml:"file"`
    JSON  bool   `yaml:"json"`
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

type Config struct {
    Logging LoggingConfig `yaml:"logging"`
    OTel    OTelConfig    `yaml:"otel"`
    Server  ServerConfig  `yaml:"server"`
    // LoadedAt is set at load time
    LoadedAt time.Time `yaml:"-"`
}

// Load reads YAML config from path (if empty, attempts ./config.yml), returns defaults when missing.
func Load(path string) (*Config, error) {
    if path == "" {
        path = "./config.yml"
    }
    cfg := &Config{
        Logging: LoggingConfig{Level: "info", JSON: false},
        OTel:    OTelConfig{Enabled: false, OTLPAddress: ""},
        Server:  ServerConfig{Port: 7713, Metrics: false},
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
