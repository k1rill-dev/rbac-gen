package loader

import (
	"os"

	"gopkg.in/yaml.v3"

	"rbac-gen/internal/model"
)

func Load(path string) (*model.RbacConfig, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	var cfg model.RbacConfig
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}

	return &cfg, nil
}
