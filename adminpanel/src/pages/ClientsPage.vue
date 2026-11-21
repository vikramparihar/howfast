<template>
  <div class="p-6 space-y-4">
    <h1 class="text-xl font-semibold text-gray-900 dark:text-white">Clients</h1>
    <p class="text-sm text-gray-500 dark:text-gray-400">All anonymous client IDs, ordered by most recently active.</p>

    <UAlert v-if="error" color="error" variant="soft" :description="error" icon="i-lucide-alert-circle" />

    <UCard :ui="{ body: 'p-0 overflow-hidden' }">
      <UTable
        v-if="!loading || clients.length > 0"
        :data="clients"
        :columns="columns"
      >
        <template #client_id-cell="{ row }">
          <span class="font-mono text-xs text-gray-700 dark:text-gray-300">{{ row.original.client_id }}</span>
        </template>
        <template #last_seen-cell="{ row }">
          <span class="text-sm text-gray-600 dark:text-gray-400">{{ fmtDate(row.original.last_seen) }}</span>
        </template>
        <template #test_count-cell="{ row }">
          <UBadge variant="soft" color="neutral">{{ row.original.test_count }}</UBadge>
        </template>
      </UTable>
    </UCard>

    <p class="text-xs text-gray-400 dark:text-gray-600 text-right">{{ clients.length }} client(s)</p>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted } from "vue";
import { useStore } from "vuex";

const store = useStore();
const loading = computed(() => store.state.admin.loading);
const error = computed(() => store.state.admin.error);
const clients = computed(() => store.state.admin.clients ?? []);

const columns = [
  { accessorKey: "client_id", header: "Client ID" },
  { accessorKey: "test_count", header: "Tests" },
  { accessorKey: "last_seen", header: "Last seen" },
];

function fmtDate(iso: string) {
  if (!iso) return "—";
  return new Date(iso).toLocaleString();
}

onMounted(() => store.dispatch("admin/fetchClients"));
</script>
