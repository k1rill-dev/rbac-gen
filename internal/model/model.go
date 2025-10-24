package model

type RbacConfig struct {
	Permissions []string              `yaml:"permissions"`
	Roles       map[string]RoleConfig `yaml:"roles"`
}

type RoleConfig struct {
	Permissions interface{} `yaml:"permissions"`
}
