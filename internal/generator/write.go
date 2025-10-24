package generator

import (
	"bytes"
	"go/format"
	"os"
	"text/template"
)

func writeTemplate(filename, tpl string, data any) error {
	t, err := template.New("tpl").Parse(tpl)
	if err != nil {
		return err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return err
	}

	formatted, err := format.Source(buf.Bytes())
	if err != nil {
		// если форматирование провалилось — запишем как есть для дебага
		formatted = buf.Bytes()
	}

	if err := os.MkdirAll(dir(filename), 0755); err != nil {
		return err
	}

	return os.WriteFile(filename, formatted, 0644)
}

func dir(path string) string {
	if i := len(path) - 1; i >= 0 {
		for ; i >= 0 && path[i] != '/'; i-- {
		}
		if i >= 0 {
			return path[:i]
		}
	}
	return "."
}
