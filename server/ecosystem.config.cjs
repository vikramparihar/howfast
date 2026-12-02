// PM2 process file for the howfast Go API.
//
// Expected layout on the server (one folder):
//   howfast-server          Linux binary (go build -o howfast-server .)
//   .env                    production settings and secrets (never commit)
//   ecosystem.config.cjs    this file
//
// Usage:
//   pm2 start ecosystem.config.cjs
//   pm2 restart howfast-server --update-env
//   pm2 save
//
// The Go binary reads .env from its working directory itself, so secrets stay
// in .env and are not duplicated here.

const path = require("path");

module.exports = {
  apps: [
    {
      name: "howfast-server",
      cwd: __dirname,
      script: path.join(__dirname, "howfast-server"),
      interpreter: "none", // compiled binary, not Node
      exec_mode: "fork", // single process: it owns the port and database
      instances: 1,
      autorestart: true,
      max_restarts: 20,
      min_uptime: "10s",
      restart_delay: 3000,
      kill_timeout: 5000,
      env: {
        // Overrides ADDR in .env so the API is only reachable through Caddy.
        ADDR: "127.0.0.1:8080",
      },
    },
  ],
};
