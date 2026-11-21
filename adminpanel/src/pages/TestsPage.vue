<template>
  <div class="p-6 space-y-4">
    <h1 class="text-xl font-semibold text-gray-900 dark:text-white">All Speed Tests</h1>

    <UAlert v-if="error" color="error" variant="soft" :description="error" icon="i-lucide-alert-circle" />

    <UCard :ui="{ body: 'p-0 overflow-hidden' }">
      <UTable
        v-if="result !== null"
        :data="items"
        :columns="columns"
      >
        <template #client_id-cell="{ row }">
          <span class="font-mono text-xs text-gray-700 dark:text-gray-300">{{ row.original.client_id }}</span>
        </template>
        <template #tested_at-cell="{ row }">
          <span class="text-sm text-gray-600 dark:text-gray-400">{{ fmtDate(row.original.tested_at) }}</span>
        </template>
        <template #download_mbps-cell="{ row }">
          <span class="font-semibold text-gray-900 dark:text-white">{{ row.original.download_mbps.toFixed(1) }}</span>
        </template>
        <template #ping_ms-cell="{ row }">
          <span class="text-sm text-gray-600 dark:text-gray-400">{{ row.original.ping_ms != null ? row.original.ping_ms + ' ms' : '—' }}</span>
        </template>
        <template #phase-cell="{ row }">
          <UBadge variant="soft" :color="row.original.phase === 'done' ? 'success' : 'neutral'" size="sm">{{ row.original.phase }}</UBadge>
        </template>
      </UTable>
      <div v-else class="flex items-center justify-center py-12">
        <UIcon name="i-lucide-loader-circle" class="w-5 h-5 animate-spin text-gray-400" />
      </div>
    </UCard>

    <div class="flex items-center justify-between">
      <p class="text-xs text-gray-400 dark:text-gray-600">
        {{ total }} total test(s) — page {{ page }} of {{ totalPages }}
      </p>
      <UPagination
        v-if="totalPages > 1"
        v-model:page="page"
        :total="total"
        :items-per-page="50"
        @update:page="onPage"
      />
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from "vue";
import { useStore } from "vuex";

const store = useStore();
const loading = computed(() => store.state.admin.loading);
const error = computed(() => store.state.admin.error);
const result = computed(() => store.state.admin.tests);
const items = computed(() => result.value?.items ?? []);
const total = computed(() => result.value?.total ?? 0);
const limit = ref(50);
const page = ref(1);
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / limit.value)));

const columns = [
  { accessorKey: "client_id",    header: "Client" },
  { accessorKey: "tested_at",    header: "Tested at" },
  { accessorKey: "download_mbps", header: "Download (Mbps)" },
  { accessorKey: "ping_ms",       header: "Ping" },
  { accessorKey: "server_name",   header: "Server" },
  { accessorKey: "phase",         header: "Phase" },
];

function fmtDate(iso: string) {
  return new Date(iso).toLocaleString();
}

function load() {
  store.dispatch("admin/fetchTests", { page: page.value, limit: limit.value });
}

function onPage(p: number) {
  page.value = p;
  load();
}

onMounted(load);
</script>
