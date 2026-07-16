package lib

import (
	"bytes"
	"fmt"
	"html/template"
)

type EmailData struct {
	Nama  string
	Email string
	Title string
}

func RenderTemplate(path string, data EmailData) (string, error) {
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		return "", fmt.Errorf("gagal parse template %s: %w", path, err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("gagal render template %s: %w", path, err)
	}

	return buf.String(), nil
}
