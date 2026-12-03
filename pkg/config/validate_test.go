package config

import "testing"

func TestEmailConfigValidate(t *testing.T) {
	tests := []struct {
		name       string
		cfg        EmailConfig
		production bool
		wantErr    bool
	}{
		{name: "log provider is fine locally", cfg: EmailConfig{Provider: "log"}},
		{name: "log provider is refused in production", cfg: EmailConfig{Provider: "log"}, production: true, wantErr: true},
		{name: "resend without key is fine locally", cfg: EmailConfig{Provider: "resend"}},
		{name: "resend without key is refused in production", cfg: EmailConfig{Provider: "resend"}, production: true, wantErr: true},
		{name: "configured resend works in production", cfg: EmailConfig{Provider: "resend", From: "a@b.c", ResendAPIKey: "k"}, production: true},
		{name: "unknown provider is refused", cfg: EmailConfig{Provider: "smtp"}, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.cfg.Validate(tt.production); (err != nil) != tt.wantErr {
				t.Fatalf("error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestQuotaConfigValidate(t *testing.T) {
	valid := QuotaConfig{TestDBGuestHourlyLimit: 10, TestDBUserHourlyLimit: 50, TestDBGuestDailyLimit: 200, TestDBDailyLimit: 500, EmailDailyLimit: 50, GuestDataRetentionDays: 30}
	if err := valid.Validate(); err != nil {
		t.Fatal(err)
	}

	invalid := valid
	invalid.EmailDailyLimit = 0
	if err := invalid.Validate(); err == nil {
		t.Fatal("a zero limit must be rejected")
	}
}

func TestAppConfigValidateTimezone(t *testing.T) {
	if err := (AppConfig{Timezone: "Asia/Jakarta"}).Validate(); err != nil {
		t.Fatal(err)
	}
	if err := (AppConfig{Timezone: "Mars/Olympus"}).Validate(); err == nil {
		t.Fatal("an unknown timezone must be rejected")
	}
}
