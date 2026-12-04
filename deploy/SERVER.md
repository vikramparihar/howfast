# Server deployment (VPS: API, database, Caddy)

This file covers the VPS only: the Go API (run by PM2), the managed PostgreSQL connection, and Caddy (HTTPS and routing). The frontends are in [WEB.md](WEB.md) and [ADMIN.md](ADMIN.md). Start with [DEPLOYMENT.md](DEPLOYMENT.md) for the order.

Requirements: Ubuntu 22.04 or 24.04 VPS with a public IP, a managed PostgreSQL database, and a Cloudflare account for `whatmyspeed.com`.

Domains (replace with yours if they differ):

- Web app: `whatmyspeed.com`
- API: `api.whatmyspeed.com`
- Admin panel: `admin.whatmyspeed.com`

---

## 1. VPS setup

```bash
sudo apt update && sudo apt -y upgrade

sudo ufw allow OpenSSH
sudo ufw allow 80/tcp
sudo ufw allow 443
sudo ufw enable

# Create the app user with sudo rights, then log in as this user from now on
sudo adduser whatmyspeed
sudo usermod -aG sudo whatmyspeed
sudo mkdir -p /opt/howfast/server /srv/howfast
sudo chown -R whatmyspeed:whatmyspeed /opt/howfast
```

Do not open port 8080. The API listens on `127.0.0.1` only.

Use a strong password for `whatmyspeed`, and log in with an SSH key rather than a password.

---

## 2. Database

In your provider's panel, create a database called `howfast` and a user. Add the VPS IP to the database's trusted sources or firewall. Nothing else needs to be allowed.

Test the connection from the VPS:

```bash
sudo apt -y install postgresql-client
psql "postgres://USER:PASSWORD@HOST:PORT/howfast?sslmode=require" -c "select 1;"
```

If the password has special characters, URL-encode them or use letters and digits only.

---

## 3. Build the API on the VPS

