import type { Module } from "vuex";
import { adminFetch } from "../config/api";

export interface StatsResult {
  total_clients: number;
  total_tests: number;
  tests_today: number;
  avg_download_mbps: number;
}

export interface ClientRow {
  client_id: string;
  test_count: number;
  last_seen: string;
}

export interface SpeedTest {
  id: string;
  client_id: string;
  tested_at: string;
  download_mbps: number;
  ping_ms: number | null;
  server_name: string | null;
  phase: string;
}

export interface AuditEvent {
  id: string;
  event_type: string;
  client_id: string;
  ip_address: string;
  user_agent: string;
  metadata: string;
  created_at: string;
}

export interface TrendPoint {
  date: string;
  avg_download_mbps: number;
  test_count: number;
}

export interface PagedResult<T> {
  items: T[];
  total: number;
  page: number;
  limit: number;
}

export interface AdminState {
  stats: StatsResult | null;
  clients: ClientRow[];
  tests: PagedResult<SpeedTest> | null;
  audit: PagedResult<AuditEvent> | null;
  trends: TrendPoint[];
  loading: boolean;
  error: string | null;
}

export const admin: Module<AdminState, unknown> = {
  namespaced: true,
  state: (): AdminState => ({
    stats: null,
    clients: [],
    tests: null,
    audit: null,
    trends: [],
    loading: false,
    error: null,
  }),
  mutations: {
    SET_LOADING(state: AdminState, v: boolean) { state.loading = v; },
    SET_ERROR(state: AdminState, msg: string | null) { state.error = msg; },
    SET_STATS(state: AdminState, v: StatsResult) { state.stats = v; },
    SET_CLIENTS(state: AdminState, v: ClientRow[]) { state.clients = v; },
    SET_TESTS(state: AdminState, v: PagedResult<SpeedTest>) { state.tests = v; },
    SET_AUDIT(state: AdminState, v: PagedResult<AuditEvent>) { state.audit = v; },
    SET_TRENDS(state: AdminState, v: TrendPoint[]) { state.trends = v; },
  },
  actions: {
    async fetchStats({ commit }: { commit: (m: string, p?: unknown) => void }) {
      commit("SET_ERROR", null);
      const res = await adminFetch("/admin/stats");
      if (!res.ok) { commit("SET_ERROR", "Failed to load stats"); return; }
      commit("SET_STATS", await res.json());
    },
    async fetchClients({ commit }: { commit: (m: string, p?: unknown) => void }) {
      commit("SET_ERROR", null);
      const res = await adminFetch("/admin/clients");
      if (!res.ok) { commit("SET_ERROR", "Failed to load clients"); return; }
      commit("SET_CLIENTS", await res.json());
    },
    async fetchTests({ commit }: { commit: (m: string, p?: unknown) => void }, { page = 1, limit = 50 } = {}) {
      commit("SET_ERROR", null);
      const res = await adminFetch(`/admin/tests?page=${page}&limit=${limit}`);
      if (!res.ok) { commit("SET_ERROR", "Failed to load tests"); return; }
      commit("SET_TESTS", await res.json());
    },
    async fetchAudit({ commit }: { commit: (m: string, p?: unknown) => void }, { page = 1, limit = 50, eventType = "" } = {}) {
      commit("SET_ERROR", null);
      const params = new URLSearchParams({ page: String(page), limit: String(limit) });
      if (eventType) params.set("event_type", eventType);
      const res = await adminFetch(`/admin/audit?${params}`);
      if (!res.ok) { commit("SET_ERROR", "Failed to load audit events"); return; }
      commit("SET_AUDIT", await res.json());
    },
    async fetchTrends({ commit }: { commit: (m: string, p?: unknown) => void }) {
      commit("SET_ERROR", null);
      const res = await adminFetch("/admin/trends");
      if (!res.ok) { commit("SET_ERROR", "Failed to load trends"); return; }
      commit("SET_TRENDS", await res.json());
    },
  },
};
