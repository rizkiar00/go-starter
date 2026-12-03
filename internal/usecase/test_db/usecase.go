package test_db

import (
	"context"

	"github.com/rizkiar00/go-starter/internal/model"
)

type Usecase interface {
	Create(ctx context.Context, actor model.Actor, request model.CreateTestDBRequest) (model.TestDBResponse, error)
	FindAll(ctx context.Context, actor model.Actor, request model.TestDBListRequest) (model.TestDBListResponse, error)
	FindByID(ctx context.Context, actor model.Actor, id string) (model.TestDBResponse, error)
	Update(ctx context.Context, actor model.Actor, id string, request model.UpdateTestDBRequest) (model.TestDBResponse, error)
	Delete(ctx context.Context, actor model.Actor, id string) error
}
