package email

import (
	"bytes"
	"fmt"
	"html/template"
	"os"
)

// RenderTemplateFile renders an HTML template with the values supplied by the caller.
func RenderTemplateFile(path string, data map[string]string) (string, error) {
	contents, err := os.ReadFile(path)
	if err != nil {
		return "", fmt.Errorf("failed to read template file: %w", err)
	}

	tmpl, err := template.New(path).Option("missingkey=error").Parse(string(contents))
	if err != nil {
		return "", fmt.Errorf("failed to parse template file: %w", err)
	}

	var rendered bytes.Buffer
	if err := tmpl.Execute(&rendered, data); err != nil {
		return "", fmt.Errorf("failed to render template file: %w", err)
	}

	return rendered.String(), nil
}
