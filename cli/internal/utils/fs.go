package utils

import (
	"cicd/cli/internal/model"
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// FolderExists checks if a directory exists
func FolderExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return info.IsDir()
}

// FileExists checks if a file exists AND is not a directory
func FileExists(path string) bool {
	info, err := os.Stat(path)
	if err != nil {
		return false
	}

	return !info.IsDir()
}

// ParseFile reads and parses a YAML config file
func ParseFile(path string) (*model.CICDConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config: %w", err)
	}

	var cfg model.CICDConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parsing config: %w", err)
	}

	// Apply default stages if not specified
	if cfg.Stages.Value == nil {
		cfg.Stages.Value = []string{"build", "test", "docs"}
	}

	return &cfg, nil
}
