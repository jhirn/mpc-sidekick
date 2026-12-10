import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import { viteSingleFile } from "vite-plugin-singlefile";
import { defineConfig } from "vite-plus";

// The page is built into ONE html file (scripts and styles inlined) in relay/web/, which the
// Go relay embeds. `vp dev` proxies the API to a relay: the MPC by default, or set
// SIDEKICK_RELAY=http://localhost:6740 for the simulator (`mise run dev`). The MPC's own
// certificate isn't trusted here (secure: false).
const relay = process.env.SIDEKICK_RELAY ?? "https://mpc-live-iii:6740";

export default defineConfig({
  plugins: [svelte(), tailwindcss(), viteSingleFile()],
  build: {
    outDir: "../relay/web",
    emptyOutDir: true,
    target: "safari16",
    modulePreload: { polyfill: false }, // everything is inlined
  },
  server: {
    host: true,
    proxy: Object.fromEntries(
      ["/state", "/events", "/cmd"].map((p) => [p, { target: relay, changeOrigin: true, secure: false }]),
    ),
  },
  test: {
    include: ["src/**/*.test.ts"],
  },
  fmt: {
    printWidth: 120,
  },
});
