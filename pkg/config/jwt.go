package config

import (
	"errors"
	"strings"
	"time"
)

const (
	defaultJWTSecret   = "local-secret"
	minJWTSecretLength = 32
)

// Placeholder secrets that ship in the example env files.
var placeholderJWTSecrets = map[string]bool{
	defaultJWTSecret:       true,
	"change-me":            true,
	"change-me-for-docker": true,
}

type JWTConfig struct {
	Secret           string `env:"JWT_SECRET" envDefault:"local-secret"`
	ExpiresInSeconds int    `env:"JWT_EXPIRES_IN_SECONDS" envDefault:"3600"`
}

func (c JWTConfig) ExpiresIn() time.Duration {
	return time.Duration(c.ExpiresInSeconds) * time.Second
}

// Validate refuses unsafe JWT settings in production. Local environments keep
// the default secret so the project still runs without extra setup.
func (c JWTConfig) Validate(appEnv string) error {
	if c.ExpiresInSeconds <= 0 {
		return errors.New("JWT_EXPIRES_IN_SECONDS must be greater than 0")
	}
	if !strings.EqualFold(strings.TrimSpace(appEnv), "production") {
		return nil
	}

	secret := strings.TrimSpace(c.Secret)
	if secret == "" || placeholderJWTSecrets[secret] {
		return errors.New("JWT_SECRET must be set to a real secret when APP_ENV=production")
	}
	if len(secret) < minJWTSecretLength {
		return errors.New("JWT_SECRET must be at least 32 characters when APP_ENV=production")
	}

	return nil
}
