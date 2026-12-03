/** Expiry of a JWT in epoch milliseconds, or null if it can't be read. */
export function tokenExpiryMs(token: string): number | null {
  try {
    const payload = token.split(".")[1];
    const json = atob(payload.replace(/-/g, "+").replace(/_/g, "/"));
    const exp = (JSON.parse(json) as { exp?: unknown }).exp;
    return typeof exp === "number" ? exp * 1000 : null;
  } catch {
    return null;
  }
}

/** True when the token exists and has not expired yet (the server still decides). */
export function isTokenValid(token: string | null): boolean {
  if (!token) return false;
  const exp = tokenExpiryMs(token);
  return exp !== null && exp > Date.now();
}
