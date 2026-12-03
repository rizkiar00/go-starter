package impl

import (
	"context"
	"math"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/rizkiar00/go-starter/internal/entity"
	"github.com/rizkiar00/go-starter/internal/model"
	testDBRepo "github.com/rizkiar00/go-starter/internal/repository/db/test_db"
	"github.com/rizkiar00/go-starter/pkg/constant"
	"github.com/rizkiar00/go-starter/pkg/customerror"
	"github.com/rizkiar00/go-starter/pkg/token"
)

type usecase struct {
	repo testDBRepo.Repository
}

func New(repo testDBRepo.Repository) *usecase {
	return &usecase{repo: repo}
}

func (u *usecase) Create(ctx context.Context, claims token.Claims, request model.CreateTestDBRequest) (model.TestDBResponse, error) {
	now := time.Now()
	row, err := u.repo.Create(ctx, entity.TestTable{
		TestID:    uuid.NewString(),
		DescTest:  request.DescTest,
		IsActive:  true,
		CreatedBy: stringPointer(claims.UserID),
		CreatedAt: now,
		UpdatedBy: stringPointer(claims.UserID),
		UpdatedAt: &now,
	})
	if err != nil {
		return model.TestDBResponse{}, err
	}
	row.CreatedByUsername = stringPointer(claims.Username)
	row.UpdatedByUsername = stringPointer(claims.Username)

	return toResponse(row), nil
}

func (u *usecase) FindAll(ctx context.Context, claims token.Claims, request model.TestDBListRequest) (model.TestDBListResponse, error) {
	request = normalizeListRequest(request)
	orderBy, err := normalizeOrderBy(request.OrderBy)
	if err != nil {
		return model.TestDBListResponse{}, err
	}

	orderDir, err := normalizeOrderDir(request.OrderDir)
	if err != nil {
		return model.TestDBListResponse{}, err
	}

	rows, total, err := u.repo.FindAll(ctx, model.TestDBFindAllOption{
		Limit:    request.Limit,
		Offset:   (request.Page - 1) * request.Limit,
		OrderBy:  orderBy,
		OrderDir: orderDir,
		UserID:   claims.UserID,
		Role:     claims.Role,
	})
	if err != nil {
		return model.TestDBListResponse{}, err
	}

	responses := make([]model.TestDBResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, toResponse(row))
	}

	return model.TestDBListResponse{
		Data: responses,
		Meta: model.PaginationMeta{
			Page:       request.Page,
			Limit:      request.Limit,
			Total:      total,
			TotalPages: int(math.Ceil(float64(total) / float64(request.Limit))),
			OrderBy:    request.OrderBy,
			OrderDir:   orderDir,
		},
	}, nil
}

func (u *usecase) FindByID(ctx context.Context, claims token.Claims, id string) (model.TestDBResponse, error) {
	row, err := u.repo.FindByID(ctx, id, claims.UserID, claims.Role)
	if err != nil {
		return model.TestDBResponse{}, err
	}

	return toResponse(row), nil
}

func (u *usecase) Update(ctx context.Context, claims token.Claims, id string, request model.UpdateTestDBRequest) (model.TestDBResponse, error) {
	row, err := u.repo.Update(ctx, entity.TestTable{
		TestID:   id,
		DescTest: request.DescTest,
	}, claims.UserID, claims.Role)
	if err != nil {
		return model.TestDBResponse{}, err
	}

	return toResponse(row), nil
}

func (u *usecase) Delete(ctx context.Context, claims token.Claims, id string) error {
	return u.repo.Delete(ctx, id, claims.UserID, claims.Role)
}

func toResponse(row entity.TestTable) model.TestDBResponse {
	return model.TestDBResponse{
		TestID:    row.TestID,
		DescTest:  row.DescTest,
		CreatedBy: row.CreatedByUsername,
		CreatedAt: row.CreatedAt,
		UpdatedBy: row.UpdatedByUsername,
		UpdatedAt: row.UpdatedAt,
	}
}

func stringPointer(value string) *string {
	return &value
}

func normalizeListRequest(request model.TestDBListRequest) model.TestDBListRequest {
	if request.Page < 1 {
		request.Page = constant.DefaultPage
	}
	if request.Limit < 1 {
		request.Limit = constant.DefaultLimit
	}
	if request.Limit > constant.MaxLimit {
		request.Limit = constant.MaxLimit
	}
	if request.OrderBy == "" {
		request.OrderBy = constant.OrderByTestID
	}
	if request.OrderDir == "" {
		request.OrderDir = constant.OrderDirAsc
	}

	return request
}

func normalizeOrderBy(orderBy string) (string, error) {
	switch orderBy {
	case constant.OrderByTestID:
		return constant.OrderByTestID, nil
	case constant.OrderByDescTest:
		return constant.OrderByDescTest, nil
	case constant.OrderByCreatedAt:
		return constant.OrderByCreatedAt, nil
	case constant.OrderByUpdatedAt:
		return constant.OrderByUpdatedAt, nil
	default:
		return "", customerror.BadRequest(constant.MessageInvalidOrderBy)
	}
}

func normalizeOrderDir(orderDir string) (string, error) {
	switch strings.ToLower(orderDir) {
	case constant.OrderDirAsc:
		return constant.OrderDirAsc, nil
	case constant.OrderDirDesc:
		return constant.OrderDirDesc, nil
	default:
		return "", customerror.BadRequest(constant.MessageInvalidOrderDir)
	}
}
