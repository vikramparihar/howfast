package store

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"time"

	"github.com/google/uuid"
)

const retention = 30 * 24 * time.Hour

// SpeedTest is one completed measurement.
type SpeedTest struct {
	ID            string    `json:"id"`
	ClientID      string    `json:"client_id"`
	TestedAt      time.Time `json:"tested_at"`
	DownloadMbps  float64   `json:"download_mbps"`
	PingMs        *int      `json:"ping_ms"`
	ServerName    *string   `json:"server_name"`
	Phase         string    `json:"phase"`
}

// DailyPoint aggregates tests on one UTC calendar day.
type DailyPoint struct {
	Date        string   `json:"date"`
	AvgDownload float64  `json:"avg_download"`
	MinDownload float64  `json:"min_download"`
	MaxDownload float64  `json:"max_download"`
	AvgPing     *float64 `json:"avg_ping"`
	Count       int      `json:"count"`
}

// Summary is the chart and comparison payload.
type Summary struct {
	Latest             *SpeedTest   `json:"latest"`
	Prior              *SpeedTest   `json:"prior"`
	MedianDownloadMbps float64      `json:"median_download_mbps"`
	MedianPingMs       *float64     `json:"median_ping_ms"`
	Daily              []DailyPoint `json:"daily"`
}

// DB stores speed test history.
type DB struct {
	sql     *sql.DB
	dialect string
}

// Close releases the database.
func (d *DB) Close() error {
	return d.sql.Close()
}

func (d *DB) migrate() error {
	var ddl string
	if d.dialect == dialectPostgres {
		ddl = `
			CREATE TABLE IF NOT EXISTS speed_tests (
				id TEXT PRIMARY KEY,
				client_id TEXT NOT NULL,
				tested_at TIMESTAMPTZ NOT NULL,
				download_mbps DOUBLE PRECISION NOT NULL,
				ping_ms INTEGER,
				server_name TEXT,
				phase TEXT NOT NULL DEFAULT 'done'
			);
			CREATE INDEX IF NOT EXISTS idx_speed_tests_client_time
				ON speed_tests(client_id, tested_at DESC);
		`
	} else {
		ddl = `
			CREATE TABLE IF NOT EXISTS speed_tests (
				id TEXT PRIMARY KEY,
				client_id TEXT NOT NULL,
				tested_at TEXT NOT NULL,
				download_mbps REAL NOT NULL,
				ping_ms INTEGER,
				server_name TEXT,
				phase TEXT NOT NULL DEFAULT 'done'
			);
			CREATE INDEX IF NOT EXISTS idx_speed_tests_client_time
				ON speed_tests(client_id, tested_at DESC);
		`
	}
	_, err := d.sql.Exec(ddl)
	return err
}

// Insert records a test and drops rows older than 30 days for that client.
func (d *DB) Insert(ctx context.Context, clientID string, download float64, ping *int, serverName *string, phase string) (*SpeedTest, error) {
	if phase == "" {
		phase = "done"
	}
	now := time.Now().UTC()
	row := SpeedTest{
		ID:           uuid.NewString(),
		ClientID:     clientID,
		TestedAt:     now,
		DownloadMbps: download,
		PingMs:       ping,
		ServerName:   serverName,
		Phase:        phase,
	}
	var err error
	if d.dialect == dialectPostgres {
		_, err = d.sql.ExecContext(ctx, `
			INSERT INTO speed_tests (id, client_id, tested_at, download_mbps, ping_ms, server_name, phase)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, row.ID, row.ClientID, row.TestedAt, row.DownloadMbps, nullableInt(ping), nullableString(serverName), row.Phase)
	} else {
		_, err = d.sql.ExecContext(ctx, `
			INSERT INTO speed_tests (id, client_id, tested_at, download_mbps, ping_ms, server_name, phase)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, row.ID, row.ClientID, row.TestedAt.Format(time.RFC3339Nano), row.DownloadMbps, nullableInt(ping), nullableString(serverName), row.Phase)
	}
	if err != nil {
		return nil, err
	}
	cutoff := now.Add(-retention)
	if d.dialect == dialectPostgres {
		_, err = d.sql.ExecContext(ctx, `DELETE FROM speed_tests WHERE client_id = $1 AND tested_at < $2`, clientID, cutoff)
	} else {
		_, err = d.sql.ExecContext(ctx, `DELETE FROM speed_tests WHERE client_id = ? AND tested_at < ?`, clientID, cutoff.Format(time.RFC3339Nano))
	}
	if err != nil {
		return nil, err
	}
	return &row, nil
}

