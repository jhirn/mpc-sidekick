import { svelte } from "@sveltejs/vite-plugin-svelte";
import tailwindcss from "@tailwindcss/vite";
import { viteSingleFile } from "vite-plugin-singlefile";
import { defineConfig } from "vite-plus";

// The page is built into ONE html file (scripts and styles inlined) in relay/web/, which the
// Go relay embeds. `vp dev` proxies the API to a relay: the MPC by default, or set
// SIDEKICK_RELAY=http://localhost:6740 for the simulator (`mise run dev`). The MPC is
// MPC_HOST from mise.local.toml ("root@<local-ip>").
const mpc = (process.env.MPC_HOST ?? "").replace(/^.*@/, "");
const relay = process.env.SIDEKICK_RELAY ?? (mpc ? `http://${mpc}:6740` : "http://localhost:6740");

export default defineConfig({
  plugins: [svelte(), tailwindcss(), viteSingleFile()],
  // Relative URLs everywhere: the page is served at http://<device>:6740/ and, behind MPC
  // Gateway, at https://<device>/sidekick/ (relay/webpath.go). The API calls are relative too.
  base: "./",
  build: {
    outDir: "../relay/web",
    emptyOutDir: true,
    target: "safari16",
    modulePreload: { polyfill: false }, // everything is inlined
  },
  server: {
    host: true,
    proxy: Object.fromEntries(["/state", "/events", "/cmd"].map((p) => [p, { target: relay, changeOrigin: true }])),
  },
  test: {
    include: ["src/**/*.test.ts"],
  },
  fmt: {
    printWidth: 120,
  },
});
