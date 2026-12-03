package maintenance

import "context"

type Usecase interface {
	// RunDailyCleanupIfDue runs the cleanup at most once per day across all app
	// instances. It is called from write requests ("lazy cleanup"), so no cron
	// job is needed. Failures are logged and never fail the calling request.
	RunDailyCleanupIfDue(ctx context.Context)
}
