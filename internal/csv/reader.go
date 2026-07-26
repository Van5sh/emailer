package csv

import (
	"encoding/csv"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/Van5sh/emailer/internal/email"
)

func ReadEmails(filePath string) ([]email.Email, error) {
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

	if len(header) != 3 || strings.ToLower(strings.TrimSpace(header[0])) != "email" || strings.ToLower(strings.TrimSpace(header[1])) != "subject" || strings.ToLower(strings.TrimSpace(header[2])) != "body" {
		return nil, fmt.Errorf("invalid CSV header: expected columns email,subject,body")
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

		if len(record) != 3 {
			return nil, fmt.Errorf("invalid CSV row: expected 3 columns, got %d", len(record))
		}

		emails = append(emails, email.Email{
			To:      strings.TrimSpace(record[0]),
			Subject: strings.TrimSpace(record[1]),
			Body:    strings.TrimSpace(record[2]),
		})
	}

	return emails, nil
}
