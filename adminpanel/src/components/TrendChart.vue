<script setup lang="ts">
import { computed } from "vue";
import type { TrendPoint } from "../store/admin";

const props = defineProps<{
  points: TrendPoint[];
}>();

const data = computed(() =>
  props.points.map((p) => ({
    date: p.date,
    mbps: Math.round(p.avg_download_mbps * 10) / 10,
    tests: p.test_count,
  })),
);

function formatMbps(value: number): string {
  return `${value.toFixed(1)} Mbps`;
}
</script>

<template>
  <UChart
    v-if="data.length"
    type="line"
    curve="monotone"
    :points="true"
    :height="260"
    :legend="true"
    :data="data"
    index="date"
    :categories="[
      { key: 'mbps',  label: 'Avg download (Mbps)', color: '#e50914' },
      { key: 'tests', label: 'Test count',           color: '#6366f1' },
    ]"
    :format="formatMbps"
    aria-label="Speed trend over last 30 days"
    class="w-full"
  />
  <p v-else class="text-sm text-gray-500 dark:text-gray-400 text-center py-10">
    No trend data yet — run some speed tests first.
  </p>
</template>
