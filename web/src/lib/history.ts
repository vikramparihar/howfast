import { apiUrl } from "../config/api";

export interface HistoryRun {
  id: string;
  client_id: string;
  tested_at: string;
  download_mbps: number;
  ping_ms: number | null;
  server_name: string | null;
  phase: string;
}

export interface DailyPoint {
  date: string;
  avg_download: number;
  min_download: number;
  max_download: number;
  avg_ping: number | null;
  count: number;
}

export interface HistorySummary {
  latest: HistoryRun | null;
  prior: HistoryRun | null;
  median_download_mbps: number;
  median_ping_ms: number | null;
  daily: DailyPoint[];
}

const creds: RequestInit = { credentials: "include", cache: "no-store" };

export async function ensureClient(): Promise<void> {
  const res = await fetch(apiUrl("/client"), creds);
  if (!res.ok) throw new Error("could not start history session");
}

export async function saveResult(input: {
  downloadMbps: number;
  pingMs: number | null;
  serverName: string | null;
}): Promise<void> {
  const res = await fetch(apiUrl("/history"), {
    ...creds,
    method: "POST",
    headers: { "Content-Type": "application/json" },
    body: JSON.stringify({
      download_mbps: input.downloadMbps,
      ping_ms: input.pingMs,
      server_name: input.serverName,
      phase: "done",
    }),
  });
  if (!res.ok) throw new Error("could not save history");
}

export async function fetchSummary(): Promise<HistorySummary> {
  const res = await fetch(apiUrl("/history/summary"), creds);
  if (!res.ok) throw new Error("could not load history");
  return (await res.json()) as HistorySummary;
}

export function insightFor(summary: HistorySummary | null): string | null {
  if (!summary?.latest) return null;
  const latest = summary.latest.download_mbps;
  const median = summary.median_download_mbps;
  if (median > 0 && latest < median * 0.7) {
    return "Possible slowdown — this run is well below your 30-day median download.";
  }
  if (
    summary.latest.ping_ms != null &&
    summary.median_ping_ms != null &&
    summary.median_ping_ms > 0 &&
    summary.latest.ping_ms > summary.median_ping_ms * 2
  ) {
    return "Higher latency than usual — Wi‑Fi, routing, or congestion may be involved.";
  }
  if (summary.daily.length >= 7) {
    const recent = summary.daily.slice(-3);
    const earlier = summary.daily.slice(0, Math.max(1, summary.daily.length - 3));
    const recentAvg = recent.reduce((s, d) => s + d.avg_download, 0) / recent.length;
    const earlierAvg = earlier.reduce((s, d) => s + d.avg_download, 0) / earlier.length;
    if (earlierAvg > 0 && recentAvg < earlierAvg * 0.8) {
      return "Speed to this server has been declining over recent days.";
    }
  }
  return null;
}
