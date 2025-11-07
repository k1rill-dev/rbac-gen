package generator

import (
	"fmt"
	"rbac-gen/internal/model"
	"strings"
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
		if p == perm || p == ALL {
			return true
		}
	}
	return false
}
`

func GenerateRBAC(outDir, pkg string, cfg *model.RbacConfig) error {
	// Валидация: все permissions из ролей должны быть в permissions
	permSet := make(map[string]bool)
	for _, p := range cfg.Permissions {
		permSet[p] = true
	}

	rolePerms := make(map[string][]string)
	for role, rc := range cfg.Roles {
		roleConst := toGoConst(role)
		var perms []string
		for _, p := range rc.Permissions {
			if !permSet[p] && p != "ALL" {
				return fmt.Errorf("permission %q used in role %q but not defined in permissions list", p, role)
			}
			perms = append(perms, toGoConst(p))
		}
		rolePerms[roleConst] = perms
	}

	data := struct {
		Package   string
		RolePerms map[string][]string
	}{pkg, rolePerms}

	return writeTemplate(outDir+"/rbac_gen.go", rbacTpl, data)
}

func toGoConst(s string) string {
	return strings.ReplaceAll(strings.ToUpper(s), " ", "_")
}
