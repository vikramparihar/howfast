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

export function getApiBase(): string {
  return API_BASE || "(same origin)";
}