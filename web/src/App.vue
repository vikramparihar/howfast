<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useStore } from "vuex";
import FastLogo from "./components/FastLogo.vue";
import HistoryChart from "./components/HistoryChart.vue";
import IpAddress from "./components/IpAddress.vue";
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
const clientInfo = computed(() => store.state.clientInfo);
const clientLocation = computed(() => {
  const c = clientInfo.value;
  if (!c) return "";
  if (c.local) return "Local network";
  return [c.city, c.country_code].filter(Boolean).join(", ");
});
const history = computed(() => store.state.history);
const historyError = computed(() => store.state.historyError);
const savedRun = computed(() => store.state.savedRun);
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
  if (phase.value === "done") {
    const previous = h.latest.id === savedRun.value?.id ? h.prior : h.latest;
    if (!previous || finalMbps.value == null) return "";
    const now = finalMbps.value;
    const prev = previous.download_mbps;
    const delta = now - prev;
    if (Math.abs(delta) <= 0.5) return "Same as last test";
    const arrow = delta > 0 ? "↑" : "↓";
    return `${arrow} ${fmtMbps(Math.abs(delta))} Mbps vs last test`;
  }
  return `Last test · ${fmtMbps(h.latest.download_mbps)} Mbps`;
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
  void store.dispatch("loadClientInfo");
  await store.dispatch("loadHistory");
  store.dispatch("startTest");
});
</script>

