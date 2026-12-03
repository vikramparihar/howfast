package handlers

import (
	"crypto/rand"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/labstack/echo/v4"
)

const (
	defaultDownloadBytes = 26_214_400 // ~25 MiB
	chunkSize            = 32 * 1024
)

// Ping returns an empty body for RTT measurement.
func Ping(c echo.Context) error {
	c.Response().Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	c.Response().Header().Set("Access-Control-Max-Age", "86400")
	return c.NoContent(http.StatusNoContent)
}

// Download streams pseudo-random bytes (incompressible) for throughput tests.
func Download(c echo.Context) error {
	total := parseDownloadLength(c)
	if total > 128*1024*1024 {
		total = 128 * 1024 * 1024
	}

	c.Response().Header().Set("Content-Type", "application/octet-stream")
	c.Response().Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	c.Response().Header().Set("Accept-Ranges", "bytes")
	c.Response().Header().Set("Content-Length", strconv.FormatInt(total, 10))

	rc := c.Request().Context()
	w := c.Response()
	w.WriteHeader(http.StatusOK)

	buf := make([]byte, chunkSize)
	_, _ = rand.Read(buf)

	var sent int64
	for sent < total {
		select {
		case <-rc.Done():
			return rc.Err()
		default:
		}

		n := chunkSize
		if rem := total - sent; int64(n) > rem {
			n = int(rem)
		}
		if _, err := w.Write(buf[:n]); err != nil {
			return err
		}
		sent += int64(n)
	}
	return nil
}

const maxUploadBytes = 128 * 1024 * 1024

// Upload accepts a request body and discards it for upload throughput tests.
func Upload(c echo.Context) error {
	c.Response().Header().Set("Cache-Control", "no-store, no-cache, must-revalidate")
	rc := c.Request().Context()
	body := c.Request().Body
	defer body.Close()

	if _, err := io.Copy(io.Discard, io.LimitReader(body, maxUploadBytes)); err != nil {
		select {
		case <-rc.Done():
			return rc.Err()
		default:
			return err
		}
	}
	return c.NoContent(http.StatusNoContent)
}

func parseDownloadLength(c echo.Context) int64 {
	if q := c.QueryParam("bytes"); q != "" {
		if n, err := strconv.ParseInt(q, 10, 64); err == nil && n > 0 {
			return n
		}
	}
	if rh := c.Request().Header.Get("Range"); strings.HasPrefix(rh, "bytes=") {
		parts := strings.Split(strings.TrimPrefix(rh, "bytes="), "-")
		if len(parts) == 2 {
			start, err1 := strconv.ParseInt(parts[0], 10, 64)
			end, err2 := strconv.ParseInt(parts[1], 10, 64)
			if err1 == nil && err2 == nil && end >= start {
				return end - start + 1
			}
		}
	}
	return defaultDownloadBytes
}

// ServerInfo returns endpoints for the active test server.
func ServerInfo(c echo.Context) error {
	return c.JSON(http.StatusOK, map[string]interface{}{
		"id":        "local",
		"name":      envOr("SERVER_NAME", "howfast local"),
		"download":  fmt.Sprintf("%s/api/download", baseURL(c)),
		"upload":    fmt.Sprintf("%s/api/upload", baseURL(c)),
		"ping":      fmt.Sprintf("%s/api/ping", baseURL(c)),
		"timestamp": time.Now().UTC(),
	})
}

// publicBaseURL is the externally visible origin of this API (PUBLIC_BASE_URL).
// When set, /api/server builds its URLs from it and ignores the request's Host
// header, so a forged Host can never appear in a response.
var publicBaseURL string

// SetPublicBaseURL validates and stores PUBLIC_BASE_URL. An empty value is
// allowed and means "derive the URLs from the request".
func SetPublicBaseURL(raw string) error {
	raw = strings.TrimRight(strings.TrimSpace(raw), "/")
	if raw == "" {
		publicBaseURL = ""
		return nil
	}
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" ||
		u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("must be an origin like https://api.example.com (no credentials, path or query)")
	}
	publicBaseURL = u.Scheme + "://" + u.Host
	return nil
}

// HasPublicBaseURL reports whether PUBLIC_BASE_URL is configured.
func HasPublicBaseURL() bool { return publicBaseURL != "" }

func baseURL(c echo.Context) string {
	if publicBaseURL != "" {
		return publicBaseURL
	}
	scheme := "http"
	if c.IsTLS() || c.Request().Header.Get("X-Forwarded-Proto") == "https" {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, c.Request().Host)
}

func envOr(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}