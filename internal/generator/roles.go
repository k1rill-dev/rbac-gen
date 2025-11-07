package generator

var rolesTpl = `package {{ .Package }}

type Role string

const (
{{- range .Roles }}
	{{ . }} Role = "{{ . }}"
{{- end }}
)

func ValidRoles() []Role {
	return []Role{
{{- range .Roles }}
		{{ . }},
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
