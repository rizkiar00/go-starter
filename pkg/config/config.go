package config

import (
	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type Config struct {
	AppConfig AppConfig
	Auth      AuthConfig
	Database  DatabaseConfig
	HTTP      HTTPConfig
	JWT       JWTConfig
	Log       LogConfig
	Email     EmailConfig
	Quota     QuotaConfig
}

func New() (Config, error) {
	_ = godotenv.Load()

	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

// Validate rejects settings that would make the server unsafe or broken. It
// runs once at server startup.
func (c Config) Validate() error {
	production := c.AppConfig.IsProduction()
	validators := []func() error{
		c.AppConfig.Validate,
		func() error { return c.JWT.Validate(c.AppConfig.Env) },
		func() error { return c.Email.Validate(production) },
		c.Quota.Validate,
	}
	for _, validate := range validators {
		if err := validate(); err != nil {
			return err
		}
	}

	return nil
}
