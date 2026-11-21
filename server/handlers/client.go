package handlers

import (
	"net/http"
	"net/url"

	"github.com/google/uuid"
	"github.com/howfast/server/store"
	"github.com/labstack/echo/v4"
)

var auditDB *store.DB

// SetAuditDB wires the store used for audit logging.
func SetAuditDB(db *store.DB) {
	auditDB = db
}

const clientCookie = "client_id"

// EnsureClient issues an anonymous client id cookie when missing.
func EnsureClient(c echo.Context) error {
	id := ClientID(c)
	isNew := id == ""
	if isNew {
		id = uuid.NewString()
		setClientCookie(c, id)
	}
	resp := c.JSON(http.StatusOK, map[string]string{"client_id": id})
	if auditDB != nil {
		meta := auditMeta("issued_new", isNew)
		if err := auditDB.InsertAuditEvent(
			c.Request().Context(),
			"client_ensure", id,
			clientIP(c),
			c.Request().UserAgent(),
			meta,
		); err != nil {
			c.Logger().Errorf("audit client_ensure: %v", err)
		}
	}
	return resp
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
