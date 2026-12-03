package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/token"
)

func TestJWTMiddleware(t *testing.T) {
	cfg := config.Config{JWT: config.JWTConfig{Secret: "test-secret", ExpiresInSeconds: 60}}
	authCfg := config.AuthConfig{CookieName: "access_token", CookieSecure: true}
	tokenService := token.New(cfg)
	valid, _, err := tokenService.Generate("u-1", "rizki", "user")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name          string
		optional      bool
		header        string
		cookie        string
		wantStatus    int
		wantSignedIn  bool
		wantCookieDel bool
	}{
		{name: "required: no credentials", wantStatus: http.StatusUnauthorized},
		{name: "required: bearer header", header: "Bearer " + valid, wantStatus: http.StatusOK, wantSignedIn: true},
		{name: "required: session cookie", cookie: valid, wantStatus: http.StatusOK, wantSignedIn: true},
		{name: "required: invalid cookie is cleared", cookie: "not-a-jwt", wantStatus: http.StatusUnauthorized, wantCookieDel: true},
		{name: "required: malformed header is not rescued by cookie", header: "Token " + valid, cookie: valid, wantStatus: http.StatusUnauthorized},
		{name: "optional: no credentials continues as guest", optional: true, wantStatus: http.StatusOK},
		{name: "optional: valid cookie signs in", optional: true, cookie: valid, wantStatus: http.StatusOK, wantSignedIn: true},
		{name: "optional: invalid header is rejected", optional: true, header: "Bearer broken", wantStatus: http.StatusUnauthorized},
		{name: "optional: invalid cookie is rejected and cleared", optional: true, cookie: "not-a-jwt", wantStatus: http.StatusUnauthorized, wantCookieDel: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			e := echo.New()
			req := httptest.NewRequest(http.MethodGet, "/test_db", nil)
			if tt.header != "" {
				req.Header.Set(echo.HeaderAuthorization, tt.header)
			}
			if tt.cookie != "" {
				req.AddCookie(&http.Cookie{Name: "access_token", Value: tt.cookie})
			}
			rec := httptest.NewRecorder()
			ctx := e.NewContext(req, rec)

			middleware := JWT(tokenService, nil, authCfg)
			if tt.optional {
				middleware = OptionalJWT(tokenService, nil, authCfg)
			}
			signedIn := false
			handler := middleware(func(ctx echo.Context) error {
				_, signedIn = GetClaims(ctx)
				return ctx.NoContent(http.StatusOK)
			})
			if err := handler(ctx); err != nil {
				t.Fatal(err)
			}

			if rec.Code != tt.wantStatus {
				t.Fatalf("got status %d, want %d", rec.Code, tt.wantStatus)
			}
			if signedIn != tt.wantSignedIn {
				t.Fatalf("signed in = %v, want %v", signedIn, tt.wantSignedIn)
			}
			deleted := strings.Contains(rec.Header().Get("Set-Cookie"), "Max-Age=0")
			if deleted != tt.wantCookieDel {
				t.Fatalf("cookie deleted = %v, want %v (Set-Cookie: %q)", deleted, tt.wantCookieDel, rec.Header().Get("Set-Cookie"))
			}
		})
	}
}
