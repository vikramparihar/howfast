<template>
  <div class="p-6 space-y-6">
    <h1 class="text-xl font-semibold text-gray-900 dark:text-white">Speed Trends</h1>
    <p class="text-sm text-gray-500 dark:text-gray-400">
      Average download speed per day across all clients — last 30 days.
    </p>

    <UAlert v-if="error" color="error" variant="soft" :description="error" icon="i-lucide-alert-circle" />

    <UCard>
      <div v-if="loading" class="flex items-center justify-center py-20">
        <UIcon name="i-lucide-loader-circle" class="w-6 h-6 animate-spin text-gray-400" />
      </div>
      <TrendChart v-else :points="trends" />
    </UCard>

    <!-- Summary table -->
    <UCard v-if="trends.length" :ui="{ body: 'p-0 overflow-hidden' }">
      <UTable
        :data="trends"
        :columns="columns"
      >
        <template #avg_download_mbps-cell="{ row }">
          <span class="font-semibold text-gray-900 dark:text-white">
            {{ row.original.avg_download_mbps.toFixed(1) }} Mbps
          </span>
        </template>
        <template #test_count-cell="{ row }">
          <UBadge variant="soft" color="neutral">{{ row.original.test_count }}</UBadge>
        </template>
      </UTable>
    </UCard>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from "vue";
import { useStore } from "vuex";
import TrendChart from "../components/TrendChart.vue";

const store = useStore();
const loading = computed(() => store.state.admin.loading);
const error = computed(() => store.state.admin.error);
const trends = computed(() => store.state.admin.trends ?? []);

const columns = [
  { accessorKey: "date",             header: "Date" },
  { accessorKey: "avg_download_mbps", header: "Avg download" },
  { accessorKey: "test_count",        header: "Tests" },
];

onMounted(() => store.dispatch("admin/fetchTrends"));
</script>
