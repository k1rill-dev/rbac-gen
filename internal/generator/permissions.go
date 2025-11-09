package generator

var permissionsTpl = `package {{ .Package }}

type Permission string

const (
{{- range .Permissions }}
	{{ . | toConst }} Permission = "{{ . }}"
{{- end }}
)

func ValidPermissions() []Permission {
	return []Permission{
{{- range .Permissions }}
		{{ . | toConst }},
{{- end }}
	}
}
`

func GeneratePermissions(outDir, pkg string, permissions []string) error {
	data := struct {
		Package     string
		Permissions []string
	}{pkg, permissions}

	return writeTemplate(outDir+"/permissions_gen.go", permissionsTpl, data)
}

var permissionsPyTpl = `from enum import Enum

class Permission(Enum):
{{- range .Permissions }}
    {{ . | toConst }} = "{{ . }}"
{{- end }}

def valid_permissions():
    return list(Permission)
`

func GeneratePermissionsPython(outDir string, permissions []string) error {
	data := struct {
		Permissions []string
	}{permissions}

	return writeTemplatePy(outDir+"/permissions.py", permissionsPyTpl, data)
}