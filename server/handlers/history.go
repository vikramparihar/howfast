package handlers

import (
	"net/http"
	"strings"

	"github.com/howfast/server/store"
	"github.com/labstack/echo/v4"
)

var historyDB *store.DB

// SetHistoryDB wires the SQLite store used by history routes.
func SetHistoryDB(db *store.DB) {
	historyDB = db
}

type historyBody struct {
	DownloadMbps float64 `json:"download_mbps"`
	PingMs       *int    `json:"ping_ms"`
	ServerName   *string `json:"server_name"`
	Phase        string  `json:"phase"`
}

// PostHistory stores one completed test for the cookie client.
func PostHistory(c echo.Context) error {
	if historyDB == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "history unavailable"})
	}
	id := ClientID(c)
	if id == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing client cookie"})
	}
	var body historyBody
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid body"})
	}
	if body.DownloadMbps < 0 {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "download_mbps must be >= 0"})
	}
	phase := strings.TrimSpace(body.Phase)
	if phase == "" {
		phase = "done"
	}
	row, err := historyDB.Insert(c.Request().Context(), id, body.DownloadMbps, body.PingMs, body.ServerName, phase)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not save"})
	}
	return c.JSON(http.StatusCreated, row)
}

// GetHistory lists tests from the last 30 days.
func GetHistory(c echo.Context) error {
	if historyDB == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "history unavailable"})
	}
	id := ClientID(c)
	if id == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing client cookie"})
	}
	rows, err := historyDB.List(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not list"})
	}
	if rows == nil {
		rows = []store.SpeedTest{}
	}
	return c.JSON(http.StatusOK, rows)
}

// GetHistorySummary returns comparison stats and daily buckets.
func GetHistorySummary(c echo.Context) error {
	if historyDB == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "history unavailable"})
	}
	id := ClientID(c)
	if id == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing client cookie"})
	}
	sum, err := historyDB.Summarize(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not summarize"})
	}
	return c.JSON(http.StatusOK, sum)
}
