# howfast — web

Vue 3 + Vuex. `npm run dev` on `:5173`.

Set `VITE_API_BASE_URL` to the Echo origin (see `.env.example`), for example `http://127.0.0.1:8080`. History requests use `credentials: 'include'` so the API can set and read the anonymous `client_id` cookie.

For production SEO, set `VITE_SITE_URL` to your public origin (no trailing slash), e.g. `https://howfast.example`. It drives the canonical link, Open Graph / Twitter URLs, `robots.txt`, and `sitemap.xml` at build time. Meta tags and JSON-LD live in `index.html`.

After a test finishes, the result is saved and **Show more info** shows the previous run, a 30-day download chart, medians, and a short note when this run looks slower or higher-latency than usual.

History is per browser, kept 30 days on the server, and is not a certified ISP measurement.