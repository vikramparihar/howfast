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
  <nav class="share" aria-label="Share your speed test result">
    <ul class="icons">
      <li>
        <a
          class="icon-btn x"
          :href="twitter"
          target="_blank"
          rel="noopener noreferrer"
          aria-label="Share on X"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path
              d="M13.7 10.6 20.8 3h-1.7l-6.1 6.7L8.2 3H3.2l7.4 8.7L3.2 21h1.7l6.5-7.1 4.9 7.1h5l-7.7-9.5Z"
              fill="currentColor"
            />
          </svg>
        </a>
      </li>
      <li>
        <a
          class="icon-btn fb"
          :href="facebook"
          target="_blank"
          rel="noopener noreferrer"
          aria-label="Share on Facebook"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path
              d="M14 8.5h2.5l-.5-3.2H14c-2 0-3.5 1.1-3.5 3.6V11H8v3h2.5v8.5H14V14h2.8l.2-3H14V8.5Z"
              fill="currentColor"
            />
          </svg>
        </a>
      </li>
      <li>
        <a
          class="icon-btn in"
          :href="linkedIn"
          target="_blank"
          rel="noopener noreferrer"
          aria-label="Share on LinkedIn"
        >
          <svg viewBox="0 0 24 24" aria-hidden="true">
            <path
              d="M7.5 9H4.8v12.5H7.5V9Zm-.1-3.6c-.9 0-1.6-.7-1.6-1.6s.7-1.6 1.6-1.6 1.6.7 1.6 1.6-.7 1.6-1.6 1.6ZM19.5 15.2c0-2.5-1.3-3.7-3.1-3.7-1.4 0-2.3.8-2.7 1.5v-1.3H11v8.8h2.7v-4.9c0-1.3.2-2.5 1.8-2.5 1.6 0 1.6 1.5 1.6 2.6v4.8H19.5v-6.5Z"
              fill="currentColor"
            />
          </svg>
        </a>
      </li>
    </ul>
  </nav>
</template>

<style scoped>
.share {
  width: 100%;
  display: flex;
  justify-content: center;
}

.icons {
  list-style: none;
  margin: 0;
  padding: 0;
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.75rem;
}

.icon-btn {
  width: 42px;
  height: 42px;
  border-radius: 50%;
  border: 1px solid #d6d6d6;
  background: #f4f4f4;
  color: #4a4a4a;
  display: flex;
  align-items: center;
  justify-content: center;
  text-decoration: none;
  transition: background 0.15s ease, transform 0.15s ease, border-color 0.15s ease;
}

.icon-btn svg {
  width: 18px;
  height: 18px;
}

.icon-btn:hover {
  background: #eaeaea;
  border-color: #bcbcbc;
  transform: translateY(-1px);
}

.icon-btn.x:hover {
  color: #0f1419;
}

.icon-btn.fb:hover {
  color: #1877f2;
}

.icon-btn.in:hover {
  color: #0a66c2;
}
</style>