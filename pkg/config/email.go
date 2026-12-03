package config

import (
	"errors"
	"fmt"
	"strings"
)

const (
	EmailProviderResend = "resend"
	// EmailProviderLog writes codes to the server log instead of sending them.
	// For local development only.
	EmailProviderLog = "log"
)

type EmailConfig struct {
	Provider     string `env:"EMAIL_PROVIDER" envDefault:"resend"`
	From         string `env:"EMAIL_FROM"`
	ResendAPIKey string `env:"RESEND_API_KEY"`
}

func (c EmailConfig) IsConfigured() bool {
	return strings.TrimSpace(c.From) != "" && strings.TrimSpace(c.ResendAPIKey) != ""
}

func (c EmailConfig) ProviderValue() string {
	if strings.TrimSpace(c.Provider) == "" {
		return EmailProviderResend
	}

	return strings.ToLower(strings.TrimSpace(c.Provider))
}

func (c EmailConfig) Validate(production bool) error {
	switch c.ProviderValue() {
	case EmailProviderLog:
		if production {
			return errors.New("EMAIL_PROVIDER=log is for local development and is not allowed when APP_ENV=production")
		}
	case EmailProviderResend:
		if production && !c.IsConfigured() {
			return errors.New("EMAIL_FROM and RESEND_API_KEY are required when APP_ENV=production")
		}
	default:
		return fmt.Errorf("EMAIL_PROVIDER must be %q or %q", EmailProviderResend, EmailProviderLog)
	}

	return nil
}
