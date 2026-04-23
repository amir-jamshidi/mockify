package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

func Load(path string) (*Config, error) {

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("could not read config file: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(path))
	var cfg Config

	switch ext {
	case ".yaml", ".yml":
		if err := yaml.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("failed to parse YAML: %w", err)
		}
	case ".json":
		if err := json.Unmarshal(data, &cfg); err != nil {
			return nil, fmt.Errorf("failed to parse JSON: %w", err)
		}
	default:
		return nil, fmt.Errorf("unsupported config format: %s (use .yaml, .yml or .json)", ext)
	}

	if cfg.Server.Port == 0 {
		cfg.Server.Port = 3001
	}

	for i := range cfg.Routes {
		cfg.Routes[i].Method = strings.ToUpper(cfg.Routes[i].Method)
		if cfg.Routes[i].Status == 0 {
			cfg.Routes[i].Status = 200
		}
	}

	return &cfg, nil
}
