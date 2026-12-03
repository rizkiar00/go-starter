package config

import "fmt"

// QuotaConfig caps how much the public can write, so a flood of bot traffic
// cannot fill the database or run up the email bill. Daily limits reset at
// midnight in APP_TIMEZONE; hourly limits are a rolling 60 minutes. Admins are
// not limited and not counted.
type QuotaConfig struct {
	// Test DB changes (create, update, delete) per guest IP per hour.
	TestDBGuestHourlyLimit int `env:"TEST_DB_GUEST_HOURLY_LIMIT" envDefault:"10"`
	// Test DB changes per signed-in user per hour.
	TestDBUserHourlyLimit int `env:"TEST_DB_USER_HOURLY_LIMIT" envDefault:"50"`
	// Test DB changes by all guests together per day.
	TestDBGuestDailyLimit int `env:"TEST_DB_GUEST_DAILY_LIMIT" envDefault:"200"`
	// Test DB changes by guests and users together per day.
	TestDBDailyLimit int `env:"TEST_DB_DAILY_LIMIT" envDefault:"500"`
	// Verification and reset emails sent per day, across all users.
	EmailDailyLimit int `env:"EMAIL_DAILY_LIMIT" envDefault:"50"`
	// Guest-created Test DB rows older than this are deleted permanently.
	GuestDataRetentionDays int `env:"GUEST_DATA_RETENTION_DAYS" envDefault:"30"`
}

func (c QuotaConfig) Validate() error {
	limits := map[string]int{
		"TEST_DB_GUEST_HOURLY_LIMIT": c.TestDBGuestHourlyLimit,
		"TEST_DB_USER_HOURLY_LIMIT":  c.TestDBUserHourlyLimit,
		"TEST_DB_GUEST_DAILY_LIMIT":  c.TestDBGuestDailyLimit,
		"TEST_DB_DAILY_LIMIT":        c.TestDBDailyLimit,
		"EMAIL_DAILY_LIMIT":          c.EmailDailyLimit,
		"GUEST_DATA_RETENTION_DAYS":  c.GuestDataRetentionDays,
	}
	for name, value := range limits {
		if value <= 0 {
			return fmt.Errorf("%s must be greater than 0", name)
		}
	}

	return nil
}
