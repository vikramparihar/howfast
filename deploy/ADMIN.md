# Admin panel deployment (admin.whatmyspeed.com)

The admin panel is the `adminpanel/` folder. You build it on your PC, upload the output to the VPS, and Caddy serves it from `/srv/howfast/admin`. Its API calls go to `/api/admin/*` on the same hostname, and Caddy forwards them to the Go API.

Before you start, the server must be set up as described in [SERVER.md](SERVER.md). Caddy must be running with the Caddyfile installed.

Start with [DEPLOYMENT.md](DEPLOYMENT.md) for the order.

---

## 1. Build on your PC

Run in PowerShell from the repo root:

```powershell
cd adminpanel
$env:VITE_API_BASE_URL = "https://admin.whatmyspeed.com"
npm install
npm run build
cd ..
```

`VITE_API_BASE_URL` is built into the files, so it must be set before the build runs. It must be the **admin** hostname. The admin panel calls its own origin, and Caddy proxies `/api/admin/*` from there.

The admin panel uses npm, not Bun.

## 2. Upload

Replace `VPS_IP` with the server address:

```powershell
ssh whatmyspeed@VPS_IP "rm -rf /tmp/howfast-admin"
scp -r adminpanel\dist whatmyspeed@VPS_IP:/tmp/howfast-admin
```

## 3. Put it in place on the VPS

```bash
sudo rm -rf /srv/howfast/admin
sudo mv /tmp/howfast-admin /srv/howfast/admin
sudo chown -R root:root /srv/howfast/admin
sudo chmod -R a+rX /srv/howfast/admin
```

`index.html` must sit directly in `/srv/howfast/admin`, not inside a `dist` subfolder.

## 4. Check

```bash
ls /srv/howfast/admin/index.html
curl -sk --resolve admin.whatmyspeed.com:443:127.0.0.1 https://admin.whatmyspeed.com/ -o /dev/null -w "%{http_code}\n"
curl -sk --resolve admin.whatmyspeed.com:443:127.0.0.1 -o /dev/null -w "%{http_code}\n" https://admin.whatmyspeed.com/api/admin/stats
curl -sk --resolve admin.whatmyspeed.com:443:127.0.0.1 -o /dev/null -w "%{http_code}\n" https://admin.whatmyspeed.com/no-such-page
```

The first `curl` should print `200`. The second should print `401` (it needs a login). The third should print `404`: only the panel's own pages (`/`, `/login`, `/dashboard`, `/clients`, `/tests`, `/audit`, `/trends`) return `index.html`, and any other unknown path is a real 404.

In a browser, open `https://admin.whatmyspeed.com`, sign in with `ADMIN_USER` and `ADMIN_PASS` from the server's `ecosystem.config.cjs`, and check that the dashboard loads.

## 5. Update later

Repeat steps 1 to 3. No Caddy restart is needed.

## 6. Put Cloudflare Access in front (recommended)

The admin token is kept in the browser's `localStorage`, where JavaScript running on the admin page could read it. The strict Content-Security-Policy, the 2-hour token life, and logout revocation limit that risk. For a panel with a single operator, the best extra protection is a login in front of the whole hostname. Cloudflare Access does this with no code changes, and it is free for small teams.

1. In the Cloudflare dashboard, open **Zero Trust**. The first time, choose the Free plan and pick a team name.
2. Go to **Access**, then **Applications**, then **Add an application**, and choose **Self-hosted**.
3. Set the application domain to `admin.whatmyspeed.com` with no path, so that `/api/admin/*` is covered as well as the pages.
4. Add a policy with the action **Allow** and the rule **Emails**, and enter your own email address (add a second one as a backup). The default login method, a one-time PIN sent by email, is fine.
5. Set the session length (for example 24 hours) and save.

Visitors now sign in with Cloudflare first, then with `ADMIN_USER` and `ADMIN_PASS` as before. The panel's calls to `/api/admin/*` go to its own hostname, so they carry the Access cookie and keep working.

Check: open `https://admin.whatmyspeed.com` in a private window. You should see the Cloudflare Access sign-in page. `curl -s -o /dev/null -w "%{http_code}\n" https://admin.whatmyspeed.com/api/admin/stats` should no longer print `401`; it prints a redirect (`302`) or `403` from Cloudflare. The `--resolve` checks in step 4 go straight to Caddy, so they are not affected by Access.

Access only helps if visitors cannot go around Cloudflare. Follow "Allow only Cloudflare to reach port 443" in [SERVER.md](SERVER.md) so that the VPS IP cannot be used directly.

Moving the token to an `HttpOnly` cookie is not recommended here. It would need CSRF protection on every admin write route, and Access gives a stronger gate with no code.

---

## Alternative: build on the server

If you build on the VPS instead, the source is the git checkout in `/opt/howfast/src`:

```bash
cd /opt/howfast/src/adminpanel
npm install
VITE_API_BASE_URL=https://admin.whatmyspeed.com npm run build
sudo rm -rf /srv/howfast/admin
sudo mv /opt/howfast/src/adminpanel/dist /srv/howfast/admin
sudo chown -R root:root /srv/howfast/admin
sudo chmod -R a+rX /srv/howfast/admin
```

---

## Troubleshooting

| Problem | Fix |
| --- | --- |
| `curl` returns 404 for `/` | `index.html` is not in `/srv/howfast/admin`. Check the `ls` output in step 4. |
| A page works when you click to it but returns 404 when you reload it | Its path is missing from the `@routes` line in the Caddyfile's admin block. Whenever you add a route to `adminpanel/src/router.ts`, add the same path there, then restart Caddy. |
| Login page loads but login does nothing | The build used the wrong `VITE_API_BASE_URL`. Rebuild with `https://admin.whatmyspeed.com` (step 1). |
| Login works but the page shows errors for fonts or icons | The Content-Security-Policy blocks a resource the admin panel loads. Check the browser console. The allowed sources are listed in the Caddyfile's admin block. |
| `401` after logging in | The session expired (default 2 hours), or the token was revoked by a logout. Log in again. |
| Admin shows "admin credentials not configured" (503) | `ADMIN_PASS` shorter than 12 characters, `JWT_SECRET` shorter than 32, or example values still set in the server's `.env`. |
