<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { settings, type Tab } from "../lib/settings.svelte";
  import FullscreenButton from "./FullscreenButton.svelte";
  import Overhead from "./Overhead.svelte";

  let { onsettings, onstatus, onsecurity }: { onsettings: () => void; onstatus: () => void; onsecurity: () => void } = $props();
  // Plain HTTP from another device: unencrypted, and open to the network. (Through MPC Gateway the
  // page is HTTPS; an SSH tunnel arrives as localhost, encrypted by SSH.)
  const GATEWAY_DOCS = "https://github.com/jhirn/mpc-sidekick/blob/main/docs/mpc-gateway.md";
  const unprotected = location.protocol === "http:" && !["localhost", "127.0.0.1", "[::1]"].includes(location.hostname);
  let warningOpen = $state(false);
  const TABS: [Tab, string][] = [["qlinks", "Q-Links"], ["controls", "Controls"]];
  const DOT = { "": "bg-faint", ok: "bg-ok", warn: "bg-warn", bad: "bg-bad" } as const;
  let label = $derived(live.message ? `${live.status}: ${live.message}` : live.status);
  let track = $derived(live.mpc?.track ?? {});
</script>

<!-- Three parts: status and track on the left, the tabs centered, buttons on the right. The
     side columns share the leftover width equally, so the tabs stay centered whatever the
     sides hold. -->
<header
  class="grid grid-cols-[minmax(0,1fr)_auto_minmax(0,1fr)] items-center gap-2.5 border-b border-line bg-panel px-3.5 py-2 phone:border-0 phone:bg-bg phone:px-2 phone:py-1 short:border-0 short:bg-bg short:px-1.5 short:py-0.5"
