package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v4"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/constant"
)

func TestClientIPExtractor(t *testing.T) {
	tests := []struct {
		name    string
		cfg     config.HTTPConfig
		remote  string
		headers map[string]string
		want    string
	}{
		{
			name:    "default ignores spoofed X-Forwarded-For",
			remote:  "10.0.0.5:4321",
			headers: map[string]string{echo.HeaderXForwardedFor: "1.2.3.4"},
			want:    "10.0.0.5",
		},
		{
			name:    "one hop takes the rightmost entry, not the client-supplied leftmost",
			cfg:     config.HTTPConfig{TrustedProxyHops: 1},
			remote:  "10.0.0.5:4321",
			headers: map[string]string{echo.HeaderXForwardedFor: "1.2.3.4, 203.0.113.9"},
			want:    "203.0.113.9",
		},
		{
			name:    "two hops skip the last proxy",
			cfg:     config.HTTPConfig{TrustedProxyHops: 2},
			remote:  "10.0.0.5:4321",
			headers: map[string]string{echo.HeaderXForwardedFor: "1.2.3.4, 203.0.113.9, 35.191.0.1"},
			want:    "203.0.113.9",
		},
		{
			name:   "hops without header fall back to peer address",
			cfg:    config.HTTPConfig{TrustedProxyHops: 1},
			remote: "10.0.0.5:4321",
			want:   "10.0.0.5",
		},
		{
			name:   "trusted proxy secret enables X-Client-IP",
			cfg:    config.HTTPConfig{ProxySecret: "s3cret", TrustedProxyHops: 1},
			remote: "10.0.0.5:4321",
			headers: map[string]string{
				constant.HeaderProxySecret: "s3cret",
				constant.HeaderClientIP:    "198.51.100.7",
				echo.HeaderXForwardedFor:   "35.191.0.1",
			},
			want: "198.51.100.7",
		},
		{
			name:   "wrong proxy secret ignores X-Client-IP",
			cfg:    config.HTTPConfig{ProxySecret: "s3cret", TrustedProxyHops: 1},
			remote: "10.0.0.5:4321",
			headers: map[string]string{
				constant.HeaderProxySecret: "guess",
				constant.HeaderClientIP:    "198.51.100.7",
				echo.HeaderXForwardedFor:   "203.0.113.9",
			},
			want: "203.0.113.9",
		},
		{
			name:    "X-Client-IP is ignored when no secret is configured",
			remote:  "10.0.0.5:4321",
			headers: map[string]string{constant.HeaderClientIP: "198.51.100.7"},
			want:    "10.0.0.5",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			req.RemoteAddr = tt.remote
			for key, value := range tt.headers {
				req.Header.Set(key, value)
			}

			if got := ClientIPExtractor(tt.cfg)(req); got != tt.want {
				t.Fatalf("got %q, want %q", got, tt.want)
			}
		})
	}
}
