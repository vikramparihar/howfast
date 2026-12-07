# howfast — server

Go module lives in **this folder** (`server/go.mod`), not the repo root.

```powershell
cd E:\howfast\server
go mod tidy
go run .
```

Listens on `:8080` by default (`ADDR` to override).

## History

Completed tests are kept for **30 days**. A background job deletes older rows once an hour, and reads ignore anything past 30 days.

**Database (choose one):**

| Env | Use |
|-----|-----|
| `DATABASE_URL` | PostgreSQL in production, e.g. `postgres://user:pass@host:5432/howfast?sslmode=require` |
| `DATABASE_PATH` | SQLite file when `DATABASE_URL` is empty (default `data/howfast.db`) |

Copy `.env.example` to `.env` in this folder; `go run .` loads `.env` automatically.

The SQLite driver needs a current Go toolchain (`go 1.26` in `go.mod`). PostgreSQL uses `pgx` via `database/sql`.

Identity is an anonymous **HttpOnly** cookie `client_id` (no account). A new browser or device starts a new history.

## Audit log

Key business events are written to the `audit_events` table for security and operational audit:

| Event | Trigger |
|-------|---------|
| `client_ensure` | `GET /api/client` — cookie issued or confirmed |
| `test_saved` | `POST /api/history` — test result persisted |
| `history_list` | `GET /api/history` — history read |
| `history_summary` | `GET /api/history/summary` — summary read |

Each row stores: `event_type`, `client_id` (cookie), `ip_address` (full client IP), `user_agent`, `metadata` (JSON with event-specific detail), and `created_at`.

Rows are purged automatically after **90 days** (override with `AUDIT_RETENTION_DAYS=<days>` in `.env`).

> **Reverse proxy note:** The server sets `Echo.IPExtractor = ExtractIPFromXFFHeader()`. Ensure your proxy forwards `X-Forwarded-For` so the real client IP is captured rather than the proxy's address.

There is no HTTP API to read audit rows; query the database directly:

```sql
SELECT * FROM audit_events ORDER BY created_at DESC LIMIT 100;
```

| Method | Path | Purpose |
|--------|------|---------|
| GET | `/api/client` | Issue or confirm the client cookie |
| POST | `/api/history` | Save `{ download_mbps, ping_ms?, server_name? }` |
| GET | `/api/history` | Tests from the last 30 days, one page at a time (see below) |
| GET | `/api/history/summary` | Latest, previous, medians, and the last 30 scans |

The web app calls these with `credentials: 'include'`.

`GET /api/history` takes `limit` (default 50, maximum 100) and `offset` (default 0). It returns:

```json
{ "tests": [ ... ], "limit": 50, "offset": 0, "has_more": false }
```

Fetch the next page with `offset = offset + limit` while `has_more` is `true`.

**Rate limits.** The three history routes have two limits each, and a request must pass both: a per-IP limit and a per-client limit (by the `client_id` cookie). The per-IP limit is the real protection, because anyone can mint a client id. The per-client limit stops one noisy browser using up the allowance of everyone behind the same IP. Requests over a limit get `429`. A browser can also keep at most 1000 tests inside the 30-day window; saving more returns `429` until older ones expire.

| Routes | Per IP | Per client |
|--------|--------|------------|
| `POST /api/history` | 120 per minute, burst 30 | 10 per minute, burst 5 |
| `GET /api/history`, `GET /api/history/summary` | 300 per minute, burst 100 | 30 per minute, burst 15 |

## Speed-test traffic limits

Three layers limit `/api/download` and `/api/upload`:

1. **Concurrency:** `MAX_TRANSFERS_PER_IP`, `MAX_CONCURRENT_TRANSFERS` and `TRANSFER_QUEUE_WAIT` bound how many transfers run at once.
2. **Bandwidth budget:** `IP_BANDWIDTH_GB`, `GLOBAL_BANDWIDTH_GB` and `BANDWIDTH_WINDOW` bound the total bytes moved over time. The counters are in memory, so they reset when the process restarts. The startup log prints the active budgets.
3. **Edge:** a Cloudflare rate-limiting rule, if you add one (see `deploy/SERVER.md`).

See `.env.example` for the defaults.

## CORS

Set `ALLOWED_ORIGINS` to a comma-separated list of exact UI origins (the web app and the admin panel, not `*`). `ALLOWED_ORIGINS=*` disables credentials and history cookies will not be sent cross-origin.

If `ALLOWED_ORIGINS` is empty, CORS is off and only same-origin requests work, unless `APP_ENV=development` is set. That allows `http://localhost:5173`, `http://127.0.0.1:5173` and the same hosts on port `5174` (the admin panel), with credentials, for the Vite dev servers.

Cross-origin requests get `SameSite=None; Secure`. Chromium treats `http://localhost` and `http://127.0.0.1` as secure enough for that cookie during local development.

## Admin sessions

`POST /api/admin/login` returns a JWT that lasts `ADMIN_TOKEN_TTL` (default `2h`, maximum `24h`). `POST /api/admin/logout` revokes the caller's token immediately. Revoked tokens are remembered in memory only, so a server restart forgets them; they still expire on schedule. Tokens without an ID (issued by older versions) are rejected, so everyone logs in again after an upgrade.

## Production with PM2

Build a Linux binary from `server/` (no C compiler needed):

```powershell
$env:GOOS="linux"; $env:GOARCH="amd64"; $env:CGO_ENABLED="0"
go build -trimpath -ldflags="-s -w" -o howfast-server .
Remove-Item Env:GOOS, Env:GOARCH, Env:CGO_ENABLED
```

Copy these into one folder on the server (for example `/opt/howfast`):

- `howfast-server` (the binary)
- `ecosystem.config.cjs`
- `.env` with production values: `DATABASE_URL`, `ALLOWED_ORIGINS`, `PUBLIC_BASE_URL`, `ADMIN_USER`, `ADMIN_PASS`, `JWT_SECRET`, and optionally `AUDIT_RETENTION_DAYS`. Lock it down with `chmod 600 .env`.

Then, on the server:

```bash
cd /opt/howfast
pm2 start ecosystem.config.cjs
pm2 save
pm2 startup systemd            # run the command it prints, once
curl http://127.0.0.1:8080/api/health
```

After a new build, replace `howfast-server` and run `pm2 restart howfast-server`. `ADDR` is set to `127.0.0.1:8080` in the PM2 file so the API is reachable only through Caddy.