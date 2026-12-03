package constant

// Usage event types counted in usage_events.
const (
	UsageEventTestDBWrite = "test_db_write"
	UsageEventEmailSent   = "email_sent"
	UsageEventLoginFailed = "login_failed"
)

// Actor types recorded with usage events.
const (
	ActorTypeGuest  = "guest"
	ActorTypeUser   = "user"
	ActorTypeSystem = "system"
)
