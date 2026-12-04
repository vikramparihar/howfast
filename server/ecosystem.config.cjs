// PM2 process file for the howfast Go API.
//
// Settings come from a .env file next to this file (on the server:
// /opt/howfast/server/.env). Copy .env.example to .env and fill in the values.
//
// Setup on the VPS:
//   1. Copy this file to /opt/howfast/server/ecosystem.config.cjs
//   2. Create /opt/howfast/server/.env with your values (see .env.example)
//   3. chmod 600 .env                 (the real file holds secrets)
//   4. pm2 start ecosystem.config.cjs
//
// After changing .env, recreate the process (pm2 restart does not re-read files):
//   pm2 delete howfast-server && pm2 start ecosystem.config.cjs && pm2 save
//
// .env format: KEY=VALUE per line. No quotes are needed. Lines starting with #
// are comments. Everything after the first "=" is the value, so do not put an
// inline comment after a value.

const fs = require("fs");
const path = require("path");

// Reads KEY=VALUE lines from a file. Returns {} if the file does not exist.
function readDotEnv(file) {
  let text;
  try {
    text = fs.readFileSync(file, "utf8");
  } catch (err) {
    if (err.code === "ENOENT") return {};
    throw err;
  }
  const values = {};
  for (const raw of text.split(/\r?\n/)) {
    const line = raw.trim();
    if (line === "" || line.startsWith("#")) continue;
    const eq = line.indexOf("=");
    if (eq < 1) continue;
    const key = line.slice(0, eq).trim();
    let value = line.slice(eq + 1).trim();
    if (value.length >= 2 && (value[0] === '"' || value[0] === "'") && value.endsWith(value[0])) {
      value = value.slice(1, -1);
    }
    values[key] = value;
  }
  return values;
}

const fileEnv = readDotEnv(path.join(__dirname, ".env"));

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
        ...fileEnv,
        // Always forced here, whatever .env says, so the API stays behind Caddy.
        ADDR: "127.0.0.1:8080",
      },
    },
  ],
};
