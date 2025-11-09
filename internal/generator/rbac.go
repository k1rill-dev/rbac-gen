package generator

import (
	"fmt"
	"rbac-gen/internal/model"
)

var rbacTpl = `package {{ .Package }}

var rolePermissions = map[Role][]Permission{
{{- range $role, $perms := .RolePerms }}
	{{ $role }}: {
{{- range $perms }}
		{{ . }},
{{- end }}
	},
{{- end }}
}

func PermissionsForRole(role Role) []Permission {
	if perms, ok := rolePermissions[role]; ok {
		cpy := make([]Permission, len(perms))
		copy(cpy, perms)
		return cpy
	}
	return nil
}

func HasPermission(role Role, perm Permission) bool {
	perms := PermissionsForRole(role)
	for _, p := range perms {
		if p == perm {{- if .HasAll }} || p == ALL {{- end }} {
			return true
		}
	}
	return false
}
`

func GenerateRBAC(outDir, pkg string, cfg *model.RbacConfig) error {
	permSet := make(map[string]bool)
	for _, p := range cfg.Permissions {
		permSet[p] = true
	}

	hasAll := false
	rolePerms := make(map[string][]string)
	for role, rc := range cfg.Roles {
		roleConst := toGoConst(role)
		var perms []string
		for _, p := range rc.Permissions {
			if !permSet[p] && p != "ALL" {
				return fmt.Errorf("permission %q used in role %q but not defined in permissions list", p, role)
			}
			if p == "ALL" {
				hasAll = true
			}
			perms = append(perms, toGoConst(p))
		}
		rolePerms[roleConst] = perms
	}

	data := struct {
		Package   string
		RolePerms map[string][]string
		HasAll    bool
	}{pkg, rolePerms, hasAll}

	return writeTemplate(outDir+"/rbac_gen.go", rbacTpl, data)
}

var rbacPyTpl = `from .permissions import Permission
from .roles import Role

role_permissions = {
{{- range $role, $perms := .RolePerms }}
    Role.{{ $role }}: [
{{- range $perms }}
        Permission.{{ . }},
{{- end }}
    ],
{{- end }}
}

def permissions_for_role(role):
    perms = role_permissions.get(role, [])
    return perms[:]

def has_permission(role, perm):
    perms = permissions_for_role(role)
    for p in perms:
        if p == perm {{- if .HasAll }} or p == Permission.ALL {{- end }}:
            return True
    return False
`

func GenerateRBACPython(outDir string, cfg *model.RbacConfig) error {
	permSet := make(map[string]bool)
	for _, p := range cfg.Permissions {
		permSet[p] = true
	}

	hasAll := false
	rolePerms := make(map[string][]string)
	for role, rc := range cfg.Roles {
		roleConst := toGoConst(role)
		var perms []string
		for _, p := range rc.Permissions {
			if !permSet[p] && p != "ALL" {
				return fmt.Errorf("permission %q used in role %q but not defined in permissions list", p, role)
			}
			if p == "ALL" {
				hasAll = true
			}
			perms = append(perms, toGoConst(p))
		}
		rolePerms[roleConst] = perms
	}

	data := struct {
		RolePerms map[string][]string
		HasAll    bool
	}{rolePerms, hasAll}

	return writeTemplatePy(outDir+"/rbac.py", rbacPyTpl, data)
}
