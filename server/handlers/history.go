package handlers

import (
	"math"
	"mime"
	"net/http"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/howfast/server/store"
	"github.com/labstack/echo/v4"
)

const (
	maxDownloadMbps  = 100_000 // 100 Gbps
	maxPingMs        = 60_000
	maxServerNameLen = 100

	// One browser can keep at most this many tests inside the 30-day window.
	// Older tests expire on their own, so a normal user never reaches it.
	maxHistoryPerClient = 1000

	// GET /api/history is paginated: the page size is capped so one request can
	// never read an unbounded number of rows.
	defaultHistoryPage = 50
	maxHistoryPage     = 100
	maxHistoryOffset   = 10_000
)

// queryInt reads an integer query parameter, using fallback when it is missing
// or not a number, and clamping the result to [lo, hi].
func queryInt(c echo.Context, name string, fallback, lo, hi int) int {
	n := fallback
	if v := c.QueryParam(name); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil {
			n = parsed
		}
	}
	if n < lo {
		return lo
	}
	if n > hi {
		return hi
	}
	return n
}

var allowedPhases = map[string]bool{"done": true}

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

func isJSONRequest(c echo.Context) bool {
	mt, _, err := mime.ParseMediaType(c.Request().Header.Get(echo.HeaderContentType))
	return err == nil && mt == "application/json"
}

// PostHistory stores one completed test for the cookie client.
func PostHistory(c echo.Context) error {
	if historyDB == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "history unavailable"})
	}
	// JSON only: browsers can send form posts cross-site without a CORS check.
	if !isJSONRequest(c) {
		return c.JSON(http.StatusUnsupportedMediaType, map[string]string{"error": "Content-Type must be application/json"})
	}
	id := ClientID(c)
	if id == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing client cookie"})
	}
	var body historyBody
	if err := c.Bind(&body); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid body"})
	}
	if math.IsNaN(body.DownloadMbps) || body.DownloadMbps < 0 || body.DownloadMbps > maxDownloadMbps {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "download_mbps must be between 0 and 100000"})
	}
	if body.PingMs != nil && (*body.PingMs < 0 || *body.PingMs > maxPingMs) {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "ping_ms must be between 0 and 60000"})
	}
	if body.ServerName != nil {
		name := strings.TrimSpace(*body.ServerName)
		if utf8.RuneCountInString(name) > maxServerNameLen {
			return c.JSON(http.StatusBadRequest, map[string]string{"error": "server_name is too long"})
		}
		body.ServerName = &name
	}
	phase := strings.TrimSpace(body.Phase)
	if phase == "" {
		phase = "done"
	}
	if !allowedPhases[phase] {
		return c.JSON(http.StatusBadRequest, map[string]string{"error": "invalid phase"})
	}
	count, err := historyDB.CountForClient(c.Request().Context(), id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not save"})
	}
	if count >= maxHistoryPerClient {
		return c.JSON(http.StatusTooManyRequests, map[string]string{"error": "history is full, older tests expire after 30 days"})
	}
	row, err := historyDB.Insert(c.Request().Context(), id, body.DownloadMbps, body.PingMs, body.ServerName, phase)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not save"})
	}
	if auditDB != nil {
		meta := auditMeta("test_id", row.ID, "phase", row.Phase, "download_mbps", row.DownloadMbps)
		if err := auditDB.InsertAuditEvent(
			c.Request().Context(),
			"test_saved", id,
			clientIP(c),
			c.Request().UserAgent(),
			meta,
		); err != nil {
			c.Logger().Errorf("audit test_saved: %v", err)
		}
	}
	return c.JSON(http.StatusCreated, row)
}

// GetHistory lists tests from the last 30 days, newest first, one page at a
// time. Query parameters: limit (default 50, max 100) and offset (default 0).
func GetHistory(c echo.Context) error {
	if historyDB == nil {
		return c.JSON(http.StatusServiceUnavailable, map[string]string{"error": "history unavailable"})
	}
	id := ClientID(c)
	if id == "" {
		return c.JSON(http.StatusUnauthorized, map[string]string{"error": "missing client cookie"})
	}
	limit := queryInt(c, "limit", defaultHistoryPage, 1, maxHistoryPage)
	offset := queryInt(c, "offset", 0, 0, maxHistoryOffset)
	// Ask for one extra row to learn whether another page exists.
	rows, err := historyDB.List(c.Request().Context(), id, limit+1, offset)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"error": "could not list"})
	}
	if rows == nil {
		rows = []store.SpeedTest{}
	}
	hasMore := len(rows) > limit
	if hasMore {
		rows = rows[:limit]
	}
	if auditDB != nil {
		meta := auditMeta("row_count", len(rows))
		if err := auditDB.InsertAuditEvent(
			c.Request().Context(),
			"history_list", id,
			clientIP(c),
			c.Request().UserAgent(),
			meta,
		); err != nil {
			c.Logger().Errorf("audit history_list: %v", err)
		}
	}
	return c.JSON(http.StatusOK, map[string]interface{}{
		"tests":    rows,
		"limit":    limit,
		"offset":   offset,
		"has_more": hasMore,
	})
}

// GetHistorySummary returns the latest scans inside the 30-day window.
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
	if auditDB != nil {
		meta := auditMeta("scan_count", len(sum.Scans))
		if err := auditDB.InsertAuditEvent(
			c.Request().Context(),
			"history_summary", id,
			clientIP(c),
			c.Request().UserAgent(),
			meta,
		); err != nil {
			c.Logger().Errorf("audit history_summary: %v", err)
		}
	}
	return c.JSON(http.StatusOK, sum)
}
