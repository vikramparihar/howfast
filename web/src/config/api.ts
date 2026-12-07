/**
 * API origin only — paths always include `/api/...` on the backend.
 * Set VITE_API_BASE_URL when the UI is served from a different host than the API.
 */
const API_BASE = (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, "") ?? "";

export function apiUrl(path: string): string {
  const p = path.startsWith("/") ? path : `/${path}`;
  const withApi = p.startsWith("/api/") ? p : `/api${p}`;
  return `${API_BASE}${withApi}`;
}

/**
 * Origin for the speed-test endpoints (/download, /upload, /ping). In production
 * this is a DNS-only hostname that bypasses Cloudflare, so the measurement is the
 * real path to the server. Set VITE_SPEED_BASE_URL at build time, for example
 * https://speed.whatmyspeed.com:8443. When it is unset, the API origin is used.
 */
const SPEED_BASE = (import.meta.env.VITE_SPEED_BASE_URL as string | undefined)?.replace(/\/$/, "") || API_BASE;

export function speedUrl(path: string): string {
  const p = path.startsWith("/") ? path : `/${path}`;
  const withApi = p.startsWith("/api/") ? p : `/api${p}`;
  return `${SPEED_BASE}${withApi}`;
}

export function getApiBase(): string {
  return API_BASE || "(same origin)";
}