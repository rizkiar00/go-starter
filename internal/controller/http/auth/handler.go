package auth

import (
	"net/http"

	"github.com/labstack/echo/v4"
	"github.com/rizkiar00/go-starter/internal/controller/http/middleware"
	"github.com/rizkiar00/go-starter/internal/model"
	authUsecase "github.com/rizkiar00/go-starter/internal/usecase/auth"
	"github.com/rizkiar00/go-starter/pkg/constant"
	httpresponse "github.com/rizkiar00/go-starter/pkg/response"
	"github.com/rizkiar00/go-starter/pkg/token"
)

type Controller struct {
	uc           authUsecase.Usecase
	tokenService *token.Service
	blacklist    *token.Blacklist
}

func NewController(uc authUsecase.Usecase, tokenService *token.Service, blacklist *token.Blacklist) *Controller {
	return &Controller{
		uc:           uc,
		tokenService: tokenService,
		blacklist:    blacklist,
	}
}

func (c *Controller) RegisterRoutes(e *echo.Echo) {
	e.POST("/auth/register", c.Register)
	e.POST("/auth/verify-email", c.VerifyEmail)
	e.POST("/auth/resend-verification", c.ResendVerification)
	e.POST("/auth/forgot-password", c.ForgotPassword)
	e.POST("/auth/reset-password", c.ResetPassword)
	e.POST("/auth/login", c.Login)
	e.POST("/auth/logout", c.Logout, middleware.JWT(c.tokenService, c.blacklist))
	e.GET("/auth/me", c.Me, middleware.JWT(c.tokenService, c.blacklist))
}

func (c *Controller) Register(ctx echo.Context) error {
	var request model.RegisterRequest
	if err := ctx.Bind(&request); err != nil {
		return httpresponse.Error(ctx, http.StatusBadRequest, constant.CodeBadRequest, constant.MessageInvalidRequestBody)
	}

	response, err := c.uc.Register(ctx.Request().Context(), request)
	if err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusCreated, constant.CodeSuccess, constant.MessageVerificationSubmitted, response)
}

func (c *Controller) VerifyEmail(ctx echo.Context) error {
	var request model.VerifyEmailRequest
	if err := ctx.Bind(&request); err != nil {
		return httpresponse.Error(ctx, http.StatusBadRequest, constant.CodeBadRequest, constant.MessageInvalidRequestBody)
	}

	if err := c.uc.VerifyEmail(ctx.Request().Context(), request); err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusOK, constant.CodeSuccess, constant.MessageEmailVerified, nil)
}

func (c *Controller) ResendVerification(ctx echo.Context) error {
	var request model.ResendVerificationRequest
	if err := ctx.Bind(&request); err != nil {
		return httpresponse.Error(ctx, http.StatusBadRequest, constant.CodeBadRequest, constant.MessageInvalidRequestBody)
	}

	if err := c.uc.ResendVerification(ctx.Request().Context(), request); err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusOK, constant.CodeSuccess, constant.MessageVerificationSent, nil)
}

func (c *Controller) ForgotPassword(ctx echo.Context) error {
	var request model.ForgotPasswordRequest
	if err := ctx.Bind(&request); err != nil {
		return httpresponse.Error(ctx, http.StatusBadRequest, constant.CodeBadRequest, constant.MessageInvalidRequestBody)
	}

	if err := c.uc.ForgotPassword(ctx.Request().Context(), request); err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusOK, constant.CodeSuccess, constant.MessageResetPasswordCodeSent, nil)
}

func (c *Controller) ResetPassword(ctx echo.Context) error {
	var request model.ResetPasswordRequest
	if err := ctx.Bind(&request); err != nil {
		return httpresponse.Error(ctx, http.StatusBadRequest, constant.CodeBadRequest, constant.MessageInvalidRequestBody)
	}

	if err := c.uc.ResetPassword(ctx.Request().Context(), request); err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusOK, constant.CodeSuccess, constant.MessagePasswordReset, nil)
}

func (c *Controller) Login(ctx echo.Context) error {
	var request model.LoginRequest
	if err := ctx.Bind(&request); err != nil {
		return httpresponse.Error(ctx, http.StatusBadRequest, constant.CodeBadRequest, constant.MessageInvalidRequestBody)
	}

	response, err := c.uc.Login(ctx.Request().Context(), request)
	if err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusOK, constant.CodeSuccess, constant.MessageSuccess, response)
}

func (c *Controller) Me(ctx echo.Context) error {
	claims, ok := ctx.Get(middleware.UserClaimsKey).(token.Claims)
	if !ok {
		return httpresponse.Error(ctx, http.StatusUnauthorized, constant.CodeUnauthorized, constant.MessageUnauthorized)
	}

	response, err := c.uc.Me(ctx.Request().Context(), claims.UserID)
	if err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusOK, constant.CodeSuccess, constant.MessageSuccess, response)
}

func (c *Controller) Logout(ctx echo.Context) error {
	claims, ok := ctx.Get(middleware.UserClaimsKey).(token.Claims)
	if !ok {
		return httpresponse.Error(ctx, http.StatusUnauthorized, constant.CodeUnauthorized, constant.MessageUnauthorized)
	}

	if err := c.uc.Logout(ctx.Request().Context(), claims); err != nil {
		return httpresponse.CustomError(ctx, err)
	}

	return httpresponse.JSON(ctx, http.StatusOK, constant.CodeSuccess, constant.MessageSuccess, nil)
}
