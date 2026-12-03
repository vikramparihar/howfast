<template>
  <UApp>
    <div v-if="isAuthenticated" class="flex h-screen bg-gray-50 dark:bg-gray-950">
      <!-- Sidebar -->
      <aside class="w-56 flex-shrink-0 bg-white dark:bg-gray-900 border-r border-gray-200 dark:border-gray-800 flex flex-col">
        <div class="px-5 py-4 border-b border-gray-200 dark:border-gray-800">
          <span class="text-lg font-bold tracking-tight text-gray-900 dark:text-white">howfast</span>
          <span class="ml-2 text-xs font-medium text-gray-500 uppercase tracking-widest">Admin</span>
        </div>
        <nav class="flex-1 py-4 px-3 space-y-1">
          <RouterLink
            v-for="item in navItems"
            :key="item.to"
            :to="item.to"
            class="flex items-center gap-2 px-3 py-2 rounded-lg text-sm font-medium transition-colors"
            :class="$route.path === item.to
              ? 'bg-gray-100 dark:bg-gray-800 text-gray-900 dark:text-white'
              : 'text-gray-600 dark:text-gray-400 hover:bg-gray-100 dark:hover:bg-gray-800 hover:text-gray-900 dark:hover:text-white'"
          >
            <UIcon :name="item.icon" class="w-4 h-4 flex-shrink-0" />
            {{ item.label }}
          </RouterLink>
        </nav>
        <div class="px-3 pb-4">
          <UButton
            variant="ghost"
            color="neutral"
            class="w-full justify-start gap-2"
            leading-icon="i-lucide-log-out"
            @click="logout()"
          >
            Logout
          </UButton>
        </div>
      </aside>

      <!-- Main content -->
      <main class="flex-1 overflow-auto">
        <RouterView />
      </main>
    </div>

    <!-- Unauthenticated — login page fills the screen -->
    <RouterView v-else />
  </UApp>
</template>

<script setup lang="ts">
import { computed, onMounted, onUnmounted, watch } from "vue";
import { useRouter } from "vue-router";
import { useStore } from "vuex";
import { UNAUTHORIZED_EVENT } from "./config/api";
import { tokenExpiryMs } from "./lib/token";

const store = useStore();
const router = useRouter();

const isAuthenticated = computed(() => store.getters["auth/isAuthenticated"]);
const token = computed<string | null>(() => store.getters["auth/token"]);

const navItems = [
  { to: "/dashboard", label: "Dashboard",  icon: "i-lucide-layout-dashboard" },
  { to: "/clients",   label: "Clients",    icon: "i-lucide-users" },
  { to: "/tests",     label: "Tests",      icon: "i-lucide-activity" },
  { to: "/audit",     label: "Audit Log",  icon: "i-lucide-shield-check" },
  { to: "/trends",    label: "Trends",     icon: "i-lucide-trending-up" },
];

/** remote=false skips the server call, for tokens that are already dead. */
async function logout(remote = true) {
  await store.dispatch("auth/logout", { remote });
  if (router.currentRoute.value.path !== "/login") {
    await router.push("/login");
  }
}

// Sign out automatically when the token expires.
let expiryTimer: number | undefined;
watch(
  token,
  (t) => {
    window.clearTimeout(expiryTimer);
    const exp = t ? tokenExpiryMs(t) : null;
    if (exp !== null) {
      expiryTimer = window.setTimeout(() => void logout(false), Math.max(exp - Date.now(), 0));
    }
  },
  { immediate: true },
);

// Sign out when the API rejects the token (expired, revoked, or the server restarted with a new secret).
function onUnauthorized() {
  if (isAuthenticated.value) void logout(false);
}
onMounted(() => window.addEventListener(UNAUTHORIZED_EVENT, onUnauthorized));
onUnmounted(() => {
  window.removeEventListener(UNAUTHORIZED_EVENT, onUnauthorized);
  window.clearTimeout(expiryTimer);
});
</script>
