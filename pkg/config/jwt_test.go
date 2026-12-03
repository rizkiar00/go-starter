package config

import (
	"strings"
	"testing"
)

func TestJWTConfigValidate(t *testing.T) {
	strongSecret := strings.Repeat("a", minJWTSecretLength)

	tests := []struct {
		name    string
		env     string
		secret  string
		expires int
		wantErr bool
	}{
		{name: "local allows default secret", env: "local", secret: defaultJWTSecret, expires: 3600},
		{name: "production rejects default secret", env: "production", secret: defaultJWTSecret, expires: 3600, wantErr: true},
		{name: "production rejects example secret", env: "production", secret: "change-me", expires: 3600, wantErr: true},
		{name: "production rejects empty secret", env: "production", secret: "  ", expires: 3600, wantErr: true},
		{name: "production rejects short secret", env: "production", secret: "short-but-custom", expires: 3600, wantErr: true},
		{name: "production env is case insensitive", env: "Production", secret: defaultJWTSecret, expires: 3600, wantErr: true},
		{name: "production accepts strong secret", env: "production", secret: strongSecret, expires: 3600},
		{name: "rejects non-positive expiry", env: "local", secret: defaultJWTSecret, expires: 0, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := JWTConfig{Secret: tt.secret, ExpiresInSeconds: tt.expires}
			err := cfg.Validate(tt.env)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Validate(%q) error = %v, wantErr %v", tt.env, err, tt.wantErr)
			}
		})
	}
}
