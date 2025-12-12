package config

import (
	"os"

	"gopkg.in/yaml.v3"
)

type OtelConfig struct {
	Otel struct {
		Service struct {
			Name string `yaml:"name"`
		} `yaml:"service"`
		Trace struct {
			Enabled  bool   `yaml:"enabled"`
			Exporter string `yaml:"exporter"`
		} `yaml:"trace"`
		Metric struct {
			Enabled  bool   `yaml:"enabled"`
			Exporter string `yaml:"exporter"`
		} `yaml:"metric"`
		Log struct {
			Enabled  bool   `yaml:"enabled"`
			Exporter string `yaml:"exporter"`
		} `yaml:"log"`
	} `yaml:"otel"`
}

func LoadOtelConfig(path string) (*OtelConfig, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var cfg OtelConfig
	dec := yaml.NewDecoder(f)
	if err := dec.Decode(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
