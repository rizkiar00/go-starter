package impl

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"time"

	"github.com/rizkiar00/go-starter/internal/model"
	usageRepo "github.com/rizkiar00/go-starter/internal/repository/db/usage"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/constant"
	"github.com/rizkiar00/go-starter/pkg/customerror"
)

// nowFunc is replaced in tests.
var nowFunc = time.Now

const (
	limitGuestHourly = "guest_hourly"
	limitGuestDaily  = "guest_daily"
	limitUserHourly  = "user_hourly"
	limitDaily       = "daily"
)

// writeQuota limits Test DB changes (create, update, delete):
//   - guests: per IP per rolling hour, and all guests together per day
//   - users: per account per rolling hour
//   - everyone except admins together per day
//
// A day starts at midnight in APP_TIMEZONE. Admins are neither limited nor counted.
type writeQuota struct {
	cfg   config.Config
	usage usageRepo.Repository
}

func newWriteQuota(cfg config.Config, usage usageRepo.Repository) *writeQuota {
	return &writeQuota{cfg: cfg, usage: usage}
}

// Reserve records one change for the actor, or returns a 429 error naming the
// limit that was reached.
func (q *writeQuota) Reserve(ctx context.Context, actor model.Actor) error {
	if actor.IsAdmin() {
		return nil
	}

	now := nowFunc()
	hourAgo := now.Add(-time.Hour)
	dayStart := startOfDay(now, q.cfg.AppConfig.Location())
	limits := q.cfg.Quota
	daily := model.UsageLimit{
		Name:   limitDaily,
		Filter: model.UsageFilter{EventType: constant.UsageEventTestDBWrite, Since: dayStart},
		Max:    int64(limits.TestDBDailyLimit),
	}

	var actorType, actorKey string
	var checks []model.UsageLimit
	if actor.IsGuest() {
		actorType, actorKey = constant.ActorTypeGuest, q.guestKey(actor.IP)
		checks = []model.UsageLimit{
			{
				Name:   limitGuestHourly,
				Filter: model.UsageFilter{EventType: constant.UsageEventTestDBWrite, ActorType: actorType, ActorKey: actorKey, Since: hourAgo},
				Max:    int64(limits.TestDBGuestHourlyLimit),
			},
			{
				Name:   limitGuestDaily,
				Filter: model.UsageFilter{EventType: constant.UsageEventTestDBWrite, ActorType: actorType, Since: dayStart},
				Max:    int64(limits.TestDBGuestDailyLimit),
			},
			daily,
		}
	} else {
		actorType, actorKey = constant.ActorTypeUser, "user:"+actor.UserID
		checks = []model.UsageLimit{
			{
				Name:   limitUserHourly,
				Filter: model.UsageFilter{EventType: constant.UsageEventTestDBWrite, ActorType: actorType, ActorKey: actorKey, Since: hourAgo},
				Max:    int64(limits.TestDBUserHourlyLimit),
			},
			daily,
		}
	}

	exceeded, err := q.usage.Reserve(ctx, constant.UsageEventTestDBWrite, actorType, actorKey, checks)
	if err != nil {
		return err
	}

	return limitError(exceeded)
}

func limitError(name string) error {
	switch name {
	case "":
		return nil
	case limitGuestHourly:
		return customerror.New(constant.CodeGuestLimit, constant.MessageGuestLimitReached, http.StatusTooManyRequests)
	case limitGuestDaily:
		return customerror.New(constant.CodeGuestLimit, constant.MessageGuestDailyClosed, http.StatusTooManyRequests)
	case limitUserHourly:
		return customerror.TooManyRequests(constant.MessageUserLimitReached)
	default:
		return customerror.TooManyRequests(constant.MessageDailyLimitReached)
	}
}

// guestKey identifies a guest without storing the raw IP. IPv6 addresses are
// grouped by /64, because one connection usually owns a whole /64 and could
// otherwise rotate addresses to dodge the limit.
func (q *writeQuota) guestKey(ip string) string {
	network := ip
	if parsed := net.ParseIP(ip); parsed != nil {
		if v4 := parsed.To4(); v4 != nil {
			network = v4.String()
		} else {
			network = parsed.Mask(net.CIDRMask(64, 128)).String() + "/64"
		}
	}

	mac := hmac.New(sha256.New, []byte(q.cfg.JWT.Secret))
	mac.Write([]byte("guest-ip:" + network))
	return "ip:" + hex.EncodeToString(mac.Sum(nil))[:32]
}

func startOfDay(now time.Time, location *time.Location) time.Time {
	year, month, day := now.In(location).Date()
	return time.Date(year, month, day, 0, 0, 0, 0, location)
}
