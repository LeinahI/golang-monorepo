package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const DefaultSeederConfigPath = "configs/seeder.yaml"

type SeederConfig struct {
	DefaultUser SeederDefaultUser `yaml:"default_user"`
}

type SeederDefaultUser struct {
	Name     string `yaml:"name"`
	Email    string `yaml:"email"`
	Password string `yaml:"password"`
	APIToken string `yaml:"api_token"`
}

func LoadSeederConfig(path string) (*SeederConfig, error) {
	if path == "" {
		path = DefaultSeederConfigPath
	}

	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read seeder config %q: %w", path, err)
	}

	var cfg SeederConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse seeder config %q: %w", path, err)
	}

	if cfg.DefaultUser.Name == "" {
		return nil, fmt.Errorf("seeder config %q: default_user.name is required", path)
	}
	if cfg.DefaultUser.Email == "" {
		return nil, fmt.Errorf("seeder config %q: default_user.email is required", path)
	}
	if cfg.DefaultUser.Password == "" {
		return nil, fmt.Errorf("seeder config %q: default_user.password is required", path)
	}
	if cfg.DefaultUser.APIToken == "" {
		return nil, fmt.Errorf("seeder config %q: default_user.api_token is required", path)
	}

	return &cfg, nil
}
