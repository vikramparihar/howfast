package handlers

import (
	"net/http"
	"strconv"

	"github.com/howfast/server/store"
	"github.com/labstack/echo/v4"
)

var adminDB *store.DB

// SetAdminDB wires the store used by admin report handlers.
func SetAdminDB(db *store.DB) {
	adminDB = db
}

func dbUnavailable(c echo.Context) error {
	return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "admin db unavailable"})
}

// internalError logs the real error server-side and returns a generic message,
// so database details never reach the browser.
func internalError(c echo.Context, err error) error {
	c.Logger().Errorf("admin %s %s: %v", c.Request().Method, c.Path(), err)
	return c.JSON(http.StatusInternalServerError, map[string]string{"error": "internal error"})
}

// AdminStats handles GET /api/admin/stats.
func AdminStats(c echo.Context) error {
	if adminDB == nil {
		return dbUnavailable(c)
	}
	res, err := adminDB.AdminStats(c.Request().Context())
	if err != nil {
		return internalError(c, err)
	}
	return c.JSON(http.StatusOK, res)
}

// AdminClients handles GET /api/admin/clients.
func AdminClients(c echo.Context) error {
	if adminDB == nil {
		return dbUnavailable(c)
	}
	rows, err := adminDB.AdminClients(c.Request().Context())
	if err != nil {
		return internalError(c, err)
	}
	if rows == nil {
		rows = []store.ClientRow{}
	}
	return c.JSON(http.StatusOK, rows)
}

// AdminTests handles GET /api/admin/tests?page=1&limit=50.
func AdminTests(c echo.Context) error {
	if adminDB == nil {
		return dbUnavailable(c)
	}
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	tests, total, err := adminDB.AdminTests(c.Request().Context(), page, limit)
	if err != nil {
		return internalError(c, err)
	}
	if tests == nil {
		tests = []store.SpeedTest{}
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 50
	}
	return c.JSON(http.StatusOK, store.PagedResult[store.SpeedTest]{
		Items: tests,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

// AdminAudit handles GET /api/admin/audit?page=1&limit=50&event_type=.
func AdminAudit(c echo.Context) error {
	if adminDB == nil {
		return dbUnavailable(c)
	}
	page, _ := strconv.Atoi(c.QueryParam("page"))
	limit, _ := strconv.Atoi(c.QueryParam("limit"))
	eventType := c.QueryParam("event_type")
	events, total, err := adminDB.AdminAudit(c.Request().Context(), page, limit, eventType)
	if err != nil {
		return internalError(c, err)
	}
	if events == nil {
		events = []store.AuditEvent{}
	}
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 50
	}
	return c.JSON(http.StatusOK, store.PagedResult[store.AuditEvent]{
		Items: events,
		Total: total,
		Page:  page,
		Limit: limit,
	})
}

// AdminTrends handles GET /api/admin/trends.
func AdminTrends(c echo.Context) error {
	if adminDB == nil {
		return dbUnavailable(c)
	}
	points, err := adminDB.AdminTrends(c.Request().Context())
	if err != nil {
		return internalError(c, err)
	}
	if points == nil {
		points = []store.TrendPoint{}
	}
	return c.JSON(http.StatusOK, points)
}
