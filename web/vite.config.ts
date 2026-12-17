import { defineConfig } from "vite";
import { svelte } from "@sveltejs/vite-plugin-svelte";
import path from "node:path";

// The UI talks to the Panel REST API under /api. In dev, Vite proxies it to
// the Panel (default :8080). In production the Panel binary embeds this
// build (see internal/panel/webui) and serves it same-origin, so /api works
// without a proxy.
export default defineConfig({
  plugins: [svelte()],
  resolve: {
    alias: {
      "@": path.resolve(import.meta.dirname, "src"),
    },
  },
  // Build straight into the Go embed target so `go build ./cmd/panel` picks
  // up the freshly compiled assets on the next build. The path is repo-root
  // relative (via import.meta.dirname/..).
  //
  // emptyOutDir is intentionally false: `scripts/clean-dist.mjs` runs as the
  // npm `prebuild` step and clears the directory while keeping the two
  // committed markers (.gitignore, index.stub.html) that make //go:embed
  // compile on a fresh checkout with no prior web build.
  build: {
    outDir: path.resolve(import.meta.dirname, "../internal/panel/webui/dist"),
    emptyOutDir: false,
  },
  server: {
    port: 5173,
    proxy: {
      "/api": {
        target: process.env.VITE_API_URL || "http://localhost:8080",
        changeOrigin: true,
        ws: true,
      },
    },
  },
});
