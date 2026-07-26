package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	SMTPHost     string
	SMTPPort     string
	SMTPUsername string
	SMTPPassword string
	SenderEmail  string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	cfg := &Config{
		SMTPHost:     strings.TrimSpace(os.Getenv("SMTP_HOST")),
		SMTPPort:     strings.TrimSpace(os.Getenv("SMTP_PORT")),
		SMTPUsername: strings.TrimSpace(os.Getenv("SMTP_USERNAME")),
		SMTPPassword: strings.TrimSpace(os.Getenv("SMTP_PASSWORD")),
		SenderEmail:  strings.TrimSpace(os.Getenv("SENDER_EMAIL")),
	}

	if cfg.SMTPHost == "" {
		return nil, fmt.Errorf("failed to load configuration: SMTP_HOST is required")
	}

	if cfg.SMTPPort == "" {
		return nil, fmt.Errorf("failed to load configuration: SMTP_PORT is required")
	}

	if _, err := strconv.Atoi(cfg.SMTPPort); err != nil {
		return nil, fmt.Errorf("failed to load configuration: SMTP_PORT must be a valid number: %w", err)
	}

	if cfg.SMTPUsername == "" {
		return nil, fmt.Errorf("failed to load configuration: SMTP_USERNAME is required")
	}

	if cfg.SMTPPassword == "" {
		return nil, fmt.Errorf("failed to load configuration: SMTP_PASSWORD is required")
	}

	if cfg.SenderEmail == "" {
		return nil, fmt.Errorf("failed to load configuration: SENDER_EMAIL is required")
	}

	return cfg, nil
}
