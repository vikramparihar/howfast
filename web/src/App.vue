<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useStore } from "vuex";
import FastLogo from "./components/FastLogo.vue";
import HistoryChart from "./components/HistoryChart.vue";
import ShareLinks from "./components/ShareLinks.vue";
import SpeedGauge from "./components/SpeedGauge.vue";
import { insightFor } from "./lib/history";

const store = useStore();
const privacyOpen = ref(false);

const phase = computed(() => store.state.phase);
const liveMbps = computed(() => store.state.liveMbps);
const finalMbps = computed(() => store.state.finalMbps);
const pingMs = computed(() => store.state.pingMs);
const showDetails = computed(() => store.state.showDetails);
const error = computed(() => store.state.error);
const serverName = computed(() => store.state.serverName);
const history = computed(() => store.state.history);
const historyError = computed(() => store.state.historyError);
const uploadPhase = computed(() => store.state.uploadPhase);
const liveUploadMbps = computed(() => store.state.liveUploadMbps);
const finalUploadMbps = computed(() => store.state.finalUploadMbps);
const uploadError = computed(() => store.state.uploadError);
const insight = computed(() => insightFor(history.value));

function toggleDetails() {
  store.dispatch("toggleDetails");
}

const uploadLabel = computed(() => {
  if (uploadPhase.value === "running") {
    const live = liveUploadMbps.value;
    return live > 0 ? `${fmtMbps(live)} Mbps…` : "Measuring…";
  }
  if (uploadPhase.value === "done" && finalUploadMbps.value != null) {
    return `${fmtMbps(finalUploadMbps.value)} Mbps`;
  }
  if (uploadPhase.value === "error") return uploadError.value ?? "Failed";
  return "—";
});

function fmtMbps(n: number): string {
  return n < 10 ? n.toFixed(1) : Math.round(n).toString();
}

function formatWhen(iso: string): string {
  const d = new Date(iso);
  return d.toLocaleString(undefined, {
    month: "short",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
  });
}

const lastTimeLabel = computed(() => {
  const h = history.value;
  if (!h?.latest) return "";
  if (phase.value === "done" && h.prior) {
    const now = h.latest.download_mbps;
    const prev = h.prior.download_mbps;
    const delta = now - prev;
    const arrow = delta > 0.5 ? "↑" : delta < -0.5 ? "↓" : "→";
    return `Today: ${fmtMbps(now)} Mbps (${arrow} vs last ${fmtMbps(prev)} Mbps)`;
  }
  if (phase.value === "done") {
    return `Saved · ${fmtMbps(h.latest.download_mbps)} Mbps · ${formatWhen(h.latest.tested_at)}`;
  }
  return `Last test: ${fmtMbps(h.latest.download_mbps)} Mbps · ${formatWhen(h.latest.tested_at)}`;
});

const displayMbps = computed(() => {
  if (phase.value === "done" && finalMbps.value != null) return finalMbps.value;
  return liveMbps.value;
});

function rerun() {
  store.dispatch("startTest");
}

function stopTest() {
  store.dispatch("stopTest");
}

onMounted(async () => {
  await store.dispatch("ensureClient");
  await store.dispatch("loadHistory");
  store.dispatch("startTest");
});
</script>

