# Web app deployment (whatmyspeed.com)

The web app is the `web/` folder. You build it on your PC, upload the output to the VPS, and Caddy serves it from `/srv/howfast/web`.

Before you start, the server must be set up as described in [SERVER.md](SERVER.md). Caddy must be running with the Caddyfile installed.

Start with [DEPLOYMENT.md](DEPLOYMENT.md) for the order.

---

## 1. Build on your PC

Run in PowerShell from the repo root:

```powershell
cd web
$env:VITE_API_BASE_URL = "https://api.whatmyspeed.com"
$env:VITE_SITE_URL = "https://whatmyspeed.com"
$env:VITE_SPEED_BASE_URL = "https://speed.whatmyspeed.com:8443"
bun install --frozen-lockfile
bun run build
cd ..
```

`VITE_API_BASE_URL`, `VITE_SITE_URL` and `VITE_SPEED_BASE_URL` are built into the files, so they must be set before the build runs. `VITE_SPEED_BASE_URL` points the download, upload and ping tests at the DNS-only speed host, so the result is not distorted by Cloudflare. Check that `web\dist\robots.txt` shows `https://whatmyspeed.com`.

Requires Bun. The web app uses `bun.lock`, so use Bun, not npm, so the dependency versions match.

## 2. Upload

Replace `VPS_IP` with the server address:

```powershell
ssh whatmyspeed@VPS_IP "rm -rf /tmp/howfast-web"
scp -r web\dist whatmyspeed@VPS_IP:/tmp/howfast-web
```

## 3. Put it in place on the VPS

```bash
sudo rm -rf /srv/howfast/web
sudo mv /tmp/howfast-web /srv/howfast/web
sudo chown -R root:root /srv/howfast/web
sudo chmod -R a+rX /srv/howfast/web
```

The files must sit directly in `/srv/howfast/web`, with `index.html` at the top level, not inside a `dist` subfolder.

## 4. Check

```bash
ls /srv/howfast/web/index.html
curl -sk --resolve whatmyspeed.com:443:127.0.0.1 https://whatmyspeed.com/ -o /dev/null -w "%{http_code}\n"
curl -sk --resolve whatmyspeed.com:443:127.0.0.1 https://whatmyspeed.com/no-such-page -o /dev/null -w "%{http_code}\n"
```

The first `curl` should print `200` and the second `404`. The web app has a single page at `/`, so any other path that is not a real file (for example `/no-such-page`) returns a real 404 with the `404.html` page. It is never `index.html` with a 200, because search engines treat that as a soft 404. `404.html` is part of the build, so upload it with the rest of `dist`.

In a browser, open `https://whatmyspeed.com` and run a speed test.

## 5. Update later

Repeat steps 1 to 3. No Caddy restart is needed, and browsers pick up the new `index.html` straight away.

---

## Alternative: build on the server

If you build on the VPS instead, the source is the git checkout in `/opt/howfast/src`:

```bash
cd /opt/howfast/src/web
VITE_API_BASE_URL=https://api.whatmyspeed.com VITE_SITE_URL=https://whatmyspeed.com VITE_SPEED_BASE_URL=https://speed.whatmyspeed.com:8443 bun run build
sudo rm -rf /srv/howfast/web
sudo mv /opt/howfast/src/web/dist /srv/howfast/web
sudo chown -R root:root /srv/howfast/web
sudo chmod -R a+rX /srv/howfast/web
```

If `bun` is not installed on the server, use `npm install` and then `npm run build` with the same two variables.

The `mv` removes `dist` from the checkout, so the next build creates it again.

---

## Troubleshooting

| Problem | Fix |
| --- | --- |
| `curl` returns 404 for `/` | `index.html` is not in `/srv/howfast/web`. Check the `ls` output in step 4. |
| `curl` returns 403 | Permissions. Run the `chown` and `chmod` commands in step 3 again. |
| Unknown paths still return 200 | The server is still running an older Caddyfile. Copy the current `deploy/Caddyfile` to `/etc/caddy/Caddyfile`, then run `sudo caddy validate --config /etc/caddy/Caddyfile` and `sudo systemctl restart caddy`. |
| Unknown paths return 404 but with an empty body | `404.html` is missing from `/srv/howfast/web`. Upload the full `dist` contents again (step 2). |
| The page loads but the speed test fails | The build used the wrong URLs. Run `grep -rl 'localhost:8080' /srv/howfast/web` on the VPS. If it finds a match, rebuild with the production values. |
| `bun: command not found` on your PC | Install Bun, then run step 1 again. |
| Blank page | Open the browser developer tools and check the console. A missing file means the upload was incomplete. Repeat steps 2 and 3. |
