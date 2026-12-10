<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { settings, type Tab } from "../lib/settings.svelte";
  import AwakeButton from "./AwakeButton.svelte";
  import FullscreenButton from "./FullscreenButton.svelte";
  import Overhead from "./Overhead.svelte";

  let { onsettings, onstatus }: { onsettings: () => void; onstatus: () => void } = $props();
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
    {#if live.https}<AwakeButton />{/if}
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
