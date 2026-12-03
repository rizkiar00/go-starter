package test_db

import (
	"context"

	"github.com/rizkiar00/go-starter/internal/entity"
	"github.com/rizkiar00/go-starter/internal/model"
)

type Repository interface {
	Create(ctx context.Context, data entity.TestTable) (entity.TestTable, error)
	FindAll(ctx context.Context, option model.TestDBFindAllOption) ([]entity.TestTable, int64, error)
	FindByID(ctx context.Context, id string) (entity.TestTable, error)
	// Update changes the description. A nil updatedBy records a guest.
	Update(ctx context.Context, id string, descTest string, updatedBy *string) (entity.TestTable, error)
	// SoftDelete hides the row; it stays in the table.
	SoftDelete(ctx context.Context, id string, deletedBy string) error
}
