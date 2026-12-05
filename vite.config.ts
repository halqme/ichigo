import { defineConfig } from "vite";

export default defineConfig({
  // Mermaid's diagrams are large, and load only when a translation has one.
  build: { chunkSizeWarningLimit: 2000 },
  // Mermaid loads on the first diagram; bundling it up front keeps the dev
  // server from reloading the page to optimize it then.
  optimizeDeps: { include: ["mermaid"] },
  server: {
    // The app loads this address during `mygo dev` (devUrl in mygo.json).
    port: 5173,
    strictPort: true,
    // The development app and the packaged builds are not the page's.
    watch: { ignored: ["**/.mygo/**", "**/build/**"] },
  },
});
