package test_db

import (
	"net/http"
	"strconv"

	"github.com/labstack/echo/v4"
	"github.com/rizkiar00/go-starter/internal/controller/http/middleware"
	"github.com/rizkiar00/go-starter/internal/model"
	testDBUsecase "github.com/rizkiar00/go-starter/internal/usecase/test_db"
	"github.com/rizkiar00/go-starter/pkg/constant"
	"github.com/rizkiar00/go-starter/pkg/customerror"
	httpresponse "github.com/rizkiar00/go-starter/pkg/response"
)

type Controller struct {
	uc testDBUsecase.Usecase
}

func NewController(uc testDBUsecase.Usecase) *Controller {
	return &Controller{uc: uc}
}

func (c *Controller) Create(ctx echo.Context) error {
	var request model.CreateTestDBRequest
	if err := ctx.Bind(&request); err != nil {
		return httpresponse.Error(ctx, http.StatusBadRequest, constant.CodeBadRequest, constant.MessageInvalidRequestBody)
	}

	response, err := c.uc.Create(ctx.Request().Context(), actor(ctx), request)
	if err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusCreated, constant.CodeSuccess, constant.MessageCreated, response)
}

func (c *Controller) FindAll(ctx echo.Context) error {
	request, err := parseListRequest(ctx)
	if err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	response, err := c.uc.FindAll(ctx.Request().Context(), actor(ctx), request)
	if err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSONWithMeta(ctx, http.StatusOK, constant.CodeSuccess, constant.MessageSuccess, response.Data, response.Meta)
}

func (c *Controller) FindByID(ctx echo.Context) error {
	response, err := c.uc.FindByID(ctx.Request().Context(), actor(ctx), ctx.Param("test_id"))
	if err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusOK, constant.CodeSuccess, constant.MessageSuccess, response)
}

func (c *Controller) Update(ctx echo.Context) error {
	var request model.UpdateTestDBRequest
	if err := ctx.Bind(&request); err != nil {
		return httpresponse.Error(ctx, http.StatusBadRequest, constant.CodeBadRequest, constant.MessageInvalidRequestBody)
	}

	response, err := c.uc.Update(ctx.Request().Context(), actor(ctx), ctx.Param("test_id"), request)
	if err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusOK, constant.CodeSuccess, constant.MessageSuccess, response)
}

func (c *Controller) Delete(ctx echo.Context) error {
	if err := c.uc.Delete(ctx.Request().Context(), actor(ctx), ctx.Param("test_id")); err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusOK, constant.CodeSuccess, constant.MessageDeleted, nil)
}

// actor is the signed-in user when the auth middleware found valid
// credentials, otherwise a guest identified by client IP.
func actor(ctx echo.Context) model.Actor {
	if claims, ok := middleware.GetClaims(ctx); ok {
		return model.Actor{
			UserID:   claims.UserID,
			Username: claims.Username,
			Role:     claims.Role,
			IP:       ctx.RealIP(),
		}
	}

	return model.Actor{IP: ctx.RealIP()}
}

func parseListRequest(ctx echo.Context) (model.TestDBListRequest, error) {
	page, err := parseIntQuery(ctx, "page", constant.DefaultPage)
	if err != nil {
		return model.TestDBListRequest{}, err
	}

	limit, err := parseIntQuery(ctx, "limit", constant.DefaultLimit)
	if err != nil {
		return model.TestDBListRequest{}, err
	}

	mine := false
	if value := ctx.QueryParam("mine"); value != "" {
		mine, err = strconv.ParseBool(value)
		if err != nil {
			return model.TestDBListRequest{}, customerror.BadRequest("mine must be true or false")
		}
	}

	return model.TestDBListRequest{
		Page:     page,
		Limit:    limit,
		OrderBy:  ctx.QueryParam("order_by"),
		OrderDir: ctx.QueryParam("order_dir"),
		Mine:     mine,
	}, nil
}

func parseIntQuery(ctx echo.Context, name string, defaultValue int) (int, error) {
	value := ctx.QueryParam(name)
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, customerror.BadRequest(name + " must be a number")
	}

	return parsed, nil
}
