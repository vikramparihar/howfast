<script setup lang="ts">
import { computed } from "vue";
import type { TestPhase } from "../store";
import CounterAnimeValue from "./CounterAnimeValue.vue";
import { formatSpeedCounter } from "../lib/counterAnime";

const props = defineProps<{
  mbps: number;
  phase: TestPhase;
}>();

const emit = defineEmits<{
  stop: [];
  restart: [];
}>();

const displayMbps = computed(() => {
  if (props.phase === "done") {
    const v = props.mbps;
    if (v < 10) return Math.round(v * 10) / 10;
    return Math.round(v);
  }
  return props.mbps;
});

const ariaSpeed = computed(() => {
  if (props.phase === "error") return "Speed unavailable";
  const label = formatSpeedCounter(displayMbps.value);
  if (label === "0") return "0 megabits per second";
  return `${label} megabits per second`;
});

const showUnit = computed(
  () => props.phase !== "error" && (props.phase === "running" || props.mbps > 0 || props.phase === "done"),
);
const waitingForSample = computed(() => props.phase === "running" && props.mbps <= 0);

const ringComplete = computed(() => props.phase === "done");

const RING_R = 17;

function onControlClick() {
  if (props.phase === "running") emit("stop");
  else if (props.phase === "done" || props.phase === "error") emit("restart");
}
</script>

<template>
  <div class="readout" :class="phase">
    <p v-if="phase === 'running' || phase === 'done'" class="lead">
      {{ phase === 'running' && !waitingForSample ? 'Download · Testing…' : 'Download' }}
    </p>

    <div class="row">
      <div class="nums" :class="{ 'waiting-for-sample': waitingForSample }">
        <span
          class="value"
          :class="{ idle: mbps <= 0 && phase !== 'done', live: mbps > 0 || phase === 'done' }"
          role="status"
          :aria-label="ariaSpeed"
        >
          <CounterAnimeValue :mbps="displayMbps" :phase="phase" />
        </span>
        <span v-if="showUnit" class="unit">Mbps</span>
        <span v-if="waitingForSample" class="measurement-status" role="status">
          Measuring download…
        </span>
      </div>

      <button
        type="button"
        class="ring-btn"
        :class="{ complete: ringComplete, running: phase === 'running' }"
        :title="phase === 'running' ? 'Stop test' : 'Test again'"
        :aria-label="phase === 'running' ? 'Stop test' : 'Test again'"
        @click="onControlClick"
      >
        <svg class="gauge-ring" viewBox="0 0 40 40" aria-hidden="true">
          <circle class="ring-track" cx="20" cy="20" :r="RING_R" fill="none" stroke-width="2" />
          <circle
            v-if="phase === 'running'"
            class="ring-live"
            cx="20"
            cy="20"
            :r="RING_R"
            fill="none"
            stroke-width="2.5"
            stroke-linecap="round"
            stroke-dasharray="28 80"
          />
          <circle
            v-if="ringComplete"
            class="ring-done"
            cx="20"
            cy="20"
            :r="RING_R"
            fill="none"
            stroke-width="2"
          />
          <g v-if="phase === 'running'" class="icon pause">
            <rect x="14" y="13" width="3.5" height="14" rx="0.5" fill="currentColor" />
            <rect x="22.5" y="13" width="3.5" height="14" rx="0.5" fill="currentColor" />
          </g>
          <g v-else-if="ringComplete" class="icon refresh">
            <path
              d="M26 18a7 7 0 1 0 1.2 4.5M26 14v5h-5"
              fill="none"
              stroke="currentColor"
              stroke-width="1.75"
              stroke-linecap="round"
              stroke-linejoin="round"
            />
          </g>
        </svg>
      </button>
    </div>
  </div>
</template>

<style scoped>
.readout {
  width: 100%;
  max-width: 36rem;
  text-align: center;
}

.lead {
  margin: 0 0 0.15rem;
  font-size: 0.78rem;
  font-weight: 700;
  letter-spacing: 0.08em;
  text-transform: uppercase;
  color: var(--muted);
}

.row {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
}

.nums {
  position: relative;
  display: flex;
  align-items: baseline;
  gap: 0.35rem;
}

.waiting-for-sample > :is(.value, .unit) {
  visibility: hidden;
}

.measurement-status {
  position: absolute;
  inset: 0;
  display: grid;
  place-items: center;
  font-size: 1rem;
  color: var(--muted);
}

.value {
  display: inline-block;
  min-width: 4ch;
  text-align: right;
  font-size: clamp(4.5rem, 20vw, 7.25rem);
  font-weight: 300;
  line-height: 1;
  font-variant-numeric: tabular-nums;
  letter-spacing: -0.03em;
  vertical-align: baseline;
}

.value :deep(.counter-host) {
  min-width: 4ch;
}

.value :deep(.numberAnimation) {
  justify-content: flex-end;
  width: 100%;
}

.value.idle {
  color: var(--speed-idle);
  font-weight: 200;
}

.value.live {
  color: var(--speed-live);
  font-weight: 400;
}

.unit {
  font-size: 1.35rem;
  font-weight: 700;
  color: var(--fg);
  align-self: flex-end;
  margin-bottom: 0.7rem;
}

.ring-btn {
  flex-shrink: 0;
  width: 44px;
  height: 44px;
  padding: 0;
  margin-left: 0.25rem;
  border: none;
  background: transparent;
  border-radius: 50%;
  align-self: center;
  color: #888;
  cursor: pointer;
}

.ring-btn.running .ring-track {
  stroke: var(--ring-track);
}

.ring-btn.complete .ring-done {
  stroke: var(--ring-success);
}

.ring-live {
  stroke: #f0a020;
  transform-origin: 20px 20px;
  animation: spin 0.9s linear infinite;
}

@keyframes spin {
  to {
    transform: rotate(360deg);
  }
}

.ring-btn.complete {
  color: #555;
}

.ring-btn:hover {
  opacity: 0.85;
}

.gauge-ring {
  width: 40px;
  height: 40px;
  display: block;
  overflow: visible;
  box-shadow: none;
}

.ring-btn:focus-visible {
  outline: 2px solid #111;
  outline-offset: 3px;
}

.ring-track {
  stroke: var(--ring-track);
}

.icon {
  transform: translate(0, 0);
}

.ring-btn.running .icon {
  color: #666;
}

@media (max-width: 380px) {
  .lead {
    font-size: 0.72rem;
  }

  .row {
    flex-wrap: nowrap;
    max-width: 100%;
  }

  .value {
    font-size: clamp(3.25rem, 16vw, 4.5rem);
  }

  .unit {
    font-size: 1rem;
    margin-bottom: 0.45rem;
  }

  .ring-btn {
    width: 40px;
    height: 40px;
  }

  .gauge-ring {
    width: 36px;
    height: 36px;
  }
}
</style>
