package generator

var permsTpl = `package {{ .Package }}

type Permission string

const (
{{- range .Perms }}
	{{ . }} Permission = "{{ . }}"
{{- end }}
)

func ValidPermissions() []Permission {
	return []Permission{
{{- range .Perms }}
		{{ . }},
{{- end }}
	}
}
`

func GeneratePermissions(outDir, pkg string, perms []string) error {
	data := struct {
		Package string
		Perms   []string
	}{pkg, perms}

	return writeTemplate(outDir+"/permissions_gen.go", permsTpl, data)
}
