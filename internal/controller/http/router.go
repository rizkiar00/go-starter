package http

import (
	"github.com/labstack/echo/v4"
	echoMiddleware "github.com/labstack/echo/v4/middleware"
	"github.com/rizkiar00/go-starter/internal/controller/http/access"
	"github.com/rizkiar00/go-starter/internal/controller/http/auth"
	"github.com/rizkiar00/go-starter/internal/controller/http/health"
	"github.com/rizkiar00/go-starter/internal/controller/http/middleware"
	"github.com/rizkiar00/go-starter/internal/controller/http/test_db"
	accessRepo "github.com/rizkiar00/go-starter/internal/repository/db/access"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/token"
	"github.com/sirupsen/logrus"
	"go.uber.org/dig"
)

type RouterParams struct {
	dig.In

	AuthController   *auth.Controller
	AccessController *access.Controller
	HealthController *health.Controller
	TestDBController *test_db.Controller
	AccessRepository accessRepo.Repository
	TokenService     *token.Service
	TokenBlacklist   *token.Blacklist
	Logger           *logrus.Logger
	Config           config.Config
}

const testDBBodyLimit = "4K"

func Register(container *dig.Container) error {
	if err := health.Register(container); err != nil {
		return err
	}
	if err := auth.Register(container); err != nil {
		return err
	}
	if err := access.Register(container); err != nil {
		return err
	}

	if err := test_db.Register(container); err != nil {
		return err
	}

	return container.Provide(NewRouter)
}

func NewRouter(params RouterParams) *echo.Echo {
	e := echo.New()
	e.HideBanner = false
	e.HTTPErrorHandler = middleware.HTTPErrorHandler(params.Logger)
	e.IPExtractor = middleware.ClientIPExtractor(params.Config.HTTP)
	e.Use(middleware.RequestID())
	e.Use(middleware.RequestLogger(params.Logger))
	e.Use(middleware.Recover(params.Logger))
	e.Use(echoMiddleware.CORSWithConfig(middleware.CORS(params.Config.HTTP)))
	e.Use(echoMiddleware.SecureWithConfig(middleware.Secure()))
	e.Use(echoMiddleware.BodyLimitWithConfig(middleware.BodyLimit(params.Config.HTTP)))
	e.Use(middleware.RateLimit(params.Config.HTTP.RateLimitRequestsPerMinute, params.Config.HTTP.RateLimitBurst))
	e.Use(echoMiddleware.ContextTimeoutWithConfig(middleware.Timeout(params.Config.HTTP)))

	handler := &APIHandler{
		AuthController:   params.AuthController,
		AccessController: params.AccessController,
		HealthController: params.HealthController,
		TestDBController: params.TestDBController,
	}

	authLimit := []echo.MiddlewareFunc{
		middleware.RateLimit(params.Config.HTTP.AuthRateLimitRequestsPerMinute, params.Config.HTTP.AuthRateLimitBurst),
	}
	// Signed-in only: valid credentials and a role that grants the action.
	private := []echo.MiddlewareFunc{
		middleware.JWT(params.TokenService, params.TokenBlacklist, params.Config.Auth),
		middleware.ActionAccess(params.AccessRepository, false),
	}
	// Open to guests. Signed-in callers are still checked against their role.
	public := []echo.MiddlewareFunc{
		middleware.OptionalJWT(params.TokenService, params.TokenBlacklist, params.Config.Auth),
		middleware.ActionAccess(params.AccessRepository, true),
	}
	// Test DB writes carry one short text field, so a small body is plenty.
	publicWrite := append([]echo.MiddlewareFunc{echoMiddleware.BodyLimit(testDBBodyLimit)}, public...)
	privateWrite := append([]echo.MiddlewareFunc{echoMiddleware.BodyLimit(testDBBodyLimit)}, private...)

	RegisterHandlersWithOptions(e, handler, RegisterHandlersOptions{
		OperationMiddlewares: map[string][]echo.MiddlewareFunc{
			"Register":           authLimit,
			"VerifyEmail":        authLimit,
			"ResendVerification": authLimit,
			"ForgotPassword":     authLimit,
			"ResetPassword":      authLimit,
			"Login":              authLimit,
			"Logout":             private,
			"GetMe":              private,
			"GetTestDBList":      public,
			"GetTestDBByID":      public,
			"CreateTestDB":       publicWrite,
			"UpdateTestDB":       publicWrite,
			"DeleteTestDB":       privateWrite,
			"GetActions":         private,
			"CreateRole":         private,
			"UpdateRole":         private,
			"SetRoleActions":     private,
			"AssignUserRole":     private,
		},
	})
	registerSwaggerRoutes(e)

	return e
}
