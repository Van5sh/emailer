package cmd

import (
	"fmt"
	"strings"

	"github.com/Van5sh/emailer/internal/config"
	"github.com/Van5sh/emailer/internal/email"
	"github.com/spf13/cobra"
)

var (
	to       string
	subject  string
	body     string
	template string
	data     []string
	count    int
)

const maxSendCount = 100

var sendCmd = &cobra.Command{
	Use:   "send",
	Short: "Send an email using SMTP",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		recipients, err := parseRecipients(to)
		if err != nil {
			return err
		}

		if count <= 0 {
			return fmt.Errorf("count must be greater than 0")
		}

		if count > maxSendCount {
			return fmt.Errorf("count must not exceed %d", maxSendCount)
		}

		templateData, err := parseTemplateData(data)
		if err != nil {
			return err
		}

		messageBody, isHTML, err := resolveMessageBody(body, template, templateData)
		if err != nil {
			return err
		}

		validator := email.NewValidator()
		sender := email.NewSMTPSender(cfg.SMTPHost, cfg.SMTPPort, cfg.SMTPUsername, cfg.SMTPPassword, cfg.SenderEmail)
		service := email.NewEmailService(validator, sender)

		fmt.Printf("Sending %d email(s) to %s...\n\n", count, strings.Join(recipients, ","))

		var firstErr error
		totalSent := 0

		for _, recipient := range recipients {
			fmt.Printf("Recipient: %s\n", recipient)

			for attempt := 1; attempt <= count; attempt++ {
				if err := service.SendEmail(email.Email{
					To:      recipient,
					Subject: subject,
					Body:    messageBody,
					IsHTML:  isHTML,
				}); err != nil {
					fmt.Printf("[%d/%d] Failed: %v\n", attempt, count, err)
					if firstErr == nil {
						firstErr = fmt.Errorf("failed to send email to %s (%d/%d): %w", recipient, attempt, count, err)
					}
					break
				}

				fmt.Printf("[%d/%d] Email sent successfully\n", attempt, count)
				totalSent++
			}

			fmt.Println()
		}

		if firstErr != nil {
			return firstErr
		}

		if len(recipients) == 1 {
			fmt.Printf("Successfully sent %d email(s) to %s\n", totalSent, recipients[0])
			return nil
		}

		fmt.Printf("Successfully sent %d email(s) to %d recipient(s)\n", totalSent, len(recipients))
		return nil
	},
}

func parseRecipients(value string) ([]string, error) {
	rawRecipients := strings.Split(value, ",")
	recipients := make([]string, 0, len(rawRecipients))

	for _, recipient := range rawRecipients {
		trimmed := strings.TrimSpace(recipient)
		if trimmed == "" {
			continue
		}

		recipients = append(recipients, trimmed)
	}

	if len(recipients) == 0 {
		return nil, fmt.Errorf("at least one recipient is required")
	}

	return recipients, nil
}

func resolveMessageBody(body string, templatePath string, templateData map[string]string) (string, bool, error) {
	trimmedBody := strings.TrimSpace(body)
	trimmedTemplatePath := strings.TrimSpace(templatePath)

	switch {
	case trimmedBody == "" && trimmedTemplatePath == "":
		return "", false, fmt.Errorf("either body or template is required")
	case trimmedBody != "" && trimmedTemplatePath != "":
		return "", false, fmt.Errorf("use either body or template, not both")
	case trimmedTemplatePath != "":
		contents, err := email.RenderTemplateFile(trimmedTemplatePath, templateData)
		if err != nil {
			return "", false, err
		}

		return contents, true, nil
	default:
		return trimmedBody, false, nil
	}
}

func parseTemplateData(values []string) (map[string]string, error) {
	data := make(map[string]string, len(values))
	for _, value := range values {
		key, content, found := strings.Cut(value, "=")
		key = strings.TrimSpace(key)
		if !found || key == "" {
			return nil, fmt.Errorf("invalid template data %q: use key=value", value)
		}

		data[key] = content
	}

	return data, nil
}

func init() {
	sendCmd.Flags().StringVarP(&to, "to", "t", "", "Recipient email address")
	sendCmd.Flags().StringVarP(&subject, "subject", "s", "", "Email subject")
	sendCmd.Flags().StringVarP(&body, "body", "b", "", "Email body")
	sendCmd.Flags().StringVar(&template, "template", "", "HTML template file path")
	sendCmd.Flags().StringArrayVar(&data, "data", nil, "Template value in key=value form; may be repeated")
	sendCmd.Flags().IntVarP(&count, "count", "c", 1, "Number of emails to send")

	_ = sendCmd.MarkFlagRequired("to")
	_ = sendCmd.MarkFlagRequired("subject")

	rootCmd.AddCommand(sendCmd)
}