<template>
  <div class="layout">
    <header class="top-bar">
      <span class="spacer" />
      <button type="button" class="top-link" @click="privacyOpen = true">Privacy</button>
    </header>

    <header class="top">
      <FastLogo />
    </header>

    <main class="page" aria-live="polite">
      <div v-if="phase === 'error'" class="err">
        {{ error }}
        <button type="button" class="pill" @click="rerun">Try again</button>
      </div>

      <template v-else>
        <SpeedGauge
          :mbps="displayMbps"
          :phase="phase"
          @stop="stopTest"
          @restart="rerun"
        />

        <p v-if="lastTimeLabel" class="last-time">{{ lastTimeLabel }}</p>

        <button
          v-if="phase === 'done'"
          type="button"
          class="pill"
          @click="toggleDetails"
        >
          {{ showDetails ? "Hide details" : "Show more info" }}
        </button>

        <ShareLinks
          v-if="phase === 'done' && finalMbps != null && !showDetails"
          :mbps="finalMbps"
          :ping-ms="pingMs"
        />

        <div v-if="showDetails && phase === 'done'" class="details-panel">
          <h2 class="panel-title">Connection details</h2>

          <div class="speed-box">
            <div class="speed-row">
              <span class="speed-label">Download</span>
              <strong class="speed-value">{{ finalMbps != null ? fmtMbps(finalMbps) : "—" }} Mbps</strong>
            </div>
            <div class="speed-row" :class="{ measuring: uploadPhase === 'running' }">
              <span class="speed-label">Upload</span>
              <strong class="speed-value">{{ uploadLabel }}</strong>
            </div>
            <div v-if="pingMs != null" class="speed-row">
              <span class="speed-label">Latency</span>
              <strong class="speed-value">{{ pingMs }} ms</strong>
            </div>
            <div v-if="serverName" class="speed-row">
              <span class="speed-label">Server</span>
              <strong class="speed-value server">{{ serverName }}</strong>
            </div>
          </div>

          <div class="cards">
            <div v-if="history?.median_download_mbps" class="card">
              <span>30-day median down</span>
              <strong>{{ fmtMbps(history.median_download_mbps) }} Mbps</strong>
            </div>
            <div v-if="history?.median_ping_ms != null" class="card">
              <span>Median latency</span>
              <strong>{{ Math.round(history.median_ping_ms) }} ms</strong>
            </div>
          </div>

          <p v-if="insight" class="insight">{{ insight }}</p>
          <HistoryChart v-if="history?.daily?.length" :days="history.daily" />
          <ShareLinks
            v-if="finalMbps != null"
            :mbps="finalMbps"
            :ping-ms="pingMs"
          />
          <p class="note">
            Speeds are to this test server, not a certified ISP measurement. Upload runs when you open this panel. History stays in this browser via an anonymous cookie for 30 days.
          </p>
          <p v-if="historyError" class="note warn">{{ historyError }}</p>
        </div>
      </template>
    </main>

    <footer class="site-footer">
      <button type="button" class="powered" @click="privacyOpen = true">About this test</button>
    </footer>

    <div v-if="privacyOpen" class="modal" role="dialog" aria-modal="true" aria-labelledby="privacy-title">
      <button type="button" class="backdrop" aria-label="Close" @click="privacyOpen = false" />
      <div class="sheet">
        <h2 id="privacy-title">Privacy</h2>
        <p>
          A finished test is saved for 30 days so you can compare it with later runs. The server stores an anonymous cookie id, download speed, latency, and the test server name. It does not store your name or raw IP.
        </p>
        <p>Results measure speed to this test server. Wi-Fi, VPN, and the device can change the number. This is not an ISP certificate.</p>
        <button type="button" class="pill" @click="privacyOpen = false">Close</button>
      </div>
    </div>
  </div>
</template>

<style scoped>
.layout {
  flex: 1;
  display: flex;
  flex-direction: column;
  min-height: 100dvh;
  min-height: 100svh;
  position: relative;
  padding-bottom: env(safe-area-inset-bottom, 0);
}

.top-bar {
  display: flex;
  justify-content: flex-end;
  align-items: center;
  padding: max(0.75rem, env(safe-area-inset-top)) 1rem 0;
  font-size: 0.8rem;
}

.spacer {
  flex: 1;
}

.top-link {
  border: none;
  background: none;
  color: var(--muted);
  text-decoration: none;
  padding: 0.25rem;
}

.top-link:focus-visible,
.powered:focus-visible,
.pill:focus-visible {
  outline: 2px solid #111;
  outline-offset: 3px;
}

.top-link:hover {
  color: var(--fg);
}

.top {
  padding: 0.25rem 1rem 0;
  display: flex;
  justify-content: center;
}

.page {
  flex: 1;
  min-height: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: safe center;
  padding: 0.25rem 1rem 0.5rem;
  text-align: center;
  gap: 0.9rem;
}

.pill {
  padding: 0.55rem 1.1rem;
  border-radius: 4px;
  border: 1px solid #c8c8c8;
  background: #fff;
  color: var(--fg);
  font-size: 0.9rem;
  font-weight: 500;
}

