package config

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

const DefaultSeederConfigPath = "configs/seeder.yaml"

type SeederConfig struct {
	DemoUsers []SeederDemoUser `yaml:"demo_users"`
}

type SeederDemoUser struct {
	Name     string   `yaml:"name"`
	Email    string   `yaml:"email"`
	Password string   `yaml:"password"`
	Roles    []string `yaml:"roles"`
	APIToken string   `yaml:"api_token"`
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

	if len(cfg.DemoUsers) == 0 {
		return nil, fmt.Errorf("seeder config %q: demo_users is required", path)
	}

	for i, user := range cfg.DemoUsers {
		if user.Name == "" {
			return nil, fmt.Errorf("seeder config %q: demo_users[%d].name is required", path, i)
		}
		if user.Email == "" {
			return nil, fmt.Errorf("seeder config %q: demo_users[%d].email is required", path, i)
		}
		if user.Password == "" {
			return nil, fmt.Errorf("seeder config %q: demo_users[%d].password is required", path, i)
		}
		if len(user.Roles) == 0 {
			return nil, fmt.Errorf("seeder config %q: demo_users[%d].roles is required", path, i)
		}
		if user.APIToken == "" {
			return nil, fmt.Errorf("seeder config %q: demo_users[%d].api_token is required", path, i)
		}
	}

	return &cfg, nil
}
