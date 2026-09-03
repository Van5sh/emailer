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

func (s *EmailService) SendEmail(message Email) error {
	if !s.validator.ValidateEmail(message.To) {
		return fmt.Errorf("invalid recipient email: %s", message.To)
	}

	if strings.TrimSpace(message.Subject) == "" {
		return fmt.Errorf("subject cannot be empty")
	}

	if strings.TrimSpace(message.Body) == "" {
		return fmt.Errorf("body cannot be empty")
	}

	return s.sender.SendEmail(message)
}
