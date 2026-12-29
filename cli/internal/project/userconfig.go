package project

import (
	"fmt"
	"os"
	"path/filepath"

	"go.yaml.in/yaml/v3"
)

// UserConfig is the part of the per-user config that rpir reads.
type UserConfig struct {
	ClaimLabel          string   `yaml:"claimLabel"`
	AllowOnStatusChange []string `yaml:"allowOnStatusChange"`
}

func UserConfigPath() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		dir = filepath.Join(os.Getenv("HOME"), ".config")
	}
	return filepath.Join(dir, "kentra-rpir", "config.yaml")
}

func LoadUserConfig() (UserConfig, error) {
	var cfg UserConfig
	data, err := os.ReadFile(UserConfigPath())
	if os.IsNotExist(err) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("%s: %w", UserConfigPath(), err)
	}
	return cfg, nil
}
