package usage

import (
	"context"

	"github.com/rizkiar00/go-starter/internal/model"
)

type Repository interface {
	// Reserve checks every limit and, when none is reached, records one event,
	// all under a lock so concurrent requests cannot overshoot a quota. It
	// returns the name of the first limit that was already reached, or "".
	Reserve(ctx context.Context, eventType string, actorType string, actorKey string, limits []model.UsageLimit) (string, error)
	Count(ctx context.Context, filter model.UsageFilter) (int64, error)
	Record(ctx context.Context, eventType string, actorType string, actorKey string) error
	Delete(ctx context.Context, eventType string, actorKey string) error
}
