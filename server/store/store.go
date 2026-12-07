package store

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
	"time"

	"github.com/google/uuid"
)

const (
	retention           = 30 * 24 * time.Hour
	scanWindow          = 30
	defaultAuditRetDays = 90
)

// auditRetention returns the configured audit retention period.
func auditRetention() time.Duration {
	if v := os.Getenv("AUDIT_RETENTION_DAYS"); v != "" {
		if n, err := strconv.Atoi(v); err == nil && n > 0 {
			return time.Duration(n) * 24 * time.Hour
		}
	}
	return defaultAuditRetDays * 24 * time.Hour
}

// AuditEvent is one audit log row.
type AuditEvent struct {
	ID        string    `json:"id"`
	EventType string    `json:"event_type"`
	ClientID  string    `json:"client_id"`
	IPAddress string    `json:"ip_address"`
	UserAgent string    `json:"user_agent"`
	Metadata  string    `json:"metadata"`
	CreatedAt time.Time `json:"created_at"`
}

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

// ScanPoint is one saved test, used for the recent-scan chart.
type ScanPoint struct {
	TestedAt     time.Time `json:"tested_at"`
	DownloadMbps float64   `json:"download_mbps"`
	PingMs       *int      `json:"ping_ms"`
}

// Summary is the chart and comparison payload.
// Scans are the newest tests inside the 30-day window, oldest first, at most 30.
type Summary struct {
	Latest             *SpeedTest  `json:"latest"`
	Prior              *SpeedTest  `json:"prior"`
	MedianDownloadMbps float64     `json:"median_download_mbps"`
	MedianPingMs       *float64    `json:"median_ping_ms"`
	Scans              []ScanPoint `json:"scans"`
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

			CREATE TABLE IF NOT EXISTS audit_events (
				id TEXT PRIMARY KEY,
				event_type TEXT NOT NULL,
				client_id TEXT,
				ip_address TEXT NOT NULL,
				user_agent TEXT,
				metadata TEXT,
				created_at TIMESTAMPTZ NOT NULL
			);
			CREATE INDEX IF NOT EXISTS idx_audit_events_created
				ON audit_events(created_at DESC);
			CREATE INDEX IF NOT EXISTS idx_audit_events_client_created
				ON audit_events(client_id, created_at DESC);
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

			CREATE TABLE IF NOT EXISTS audit_events (
				id TEXT PRIMARY KEY,
				event_type TEXT NOT NULL,
				client_id TEXT,
				ip_address TEXT NOT NULL,
				user_agent TEXT,
				metadata TEXT,
				created_at TEXT NOT NULL
			);
			CREATE INDEX IF NOT EXISTS idx_audit_events_created
				ON audit_events(created_at DESC);
			CREATE INDEX IF NOT EXISTS idx_audit_events_client_created
				ON audit_events(client_id, created_at DESC);
		`
	}
	_, err := d.sql.Exec(ddl)
	return err
}

// Insert records one test. Expired rows are removed by RunRetention, and reads
// already ignore anything older than 30 days.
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
	return &row, nil
}

// List returns up to limit tests from the last 30 days, newest first, after
// skipping the first offset rows. A limit below 1 returns no rows, so a caller
// can never read an unbounded history.
func (d *DB) List(ctx context.Context, clientID string, limit, offset int) ([]SpeedTest, error) {
	if limit < 1 {
		return nil, nil
	}
	if offset < 0 {
		offset = 0
	}
	cutoff := time.Now().UTC().Add(-retention)
	var rows *sql.Rows
	var err error
	if d.dialect == dialectPostgres {
		rows, err = d.sql.QueryContext(ctx, `
			SELECT id, client_id, tested_at, download_mbps, ping_ms, server_name, phase
			FROM speed_tests
			WHERE client_id = $1 AND tested_at >= $2
			ORDER BY tested_at DESC
			LIMIT $3 OFFSET $4
		`, clientID, cutoff, limit, offset)
	} else {
		rows, err = d.sql.QueryContext(ctx, `
			SELECT id, client_id, tested_at, download_mbps, ping_ms, server_name, phase
			FROM speed_tests
			WHERE client_id = ? AND tested_at >= ?
			ORDER BY tested_at DESC
			LIMIT ? OFFSET ?
		`, clientID, cutoff.Format(time.RFC3339Nano), limit, offset)
	}
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return d.scanTests(rows)
}

// CountForClient returns how many tests the client has inside the 30-day window.
func (d *DB) CountForClient(ctx context.Context, clientID string) (int, error) {
	cutoff := time.Now().UTC().Add(-retention)
	var n int
	var err error
	if d.dialect == dialectPostgres {
		err = d.sql.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM speed_tests WHERE client_id = $1 AND tested_at >= $2
		`, clientID, cutoff).Scan(&n)
	} else {
		err = d.sql.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM speed_tests WHERE client_id = ? AND tested_at >= ?
		`, clientID, cutoff.Format(time.RFC3339Nano)).Scan(&n)
	}
	return n, err
}

// Summarize builds comparison stats from the newest scans inside the 30-day window.
func (d *DB) Summarize(ctx context.Context, clientID string) (*Summary, error) {
	// Only the newest scanWindow tests are used, so only those are read.
	tests, err := d.List(ctx, clientID, scanWindow, 0)
	if err != nil {
		return nil, err
	}
	out := &Summary{Scans: []ScanPoint{}}
	if len(tests) == 0 {
		return out, nil
	}
	window := tests
	if len(window) > scanWindow {
		window = window[:scanWindow]
	}

	latest := window[0]
	out.Latest = &latest
	if len(window) > 1 {
		prior := window[1]
		out.Prior = &prior
	}

	downloads := make([]float64, len(window))
	var pings []float64
	out.Scans = make([]ScanPoint, len(window))
	for i, t := range window {
		downloads[i] = t.DownloadMbps
		if t.PingMs != nil {
			pings = append(pings, float64(*t.PingMs))
		}
		// List is newest first; the chart reads left to right, oldest first.
		out.Scans[len(window)-1-i] = ScanPoint{
			TestedAt:     t.TestedAt,
			DownloadMbps: t.DownloadMbps,
			PingMs:       t.PingMs,
		}
	}
	out.MedianDownloadMbps = median(downloads)
	if len(pings) > 0 {
		m := median(pings)
		out.MedianPingMs = &m
	}
	return out, nil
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

// InsertAuditEvent writes one audit row. Old rows are removed by RunRetention.
// Errors are returned but callers should treat audit as best-effort.
func (d *DB) InsertAuditEvent(ctx context.Context, eventType, clientID, ipAddress, userAgent, metadata string) error {
	now := time.Now().UTC()
	id := uuid.NewString()
	var err error
	if d.dialect == dialectPostgres {
		_, err = d.sql.ExecContext(ctx, `
			INSERT INTO audit_events (id, event_type, client_id, ip_address, user_agent, metadata, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)
		`, id, eventType, nullableString(&clientID), ipAddress, nullableString(&userAgent), nullableString(&metadata), now)
	} else {
		_, err = d.sql.ExecContext(ctx, `
			INSERT INTO audit_events (id, event_type, client_id, ip_address, user_agent, metadata, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?)
		`, id, eventType, nullableString(&clientID), ipAddress, nullableString(&userAgent), nullableString(&metadata), now.Format(time.RFC3339Nano))
	}
	return err
}

// PurgeExpired deletes speed tests older than 30 days and audit rows older than
// AUDIT_RETENTION_DAYS (default 90).
func (d *DB) PurgeExpired(ctx context.Context) error {
	now := time.Now().UTC()
	speedCutoff := now.Add(-retention)
	auditCutoff := now.Add(-auditRetention())

	if d.dialect == dialectPostgres {
		if _, err := d.sql.ExecContext(ctx, `DELETE FROM speed_tests WHERE tested_at < $1`, speedCutoff); err != nil {
			return err
		}
		_, err := d.sql.ExecContext(ctx, `DELETE FROM audit_events WHERE created_at < $1`, auditCutoff)
		return err
	}

	if _, err := d.sql.ExecContext(ctx, `DELETE FROM speed_tests WHERE tested_at < ?`, speedCutoff.Format(time.RFC3339Nano)); err != nil {
		return err
	}
	_, err := d.sql.ExecContext(ctx, `DELETE FROM audit_events WHERE created_at < ?`, auditCutoff.Format(time.RFC3339Nano))
	return err
}

// RunRetention purges expired rows now and then once per interval until ctx is done.
func (d *DB) RunRetention(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		if err := d.PurgeExpired(ctx); err != nil && ctx.Err() == nil {
			log.Printf("retention purge: %v", err)
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

