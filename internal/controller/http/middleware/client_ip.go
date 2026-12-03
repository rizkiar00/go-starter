package middleware

import (
	"crypto/subtle"
	"net"
	"net/http"
	"strings"

	"github.com/labstack/echo/v4"
	"github.com/rizkiar00/go-starter/pkg/config"
	"github.com/rizkiar00/go-starter/pkg/constant"
)

// ClientIPExtractor decides which IP ctx.RealIP() returns, and therefore which
// IP the rate limiters and request logs use.
//
// Order of trust:
//  1. X-Client-IP, only when the request also carries the shared X-Proxy-Secret
//     (set by the frontend Nginx, which overwrites any value the browser sent).
//  2. X-Forwarded-For counted from the right by TrustedProxyHops. Proxies
//     append to the right, so the leftmost entries are whatever the client
//     claimed and are never trusted.
//  3. The TCP peer address.
func ClientIPExtractor(cfg config.HTTPConfig) echo.IPExtractor {
	secret := []byte(strings.TrimSpace(cfg.ProxySecret))
	hops := cfg.TrustedProxyHops

	return func(req *http.Request) string {
		if len(secret) > 0 {
			sent := []byte(req.Header.Get(constant.HeaderProxySecret))
			if subtle.ConstantTimeCompare(sent, secret) == 1 {
				if ip := parseIP(req.Header.Get(constant.HeaderClientIP)); ip != "" {
					return ip
				}
			}
		}

		if hops > 0 {
			if ip := forwardedIP(req.Header.Values(echo.HeaderXForwardedFor), hops); ip != "" {
				return ip
			}
		}

		return directIP(req.RemoteAddr)
	}
}

// forwardedIP returns the entry that is hops positions from the right of the
// combined X-Forwarded-For list, or "" when the list is too short or invalid.
func forwardedIP(headers []string, hops int) string {
	entries := make([]string, 0, len(headers))
	for _, header := range headers {
		for _, part := range strings.Split(header, ",") {
			if part = strings.TrimSpace(part); part != "" {
				entries = append(entries, part)
			}
		}
	}

	index := len(entries) - hops
	if index < 0 {
		return ""
	}

	return parseIP(entries[index])
}

func directIP(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err != nil {
		host = remoteAddr
	}

	if ip := parseIP(host); ip != "" {
		return ip
	}

	return host
}

func parseIP(value string) string {
	value = strings.TrimSpace(value)
	value = strings.TrimPrefix(value, "[")
	value = strings.TrimSuffix(value, "]")

	ip := net.ParseIP(value)
	if ip == nil {
		return ""
	}

	return ip.String()
}
