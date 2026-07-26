package email

import (
	"fmt"
	"strings"
)

type EmailService struct {
	validator EmailValidator
	sender    EmailSender
}

func NewEmailService(validator EmailValidator, sender EmailSender) *EmailService {
	return &EmailService{
		validator: validator,
		sender:    sender,
	}
}

func (s *EmailService) SendEmail(to string, subject string, body string) error {
	if !s.validator.ValidateEmail(to) {
		return fmt.Errorf("invalid recipient email: %s", to)
	}

	if strings.TrimSpace(subject) == "" {
		return fmt.Errorf("subject cannot be empty")
	}

	if strings.TrimSpace(body) == "" {
		return fmt.Errorf("body cannot be empty")
	}

	return s.sender.SendEmail(to, subject, body)
}
