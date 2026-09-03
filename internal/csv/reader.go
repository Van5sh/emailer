package csv

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Van5sh/emailer/internal/email"
)

func ReadEmails(filePath string, defaultTemplatePath string) ([]email.Email, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open CSV file: %w", err)
	}
	defer file.Close()

	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true
	reader.FieldsPerRecord = -1

	header, err := reader.Read()
	if err != nil {
		return nil, fmt.Errorf("failed to read CSV header: %w", err)
	}

	if err := validateHeader(header, defaultTemplatePath); err != nil {
		return nil, err
	}

	var emails []email.Email

	for {
		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			return nil, fmt.Errorf("failed to read CSV record: %w", err)
		}

		if len(record) != len(header) {
			return nil, fmt.Errorf("invalid CSV row: expected %d columns, got %d", len(header), len(record))
		}

		message, err := parseEmailRecord(header, record, defaultTemplatePath)
		if err != nil {
			return nil, err
		}

		emails = append(emails, message)
	}

	return emails, nil
}

func validateHeader(header []string, defaultTemplatePath string) error {
	if len(header) < 2 {
		return fmt.Errorf("invalid CSV header: email and subject columns are required")
	}

	expected := []string{"email", "subject"}
	for index, column := range expected {
		if strings.ToLower(strings.TrimSpace(header[index])) != column {
			return fmt.Errorf("invalid CSV header: first columns must be email,subject")
		}
	}

	if defaultTemplatePath == "" && !hasColumn(header, "body") && !hasColumn(header, "template") {
		return fmt.Errorf("invalid CSV header: body or template column is required when --template is not provided")
	}

	return nil
}

func parseEmailRecord(header []string, record []string, defaultTemplatePath string) (email.Email, error) {
	message := email.Email{
		To:      strings.TrimSpace(record[0]),
		Subject: strings.TrimSpace(record[1]),
	}

	fields := make(map[string]string, len(header))
	for index, name := range header {
		fields[strings.TrimSpace(name)] = strings.TrimSpace(record[index])
	}

	message.Body = fields["body"]
	templatePath := fields["template"]
	if templatePath == "" {
		templatePath = strings.TrimSpace(defaultTemplatePath)
	}

	switch {
	case message.Body == "" && templatePath == "":
		return email.Email{}, fmt.Errorf("invalid CSV row for %s: either body or template is required", message.To)
	case message.Body != "" && templatePath != "":
		return email.Email{}, fmt.Errorf("invalid CSV row for %s: use either body or template", message.To)
	case templatePath == "":
		return message, nil
	}

	templateData := make(map[string]string, len(fields))
	for name, value := range fields {
		if name != "body" && name != "template" {
			templateData[name] = value
		}
	}

	contents, err := email.RenderTemplateFile(templatePath, templateData)
	if err != nil {
		return email.Email{}, fmt.Errorf("failed to prepare template for %s: %w", message.To, err)
	}

	message.Body = contents
	message.IsHTML = true
	return message, nil
}

func hasColumn(header []string, expected string) bool {
	for _, column := range header {
		if strings.EqualFold(strings.TrimSpace(column), expected) {
			return true
		}
	}

	return false
}
