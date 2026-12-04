# howfast — web

Vue 3 + Vuex + [Nuxt UI](https://ui.nuxt.com) (Vite) + Tailwind CSS. `npm run dev` on `:5173`.

Set `VITE_API_BASE_URL` to the Echo origin (see `.env.example`), for example `http://127.0.0.1:8080`. History requests use `credentials: 'include'` so the API can set and read the anonymous `client_id` cookie.

For production SEO, set `VITE_SITE_URL` to your public origin (no trailing slash), e.g. `https://whatmyspeed.com`. It drives the canonical link, Open Graph / Twitter URLs, JSON-LD, `robots.txt`, and `sitemap.xml` at build time (the sitemap `<lastmod>` is the build date). Meta tags and JSON-LD live in `index.html`.

After a test finishes, the result is saved and **Show more info** shows the previous run, a line of the last 30 tests, their median, and a short note when this run looks slower or higher-latency than usual.

History is per browser. Each chart uses at most the last 30 tests, and anything older than 30 days is deleted. It is not a certified ISP measurement.