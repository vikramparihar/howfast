import { createStore } from "vuex";
import { apiUrl, speedUrl } from "../config/api";
import { ensureClient, fetchSummary, saveResult, type HistoryRun, type HistorySummary } from "../lib/history";
import type { TestConfig, WorkerUpdate } from "../lib/speedtest-types";
import SpeedTestWorker from "../workers/speedtest.worker?worker";
import UploadTestWorker from "../workers/uploadtest.worker?worker";

export type TestPhase = "idle" | "running" | "done" | "error";
export type UploadPhase = "idle" | "running" | "done" | "error";

export interface ClientInfo {
  ip: string;
  city?: string;
  region?: string;
  country_code?: string;
  isp?: string;
  local?: boolean;
}

export interface SpeedState {
  phase: TestPhase;
  liveMbps: number;
  finalMbps: number | null;
  pingMs: number | null;
  error: string | null;
  showDetails: boolean;
  serverName: string | null;
  clientInfo: ClientInfo | null;
  history: HistorySummary | null;
  historyError: string | null;
  savedRun: HistoryRun | null;
  uploadPhase: UploadPhase;
  liveUploadMbps: number;
  finalUploadMbps: number | null;
  uploadError: string | null;
}

function buildTestConfig(): TestConfig {
  return {
    downloadUrl: speedUrl("/download"),
    uploadUrl: speedUrl("/upload"),
    pingUrl: speedUrl("/ping"),
    parallel: 3,
    chunkBytes: 26_214_400,
    maxDurationMs: 30_000,
    stabilityPercent: 3,
    rampUpMs: 1500,
  };
}

let worker: Worker | null = null;
let uploadWorker: Worker | null = null;
let testGeneration = 0;