>
  <div class="flex min-w-0 items-center gap-2.5">
    {#if unprotected}
      <button
        type="button"
        class="grid size-[30px] flex-none place-items-center rounded-full text-warn focus-visible:outline-2 focus-visible:outline-accent short:size-6"
        title="Your Sidekick is unprotected"
        aria-label="Your Sidekick is unprotected"
        aria-expanded={warningOpen}
        onclick={() => (warningOpen = !warningOpen)}
      >
        <!-- Feather "alert-triangle" icon (MIT) -->
        <svg width="20" height="20" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
          <path d="M10.29 3.86L1.82 18a2 2 0 0 0 1.71 3h16.94a2 2 0 0 0 1.71-3L13.71 3.86a2 2 0 0 0-3.42 0z" />
          <line x1="12" y1="9" x2="12" y2="13" />
          <line x1="12" y1="17" x2="12.01" y2="17" />
        </svg>
      </button>
    {/if}
    <button type="button" class="grid size-[30px] flex-none place-items-center rounded-full focus-visible:outline-2 focus-visible:outline-accent" title={live.message || live.status} aria-label={label} onclick={onstatus}>
      <span class={["grid size-[18px] place-items-center rounded-full text-xs font-extrabold text-bg", DOT[live.dot]]}>
        {live.dot === "warn" || live.dot === "bad" ? "!" : ""}
      </span>
    </button>
    {#if live.connected}
      <div class="min-w-0 phone:hidden short:hidden">
        <div class="text-xs tracking-[.12em] text-accent uppercase">{live.mpc?.mode || "—"}</div>
        <div class="truncate text-[17px] font-semibold">
          {track.name || "—"}
          {#if track.count}<small class="ml-1.5 font-normal text-dim">{(track.index ?? 0) + 1} / {track.count}</small>{/if}
        </div>
      </div>
    {/if}
  </div>
  {#if live.connected}
    <nav class="flex rounded-lg border border-line p-0.5" aria-label="Pages">
      {#each TABS as [id, name] (id)}
        <button
          type="button"
          class={["rounded-md px-3 py-1 text-[13px] font-semibold short:py-0.5 short:text-xs", settings.tab === id ? "bg-accent text-black" : "text-dim"]}
          aria-current={settings.tab === id ? "page" : undefined}
          onclick={() => settings.setTab(id)}>{name}</button
        >
      {/each}
    </nav>
  {:else}
    <span></span>
  {/if}
  <div class="flex items-center justify-end gap-2.5">
    {#if settings.showOverhead && live.connected && live.relayCpu !== null}<Overhead />{/if}
    <FullscreenButton />
    <button type="button" class="grid size-[30px] flex-none place-items-center rounded-lg border border-line text-dim short:size-6" title="Settings" aria-label="Settings" onclick={onsettings}>
      <!-- Feather "settings" icon (MIT) -->
      <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
        <circle cx="12" cy="12" r="3" />
        <path
          d="M19.4 15a1.65 1.65 0 0 0 .33 1.82l.06.06a2 2 0 0 1 0 2.83 2 2 0 0 1-2.83 0l-.06-.06a1.65 1.65 0 0 0-1.82-.33 1.65 1.65 0 0 0-1 1.51V21a2 2 0 0 1-2 2 2 2 0 0 1-2-2v-.09A1.65 1.65 0 0 0 9 19.4a1.65 1.65 0 0 0-1.82.33l-.06.06a2 2 0 0 1-2.83 0 2 2 0 0 1 0-2.83l.06-.06a1.65 1.65 0 0 0 .33-1.82 1.65 1.65 0 0 0-1.51-1H3a2 2 0 0 1-2-2 2 2 0 0 1 2-2h.09A1.65 1.65 0 0 0 4.6 9a1.65 1.65 0 0 0-.33-1.82l-.06-.06a2 2 0 0 1 0-2.83 2 2 0 0 1 2.83 0l.06.06a1.65 1.65 0 0 0 1.82.33H9a1.65 1.65 0 0 0 1-1.51V3a2 2 0 0 1 2-2 2 2 0 0 1 2 2v.09a1.65 1.65 0 0 0 1 1.51 1.65 1.65 0 0 0 1.82-.33l.06-.06a2 2 0 0 1 2.83 0 2 2 0 0 1 0 2.83l-.06.06a1.65 1.65 0 0 0-.33 1.82V9a1.65 1.65 0 0 0 1.51 1H21a2 2 0 0 1 2 2 2 2 0 0 1-2 2h-.09a1.65 1.65 0 0 0-1.51 1z"
        />
      </svg>
    </button>
  </div>
</header>

{#if unprotected && warningOpen}
  <div
    class="fixed top-[calc(env(safe-area-inset-top)+48px)] left-3 z-30 w-[min(380px,calc(100vw-24px))] rounded-[10px] border border-warn/70 bg-panel p-3 text-[13px] text-fg shadow-[0_6px_24px_rgb(0_0_0/.35)] short:top-[calc(env(safe-area-inset-top)+30px)]"
    role="dialog"
    aria-label="Your Sidekick is unprotected"
  >
    <div class="flex items-start gap-2">
      <p class="flex-1">
        <b class="font-semibold text-warn">Your Sidekick is unprotected.</b>
        This page isn't encrypted, and anyone on your network can open it and turn your knobs. Install and set up MPC
        Gateway for a password and HTTPS, then turn on HTTPS only in Settings &gt; Security.
      </p>
      <button type="button" class="text-lg leading-none text-dim" aria-label="Close" onclick={() => (warningOpen = false)}>&times;</button>
    </div>
    <div class="mt-2.5 flex flex-wrap gap-2">
      <a class="rounded-lg border border-line px-3 py-1.5 text-accent" href={GATEWAY_DOCS} target="_blank" rel="noopener">How to set up MPC Gateway</a>
      <button
        type="button"
        class="rounded-lg border border-line px-3 py-1.5"
        onclick={() => {
          warningOpen = false;
          onsecurity();
        }}>Security settings</button
      >
    </div>
  </div>
{/if}
