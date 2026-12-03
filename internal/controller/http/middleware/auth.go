package middleware

import (
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/constant"
	httpresponse "github.com/rizkiar00/go-starter/pkg/response"
	"github.com/rizkiar00/go-starter/pkg/token"
)

const UserClaimsKey = constant.ContextUserClaimsKey

// SessionCookie builds the HttpOnly cookie that carries the access token for
// browsers. A negative maxAge deletes it.
func SessionCookie(cfg config.AuthConfig, value string, maxAge int) *http.Cookie {
	return &http.Cookie{
		Name:     cfg.AccessTokenCookieName(),
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   cfg.CookieSecure,
		SameSite: http.SameSiteStrictMode,
	}
}

// JWT requires a valid access token from an "Authorization: Bearer" header
// (API clients, Swagger UI) or, when that header is absent, from the session
// cookie (browsers).
func JWT(tokenService *token.Service, blacklist *token.Blacklist, cfg config.AuthConfig) echo.MiddlewareFunc {
	return authenticate(tokenService, blacklist, cfg, false)
}

// OptionalJWT lets requests without credentials through as guests. Requests
// that do send credentials must still send valid ones.
func OptionalJWT(tokenService *token.Service, blacklist *token.Blacklist, cfg config.AuthConfig) echo.MiddlewareFunc {
	return authenticate(tokenService, blacklist, cfg, true)
}

func authenticate(tokenService *token.Service, blacklist *token.Blacklist, cfg config.AuthConfig, optional bool) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(ctx echo.Context) error {
			value, fromCookie, present := accessToken(ctx, cfg.AccessTokenCookieName())
			if !present {
				if optional {
					return next(ctx)
				}
				return httpresponse.Error(ctx, http.StatusUnauthorized, constant.CodeUnauthorized, constant.MessageUnauthorized)
			}

			claims, err := tokenService.Parse(value)
			if err == nil && blacklist != nil && blacklist.IsRevoked(ctx.Request().Context(), claims) {
				err = token.ErrRevoked
			}
			if err != nil {
				// Drop a dead session cookie so the browser continues as a guest
				// instead of failing every request until the cookie expires.
				if fromCookie {
					ctx.SetCookie(SessionCookie(cfg, "", -1))
				}
				return httpresponse.Error(ctx, http.StatusUnauthorized, constant.CodeUnauthorized, constant.MessageUnauthorized)
			}

			ctx.Set(UserClaimsKey, claims)
			return next(ctx)
		}
	}
}

// accessToken returns the token, whether it came from the cookie, and whether
// any credentials were sent at all. A malformed Authorization header counts as
// sent credentials, so it is rejected rather than silently treated as a guest.
func accessToken(ctx echo.Context, cookieName string) (string, bool, bool) {
	if header := ctx.Request().Header.Get(echo.HeaderAuthorization); header != "" {
		value := strings.TrimPrefix(header, constant.AuthorizationBearerPrefix)
		if value == header {
			return "", false, true
		}
		return value, false, true
	}

	if cookieName == "" {
		return "", false, false
	}
	cookie, err := ctx.Cookie(cookieName)
	if err != nil || cookie.Value == "" {
		return "", false, false
	}

	return cookie.Value, true, true
}

// GetClaims returns the signed-in user's claims, if any.
func GetClaims(ctx echo.Context) (token.Claims, bool) {
	claims, ok := ctx.Get(UserClaimsKey).(token.Claims)
	return claims, ok
}
