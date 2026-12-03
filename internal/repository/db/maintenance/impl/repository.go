package impl

import (
	"context"
	"errors"
	"time"

	"github.com/rizkiar00/go-starter/internal/model"
	"github.com/rizkiar00/go-starter/pkg/constant"
)

type repository struct {
	db model.Database
}

func New(db model.Database) *repository {
	return &repository{db: db}
}

// Cutoffs are computed in SQL from now() so they do not depend on the app
// server clock or on how timestamp columns store time zones.

func (r *repository) ClaimJob(ctx context.Context, name string, interval time.Duration) (bool, error) {
	if r.db == nil {
		return false, errors.New(constant.MessageDatabaseNotConfigured)
	}

	result := r.db.WithContext(ctx).Exec(`
		INSERT INTO `+constant.TableAppJobs+` (job_name, last_run_at)
		VALUES (?, now())
		ON CONFLICT (job_name) DO UPDATE SET last_run_at = EXCLUDED.last_run_at
		WHERE app_jobs.last_run_at < now() - make_interval(secs => ?)`,
		name, interval.Seconds())
	if result.Error != nil {
		return false, result.Error
	}

	return result.RowsAffected == 1, nil
}

func (r *repository) DeleteGuestTestRows(ctx context.Context, olderThan time.Duration) (int64, error) {
	return r.exec(ctx, `
		DELETE FROM `+constant.TableTestTable+`
		WHERE created_by IS NULL
			AND created_at < now() - make_interval(secs => ?)`,
		olderThan.Seconds())
}

func (r *repository) DeleteUsageEvents(ctx context.Context, olderThan time.Duration) (int64, error) {
	return r.exec(ctx, `
		DELETE FROM `+constant.TableUsageEvents+`
		WHERE created_at < now() - make_interval(secs => ?)`,
		olderThan.Seconds())
}

func (r *repository) DeleteExpiredRevokedTokens(ctx context.Context) (int64, error) {
	return r.exec(ctx, `DELETE FROM `+constant.TableRevokedTokens+` WHERE expires_at < now()`)
}

func (r *repository) DeleteExpiredCodes(ctx context.Context, olderThan time.Duration) (int64, error) {
	verifications, err := r.exec(ctx, `
		DELETE FROM `+constant.TableEmailVerifications+`
		WHERE expires_at < now() - make_interval(secs => ?)`,
		olderThan.Seconds())
	if err != nil {
		return 0, err
	}

	resets, err := r.exec(ctx, `
		DELETE FROM `+constant.TablePasswordResets+`
		WHERE expires_at < now() - make_interval(secs => ?)`,
		olderThan.Seconds())

	return verifications + resets, err
}

func (r *repository) exec(ctx context.Context, sql string, args ...interface{}) (int64, error) {
	if r.db == nil {
		return 0, errors.New(constant.MessageDatabaseNotConfigured)
	}

	result := r.db.WithContext(ctx).Exec(sql, args...)
	return result.RowsAffected, result.Error
}
