package impl

import (
	"context"
	"time"

	maintenanceRepo "github.com/rizkiar00/go-starter/internal/repository/db/maintenance"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/sirupsen/logrus"
)

const (
	dailyCleanupJob      = "daily_cleanup"
	dailyCleanupInterval = 24 * time.Hour
	cleanupTimeout       = 20 * time.Second

	// Usage events only matter inside the longest quota window (one calendar
	// day); two days leaves a margin for time zones.
	usageEventRetention = 48 * time.Hour
	// Keep expired codes a day so recent rate-limit history stays readable.
	expiredCodeRetention = 24 * time.Hour
)

type usecase struct {
	cfg    config.Config
	repo   maintenanceRepo.Repository
	logger *logrus.Logger
}

func New(cfg config.Config, repo maintenanceRepo.Repository, logger *logrus.Logger) *usecase {
	return &usecase{cfg: cfg, repo: repo, logger: logger}
}

func (u *usecase) RunDailyCleanupIfDue(ctx context.Context) {
	// Detach from the request so a client disconnect does not cut the cleanup
	// short, but still bound how long it may take.
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), cleanupTimeout)
	defer cancel()

	claimed, err := u.repo.ClaimJob(ctx, dailyCleanupJob, dailyCleanupInterval)
	if err != nil {
		u.logger.WithError(err).Warn("daily cleanup: could not claim job")
		return
	}
	if !claimed {
		return
	}

	retention := time.Duration(u.cfg.Quota.GuestDataRetentionDays) * 24 * time.Hour
	fields := logrus.Fields{}
	steps := []struct {
		name string
		run  func() (int64, error)
	}{
		{"guest_test_rows", func() (int64, error) { return u.repo.DeleteGuestTestRows(ctx, retention) }},
		{"usage_events", func() (int64, error) { return u.repo.DeleteUsageEvents(ctx, usageEventRetention) }},
		{"revoked_tokens", func() (int64, error) { return u.repo.DeleteExpiredRevokedTokens(ctx) }},
		{"expired_codes", func() (int64, error) { return u.repo.DeleteExpiredCodes(ctx, expiredCodeRetention) }},
	}
	for _, step := range steps {
		deleted, err := step.run()
		if err != nil {
			u.logger.WithError(err).WithField("step", step.name).Warn("daily cleanup step failed")
			continue
		}
		fields[step.name] = deleted
	}

	u.logger.WithFields(fields).Info("daily cleanup finished")
}
