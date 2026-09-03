package email

import (
	"fmt"
	"net/smtp"
	"strings"
)

type EmailSender interface {
	SendEmail(message Email) error
}

type SMTPSender struct {
	host     string
	port     string
	username string
	password string
	from     string
}

func NewSMTPSender(host string, port string, username string, password string, from string) *SMTPSender {
	return &SMTPSender{
		host:     host,
		port:     port,
		username: username,
		password: password,
		from:     from,
	}
}

func (s *SMTPSender) SendEmail(message Email) error {
	addr := s.host + ":" + s.port
	auth := smtp.PlainAuth("", s.username, s.password, s.host)
	contentType := "text/plain"
	if message.IsHTML {
		contentType = "text/html"
	}

	mimeMessage := strings.Join([]string{
		"From: " + s.from,
		"To: " + message.To,
		"Subject: " + message.Subject,
		"MIME-Version: 1.0",
		"Content-Type: " + contentType + "; charset=UTF-8",
		"",
		message.Body,
		"",
	}, "\r\n")

	if err := smtp.SendMail(addr, auth, s.from, []string{message.To}, []byte(mimeMessage)); err != nil {
		return fmt.Errorf("failed to send email: %w", err)
	}

	return nil
}
