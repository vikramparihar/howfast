package store

import (
	"context"
	"database/sql"
	"time"
)

// StatsResult holds dashboard counters.
type StatsResult struct {
	TotalClients  int     `json:"total_clients"`
	TotalTests    int     `json:"total_tests"`
	TestsToday    int     `json:"tests_today"`
	AvgDownloadMbps float64 `json:"avg_download_mbps"`
}

// ClientRow is one row in the clients admin table.
type ClientRow struct {
	ClientID  string    `json:"client_id"`
	TestCount int       `json:"test_count"`
	LastSeen  time.Time `json:"last_seen"`
}

// TrendPoint is one day's aggregated speed.
type TrendPoint struct {
	Date            string  `json:"date"`
	AvgDownloadMbps float64 `json:"avg_download_mbps"`
	TestCount       int     `json:"test_count"`
}

// PagedResult wraps a slice of items with total count for pagination.
type PagedResult[T any] struct {
	Items []T `json:"items"`
	Total int `json:"total"`
	Page  int `json:"page"`
	Limit int `json:"limit"`
}

// AdminStats returns global counters for the dashboard.
func (d *DB) AdminStats(ctx context.Context) (*StatsResult, error) {
	var res StatsResult

	// Total distinct clients
	if err := d.sql.QueryRowContext(ctx, `SELECT COUNT(DISTINCT client_id) FROM speed_tests`).Scan(&res.TotalClients); err != nil {
		return nil, err
	}
	// Total tests
	if err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM speed_tests`).Scan(&res.TotalTests); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	var err error
	if d.dialect == dialectPostgres {
		err = d.sql.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM speed_tests WHERE tested_at >= $1`, startOfDay,
		).Scan(&res.TestsToday)
	} else {
		err = d.sql.QueryRowContext(ctx,
			`SELECT COUNT(*) FROM speed_tests WHERE tested_at >= ?`, startOfDay.Format(time.RFC3339Nano),
		).Scan(&res.TestsToday)
	}
	if err != nil {
		return nil, err
	}

	// Avg download (overall)
	var avg sql.NullFloat64
	if err := d.sql.QueryRowContext(ctx, `SELECT AVG(download_mbps) FROM speed_tests`).Scan(&avg); err != nil {
		return nil, err
	}
	if avg.Valid {
		res.AvgDownloadMbps = avg.Float64
	}

	return &res, nil
}

// AdminClients returns all distinct clients ordered by last-seen descending.
func (d *DB) AdminClients(ctx context.Context) ([]ClientRow, error) {
	rows, err := d.sql.QueryContext(ctx, `
		SELECT client_id, COUNT(*) AS test_count, MAX(tested_at) AS last_seen
		FROM speed_tests
		GROUP BY client_id
		ORDER BY last_seen DESC
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []ClientRow
	for rows.Next() {
		var r ClientRow
		if d.dialect == dialectPostgres {
			if err := rows.Scan(&r.ClientID, &r.TestCount, &r.LastSeen); err != nil {
				return nil, err
			}
			r.LastSeen = r.LastSeen.UTC()
		} else {
			var lastStr string
			if err := rows.Scan(&r.ClientID, &r.TestCount, &lastStr); err != nil {
				return nil, err
			}
			t, err := time.Parse(time.RFC3339Nano, lastStr)
			if err != nil {
				t, err = time.Parse(time.RFC3339, lastStr)
				if err != nil {
					return nil, err
				}
			}
			r.LastSeen = t.UTC()
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

// AdminTests returns a paginated list of all speed tests (newest first) and the total count.
func (d *DB) AdminTests(ctx context.Context, page, limit int) ([]SpeedTest, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 500 {
		limit = 50
	}
	offset := (page - 1) * limit

	var total int
	if err := d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM speed_tests`).Scan(&total); err != nil {
		return nil, 0, err
	}

	var (
		rows *sql.Rows
		err  error
	)
	if d.dialect == dialectPostgres {
		rows, err = d.sql.QueryContext(ctx, `
			SELECT id, client_id, tested_at, download_mbps, ping_ms, server_name, phase
			FROM speed_tests ORDER BY tested_at DESC LIMIT $1 OFFSET $2
		`, limit, offset)
	} else {
		rows, err = d.sql.QueryContext(ctx, `
			SELECT id, client_id, tested_at, download_mbps, ping_ms, server_name, phase
			FROM speed_tests ORDER BY tested_at DESC LIMIT ? OFFSET ?
		`, limit, offset)
	}
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	tests, err := d.scanTests(rows)
	return tests, total, err
}