Install git and Go 1.26 (check [go.dev/dl](https://go.dev/dl/) for the latest 1.26.x). The download below is for x86-64 servers. On an ARM server, replace `linux-amd64` with `linux-arm64`. Check with `uname -m`. If `/usr/local/go/bin/go version` already shows Go 1.26 or newer, skip this.

```bash
sudo apt -y install git
curl -fsSL https://go.dev/dl/go1.26.0.linux-amd64.tar.gz -o /tmp/go.tgz
sudo rm -rf /usr/local/go && sudo tar -C /usr/local -xzf /tmp/go.tgz
```

Clone the repo and build:

```bash
sudo -u whatmyspeed git clone --branch v2 https://github.com/vikramparihar/howfast.git /opt/howfast/src

cd /opt/howfast/src/server
sudo -u whatmyspeed -H env CGO_ENABLED=0 /usr/local/go/bin/go build -trimpath -o /opt/howfast/server/howfast-server .

# first install only: copies the PM2 config. The settings go in .env (step 4).
sudo -u whatmyspeed cp /opt/howfast/src/server/ecosystem.config.cjs /opt/howfast/server/
```

If the repo is private, the clone needs a read-only deploy key or access token.

If the build is killed for lack of memory, add swap and build again:

```bash
sudo fallocate -l 2G /swapfile && sudo chmod 600 /swapfile && sudo mkswap /swapfile && sudo swapon /swapfile
```

---

## 4. Set the API settings

All settings go in one file on the server: `/opt/howfast/server/.env`. `ecosystem.config.cjs` reads it and passes the values to the API.

Generate two secrets first:

```bash
openssl rand -hex 32        # use as JWT_SECRET (64 characters)
openssl rand -base64 18     # use as ADMIN_PASS
```

Create the file and protect it:

```bash
sudo -u whatmyspeed nano /opt/howfast/server/.env
sudo chmod 600 /opt/howfast/server/.env
```

Contents (one `KEY=VALUE` per line):

```ini
ADDR=127.0.0.1:8080
SERVER_NAME=howfast production
DATABASE_URL=postgres://USER:PASSWORD@HOST:PORT/howfast?sslmode=require
ALLOWED_ORIGINS=https://whatmyspeed.com
PUBLIC_BASE_URL=https://api.whatmyspeed.com
ADMIN_USER=admin
ADMIN_PASS=REPLACE_WITH_ADMIN_PASSWORD
JWT_SECRET=REPLACE_WITH_64_HEX_CHARACTERS
ADMIN_TOKEN_TTL=2h
AUDIT_RETENTION_DAYS=90
```

Rules for the file:

- `ADMIN_PASS` must be at least 12 characters, and `JWT_SECRET` at least 32.
- Do not put a `#` comment after a value. A `#` inside a value is kept, so passwords can contain it.
- Quotes are optional. If a value is wrapped in matching quotes, they are removed.
- `ADDR` is always forced to `127.0.0.1:8080` by `ecosystem.config.cjs`, whatever this file says.
- Do not set `APP_ENV=development`.
- The speed-test limits (`MAX_TRANSFERS_PER_IP`, `MAX_CONCURRENT_TRANSFERS`, `TRANSFER_QUEUE_WAIT`) are optional. Add them only if you need different values.

---
## 5. Run the API with PM2

```bash
curl -fsSL https://deb.nodesource.com/setup_22.x | sudo -E bash -
sudo apt -y install nodejs
sudo npm install -g pm2

sudo -u whatmyspeed -H bash -c 'cd /opt/howfast/server && pm2 start ecosystem.config.cjs && pm2 save'
sudo env PATH=$PATH:/usr/bin pm2 startup systemd -u whatmyspeed --hp /home/whatmyspeed
```

The last command installs a boot service. If PM2 prints another command to run, run that too.

**Applying changes later.** `pm2 restart` does not re-read `.env` or `ecosystem.config.cjs`, so the API keeps its old settings. After editing either file, recreate the process:

```bash
sudo -u whatmyspeed -H bash -c 'cd /opt/howfast/server && pm2 delete howfast-server; pm2 start ecosystem.config.cjs && pm2 save'
```

Check it:

```bash
curl -s http://127.0.0.1:8080/api/health        # {"status":"ok"}
sudo -u whatmyspeed -H pm2 logs howfast-server --lines 20
```

---

## 6. Caddy: install, certificate, and Caddyfile

**6.1 Install a current Caddy.** Ubuntu's own package is old (2.6.2) and can't read the `trusted_proxies` option in the Caddyfile. Install from the official repository:

```bash
sudo apt -y install debian-keyring debian-archive-keyring apt-transport-https curl
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/gpg.key' | sudo gpg --dearmor -o /usr/share/keyrings/caddy-stable-archive-keyring.gpg
curl -1sLf 'https://dl.cloudsmith.io/public/caddy/stable/debian.deb.txt' | sudo tee /etc/apt/sources.list.d/caddy-stable.list
sudo apt update && sudo apt -y install caddy
caddy version      # must be 2.7 or newer; the Caddyfile was tested with 2.11.9
```

If the version is still old, run `sudo apt install --only-upgrade caddy`. If the repository shows only 2.6.2, download the official binary and replace `/usr/bin/caddy`:

```bash
curl -fsSL "https://caddyserver.com/api/download?os=linux&arch=amd64" -o /tmp/caddy
sudo install -m 755 /tmp/caddy /usr/bin/caddy
caddy version
```

**6.2 Put the Cloudflare Origin certificate in place.** Use the files you already have on the server. The Caddyfile expects them at these paths:

```bash
sudo mkdir -p /etc/caddy/certs
sudo chmod 644 /etc/caddy/certs/origin.pem
sudo chown root:caddy /etc/caddy/certs/origin-key.pem
sudo chmod 640 /etc/caddy/certs/origin-key.pem
```

If your files are somewhere else, set `ORIGIN_CERT` and `ORIGIN_KEY` with `sudo systemctl edit caddy` instead of moving them.

**6.3 Install the Caddyfile and start Caddy:**

```bash
sudo install -m 644 /opt/howfast/src/deploy/Caddyfile /etc/caddy/Caddyfile
sudo caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
sudo systemctl restart caddy
sudo systemctl status caddy --no-pager | head -n 5
```

Use `restart`, not `reload`, after a Caddy upgrade. A reload sends the new config to the old running process, which can reject it.

**6.4 Cloudflare settings:** for `whatmyspeed.com`, keep the proxy on (orange cloud) and set **SSL/TLS → Full (strict)**.

The Caddyfile uses the Origin certificate, so Caddy does not request its own Let's Encrypt certificate. Let's Encrypt expiry emails are not sent. The `email` line in the Caddyfile's global block is commented out. Add a real address there if you want them.

---

## 7. Check the server

```bash
curl -s http://127.0.0.1:8080/api/health                                    # {"status":"ok"}
curl -sk --resolve api.whatmyspeed.com:443:127.0.0.1 https://api.whatmyspeed.com/api/health -w " (%{http_code})\n"
curl -sk --resolve api.whatmyspeed.com:443:127.0.0.1 -o /dev/null -w "%{http_code}\n" https://api.whatmyspeed.com/api/admin/stats   # 404 (blocked on the public API host)
```

The first command should print `{"status":"ok"}`. The second should print the same JSON followed by `(200)`. The third should print `404`.

---

## Updating the API and Caddy

**API.** Your secrets are in `.env`, so copying the updated `ecosystem.config.cjs` from the repo is safe:

```bash
sudo -u whatmyspeed cp /opt/howfast/src/server/ecosystem.config.cjs /opt/howfast/server/
```

Then apply it with the command in step 5.

```bash
sudo -u whatmyspeed git -C /opt/howfast/src pull
cd /opt/howfast/src/server
sudo -u whatmyspeed cp /opt/howfast/server/howfast-server /opt/howfast/server/howfast-server.prev
sudo -u whatmyspeed -H env CGO_ENABLED=0 /usr/local/go/bin/go build -trimpath -o /opt/howfast/server/howfast-server .
sudo -u whatmyspeed -H bash -c 'cd /opt/howfast/server && pm2 delete howfast-server; pm2 start ecosystem.config.cjs && pm2 save'
```

To roll back the API:

```bash
sudo -u whatmyspeed mv /opt/howfast/server/howfast-server.prev /opt/howfast/server/howfast-server
sudo -u whatmyspeed -H bash -c 'cd /opt/howfast/server && pm2 delete howfast-server; pm2 start ecosystem.config.cjs && pm2 save'
```

**Caddyfile.** After `git pull`, install, validate, and restart:

```bash
sudo install -m 644 /opt/howfast/src/deploy/Caddyfile /etc/caddy/Caddyfile
sudo caddy validate --config /etc/caddy/Caddyfile --adapter caddyfile
sudo systemctl restart caddy
```

---

## Troubleshooting

| Problem | What to check |
| --- | --- |
| Cloudflare shows **526** | The Origin certificate is invalid or missing on the server. Check the files in `/etc/caddy/certs` (step 6.2) and `sudo journalctl -u caddy -n 50`. |
| Cloudflare shows **525** or **502** from the server side | Caddy can't reach the origin. Check that `systemctl status caddy` is active, and that port 443 is open in `ufw`. |
| Browser shows **502** from Caddy | The Go API is not running. Run `sudo -u whatmyspeed -H pm2 status` and `pm2 logs howfast-server`. |
| Browser shows **503** from Caddy | The API is running but failing its health check. Check `curl http://127.0.0.1:8080/api/health`. |
| `caddy validate` says `unrecognized servers option 'trusted_proxies'` | Caddy is older than 2.7. Upgrade it (step 6.1). |
| `systemctl reload caddy` fails after an upgrade | Use `sudo systemctl restart caddy` instead. |
| API does not start | `pm2 logs howfast-server`. Usually `DATABASE_URL` is wrong or the VPS IP is missing from the database's trusted sources. |
| Speed test shows CORS errors | `ALLOWED_ORIGINS` must match the web address exactly, with `https://` and no trailing slash. Apply it with the command in step 5. |
| Admin login fails | Check `ADMIN_USER` and `ADMIN_PASS` in `/opt/howfast/server/.env`. After any change, apply it with the command in step 5. |
| Go build fails with `Killed` | The server ran out of memory. Add swap (step 3) and build again. |
