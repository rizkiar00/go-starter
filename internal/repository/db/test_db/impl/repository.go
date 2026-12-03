package impl

import (
	"context"
	"errors"
	"time"

	"github.com/rizkiar00/go-starter/internal/entity"
	"github.com/rizkiar00/go-starter/internal/model"
	"github.com/rizkiar00/go-starter/pkg/constant"
	"gorm.io/gorm"
)

const selectWithUsernames = "test_table.*, creator.username AS created_by_username, updater.username AS updated_by_username"

type repository struct {
	db model.Database
}

func New(db model.Database) *repository {
	return &repository{db: db}
}

func (r *repository) Create(ctx context.Context, data entity.TestTable) (entity.TestTable, error) {
	if r.db == nil {
		return entity.TestTable{}, errors.New(constant.MessageDatabaseNotConfigured)
	}

	if err := r.db.WithContext(ctx).Create(&data).Error; err != nil {
		return entity.TestTable{}, err
	}

	return r.FindByID(ctx, data.TestID)
}

func (r *repository) FindAll(ctx context.Context, option model.TestDBFindAllOption) ([]entity.TestTable, int64, error) {
	if r.db == nil {
		return nil, 0, errors.New(constant.MessageDatabaseNotConfigured)
	}

	query := r.db.WithContext(ctx).Model(&entity.TestTable{}).Where("test_table.is_active = ?", true)
	if option.Creators != nil {
		query = whereCreators(query, *option.Creators)
	}

	// Count on a fresh session so it does not leak into the list query below.
	var total int64
	if err := query.Session(&gorm.Session{}).Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Qualify the sort column: the joined users table also has created_at and
	// updated_at. OrderBy and OrderDir come from a whitelist in the usecase.
	order := "test_table." + option.OrderBy + " " + option.OrderDir + ", test_table." + constant.ColumnTestID + " asc"

	var rows []entity.TestTable
	if err := withUsernames(query).
		Order(order).
		Limit(option.Limit).
		Offset(option.Offset).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}

	return rows, total, nil
}

func (r *repository) FindByID(ctx context.Context, id string) (entity.TestTable, error) {
	if r.db == nil {
		return entity.TestTable{}, errors.New(constant.MessageDatabaseNotConfigured)
	}

	var row entity.TestTable
	query := r.db.WithContext(ctx).
		Model(&entity.TestTable{}).
		Where("test_table."+constant.ColumnTestID+" = ? AND test_table.is_active = ?", id, true)
	if err := withUsernames(query).First(&row).Error; err != nil {
		return entity.TestTable{}, err
	}

	return row, nil
}

func (r *repository) Update(ctx context.Context, id string, descTest string, updatedBy *string) (entity.TestTable, error) {
	if r.db == nil {
		return entity.TestTable{}, errors.New(constant.MessageDatabaseNotConfigured)
	}

	result := r.db.WithContext(ctx).
		Model(&entity.TestTable{}).
		Where(constant.ColumnTestID+" = ? AND is_active = ?", id, true).
		Updates(map[string]interface{}{
			constant.ColumnDescTest: descTest,
			"updated_by":            updatedBy,
			"updated_at":            time.Now(),
		})
	if result.Error != nil {
		return entity.TestTable{}, result.Error
	}
	if result.RowsAffected == 0 {
		return entity.TestTable{}, gorm.ErrRecordNotFound
	}

	return r.FindByID(ctx, id)
}

func (r *repository) SoftDelete(ctx context.Context, id string, deletedBy string) error {
	if r.db == nil {
		return errors.New(constant.MessageDatabaseNotConfigured)
	}

	result := r.db.WithContext(ctx).
		Model(&entity.TestTable{}).
		Where(constant.ColumnTestID+" = ? AND is_active = ?", id, true).
		Updates(map[string]interface{}{
			"is_active":  false,
			"updated_by": deletedBy,
			"updated_at": time.Now(),
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}

func whereCreators(query *gorm.DB, creators model.TestDBCreators) *gorm.DB {
	switch {
	case creators.Guests && creators.UserID != "":
		return query.Where("(test_table.created_by IS NULL OR test_table.created_by = ?)", creators.UserID)
	case creators.Guests:
		return query.Where("test_table.created_by IS NULL")
	case creators.UserID != "":
		return query.Where("test_table.created_by = ?", creators.UserID)
	default:
		return query.Where("1 = 0")
	}
}

func withUsernames(query *gorm.DB) *gorm.DB {
	return query.
		Select(selectWithUsernames).
		Joins("LEFT JOIN " + constant.TableUsers + " AS creator ON creator.user_id = test_table.created_by").
		Joins("LEFT JOIN " + constant.TableUsers + " AS updater ON updater.user_id = test_table.updated_by")
}