// AdminAudit returns a paginated list of audit events (newest first) with optional event-type filter.
func (d *DB) AdminAudit(ctx context.Context, page, limit int, eventType string) ([]AuditEvent, int, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 500 {
		limit = 50
	}
	offset := (page - 1) * limit

	var (
		total    int
		countErr error
		rows     *sql.Rows
		rowsErr  error
	)

	if eventType != "" {
		if d.dialect == dialectPostgres {
			countErr = d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_events WHERE event_type=$1`, eventType).Scan(&total)
		} else {
			countErr = d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_events WHERE event_type=?`, eventType).Scan(&total)
		}
	} else {
		countErr = d.sql.QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_events`).Scan(&total)
	}
	if countErr != nil {
		return nil, 0, countErr
	}

	if eventType != "" {
		if d.dialect == dialectPostgres {
			rows, rowsErr = d.sql.QueryContext(ctx, `
				SELECT id, event_type, COALESCE(client_id,''), ip_address, COALESCE(user_agent,''), COALESCE(metadata,''), created_at
				FROM audit_events WHERE event_type=$1 ORDER BY created_at DESC LIMIT $2 OFFSET $3
			`, eventType, limit, offset)
		} else {
			rows, rowsErr = d.sql.QueryContext(ctx, `
				SELECT id, event_type, COALESCE(client_id,''), ip_address, COALESCE(user_agent,''), COALESCE(metadata,''), created_at
				FROM audit_events WHERE event_type=? ORDER BY created_at DESC LIMIT ? OFFSET ?
			`, eventType, limit, offset)
		}
	} else {
		if d.dialect == dialectPostgres {
			rows, rowsErr = d.sql.QueryContext(ctx, `
				SELECT id, event_type, COALESCE(client_id,''), ip_address, COALESCE(user_agent,''), COALESCE(metadata,''), created_at
				FROM audit_events ORDER BY created_at DESC LIMIT $1 OFFSET $2
			`, limit, offset)
		} else {
			rows, rowsErr = d.sql.QueryContext(ctx, `
				SELECT id, event_type, COALESCE(client_id,''), ip_address, COALESCE(user_agent,''), COALESCE(metadata,''), created_at
				FROM audit_events ORDER BY created_at DESC LIMIT ? OFFSET ?
			`, limit, offset)
		}
	}
	if rowsErr != nil {
		return nil, 0, rowsErr
	}
	defer rows.Close()

	var out []AuditEvent
	for rows.Next() {
		var ev AuditEvent
		if d.dialect == dialectPostgres {
			if err := rows.Scan(&ev.ID, &ev.EventType, &ev.ClientID, &ev.IPAddress, &ev.UserAgent, &ev.Metadata, &ev.CreatedAt); err != nil {
				return nil, 0, err
			}
			ev.CreatedAt = ev.CreatedAt.UTC()
		} else {
			var createdStr string
			if err := rows.Scan(&ev.ID, &ev.EventType, &ev.ClientID, &ev.IPAddress, &ev.UserAgent, &ev.Metadata, &createdStr); err != nil {
				return nil, 0, err
			}
			t, err := time.Parse(time.RFC3339Nano, createdStr)
			if err != nil {
				t, err = time.Parse(time.RFC3339, createdStr)
				if err != nil {
					return nil, 0, err
				}
			}
			ev.CreatedAt = t.UTC()
		}
		out = append(out, ev)
	}
	return out, total, rows.Err()
}

// AdminTrends returns average download speed per day for the last 30 days.
func (d *DB) AdminTrends(ctx context.Context) ([]TrendPoint, error) {
	cutoff := time.Now().UTC().AddDate(0, 0, -30)

	var (
		rows *sql.Rows
		err  error
	)
	if d.dialect == dialectPostgres {
		rows, err = d.sql.QueryContext(ctx, `
			SELECT TO_CHAR(tested_at AT TIME ZONE 'UTC', 'YYYY-MM-DD') AS day,
			       AVG(download_mbps),
			       COUNT(*)
			FROM speed_tests
			WHERE tested_at >= $1
			GROUP BY day
			ORDER BY day ASC
		`, cutoff)
	} else {
		rows, err = d.sql.QueryContext(ctx, `
			SELECT strftime('%Y-%m-%d', tested_at) AS day,
			       AVG(download_mbps),
			       COUNT(*)
			FROM speed_tests
			WHERE tested_at >= ?
			GROUP BY day
			ORDER BY day ASC
		`, cutoff.Format(time.RFC3339Nano))
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []TrendPoint
	for rows.Next() {
		var p TrendPoint
		if err := rows.Scan(&p.Date, &p.AvgDownloadMbps, &p.TestCount); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}
