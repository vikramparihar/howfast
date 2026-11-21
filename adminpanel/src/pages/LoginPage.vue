<template>
  <div class="min-h-screen flex items-center justify-center bg-gray-50 dark:bg-gray-950 p-4">
    <UCard class="w-full max-w-sm">
      <template #header>
        <div class="text-center">
          <p class="text-2xl font-bold text-gray-900 dark:text-white">howfast</p>
          <p class="text-sm text-gray-500 dark:text-gray-400 mt-1">Admin panel</p>
        </div>
      </template>

      <form class="space-y-4" @submit.prevent="submit">
        <UFormField label="Username">
          <UInput
            v-model="username"
            placeholder="admin"
            autocomplete="username"
            :disabled="loggingIn"
            class="w-full"
          />
        </UFormField>

        <UFormField label="Password">
          <UInput
            v-model="password"
            type="password"
            placeholder="••••••••"
            autocomplete="current-password"
            :disabled="loggingIn"
            class="w-full"
          />
        </UFormField>

        <UAlert
          v-if="loginError"
          color="error"
          variant="soft"
          :description="loginError"
          icon="i-lucide-alert-circle"
        />

        <UButton
          type="submit"
          block
          :loading="loggingIn"
          :disabled="!username || !password"
        >
          Sign in
        </UButton>
      </form>
    </UCard>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from "vue";
import { useRouter } from "vue-router";
import { useStore } from "vuex";

const store = useStore();
const router = useRouter();

const username = ref("");
const password = ref("");

const loggingIn = computed(() => store.state.auth.loggingIn);
const loginError = computed(() => store.state.auth.loginError);

async function submit() {
  const ok = await store.dispatch("auth/login", {
    username: username.value,
    password: password.value,
  });
  if (ok) router.push("/dashboard");
}
</script>
