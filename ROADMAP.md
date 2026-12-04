# whatmyspeed — Roadmap

Ideas and planned features, roughly in priority order. Nothing here is committed to a timeline.

---

## Planned

### i18n — UI labels in the user's local language
Detect the user's browser language with `navigator.language` (e.g. `"hi-IN"`, `"fr-FR"`, `"es-MX"`) and show all UI text — button labels, section headings, units, the privacy note — in that language. Fall back to English when the language is not yet translated.

**Technical approach (frontend only, no server change needed):**

1. Pick a lightweight Vue i18n library. [`vue-i18n`](https://vue-i18n.intlify.dev/) is the standard choice for Vue 3; it adds ~15 kB gzipped.
2. Create a `web/src/locales/` folder with one JSON file per language:
   - `en.json` (source of truth, extracted from the current hardcoded strings)
   - `hi.json` (Hindi)
   - `ta.json`, `bn.json`, `mr.json` etc. — add as translated
3. At app startup, read `navigator.language` (or `navigator.languages[0]`) and select the closest available locale.
4. Replace hardcoded strings in `App.vue`, `SpeedGauge.vue`, `IpAddress.vue`, etc. with `t('key')` calls.
5. For number formatting (Mbps values), use `Intl.NumberFormat` with the detected locale — this is already available in all modern browsers.

**Considerations:**
- Right-to-left (RTL) languages like Arabic and Urdu need a `dir="rtl"` attribute on `<html>` and mirrored flex directions.
- Keep the locale selection in the Vuex store so a user can override the auto-detected language from a future language picker.
- Translations can be crowd-sourced or done via a tool like Crowdin or Weblate.

---

## Ideas (not yet scoped)

- **Multiple test servers** — show nearest server automatically; list city names (Jodhpur, Gurgaon, Noida) in the Server row once those VPSes are deployed.
- **GeoIP lookup** — show city and ISP in the client info row using MaxMind GeoLite2 (runs offline on the VPS) or ipinfo.io. Code is already written and commented out in `server/handlers/clientinfo.go`.
- **Admin panel deployment** — the admin panel is built but not yet uploaded to `/srv/howfast/admin`.
- **Social share image** — a 1200×630 OG image generated server-side or at build time with the brand logo.
- **PWA / installable** — add a `manifest.json` and a service worker so the site can be pinned to a phone home screen.
