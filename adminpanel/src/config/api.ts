const API_BASE =
  (import.meta.env.VITE_API_BASE_URL as string | undefined)?.replace(/\/$/, "") ?? "";

export function apiUrl(path: string): string {
  const p = path.startsWith("/") ? path : `/${path}`;
  const withApi = p.startsWith("/api/") ? p : `/api${p}`;
  return `${API_BASE}${withApi}`;
}

/** Fired when the API rejects the admin token (expired, revoked or invalid). */
export const UNAUTHORIZED_EVENT = "admin-unauthorized";

/** Fetch wrapper that automatically injects the admin JWT from localStorage. */
export async function adminFetch(path: string, init: RequestInit = {}): Promise<Response> {
  const token = localStorage.getItem("admin_token");
  const headers: Record<string, string> = {
    "Content-Type": "application/json",
    ...(init.headers as Record<string, string> | undefined),
  };
  if (token) {
    headers["Authorization"] = `Bearer ${token}`;
  }
  const res = await fetch(apiUrl(path), { ...init, headers });
  if (res.status === 401) {
    window.dispatchEvent(new Event(UNAUTHORIZED_EVENT));
  }
  return res;
}
