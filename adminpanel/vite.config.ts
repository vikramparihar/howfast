import ui from "@nuxt/ui/vite";
import vue from "@vitejs/plugin-vue";
import { defineConfig } from "vite";

export default defineConfig({
  plugins: [vue(), ui({ colorMode: false })],
  worker: {
    format: "es",
  },
  server: {
    port: 5174,
  },
});
