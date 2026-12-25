import { defineConfig } from "vite";
import vue from "@vitejs/plugin-vue";

export default defineConfig({
  plugins: [vue()],
  server: {
    host: "127.0.0.1",
    proxy: {
      "/api": "http://127.0.0.1:10000",
      "/ws": {
        target: "ws://127.0.0.1:10000",
        ws: true,
        changeOrigin: true,
        configure(proxy) {
          proxy.on("proxyReqWs", (req, source) => {
            if (source.headers.origin === "http://" + source.headers.host) {
              req.setHeader("Origin", "http://127.0.0.1:10000");
            }
          });
        },
      },
    },
  },
});
