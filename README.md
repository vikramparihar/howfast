# howfast

Fast-minimal speed test with separate frontend and backend:

- web/ — Vue 3 + Vuex SPA
- server/ — Go Echo API only

See `web/README.md` and `server/README.md`. They talk over HTTP + CORS.

Finished tests are stored for 30 days (anonymous cookie) so the UI can compare this run with the last one and chart the latest 30 scans.

**Go:** run commands from `server/` — `go run .` from `E:\howfast` will report `go.mod file not found`.
