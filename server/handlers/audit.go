package handlers

import (
	"fmt"
	"net"
	"strings"

	"github.com/labstack/echo/v4"
)

// clientIP returns the best-effort real IP from the request.
// When Echo's IPExtractor is configured (e.g. ExtractIPFromXFFHeader), c.RealIP()
// already returns the extracted value; otherwise it falls back to RemoteAddr.
func clientIP(c echo.Context) string {
	ip := c.RealIP()
	if ip == "" {
		host, _, err := net.SplitHostPort(c.Request().RemoteAddr)
		if err != nil {
			return c.Request().RemoteAddr
		}
		return host
	}
	// Strip port if present (some extractors leave it in).
	if !strings.Contains(ip, ":") {
		return ip
	}
	host, _, err := net.SplitHostPort(ip)
	if err != nil {
		return ip
	}
	return host
}

// auditMeta builds a simple JSON string from key-value pairs.
// Values must be JSON-safe primitives (string, bool, int, float).
func auditMeta(pairs ...any) string {
	if len(pairs)%2 != 0 {
		return "{}"
	}
	parts := make([]string, 0, len(pairs)/2)
	for i := 0; i < len(pairs); i += 2 {
		k := fmt.Sprintf("%v", pairs[i])
		v := pairs[i+1]
		switch val := v.(type) {
		case string:
			parts = append(parts, fmt.Sprintf("%q:%q", k, val))
		case bool:
			parts = append(parts, fmt.Sprintf("%q:%t", k, val))
		case int:
			parts = append(parts, fmt.Sprintf("%q:%d", k, val))
		case float64:
			parts = append(parts, fmt.Sprintf("%q:%.4g", k, val))
		default:
			parts = append(parts, fmt.Sprintf("%q:%q", k, fmt.Sprintf("%v", val)))
		}
	}
	return "{" + strings.Join(parts, ",") + "}"
}
