package email

import (
	"github.com/rizkiar00/go-starter/internal/repository/email/logger"
	"github.com/rizkiar00/go-starter/internal/repository/email/resend"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/sirupsen/logrus"
	"go.uber.org/dig"
)

// Register picks the provider from EMAIL_PROVIDER: "resend" (default) sends
// real email, "log" writes codes to the server log for local development.
func Register(container *dig.Container) error {
	return container.Provide(func(cfg config.Config, log *logrus.Logger) Repository {
		if cfg.Email.ProviderValue() == config.EmailProviderLog {
			return logger.New(log)
		}
		return resend.New(cfg)
	})
}