.pill:hover {
  border-color: #999;
  background: #fafafa;
}

.details-panel {
  width: min(28rem, 100%);
  margin-top: 0.25rem;
  padding: 1rem 1rem 1.1rem;
  border: 1px solid #e2e2e2;
  border-radius: 16px;
  background: #fff;
  box-shadow: 0 2px 16px rgba(0, 0, 0, 0.06);
  font-size: 0.9rem;
  color: var(--muted);
  display: flex;
  flex-direction: column;
  align-items: stretch;
  gap: 0.85rem;
  text-align: left;
}

.panel-title {
  margin: 0;
  font-size: 0.78rem;
  font-weight: 700;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  color: #888;
  text-align: center;
}

.speed-box {
  display: flex;
  flex-direction: column;
  gap: 0.55rem;
  padding: 0.75rem 0.85rem;
  border-radius: 12px;
  background: #fafafa;
  border: 1px solid #ececec;
}

.speed-row {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  gap: 1rem;
}

.speed-row.measuring .speed-value {
  color: #9a3412;
}

.speed-label {
  font-size: 0.78rem;
  text-transform: uppercase;
  letter-spacing: 0.04em;
  color: #888;
}

.speed-value {
  color: var(--fg);
  font-size: 1.05rem;
  font-weight: 600;
  font-variant-numeric: tabular-nums;
}

.speed-value.server {
  font-size: 0.92rem;
  font-weight: 500;
  text-align: right;
  max-width: 60%;
}

.cards {
  display: grid;
  grid-template-columns: repeat(2, minmax(0, 1fr));
  gap: 0.5rem;
  width: 100%;
}

.card {
  border: 1px solid #ececec;
  border-radius: 12px;
  background: #fafafa;
  padding: 0.7rem 0.75rem;
  text-align: left;
}

.card span {
  display: block;
  font-size: 0.72rem;
  letter-spacing: 0.04em;
  text-transform: uppercase;
  color: #888;
}

.card strong {
  display: block;
  margin-top: 0.2rem;
  color: var(--fg);
  font-size: 1rem;
  font-weight: 600;
}

.last-time {
  margin: -0.5rem 0 0;
  font-size: 0.95rem;
  color: var(--muted);
}

.insight {
  margin: 0.35rem 0 0;
  color: #9a3412;
  max-width: 22rem;
}

.note {
  margin: 0.35rem 0 0;
  max-width: 22rem;
  font-size: 0.75rem;
  line-height: 1.4;
}

.note.warn {
  color: #9a3412;
}

.err {
  max-width: 20rem;
  color: #b91c1c;
  font-size: 0.95rem;
  display: flex;
  flex-direction: column;
  gap: 1rem;
  align-items: center;
}

.site-footer {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.65rem;
  padding: 0.5rem 1rem max(1rem, env(safe-area-inset-bottom));
}

.powered {
  margin: 0;
  border: none;
  background: none;
  text-align: center;
  font-size: 0.7rem;
  color: #8a8a8a;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  text-decoration: underline;
  text-underline-offset: 3px;
  cursor: pointer;
}

.modal {
  position: fixed;
  inset: 0;
  z-index: 20;
  display: flex;
  align-items: center;
  justify-content: center;
  padding: 1rem;
}

.backdrop {
  position: absolute;
  inset: 0;
  border: none;
  background: rgba(0, 0, 0, 0.35);
}

.sheet {
  position: relative;
  width: min(26rem, 100%);
  background: #fff;
  border-radius: 16px;
  padding: 1.25rem 1.25rem 1rem;
  text-align: left;
  box-shadow: 0 16px 40px rgba(0, 0, 0, 0.16);
}

.sheet h2 {
  margin: 0 0 0.75rem;
  font-size: 1.15rem;
}

.sheet p {
  margin: 0 0 0.75rem;
  color: #444;
  font-size: 0.92rem;
  line-height: 1.45;
}

@media (min-width: 640px) {
  .top {
    padding: 0.75rem 1.5rem 0;
  }

  .page {
    padding: 1rem 1.25rem 1.25rem;
    gap: 1.5rem;
  }
}
</style>