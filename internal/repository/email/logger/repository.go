// Package logger is an email provider for local development: instead of
// sending, it writes the code to the server log. config.EmailConfig.Validate
// refuses it when APP_ENV=production.
package logger

import (
	"context"

	"github.com/sirupsen/logrus"
)

type Repository struct {
	logger *logrus.Logger
}

func New(logger *logrus.Logger) *Repository {
	return &Repository{logger: logger}
}

func (r *Repository) SendVerificationCode(_ context.Context, to string, _ string, code string) error {
	r.log("verification", to, code)
	return nil
}

func (r *Repository) SendPasswordResetCode(_ context.Context, to string, _ string, code string) error {
	r.log("password reset", to, code)
	return nil
}

func (r *Repository) log(kind string, to string, code string) {
	r.logger.WithFields(logrus.Fields{
		"to":   to,
		"code": code,
	}).Warn("EMAIL_PROVIDER=log: " + kind + " email not sent, use this code")
}
