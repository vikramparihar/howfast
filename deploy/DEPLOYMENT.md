# Production deployment

Deployment is split into one file per part. Do them in this order.

| Step | File | What it covers |
| --- | --- | --- |
| 1 | This file, below | DNS records |
| 2 | [SERVER.md](SERVER.md) | VPS setup, database, Go API with PM2, Caddy, Cloudflare certificate |
| 3 | [WEB.md](WEB.md) | Web app: build on your PC, upload, check |
| 4 | [ADMIN.md](ADMIN.md) | Admin panel: build on your PC, upload, check |

Domains (replace with yours):

- Web app: `whatmyspeed.com`
- API: `api.whatmyspeed.com`
- Admin panel: `admin.whatmyspeed.com`
- Speed test: `speed.whatmyspeed.com`, on port 8443 and **not** behind Cloudflare, so results show the real line speed

## DNS (Cloudflare)

In the Cloudflare DNS panel for `whatmyspeed.com`, create these `A` records pointing to the VPS IP:

| Name | Type | Value | Proxy |
| --- | --- | --- | --- |
| `@` (the bare domain) | A | `<VPS_IP>` | On (orange cloud) |
| `api` | A | `<VPS_IP>` | On (orange cloud) |
| `admin` | A | `<VPS_IP>` | On (orange cloud) |
| `speed` | A | `<VPS_IP>` | **Off (grey cloud, DNS only)** |

The `speed` record must be grey. Caddy gets its Let's Encrypt certificate for it on first start, which needs this record to resolve to the VPS.

Set **SSL/TLS → Full (strict)** for the zone. See [SERVER.md](SERVER.md), step 6.4.

## Order of work

1. Create the DNS records above.
2. Follow [SERVER.md](SERVER.md) through step 7 (server check). The API must be running before the sites can work.
3. Follow [WEB.md](WEB.md).
4. Follow [ADMIN.md](ADMIN.md).
5. Open `https://whatmyspeed.com` and run a speed test. Open `https://admin.whatmyspeed.com` and sign in.
