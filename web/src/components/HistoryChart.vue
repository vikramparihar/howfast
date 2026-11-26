<script setup lang="ts">
import { computed } from "vue";
import type { ScanPoint } from "../lib/history";

const props = defineProps<{
  scans: ScanPoint[];
}>();

const data = computed(() =>
  props.scans.map((scan) => ({
    when: label(scan.tested_at),
    mbps: Math.round(scan.download_mbps * 10) / 10,
  })),
);

function label(iso: string): string {
  const d = new Date(iso);
  return d.toLocaleString(undefined, {
    month: "numeric",
    day: "numeric",
    hour: "numeric",
    minute: "2-digit",
  });
}

function formatMbps(value: number): string {
  const n = value < 10 ? value.toFixed(1) : Math.round(value).toString();
  return `${n} Mbps`;
}
</script>

<template>
  <div v-if="data.length === 1" class="w-full rounded-lg border border-default p-4 text-center">
    <p class="text-sm font-semibold tabular-nums">
      <span class="mr-1.5 inline-block size-2 rounded-full bg-[#e50914]" aria-hidden="true" />
      {{ formatMbps(data[0].mbps) }} download
    </p>
    <p class="mt-1 text-xs text-muted">Run another test to compare.</p>
  </div>
  <UChart
    v-else-if="data.length > 1"
    type="line"
    curve="monotone"
    :points="true"
    :height="160"
    :legend="false"
    :data="data"
    index="when"
    :categories="[{ key: 'mbps', label: 'Download', color: '#e50914' }]"
    :format="formatMbps"
    aria-label="Last 30 download tests"
    class="w-full"
  />
</template>
