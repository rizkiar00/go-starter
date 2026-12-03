package maintenance

import (
	"context"
	"time"
)

type Repository interface {
	// ClaimJob marks the job as run now if it last ran more than interval ago.
	// It returns true for exactly one caller, even across app instances.
	ClaimJob(ctx context.Context, name string, interval time.Duration) (bool, error)
	// DeleteGuestTestRows permanently deletes Test DB rows created by guests
	// before the cutoff. Rows created by signed-in users are never touched.
	DeleteGuestTestRows(ctx context.Context, olderThan time.Duration) (int64, error)
	DeleteUsageEvents(ctx context.Context, olderThan time.Duration) (int64, error)
	DeleteExpiredRevokedTokens(ctx context.Context) (int64, error)
	// DeleteExpiredCodes removes email verification and password reset codes
	// that expired more than olderThan ago.
	DeleteExpiredCodes(ctx context.Context, olderThan time.Duration) (int64, error)
}
