package attempt

import (
	"context"
	"testing"
	"time"
)

func newLocalLimiter(max int, window time.Duration) (*Limiter, *time.Time) {
	clock := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	limiter := New(nil, "test", max, window)
	limiter.now = func() time.Time { return clock }
	return limiter, &clock
}

func TestLimiterBlocksAfterMaxFailures(t *testing.T) {
	ctx := context.Background()
	limiter, _ := newLocalLimiter(3, time.Minute)

	for i := 0; i < 2; i++ {
		limiter.RecordFailure(ctx, "rizki")
	}
	if limiter.Blocked(ctx, "rizki") {
		t.Fatal("blocked before reaching the limit")
	}

	limiter.RecordFailure(ctx, "rizki")
	if !limiter.Blocked(ctx, "rizki") {
		t.Fatal("not blocked after reaching the limit")
	}
	if limiter.Blocked(ctx, "someone-else") {
		t.Fatal("other keys must not be affected")
	}
}

func TestLimiterUnblocksAfterWindow(t *testing.T) {
	ctx := context.Background()
	limiter, clock := newLocalLimiter(1, time.Minute)

	limiter.RecordFailure(ctx, "rizki")
	if !limiter.Blocked(ctx, "rizki") {
		t.Fatal("expected key to be blocked")
	}

	*clock = clock.Add(time.Minute)
	if limiter.Blocked(ctx, "rizki") {
		t.Fatal("expected block to expire after the window")
	}
}

func TestLimiterReset(t *testing.T) {
	ctx := context.Background()
	limiter, _ := newLocalLimiter(1, time.Minute)

	limiter.RecordFailure(ctx, "rizki")
	limiter.Reset(ctx, "rizki")
	if limiter.Blocked(ctx, "rizki") {
		t.Fatal("expected reset to clear failures")
	}
}