<template>
  <UApp>
    <div class="flex min-h-dvh min-h-svh flex-1 flex-col bg-default text-default">
      <header
        class="flex items-center justify-end px-4 pb-0 pt-[max(0.75rem,env(safe-area-inset-top))]"
      >
        <UButton variant="link" color="neutral" size="sm" @click="privacyOpen = true">
          Privacy
        </UButton>
      </header>

      <header class="flex justify-center px-4 pt-1">
        <FastLogo />
      </header>

      <main
        class="flex flex-1 flex-col items-center gap-2 px-4 pb-4 pt-6 text-center sm:gap-3 sm:px-5 sm:pt-8"
        aria-live="polite"
      >
        <div v-if="phase === 'error'" class="flex w-full max-w-xs flex-col items-center gap-4">
          <UAlert
            color="error"
            variant="subtle"
            :title="error ?? 'Something went wrong'"
            class="w-full text-left"
          />
          <UButton color="neutral" variant="outline" @click="rerun">Try again</UButton>
        </div>

        <template v-else>
          <SpeedGauge
            :mbps="displayMbps"
            :phase="phase"
            @stop="stopTest"
            @restart="rerun"
          />

          <IpAddress v-if="clientInfo?.ip" :ip="clientInfo.ip" />

          <p v-if="lastTimeLabel" class="m-0 text-sm font-medium text-muted">
            {{ lastTimeLabel }}
          </p>

          <p v-if="phase === 'done' && savedRun" class="m-0 text-xs text-muted">
            Saved to history
          </p>

          <UButton
            v-if="phase === 'done'"
            color="neutral"
            variant="outline"
            :aria-expanded="showDetails"
            :aria-describedby="!showDetails && uploadPhase !== 'done' ? 'upload-hint' : undefined"
            @click="toggleDetails"
          >
            {{ showDetails ? "Hide details" : "Show more info" }}
          </UButton>
          <p
            v-if="phase === 'done' && !showDetails && uploadPhase !== 'done'"
            id="upload-hint"
            class="m-0 text-xs text-muted"
          >
            Runs an upload test
          </p>

          <ShareLinks
            v-if="phase === 'done' && finalMbps != null && !showDetails"
            :mbps="finalMbps"
            :ping-ms="pingMs"
          />

          <UCard
            v-if="showDetails && phase === 'done'"
            variant="outline"
            class="w-full max-w-md bg-default text-left text-default"
          >
            <template #header>
              <div class="text-center text-xs font-bold uppercase tracking-wider text-muted">
                Connection details
              </div>
            </template>

            <div class="flex flex-col gap-2 rounded-lg border border-default bg-elevated/50 p-3">
              <div class="flex items-baseline justify-between gap-3">
                <span class="text-xs uppercase tracking-wide text-muted">Download</span>
                <span class="font-semibold tabular-nums">
                  {{ finalMbps != null ? fmtMbps(finalMbps) : "—" }} Mbps
                </span>
              </div>
              <div
                class="flex items-baseline justify-between gap-3"
                :class="{ 'text-warning': uploadPhase === 'running' }"
              >
                <span class="text-xs uppercase tracking-wide text-muted">Upload</span>
                <span class="font-semibold tabular-nums">{{ uploadLabel }}</span>
              </div>
              <div v-if="pingMs != null" class="flex items-baseline justify-between gap-3">
                <span class="text-xs uppercase tracking-wide text-muted">Latency</span>
                <span class="font-semibold tabular-nums">{{ pingMs }} ms</span>
              </div>
              <div v-if="serverName" class="flex items-baseline justify-between gap-3">
                <span class="shrink-0 text-xs uppercase tracking-wide text-muted">Server</span>
                <span class="max-w-[60%] text-right text-sm font-medium">{{ serverName }}</span>
              </div>
              <div v-if="clientLocation" class="flex items-baseline justify-between gap-3">
                <span class="shrink-0 text-xs uppercase tracking-wide text-muted">Client</span>
                <span class="max-w-[60%] text-right text-sm font-medium">{{ clientLocation }}</span>
              </div>
              <div v-if="clientInfo?.isp" class="flex items-baseline justify-between gap-3">
                <span class="shrink-0 text-xs uppercase tracking-wide text-muted">ISP</span>
                <span class="max-w-[60%] text-right text-sm font-medium">{{ clientInfo.isp }}</span>
              </div>
              <div v-if="savedRun" class="flex items-baseline justify-between gap-3">
                <span class="text-xs uppercase tracking-wide text-muted">Saved</span>
                <time :datetime="savedRun.tested_at" class="text-right text-sm font-medium">
                  {{ formatWhen(savedRun.tested_at) }}
                </time>
              </div>
            </div>

            <div class="mt-4 grid grid-cols-2 gap-2">
              <UCard v-if="history?.median_download_mbps" variant="subtle" :ui="{ body: 'p-3 sm:p-3' }">
                <p class="text-[0.7rem] uppercase tracking-wide text-muted">Median of last 30</p>
                <p class="mt-0.5 font-semibold tabular-nums">
                  {{ fmtMbps(history.median_download_mbps) }} Mbps
                </p>
              </UCard>
              <UCard v-if="history?.median_ping_ms != null" variant="subtle" :ui="{ body: 'p-3 sm:p-3' }">
                <p class="text-[0.7rem] uppercase tracking-wide text-muted">Median latency</p>
                <p class="mt-0.5 font-semibold tabular-nums">
                  {{ Math.round(history.median_ping_ms) }} ms
                </p>
              </UCard>
            </div>

            <UAlert
              v-if="insight"
              class="mt-4"
              color="warning"
              variant="subtle"
              :title="insight"
            />

            <HistoryChart v-if="history?.scans?.length" :scans="history.scans" class="mt-4" />

            <ShareLinks
              v-if="finalMbps != null"
              class="mt-4"
              :mbps="finalMbps"
              :ping-ms="pingMs"
            />

            <p class="mt-4 text-pretty text-xs leading-snug text-muted">
              Speeds are to this test server, not a certified ISP measurement.
              The chart shows your last 30 tests. Results older than 30 days are deleted.
            </p>

            <UAlert
              v-if="historyError"
              class="mt-2"
              color="error"
              variant="subtle"
              :title="historyError"
            />
          </UCard>
        </template>
      </main>

      <footer class="px-4 pb-[max(1rem,env(safe-area-inset-bottom))] pt-2 text-center">
        <UButton variant="link" color="neutral" size="xs" class="uppercase" @click="privacyOpen = true">
          About this test
        </UButton>
      </footer>

      <UModal v-model:open="privacyOpen" title="Privacy">
        <template #body>
          <p class="text-sm text-muted">
            A finished test is saved for 30 days so you can compare it with later runs. The chart
            uses the newest 30 of those tests. The server stores an anonymous cookie id, download
            speed, latency, and the test server name. Your name is never stored. For security and
            audit purposes, your IP address is recorded in an audit log and kept for 90 days.
          </p>
          <p class="mt-3 text-sm text-muted">
            Results measure speed to this test server. Wi-Fi, VPN, and the device can change the
            number. This is not an ISP certificate.
          </p>
        </template>
        <template #footer>
          <UButton color="neutral" variant="outline" block @click="privacyOpen = false">
            Close
          </UButton>
        </template>
      </UModal>
    </div>
  </UApp>
</template>
