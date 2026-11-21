package handlers

import (
	"net/http"
	"net/url"

	"github.com/google/uuid"
	"github.com/labstack/echo/v4"
)

const clientCookie = "client_id"

// EnsureClient issues an anonymous client id cookie when missing.
func EnsureClient(c echo.Context) error {
	id := ClientID(c)
	if id == "" {
		id = uuid.NewString()
		setClientCookie(c, id)
	}
	return c.JSON(http.StatusOK, map[string]string{"client_id": id})
}

// ClientID reads a valid client cookie.
func ClientID(c echo.Context) string {
	ck, err := c.Cookie(clientCookie)
	if err != nil || ck.Value == "" {
		return ""
	}
	if _, err := uuid.Parse(ck.Value); err != nil {
		return ""
	}
	return ck.Value
}

func setClientCookie(c echo.Context, id string) {
	secure := c.Scheme() == "https" || c.Request().Header.Get("X-Forwarded-Proto") == "https"
	sameSite := http.SameSiteLaxMode
	if crossOrigin(c) {
		// Cross-site fetch does not send Lax cookies. Localhost is a secure context in Chromium.
		sameSite = http.SameSiteNoneMode
		secure = true
	}
	c.SetCookie(&http.Cookie{
		Name:     clientCookie,
		Value:    id,
		Path:     "/",
		HttpOnly: true,
		SameSite: sameSite,
		Secure:   secure,
		MaxAge:   60 * 60 * 24 * 400,
	})
}

func crossOrigin(c echo.Context) bool {
	origin := c.Request().Header.Get("Origin")
	if origin == "" {
		return false
	}
	u, err := url.Parse(origin)
	if err != nil {
		return true
	}
	return u.Host != c.Request().Host
}
