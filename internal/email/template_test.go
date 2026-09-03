package email

import (
	"os"
	"path/filepath"
	"testing"
)

func TestRenderTemplateFile(t *testing.T) {
	templatePath := filepath.Join(t.TempDir(), "welcome.html")
	if err := os.WriteFile(templatePath, []byte("<p>Hello {{.name}}</p>"), 0o600); err != nil {
		t.Fatalf("write template: %v", err)
	}

	got, err := RenderTemplateFile(templatePath, map[string]string{"name": "Alex & Sam"})
	if err != nil {
		t.Fatalf("render template: %v", err)
	}

	if want := "<p>Hello Alex &amp; Sam</p>"; got != want {
		t.Errorf("rendered template = %q, want %q", got, want)
	}
}
