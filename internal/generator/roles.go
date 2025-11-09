package generator

var rolesTpl = `package {{ .Package }}

type Role string

const (
{{- range .Roles }}
	{{ . | toConst }} Role = "{{ . }}"
{{- end }}
)

func ValidRoles() []Role {
	return []Role{
{{- range .Roles }}
		{{ . | toConst }},
{{- end }}
	}
}
`

func GenerateRoles(outDir, pkg string, roles []string) error {
	data := struct {
		Package string
		Roles   []string
	}{pkg, roles}

	return writeTemplate(outDir+"/roles_gen.go", rolesTpl, data)
}

var rolesPyTpl = `from enum import Enum

class Role(Enum):
{{- range .Roles }}
    {{ . | toConst }} = "{{ . }}"
{{- end }}

def valid_roles():
    return list(Role)
`

func GenerateRolesPython(outDir string, roles []string) error {
	data := struct {
		Roles []string
	}{roles}

	return writeTemplatePy(outDir+"/roles.py", rolesPyTpl, data)
}