package impl

import (
	"context"
	"net/http"
	"time"

	"github.com/rizkiar00/go-starter/internal/model"
	usageRepo "github.com/rizkiar00/go-starter/internal/repository/db/usage"
	"github.com/rizkiar00/go-starter/pkg/constant"
	"github.com/rizkiar00/go-starter/pkg/customerror"
)

// LoginAttemptLimiter tracks failed logins per username.
type LoginAttemptLimiter interface {
	Blocked(ctx context.Context, key string) bool
	RecordFailure(ctx context.Context, key string)
	Reset(ctx context.Context, key string)
}

// DBLoginAttempts keeps failed logins in usage_events, so the count is shared
// by every app instance and survives restarts.
type DBLoginAttempts struct {
	usage  usageRepo.Repository
	max    int64
	window time.Duration
}

func NewDBLoginAttempts(usage usageRepo.Repository, max int, window time.Duration) *DBLoginAttempts {
	return &DBLoginAttempts{usage: usage, max: int64(max), window: window}
}

// Blocked fails open when the count cannot be read, so a database hiccup
// does not lock everyone out; the login query itself will fail anyway.
func (l *DBLoginAttempts) Blocked(ctx context.Context, key string) bool {
	count, err := l.usage.Count(ctx, model.UsageFilter{
		EventType: constant.UsageEventLoginFailed,
		ActorKey:  loginKey(key),
		Since:     time.Now().Add(-l.window),
	})
	return err == nil && count >= l.max
}

func (l *DBLoginAttempts) RecordFailure(ctx context.Context, key string) {
	_ = l.usage.Record(ctx, constant.UsageEventLoginFailed, constant.ActorTypeUser, loginKey(key))
}

func (l *DBLoginAttempts) Reset(ctx context.Context, key string) {
	_ = l.usage.Delete(ctx, constant.UsageEventLoginFailed, loginKey(key))
}

func loginKey(username string) string {
	return "login:" + username
}

// ensureEmailCapacity rejects early when today's email budget is spent. It
// runs before any account lookup, so the answer does not reveal whether an
// email address is registered.
func (u *usecase) ensureEmailCapacity(ctx context.Context) error {
	count, err := u.usage.Count(ctx, model.UsageFilter{
		EventType: constant.UsageEventEmailSent,
		Since:     u.startOfToday(),
	})
	if err != nil {
		return err
	}
	if count >= int64(u.cfg.Quota.EmailDailyLimit) {
		return emailLimitError()
	}

	return nil
}

// reserveEmail counts one email against today's budget, right before sending.
func (u *usecase) reserveEmail(ctx context.Context) error {
	exceeded, err := u.usage.Reserve(ctx, constant.UsageEventEmailSent, constant.ActorTypeSystem, "all", []model.UsageLimit{{
		Name:   "email_daily",
		Filter: model.UsageFilter{EventType: constant.UsageEventEmailSent, Since: u.startOfToday()},
		Max:    int64(u.cfg.Quota.EmailDailyLimit),
	}})
	if err != nil {
		return err
	}
	if exceeded != "" {
		return emailLimitError()
	}

	return nil
}

func (u *usecase) startOfToday() time.Time {
	location := u.cfg.AppConfig.Location()
	year, month, day := time.Now().In(location).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, location)
}

func emailLimitError() error {
	return customerror.New(constant.CodeTooManyRequests, constant.MessageEmailDailyLimit, http.StatusTooManyRequests)
}