// List returns tests in the last 30 days, newest first.
func (d *DB) List(ctx context.Context, clientID string) ([]SpeedTest, error) {
	cutoff := time.Now().UTC().Add(-retention)
	var rows *sql.Rows
	var err error
	if d.dialect == dialectPostgres {
		rows, err = d.sql.QueryContext(ctx, `
			SELECT id, client_id, tested_at, download_mbps, ping_ms, server_name, phase
			FROM speed_tests
			WHERE client_id = $1 AND tested_at >= $2
			ORDER BY tested_at DESC
		`, clientID, cutoff)
	} else {
		rows, err = d.sql.QueryContext(ctx, `
			SELECT id, client_id, tested_at, download_mbps, ping_ms, server_name, phase
			FROM speed_tests
			WHERE client_id = ? AND tested_at >= ?
			ORDER BY tested_at DESC
		`, clientID, cutoff.Format(time.RFC3339Nano))
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return d.scanTests(rows)
}

// Summarize builds comparison stats and daily buckets.
func (d *DB) Summarize(ctx context.Context, clientID string) (*Summary, error) {
	tests, err := d.List(ctx, clientID)
	if err != nil {
		return nil, err
	}
	out := &Summary{Daily: []DailyPoint{}}
	if len(tests) == 0 {
		return out, nil
	}
	latest := tests[0]
	out.Latest = &latest
	if len(tests) > 1 {
		prior := tests[1]
		out.Prior = &prior
	}

	downloads := make([]float64, len(tests))
	var pings []float64
	for i, t := range tests {
		downloads[i] = t.DownloadMbps
		if t.PingMs != nil {
			pings = append(pings, float64(*t.PingMs))
		}
	}
	out.MedianDownloadMbps = median(downloads)
	if len(pings) > 0 {
		m := median(pings)
		out.MedianPingMs = &m
	}
	out.Daily = dailyBuckets(tests)
	return out, nil
}

func dailyBuckets(tests []SpeedTest) []DailyPoint {
	type acc struct {
		downloads []float64
		pings     []float64
	}
	byDay := map[string]*acc{}
	for _, t := range tests {
		day := t.TestedAt.UTC().Format("2006-01-02")
		a := byDay[day]
		if a == nil {
			a = &acc{}
			byDay[day] = a
		}
		a.downloads = append(a.downloads, t.DownloadMbps)
		if t.PingMs != nil {
			a.pings = append(a.pings, float64(*t.PingMs))
		}
	}
	days := make([]string, 0, len(byDay))
	for day := range byDay {
		days = append(days, day)
	}
	sort.Strings(days)
	out := make([]DailyPoint, 0, len(days))
	for _, day := range days {
		a := byDay[day]
		pt := DailyPoint{
			Date:        day,
			AvgDownload: avg(a.downloads),
			MinDownload: minFloat(a.downloads),
			MaxDownload: maxFloat(a.downloads),
			Count:       len(a.downloads),
		}
		if len(a.pings) > 0 {
			p := avg(a.pings)
			pt.AvgPing = &p
		}
		out = append(out, pt)
	}
	return out
}

func (d *DB) scanTests(rows *sql.Rows) ([]SpeedTest, error) {
	var out []SpeedTest
	for rows.Next() {
		var t SpeedTest
		var ping sql.NullInt64
		var server sql.NullString
		if d.dialect == dialectPostgres {
			if err := rows.Scan(&t.ID, &t.ClientID, &t.TestedAt, &t.DownloadMbps, &ping, &server, &t.Phase); err != nil {
				return nil, err
			}
			t.TestedAt = t.TestedAt.UTC()
		} else {
			var tested string
			if err := rows.Scan(&t.ID, &t.ClientID, &tested, &t.DownloadMbps, &ping, &server, &t.Phase); err != nil {
				return nil, err
			}
			parsed, err := time.Parse(time.RFC3339Nano, tested)
			if err != nil {
				parsed, err = time.Parse(time.RFC3339, tested)
				if err != nil {
					return nil, fmt.Errorf("tested_at: %w", err)
				}
			}
			t.TestedAt = parsed.UTC()
		}
		if ping.Valid {
			v := int(ping.Int64)
			t.PingMs = &v
		}
		if server.Valid {
			t.ServerName = &server.String
		}
		out = append(out, t)
	}
	return out, rows.Err()
}

func nullableInt(v *int) any {
	if v == nil {
		return nil
	}
	return *v
}

func nullableString(v *string) any {
	if v == nil || *v == "" {
		return nil
	}
	return *v
}

func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	cp := append([]float64(nil), values...)
	sort.Float64s(cp)
	mid := len(cp) / 2
	if len(cp)%2 == 0 {
		return (cp[mid-1] + cp[mid]) / 2
	}
	return cp[mid]
}

func avg(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	var s float64
	for _, v := range values {
		s += v
	}
	return s / float64(len(values))
}

func minFloat(values []float64) float64 {
	m := values[0]
	for _, v := range values[1:] {
		if v < m {
			m = v
		}
	}
	return m
}

func maxFloat(values []float64) float64 {
	m := values[0]
	for _, v := range values[1:] {
		if v > m {
			m = v
		}
	}
	return m
}
