<script setup lang="ts">
import { onUnmounted, ref } from "vue";

const props = defineProps<{ ip: string }>();

const copied = ref(false);
const copyMessage = ref("");
let resetTimer: ReturnType<typeof setTimeout> | null = null;

onUnmounted(() => {
  if (resetTimer) clearTimeout(resetTimer);
});

async function copyIp() {
  const text = props.ip;
  let success = false;
  try {
    await navigator.clipboard.writeText(text);
    success = true;
  } catch {
    // Fallback for non-secure contexts or older browsers.
    const ta = document.createElement("textarea");
    ta.value = text;
    ta.style.cssText = "position:fixed;top:0;left:0;width:1px;height:1px;opacity:0;pointer-events:none";
    document.body.appendChild(ta);
    const focused = document.activeElement;
    try {
      ta.select();
      success = document.execCommand("copy");
    } catch {
      success = false;
    } finally {
      ta.remove();
      if (focused instanceof HTMLElement) focused.focus({ preventScroll: true });
    }
  }
  copied.value = success;
  copyMessage.value = success ? "IP address copied" : "Couldn't copy the IP address";
  if (resetTimer) clearTimeout(resetTimer);
  resetTimer = setTimeout(() => {
    copied.value = false;
    copyMessage.value = "";
    resetTimer = null;
  }, 2000);
}
</script>

<template>
  <div class="ip-row">
    <span class="label">Your IP</span>
    <span class="address">{{ ip }}</span>
    <button
      type="button"
      class="copy-btn"
      aria-label="Copy IP address"
      @click="copyIp"
    >
      <!-- Copy icon -->
      <svg v-if="!copied" viewBox="0 0 24 24" class="icon" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="1.75">
        <rect x="9" y="9" width="13" height="13" rx="2" />
        <path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1" />
      </svg>
      <!-- Check icon -->
      <svg v-else viewBox="0 0 24 24" class="icon check" aria-hidden="true" fill="none" stroke="currentColor" stroke-width="2">
        <polyline points="20 6 9 17 4 12" />
      </svg>
    </button>
    <!-- Screen-reader live region -->
    <span role="status" class="sr-only">{{ copyMessage }}</span>
  </div>
</template>

<style scoped>
.ip-row {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  max-width: 100%;
  font-size: 0.8rem;
  color: var(--muted, #5c5c5c);
  user-select: none;
}

.label {
  letter-spacing: 0.03em;
}

.address {
  font-family: ui-monospace, SFMono-Regular, Menlo, Monaco, Consolas, monospace;
  font-size: 0.82rem;
  color: var(--fg, #141414);
  user-select: all;
  cursor: text;
  /* IPv6 addresses have no spaces, so let them break anywhere on narrow screens. */
  min-width: 0;
  overflow-wrap: anywhere;
  word-break: break-all;
}

.copy-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 1.5rem;
  height: 1.5rem;
  padding: 0;
  border: none;
  border-radius: 0.375rem;
  background: transparent;
  color: var(--muted, #5c5c5c);
  cursor: pointer;
  transition: color 0.15s, background 0.15s;
  flex-shrink: 0;
}

.copy-btn:hover {
  color: var(--fg, #141414);
  background: color-mix(in srgb, var(--fg, #141414) 8%, transparent);
}

.copy-btn:focus-visible {
  outline: 2px solid currentColor;
  outline-offset: 2px;
}

.icon {
  width: 0.95rem;
  height: 0.95rem;
}

.check {
  color: var(--accent, #e50914);
}

.sr-only {
  position: absolute;
  width: 1px;
  height: 1px;
  padding: 0;
  margin: -1px;
  overflow: hidden;
  clip: rect(0, 0, 0, 0);
  white-space: nowrap;
  border: 0;
}
</style>
