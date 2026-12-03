package impl

import (
	"context"
	"errors"

	"github.com/rizkiar00/go-starter/internal/entity"
	"github.com/rizkiar00/go-starter/internal/model"
	"github.com/rizkiar00/go-starter/pkg/constant"
	"gorm.io/gorm"
)

type repository struct {
	db model.Database
}

func New(db model.Database) *repository {
	return &repository{db: db}
}

func (r *repository) Reserve(ctx context.Context, eventType string, actorType string, actorKey string, limits []model.UsageLimit) (string, error) {
	if r.db == nil {
		return "", errors.New(constant.MessageDatabaseNotConfigured)
	}

	exceeded := ""
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// One lock per event type serializes check-and-record. Traffic here is
		// small, so the brief wait is cheaper than overshooting a quota.
		if err := tx.Exec("SELECT pg_advisory_xact_lock(hashtext(?))", "usage:"+eventType).Error; err != nil {
			return err
		}

		for _, limit := range limits {
			count, err := count(tx, limit.Filter)
			if err != nil {
				return err
			}
			if count >= limit.Max {
				exceeded = limit.Name
				return nil
			}
		}

		return tx.Create(&entity.UsageEvent{EventType: eventType, ActorType: actorType, ActorKey: actorKey}).Error
	})

	return exceeded, err
}

func (r *repository) Count(ctx context.Context, filter model.UsageFilter) (int64, error) {
	if r.db == nil {
		return 0, errors.New(constant.MessageDatabaseNotConfigured)
	}

	return count(r.db.WithContext(ctx), filter)
}

func (r *repository) Record(ctx context.Context, eventType string, actorType string, actorKey string) error {
	if r.db == nil {
		return errors.New(constant.MessageDatabaseNotConfigured)
	}

	return r.db.WithContext(ctx).Create(&entity.UsageEvent{EventType: eventType, ActorType: actorType, ActorKey: actorKey}).Error
}

func (r *repository) Delete(ctx context.Context, eventType string, actorKey string) error {
	if r.db == nil {
		return errors.New(constant.MessageDatabaseNotConfigured)
	}

	return r.db.WithContext(ctx).
		Where("event_type = ? AND actor_key = ?", eventType, actorKey).
		Delete(&entity.UsageEvent{}).Error
}

func count(db *gorm.DB, filter model.UsageFilter) (int64, error) {
	query := db.Model(&entity.UsageEvent{}).
		Where("event_type = ? AND created_at >= ?", filter.EventType, filter.Since)
	if filter.ActorType != "" {
		query = query.Where("actor_type = ?", filter.ActorType)
	}
	if filter.ActorKey != "" {
		query = query.Where("actor_key = ?", filter.ActorKey)
	}

	var total int64
	err := query.Count(&total).Error
	return total, err
}
