package impl

import (
	"context"
	"math"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/rizkiar00/go-starter/internal/entity"
	"github.com/rizkiar00/go-starter/internal/model"
	testDBRepo "github.com/rizkiar00/go-starter/internal/repository/db/test_db"
	usageRepo "github.com/rizkiar00/go-starter/internal/repository/db/usage"
	"github.com/rizkiar00/go-starter/internal/usecase/maintenance"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/constant"
	"github.com/rizkiar00/go-starter/pkg/customerror"
)

type usecase struct {
	cfg     config.Config
	repo    testDBRepo.Repository
	quota   *writeQuota
	cleanup maintenance.Usecase
}

func New(cfg config.Config, repo testDBRepo.Repository, usage usageRepo.Repository, cleanup maintenance.Usecase) *usecase {
	return &usecase{
		cfg:     cfg,
		repo:    repo,
		quota:   newWriteQuota(cfg, usage),
		cleanup: cleanup,
	}
}

func (u *usecase) Create(ctx context.Context, actor model.Actor, request model.CreateTestDBRequest) (model.TestDBResponse, error) {
	descTest, err := validateDescTest(request.DescTest)
	if err != nil {
		return model.TestDBResponse{}, err
	}
	if err := u.quota.Reserve(ctx, actor); err != nil {
		return model.TestDBResponse{}, err
	}

	row, err := u.repo.Create(ctx, entity.TestTable{
		TestID:    uuid.NewString(),
		DescTest:  descTest,
		IsActive:  true,
		CreatedBy: actorID(actor),
		CreatedAt: nowFunc(),
	})
	if err != nil {
		return model.TestDBResponse{}, err
	}
	u.cleanup.RunDailyCleanupIfDue(ctx)

	return toResponse(row, actor), nil
}

func (u *usecase) FindAll(ctx context.Context, actor model.Actor, request model.TestDBListRequest) (model.TestDBListResponse, error) {
	request = normalizeListRequest(request)
	orderBy, err := normalizeOrderBy(request.OrderBy)
	if err != nil {
		return model.TestDBListResponse{}, err
	}

	orderDir, err := normalizeOrderDir(request.OrderDir)
	if err != nil {
		return model.TestDBListResponse{}, err
	}

	option := model.TestDBFindAllOption{
		Limit:    request.Limit,
		Offset:   (request.Page - 1) * request.Limit,
		OrderBy:  orderBy,
		OrderDir: orderDir,
	}
	if request.Mine {
		if actor.IsGuest() {
			return model.TestDBListResponse{}, customerror.Unauthorized(constant.MessageMineRequiresLogin)
		}
		option.CreatedBy = actor.UserID
	}

	rows, total, err := u.repo.FindAll(ctx, option)
	if err != nil {
		return model.TestDBListResponse{}, err
	}

	responses := make([]model.TestDBResponse, 0, len(rows))
	for _, row := range rows {
		responses = append(responses, toResponse(row, actor))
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

func (u *usecase) FindByID(ctx context.Context, actor model.Actor, id string) (model.TestDBResponse, error) {
	row, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return model.TestDBResponse{}, err
	}

	return toResponse(row, actor), nil
}

func (u *usecase) Update(ctx context.Context, actor model.Actor, id string, request model.UpdateTestDBRequest) (model.TestDBResponse, error) {
	descTest, err := validateDescTest(request.DescTest)
	if err != nil {
		return model.TestDBResponse{}, err
	}
	// Check the row exists first, so a typo in the ID does not use up quota.
	if _, err := u.repo.FindByID(ctx, id); err != nil {
		return model.TestDBResponse{}, err
	}
	if err := u.quota.Reserve(ctx, actor); err != nil {
		return model.TestDBResponse{}, err
	}

	row, err := u.repo.Update(ctx, id, descTest, actorID(actor))
	if err != nil {
		return model.TestDBResponse{}, err
	}
	u.cleanup.RunDailyCleanupIfDue(ctx)

	return toResponse(row, actor), nil
}

func (u *usecase) Delete(ctx context.Context, actor model.Actor, id string) error {
	if actor.IsGuest() {
		return customerror.Unauthorized(constant.MessageUnauthorized)
	}

	row, err := u.repo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if !canDelete(row, actor) {
		return customerror.Forbidden(constant.MessageDeleteOwnDataOnly)
	}
	if err := u.quota.Reserve(ctx, actor); err != nil {
		return err
	}

	if err := u.repo.SoftDelete(ctx, id, actor.UserID); err != nil {
		return err
	}
	u.cleanup.RunDailyCleanupIfDue(ctx)

	return nil
}

// validateDescTest trims the value and enforces the column rules: required
// and at most MaxDescTestLength characters (not bytes).
func validateDescTest(value *string) (string, error) {
	if value == nil {
		return "", customerror.BadRequest(constant.MessageDescTestRequired)
	}

	descTest := strings.TrimSpace(*value)
	if descTest == "" {
		return "", customerror.BadRequest(constant.MessageDescTestRequired)
	}
	if utf8.RuneCountInString(descTest) > constant.MaxDescTestLength {
		return "", customerror.BadRequest(constant.MessageDescTestTooLong)
	}

	return descTest, nil
}

// canDelete: admins may delete any row, users only rows they created, guests none.
func canDelete(row entity.TestTable, actor model.Actor) bool {
	if actor.IsGuest() {
		return false
	}
	if actor.IsAdmin() {
		return true
	}

	return row.CreatedBy != nil && *row.CreatedBy == actor.UserID
}

// actorID is the value stored in created_by / updated_by: the user ID, or
// NULL for guests.
func actorID(actor model.Actor) *string {
	if actor.IsGuest() {
		return nil
	}

	id := actor.UserID
	return &id
}

func toResponse(row entity.TestTable, actor model.Actor) model.TestDBResponse {
	return model.TestDBResponse{
		TestID:    row.TestID,
		DescTest:  row.DescTest,
		CreatedBy: row.CreatedByUsername,
		CreatedAt: row.CreatedAt,
		UpdatedBy: row.UpdatedByUsername,
		UpdatedAt: row.UpdatedAt,
		CanDelete: canDelete(row, actor),
	}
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
		request.OrderBy = constant.OrderByCreatedAt
	}
	if request.OrderDir == "" {
		request.OrderDir = constant.OrderDirDesc
	}

	return request
}

func normalizeOrderBy(orderBy string) (string, error) {
	switch orderBy {
	case constant.OrderByTestID, constant.OrderByDescTest, constant.OrderByCreatedAt, constant.OrderByUpdatedAt:
		return orderBy, nil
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
