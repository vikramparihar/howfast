<script setup lang="ts">
import { onMounted, onUnmounted, ref, watch } from "vue";
import type { TestPhase } from "../store";
import { CounterAnime, formatSpeedCounter } from "../lib/counterAnime";

const props = defineProps<{
  mbps: number;
  phase: TestPhase;
}>();

const host = ref<HTMLElement | null>(null);
let counter: CounterAnime | null = null;

function displayString(): string {
  if (props.phase === "error") return "";
  return formatSpeedCounter(Math.max(0, props.mbps));
}

onMounted(() => {
  if (!host.value) return;
  counter = new CounterAnime(host.value, displayString() || "0");
});

onUnmounted(() => {
  counter?.destroy();
  counter = null;
});

watch(
  () => [props.mbps, props.phase] as const,
  () => {
    if (props.phase === "error") return;
    counter?.setDisplay(displayString());
  },
);
</script>

<template>
  <span v-if="phase === 'error'" class="fallback">—</span>
  <span v-else ref="host" class="counter-host" aria-hidden="true" />
</template>

<style scoped>
.counter-host {
  display: inline-block;
  vertical-align: baseline;
}

.counter-host :deep(.numberAnimation) {
  font: inherit;
  font-weight: inherit;
  line-height: 1em;
  display: inline-flex;
  align-items: baseline;
}

.counter-host :deep(.numberAnimation *) {
  margin: 0;
  padding: 0;
  box-sizing: border-box;
}

.counter-host :deep(.numberSlideWrapper) {
  height: 1em;
  overflow: hidden;
  display: inline-flex;
  align-items: baseline;
}

.counter-host :deep(.numberSlide) {
  display: flex;
  flex-direction: column;
  flex: 0 0 auto;
  transition: transform 0.4s ease-in-out;
}

.counter-host :deep(.num) {
  height: 1em;
  line-height: 1em;
  display: block;
  text-align: center;
}

.counter-host :deep(.numberDot) {
  height: 1em;
  line-height: 1em;
  display: inline-block;
  text-align: center;
  width: 0.28em;
}

.fallback {
  display: inline-block;
  min-width: 4ch;
  text-align: right;
}
</style>