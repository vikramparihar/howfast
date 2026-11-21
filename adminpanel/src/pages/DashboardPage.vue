<template>
  <div class="p-6 space-y-6">
    <h1 class="text-xl font-semibold text-gray-900 dark:text-white">Dashboard</h1>

    <UAlert v-if="error" color="error" variant="soft" :description="error" icon="i-lucide-alert-circle" />

    <!-- Stat cards -->
    <div class="grid grid-cols-2 lg:grid-cols-4 gap-4">
      <UCard v-for="stat in statCards" :key="stat.label" class="text-center">
        <div class="text-3xl font-bold text-gray-900 dark:text-white">
          <template v-if="loading">—</template>
          <template v-else>{{ stat.value }}</template>
        </div>
        <div class="text-sm text-gray-500 dark:text-gray-400 mt-1">{{ stat.label }}</div>
      </UCard>
    </div>

    <!-- Quick links -->
    <div class="grid grid-cols-2 md:grid-cols-4 gap-3">
      <RouterLink
        v-for="link in quickLinks"
        :key="link.to"
        :to="link.to"
      >
        <UCard
          class="flex items-center gap-3 cursor-pointer hover:bg-gray-50 dark:hover:bg-gray-800 transition-colors"
        >
          <UIcon :name="link.icon" class="w-5 h-5 text-gray-600 dark:text-gray-400" />
          <span class="text-sm font-medium text-gray-700 dark:text-gray-300">{{ link.label }}</span>
        </UCard>
      </RouterLink>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from "vue";
import { useStore } from "vuex";

const store = useStore();

const loading = computed(() => store.state.admin.loading);
const error = computed(() => store.state.admin.error);
const stats = computed(() => store.state.admin.stats);

const statCards = computed(() => [
  { label: "Total clients",   value: stats.value?.total_clients  ?? "—" },
  { label: "Total tests",     value: stats.value?.total_tests    ?? "—" },
  { label: "Tests today",     value: stats.value?.tests_today    ?? "—" },
  { label: "Avg speed (Mbps)", value: stats.value ? stats.value.avg_download_mbps.toFixed(1) : "—" },
]);

const quickLinks = [
  { to: "/clients", label: "Clients",   icon: "i-lucide-users" },
  { to: "/tests",   label: "All tests", icon: "i-lucide-activity" },
  { to: "/audit",   label: "Audit log", icon: "i-lucide-shield-check" },
  { to: "/trends",  label: "Trends",    icon: "i-lucide-trending-up" },
];

onMounted(() => store.dispatch("admin/fetchStats"));
</script>
