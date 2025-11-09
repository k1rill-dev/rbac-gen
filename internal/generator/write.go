package generator

import (
	"bytes"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

func toGoConst(s string) string {
	return strings.ReplaceAll(strings.ToUpper(s), " ", "_")
}

func writeTemplate(filename, tpl string, data any) error {
	t, err := template.New("tpl").Funcs(template.FuncMap{"toConst": toGoConst}).Parse(tpl)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return err
	}

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		formatted = buf.Bytes() // для дебага
	}

	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return err
	}

	return os.WriteFile(filename, formatted, 0644)
}

func writeTemplatePy(filename, tpl string, data any) error {
	t, err := template.New("tpl").Funcs(template.FuncMap{"toConst": toGoConst}).Parse(tpl)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return err
	}

	if err := os.MkdirAll(filepath.Dir(filename), 0755); err != nil {
		return err
	}

	return os.WriteFile(filename, buf.Bytes(), 0644)
}
