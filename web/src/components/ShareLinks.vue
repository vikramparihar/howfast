<script setup lang="ts">
import { computed } from "vue";
import { shareFacebook, shareLinkedIn, shareTwitter } from "../lib/share";

const props = defineProps<{
  mbps: number;
  pingMs: number | null;
}>();

const twitter = computed(() => shareTwitter(props.mbps, props.pingMs));
const facebook = computed(() => shareFacebook(props.mbps, props.pingMs));
const linkedIn = computed(() => shareLinkedIn(props.mbps, props.pingMs));
</script>

<template>
  <nav class="flex w-full justify-center" aria-label="Share your speed test result">
    <div class="flex items-center justify-center gap-3">
      <UButton
        :href="twitter"
        target="_blank"
        rel="noopener noreferrer"
        color="neutral"
        variant="outline"
        size="md"
        square
        class="rounded-full"
        aria-label="Share on X"
      >
        <svg viewBox="0 0 24 24" class="size-4" aria-hidden="true">
          <path
            d="M13.7 10.6 20.8 3h-1.7l-6.1 6.7L8.2 3H3.2l7.4 8.7L3.2 21h1.7l6.5-7.1 4.9 7.1h5l-7.7-9.5Z"
            fill="currentColor"
          />
        </svg>
      </UButton>
      <UButton
        :href="facebook"
        target="_blank"
        rel="noopener noreferrer"
        color="neutral"
        variant="outline"
        size="md"
        square
        class="rounded-full"
        aria-label="Share on Facebook"
      >
        <svg viewBox="0 0 24 24" class="size-4" aria-hidden="true">
          <path
            d="M14 8.5h2.5l-.5-3.2H14c-2 0-3.5 1.1-3.5 3.6V11H8v3h2.5v8.5H14V14h2.8l.2-3H14V8.5Z"
            fill="currentColor"
          />
        </svg>
      </UButton>
      <UButton
        :href="linkedIn"
        target="_blank"
        rel="noopener noreferrer"
        color="neutral"
        variant="outline"
        size="md"
        square
        class="rounded-full"
        aria-label="Share on LinkedIn"
      >
        <svg viewBox="0 0 24 24" class="size-4" aria-hidden="true">
          <path
            d="M7.5 9H4.8v12.5H7.5V9Zm-.1-3.6c-.9 0-1.6-.7-1.6-1.6s.7-1.6 1.6-1.6 1.6.7 1.6 1.6-.7 1.6-1.6 1.6ZM19.5 15.2c0-2.5-1.3-3.7-3.1-3.7-1.4 0-2.3.8-2.7 1.5v-1.3H11v8.8h2.7v-4.9c0-1.3.2-2.5 1.8-2.5 1.6 0 1.6 1.5 1.6 2.6v4.8H19.5v-6.5Z"
            fill="currentColor"
          />
        </svg>
      </UButton>
    </div>
  </nav>
</template>