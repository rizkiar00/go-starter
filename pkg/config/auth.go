package config

import "time"

type AuthConfig struct {
	// CookieName is the HttpOnly cookie that carries the access token for browser clients.
	CookieName string `env:"AUTH_COOKIE_NAME" envDefault:"access_token"`
	// CookieSecure marks the cookie as HTTPS-only. Browsers still accept Secure
	// cookies on http://localhost, so this can stay true during local development.
	CookieSecure bool `env:"AUTH_COOKIE_SECURE" envDefault:"true"`

	// LoginMaxFailedAttempts is how many wrong passwords one username may have
	// inside LoginLockMinutes before login is temporarily blocked.
	LoginMaxFailedAttempts int `env:"AUTH_LOGIN_MAX_FAILED_ATTEMPTS" envDefault:"5"`
	LoginLockMinutes       int `env:"AUTH_LOGIN_LOCK_MINUTES" envDefault:"15"`
}

func (c AuthConfig) LoginLockDuration() time.Duration {
	if c.LoginLockMinutes <= 0 {
		return 15 * time.Minute
	}

	return time.Duration(c.LoginLockMinutes) * time.Minute
}

func (c AuthConfig) MaxFailedLoginAttempts() int {
	if c.LoginMaxFailedAttempts <= 0 {
		return 5
	}

	return c.LoginMaxFailedAttempts
}

func (c AuthConfig) AccessTokenCookieName() string {
	if c.CookieName == "" {
		return "access_token"
	}

	return c.CookieName
}
