<template>
  <div class="p-6 space-y-4">
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h1 class="text-xl font-semibold text-gray-900 dark:text-white">Audit Log</h1>
      <div class="flex items-center gap-2">
        <USelect
          v-model="filterType"
          :items="eventTypeOptions"
          value-key="value"
          label-key="label"
          placeholder="All event types"
          class="w-48"
          @update:model-value="onFilter"
        />
      </div>
    </div>

    <UAlert v-if="error" color="error" variant="soft" :description="error" icon="i-lucide-alert-circle" />

    <UCard :ui="{ body: 'p-0 overflow-hidden' }">
      <UTable
        v-if="result !== null"
        :data="items"
        :columns="columns"
      >
        <template #event_type-cell="{ row }">
          <UBadge variant="soft" :color="eventColor(row.original.event_type)" size="sm">
            {{ row.original.event_type }}
          </UBadge>
        </template>
        <template #client_id-cell="{ row }">
          <span class="font-mono text-xs text-gray-700 dark:text-gray-300">{{ row.original.client_id || '—' }}</span>
        </template>
        <template #created_at-cell="{ row }">
          <span class="text-sm text-gray-600 dark:text-gray-400">{{ fmtDate(row.original.created_at) }}</span>
        </template>
        <template #metadata-cell="{ row }">
          <span class="font-mono text-xs text-gray-500 dark:text-gray-500">{{ row.original.metadata || '{}' }}</span>
        </template>
      </UTable>
      <div v-else class="flex items-center justify-center py-12">
        <UIcon name="i-lucide-loader-circle" class="w-5 h-5 animate-spin text-gray-400" />
      </div>
    </UCard>

    <div class="flex items-center justify-between">
      <p class="text-xs text-gray-400 dark:text-gray-600">
        {{ total }} total event(s) — page {{ page }} of {{ totalPages }}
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
const result = computed(() => store.state.admin.audit);
const items = computed(() => result.value?.items ?? []);
const total = computed(() => result.value?.total ?? 0);
const limit = ref(50);
const page = ref(1);
const filterType = ref("");
const totalPages = computed(() => Math.max(1, Math.ceil(total.value / limit.value)));

const eventTypeOptions = [
  { label: "All types", value: "" },
  { label: "client_ensure", value: "client_ensure" },
  { label: "test_saved", value: "test_saved" },
  { label: "history_list", value: "history_list" },
  { label: "history_summary", value: "history_summary" },
];

const columns = [
  { accessorKey: "created_at", header: "Time" },
  { accessorKey: "event_type", header: "Event" },
  { accessorKey: "client_id",  header: "Client" },
  { accessorKey: "ip_address", header: "IP" },
  { accessorKey: "metadata",   header: "Metadata" },
];

function fmtDate(iso: string) {
  return new Date(iso).toLocaleString();
}

function eventColor(t: string) {
  if (t === "test_saved") return "success";
  if (t === "client_ensure") return "info";
  return "neutral";
}

function load() {
  store.dispatch("admin/fetchAudit", {
    page: page.value,
    limit: limit.value,
    eventType: filterType.value,
  });
}

function onPage(p: number) {
  page.value = p;
  load();
}

function onFilter() {
  page.value = 1;
  load();
}

onMounted(load);
</script>
