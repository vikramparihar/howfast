<template>
  <h1 class="logo">
    <img
      class="icon"
      src="/logo-v2.svg"
      width="88"
      height="64"
      alt="howfast speed test"
    />
    <span class="wordmark">howfast</span>
  </h1>
</template>

<style scoped>
.logo {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.15rem;
  margin: 0;
  font: inherit;
  font-weight: inherit;
}

.icon {
  width: 84px;
  height: auto;
  display: block;
}

.wordmark {
  font-size: 0.85rem;
  font-weight: 800;
  letter-spacing: 0.16em;
  text-transform: lowercase;
  color: var(--fg);
}
</style>
