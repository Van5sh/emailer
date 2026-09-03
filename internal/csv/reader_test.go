package csv

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadEmailsWithSharedTemplateAndRowData(t *testing.T) {
	directory := t.TempDir()
	templatePath := filepath.Join(directory, "welcome.html")
	csvPath := filepath.Join(directory, "emails.csv")

	if err := os.WriteFile(templatePath, []byte("<p>{{.name}}: {{.subject}}</p>"), 0o600); err != nil {
		t.Fatalf("write template: %v", err)
	}
	if err := os.WriteFile(csvPath, []byte("email,subject,name\nalice@example.com,Welcome,Alice\n"), 0o600); err != nil {
		t.Fatalf("write CSV: %v", err)
	}

	emails, err := ReadEmails(csvPath, templatePath)
	if err != nil {
		t.Fatalf("read emails: %v", err)
	}

	if len(emails) != 1 {
		t.Fatalf("email count = %d, want 1", len(emails))
	}
	if got, want := emails[0].Body, "<p>Alice: Welcome</p>"; got != want {
		t.Errorf("body = %q, want %q", got, want)
	}
	if !emails[0].IsHTML {
		t.Error("IsHTML = false, want true")
	}
}