export default createStore({
  state: (): SpeedState => ({
    phase: "idle",
    liveMbps: 0,
    finalMbps: null,
    pingMs: null,
    error: null,
    showDetails: false,
    serverName: null,
    clientInfo: null,
    history: null,
    historyError: null,
    savedRun: null,
    uploadPhase: "idle",
    liveUploadMbps: 0,
    finalUploadMbps: null,
    uploadError: null,
  }),
  mutations: {
    setPhase(state: SpeedState, phase: TestPhase) {
      state.phase = phase;
    },
    setLiveMbps(state: SpeedState, v: number) {
      state.liveMbps = v;
    },
    setFinalMbps(state: SpeedState, v: number) {
      state.finalMbps = v;
    },
    setPingMs(state: SpeedState, v: number) {
      state.pingMs = v;
    },
    setError(state: SpeedState, msg: string | null) {
      state.error = msg;
    },
    setShowDetails(state: SpeedState, open: boolean) {
      state.showDetails = open;
    },
    setUploadPhase(state: SpeedState, phase: UploadPhase) {
      state.uploadPhase = phase;
    },
    setLiveUploadMbps(state: SpeedState, v: number) {
      state.liveUploadMbps = v;
    },
    setFinalUploadMbps(state: SpeedState, v: number) {
      state.finalUploadMbps = v;
    },
    setUploadError(state: SpeedState, msg: string | null) {
      state.uploadError = msg;
    },
    resetUpload(state: SpeedState) {
      state.uploadPhase = "idle";
      state.liveUploadMbps = 0;
      state.finalUploadMbps = null;
      state.uploadError = null;
    },
    setServerName(state: SpeedState, name: string) {
      state.serverName = name;
    },
    setClientInfo(state: SpeedState, info: ClientInfo | null) {
      state.clientInfo = info;
    },
    setHistory(state: SpeedState, summary: HistorySummary | null) {
      state.history = summary;
    },
    setHistoryError(state: SpeedState, msg: string | null) {
      state.historyError = msg;
    },
    setSavedRun(state: SpeedState, run: HistoryRun) {
      state.savedRun = run;
    },
    reset(state: SpeedState) {
      testGeneration++;
      state.savedRun = null;
      state.phase = "idle";
      state.liveMbps = 0;
      state.finalMbps = null;
      state.pingMs = null;
      state.error = null;
      state.showDetails = false;
    },
  },
  actions: {
    async loadServerMeta({ commit }: { commit: (m: string, p?: unknown) => void }) {
      try {
        const res = await fetch(apiUrl("/server"), { cache: "no-store" });
        if (!res.ok) return;
        const data = (await res.json()) as { name?: string };
        if (data.name) commit("setServerName", data.name);
      } catch {
        /* optional */
      }
    },

    async loadClientInfo({ commit }: { commit: (m: string, p?: unknown) => void }) {
      try {
        const res = await fetch(apiUrl("/client-info"), { cache: "no-store" });
        if (!res.ok) return;
        commit("setClientInfo", (await res.json()) as ClientInfo);
      } catch {
        /* optional */
      }
    },

    async measurePing({ commit, state }: { commit: (m: string, p?: unknown) => void; state: SpeedState }) {
      const config = buildTestConfig();
      if (state.pingMs != null) return;
      const url = config.pingUrl + "?_=" + Date.now();
      const times: number[] = [];
      for (let i = 0; i < 5; i++) {
        const t0 = performance.now();
        try {
          await fetch(url, { method: "HEAD", cache: "no-store" });
          times.push(performance.now() - t0);
        } catch {
          /* ignore */
        }
      }
      if (times.length) {
        times.sort((a, b) => a - b);
        commit("setPingMs", Math.round(times[0]));
      }
    },

    startTest({ commit, dispatch }: { commit: (m: string, p?: unknown) => void; dispatch: (a: string) => void }) {
      const config = buildTestConfig();
      if (worker) {
        worker.terminate();
        worker = null;
      }
      if (uploadWorker) {
        uploadWorker.terminate();
        uploadWorker = null;
      }
      commit("reset");
      commit("resetUpload");
      commit("setPhase", "running");
      void dispatch("loadServerMeta");

      worker = new SpeedTestWorker();

      worker.onmessage = (ev: MessageEvent<WorkerUpdate>) => {
        const msg = ev.data;
        if (msg.type === "progress") {
          commit("setLiveMbps", msg.mbps);
        } else if (msg.type === "done") {
          commit("setLiveMbps", msg.mbps);
          commit("setFinalMbps", msg.mbps);
          commit("setPhase", "done");
          worker?.terminate();
          worker = null;
          void dispatch("finishAndSave");
        } else if (msg.type === "error") {
          commit("setError", msg.message);
          commit("setPhase", "error");
          worker?.terminate();
          worker = null;
        }
      };

      worker.onerror = () => {
        commit("setError", "Speed test worker failed.");
        commit("setPhase", "error");
      };

      worker.postMessage({ type: "start", config });
    },

    stopTest({ commit, state, dispatch }: { commit: (m: string, p?: unknown) => void; state: SpeedState; dispatch: (a: string) => void }) {
      if (worker) {
        worker.terminate();
        worker = null;
      }
      if (state.liveMbps > 0) {
        commit("setFinalMbps", Math.round(state.liveMbps * 10) / 10);
        commit("setPhase", "done");
        void dispatch("finishAndSave");
      } else {
        commit("setPhase", "idle");
        commit("setLiveMbps", 0);
      }
    },

    async ensureClient({ commit }: { commit: (m: string, p?: unknown) => void }) {
      try {
        await ensureClient();
        commit("setHistoryError", null);
      } catch {
        commit("setHistoryError", "History is unavailable until the API accepts this browser.");
      }
    },

    async loadHistory({ commit }: { commit: (m: string, p?: unknown) => void }) {
      try {
        const summary = await fetchSummary();
        commit("setHistory", summary);
        commit("setHistoryError", null);
      } catch {
        commit("setHistoryError", "Could not load your recent tests.");
      }
    },

    stopUploadTest({ commit, state }: { commit: (m: string, p?: unknown) => void; state: SpeedState }) {
      if (uploadWorker) {
        uploadWorker.terminate();
        uploadWorker = null;
      }
      if (state.uploadPhase === "running") {
        commit("resetUpload");
      }
    },

    startUploadTest({ commit, state }: { commit: (m: string, p?: unknown) => void; state: SpeedState }) {
      if (state.uploadPhase === "running") return;
      if (state.uploadPhase === "done" && state.finalUploadMbps != null) return;
      const config = {
        ...buildTestConfig(),
        // Smaller POST bodies (crypto fill is capped at 64 KiB per call).
        chunkBytes: 2 * 1024 * 1024,
      };
      if (uploadWorker) {
        uploadWorker.terminate();
        uploadWorker = null;
      }
      commit("setUploadPhase", "running");
      commit("setLiveUploadMbps", 0);
      commit("setFinalUploadMbps", null);
      commit("setUploadError", null);

      uploadWorker = new UploadTestWorker();

      uploadWorker.onmessage = (ev: MessageEvent<WorkerUpdate>) => {
        const msg = ev.data;
        if (msg.type === "progress") {
          commit("setLiveUploadMbps", msg.mbps);
        } else if (msg.type === "done") {
          commit("setLiveUploadMbps", msg.mbps);
          commit("setFinalUploadMbps", msg.mbps);
          commit("setUploadPhase", "done");
          uploadWorker?.terminate();
          uploadWorker = null;
        } else if (msg.type === "error") {
          commit("setUploadError", msg.message);
          commit("setUploadPhase", "error");
          uploadWorker?.terminate();
          uploadWorker = null;
        }
      };

      uploadWorker.onerror = () => {
        commit("setUploadError", "Upload test worker failed.");
        commit("setUploadPhase", "error");
      };

      uploadWorker.postMessage({ type: "start", config });
    },

    toggleDetails({
      state,
      commit,
      dispatch,
    }: {
      state: SpeedState;
      commit: (m: string, p?: unknown) => void;
      dispatch: (a: string) => void;
    }) {
      if (state.showDetails) {
        commit("setShowDetails", false);
        dispatch("stopUploadTest");
        return;
      }
      commit("setShowDetails", true);
      if (state.phase === "done") {
        dispatch("startUploadTest");
      }
    },

    async finishAndSave({ commit, dispatch, state }: { commit: (m: string, p?: unknown) => void; dispatch: (a: string) => Promise<void>; state: SpeedState }) {
      const generation = testGeneration;
      const mbps = state.finalMbps ?? state.liveMbps;
      if (mbps == null || mbps <= 0) return;
      await dispatch("measurePing");
      if (generation !== testGeneration) return;
      try {
        const run = await saveResult({
          downloadMbps: mbps,
          pingMs: state.pingMs,
          serverName: state.serverName,
        });
        if (generation === testGeneration) commit("setSavedRun", run);
        await dispatch("loadHistory");
      } catch {
        if (generation === testGeneration) commit("setHistoryError", "This run was not saved to history.");
      }
    },
  },
});
