package config

import (
	"fmt"
	"strings"
	"time"

	// Embed the timezone database so APP_TIMEZONE works on minimal images.
	_ "time/tzdata"
)

type AppConfig struct {
	Name                   string `env:"APP_NAME" envDefault:"go-starter-api"`
	Env                    string `env:"APP_ENV" envDefault:"local"`
	Host                   string `env:"APP_HOST" envDefault:"0.0.0.0"`
	Port                   string `env:"APP_PORT"`
	PlatformPort           string `env:"PORT"`
	ShutdownTimeoutSeconds int    `env:"APP_SHUTDOWN_TIMEOUT_SECONDS" envDefault:"10"`
	// Timezone decides when a "day" starts for the daily limits.
	Timezone string `env:"APP_TIMEZONE" envDefault:"Asia/Jakarta"`
}

func (c AppConfig) IsProduction() bool {
	return strings.EqualFold(strings.TrimSpace(c.Env), "production")
}

// Location returns the configured timezone, falling back to UTC if it is
// invalid. Validate rejects invalid values at startup.
func (c AppConfig) Location() *time.Location {
	location, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return time.UTC
	}

	return location
}

func (c AppConfig) Validate() error {
	if _, err := time.LoadLocation(c.Timezone); err != nil {
		return fmt.Errorf("APP_TIMEZONE %q is not a valid timezone: %w", c.Timezone, err)
	}

	return nil
}

func (c AppConfig) Address() string {
	return c.Host + ":" + c.ListenPort()
}

func (c AppConfig) ListenPort() string {
	if strings.TrimSpace(c.Port) != "" {
		return c.Port
	}
	if strings.TrimSpace(c.PlatformPort) != "" {
		return c.PlatformPort
	}

	return "8080"
}
