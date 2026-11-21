<script setup lang="ts">
import { computed } from "vue";
import type { DailyPoint } from "../lib/history";

const props = defineProps<{
  days: DailyPoint[];
}>();

const max = computed(() => Math.max(1, ...props.days.map((d) => d.max_download)));

function height(d: DailyPoint): string {
  return `${Math.max(4, (d.avg_download / max.value) * 100)}%`;
}

function label(date: string): string {
  const [, m, day] = date.split("-");
  return `${Number(m)}/${Number(day)}`;
}

function showTick(index: number): boolean {
  const n = props.days.length;
  if (n <= 7) return true;
  const step = Math.ceil(n / 6);
  return index === 0 || index === n - 1 || index % step === 0;
}
</script>

<template>
  <div v-if="days.length" class="chart" role="img" aria-label="Download speed over the last 30 days">
    <div class="bars">
      <div
        v-for="(d, i) in days"
        :key="d.date"
        class="col"
        :title="`${d.date}: ${d.avg_download.toFixed(1)} Mbps`"
      >
        <div class="bar" :style="{ height: height(d) }" />
        <span class="tick">{{ showTick(i) ? label(d.date) : "" }}</span>
      </div>
    </div>
  </div>
</template>

<style scoped>
.chart {
  width: min(22rem, 100%);
  margin-top: 0.25rem;
}

.bars {
  display: flex;
  align-items: flex-end;
  gap: 4px;
  height: 72px;
}

.col {
  flex: 1;
  min-width: 0;
  height: 100%;
  display: flex;
  flex-direction: column;
  justify-content: flex-end;
  align-items: center;
}

.bar {
  width: 100%;
  max-width: 14px;
  background: #e50914;
  border-radius: 2px 2px 0 0;
  opacity: 0.85;
}

.tick {
  margin-top: 4px;
  font-size: 0.6rem;
  color: var(--muted);
  white-space: nowrap;
}
</style>
