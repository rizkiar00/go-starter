package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/token"
)

func TestJWTAcceptsBearerHeaderOrCookie(t *testing.T) {
	cfg := config.Config{JWT: config.JWTConfig{Secret: "test-secret", ExpiresInSeconds: 60}}
	tokenService := token.New(cfg)
	valid, _, err := tokenService.Generate("u-1", "rizki", "user")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		header string
		cookie string
		want   int
	}{
		{name: "no credentials", want: http.StatusUnauthorized},
		{name: "bearer header", header: "Bearer " + valid, want: http.StatusOK},
		{name: "session cookie", cookie: valid, want: http.StatusOK},
		{name: "invalid cookie", cookie: "not-a-jwt", want: http.StatusUnauthorized},
		{name: "malformed header is not rescued by cookie", header: "Token " + valid, cookie: valid, want: http.StatusUnauthorized},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/auth/me", nil)
			if tt.header != "" {
				req.Header.Set(echo.HeaderAuthorization, tt.header)
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: "access_token", Value: tt.cookie})
			}
			rec := httptest.NewRecorder()
			ctx := e.NewContext(req, rec)

			handler := JWT(tokenService, nil, "access_token")(func(ctx echo.Context) error {
				return ctx.NoContent(http.StatusOK)
			})
			if err := handler(ctx); err != nil {
				t.Fatal(err)
			}
			if rec.Code != tt.want {
				t.Fatalf("got status %d, want %d", rec.Code, tt.want)
			}
		})
	}
}
