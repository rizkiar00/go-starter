package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/rizkiar00/go-starter/pkg/constant"
	httpresponse "github.com/rizkiar00/go-starter/pkg/response"
	"github.com/rizkiar00/go-starter/pkg/token"
)

const UserClaimsKey = constant.ContextUserClaimsKey

// JWT accepts the access token from an "Authorization: Bearer" header (API
// clients, Swagger UI) or, when that header is absent, from the HttpOnly
// session cookie set at login (browsers).
func JWT(tokenService *token.Service, blacklist *token.Blacklist, cookieName string) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			value, ok := accessToken(ctx, cookieName)
			if !ok {
				return httpresponse.Error(ctx, http.StatusUnauthorized, constant.CodeUnauthorized, constant.MessageUnauthorized)
			}

			claims, err := tokenService.Parse(value)
			if err != nil {
				return httpresponse.Error(ctx, http.StatusUnauthorized, constant.CodeUnauthorized, constant.MessageUnauthorized)
			}
			if blacklist != nil && blacklist.IsRevoked(ctx.Request().Context(), claims) {
				return httpresponse.Error(ctx, http.StatusUnauthorized, constant.CodeUnauthorized, constant.MessageUnauthorized)
			}

			ctx.Set(UserClaimsKey, claims)
			return next(ctx)
		}
	}
}

func accessToken(ctx echo.Context, cookieName string) (string, bool) {
	if header := ctx.Request().Header.Get(echo.HeaderAuthorization); header != "" {
		value := strings.TrimPrefix(header, constant.AuthorizationBearerPrefix)
		if value == header || value == "" {
			return "", false
		}
		return value, true
	}

	if cookieName == "" {
		return "", false
	}
	cookie, err := ctx.Cookie(cookieName)
	if err != nil || cookie.Value == "" {
		return "", false
	}

	return cookie.Value, true
}
