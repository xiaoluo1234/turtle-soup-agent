import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";
export default defineConfig({
  plugins: [vue()],
  server: { proxy: { "/api/wolf": "http://127.0.0.1:18765", "/ws": { target: "ws://127.0.0.1:18765", ws: true } } },
});
