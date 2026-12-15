<script lang="ts">
  import { onMount } from "svelte";
  import ControlsTab from "./components/ControlsTab.svelte";
  import Header from "./components/Header.svelte";
  import QLinksTab from "./components/QLinksTab.svelte";
  import Pair from "./components/Pair.svelte";
  import SettingsDialog from "./components/SettingsDialog.svelte";
  import { live } from "./lib/live.svelte";
  import { settings } from "./lib/settings.svelte";

  let settingsDialog: SettingsDialog;
  let trackWarningClosed = $state(false);
  let toast = $state(false);
  let toastTimer: ReturnType<typeof setTimeout> | undefined;

  function showStatus() {
    if (!live.message) return;
    toast = true;
    clearTimeout(toastTimer);
    toastTimer = setTimeout(() => (toast = false), 5000);
  }
  $effect(() => {
    void live.message; // a new status hides the old toast
    toast = false;
  });

  onMount(() => {
    live.start();
    // Keep the screen awake where supported (iPadOS 16.4+ Safari).
    const wake = async () => {
      try {
        await navigator.wakeLock?.request("screen");
      } catch {}
    };
    const onVisible = () => !document.hidden && wake();
    document.addEventListener("visibilitychange", onVisible);
    wake();
    return () => document.removeEventListener("visibilitychange", onVisible);
  });
</script>

<Header onsettings={() => settingsDialog.open()} onstatus={showStatus} onsecurity={() => settingsDialog.open("security")} />

{#if live.connected && live.midiTrackOn && !trackWarningClosed}
  <div class="flex items-start gap-3 border-b border-banner-line bg-banner-bg px-3.5 py-2 text-[13px] text-banner-fg" role="note">
    <p class="flex-1">
      <b>Turn off Track for "MPC Sidekick"</b> in the MPC's Preferences &gt; MIDI. Q-Link drags reach the MPC as MIDI from
      that input, and with Track on they may also go to the armed track (recorded as CC events, or moving MIDI-learned
      plugin controls). The Q-Links work either way.
    </p>
    <button type="button" class="text-lg leading-none" aria-label="Hide this warning" onclick={() => (trackWarningClosed = true)}>&times;</button>
  </div>
{/if}

{#if toast && live.message}
  <div
    class="pointer-events-none fixed top-[calc(env(safe-area-inset-top)+48px)] left-1/2 z-20 max-h-[calc(100dvh-24px)] w-[min(600px,calc(100vw-24px))] -translate-x-1/2 overflow-auto rounded-[10px] border border-banner-line bg-banner-bg px-3 py-2 text-[13px] text-banner-fg shadow-[0_6px_24px_rgb(0_0_0/.35)] short:top-[calc(env(safe-area-inset-top)+30px)]"
    role="status"
    aria-live="polite"
  >
    {live.message}
  </div>
{/if}

<main
  class={[
    "flex min-h-0 flex-1 flex-col gap-2 px-3.5 pt-2 pb-3 narrow:gap-1.5 narrow:p-2 phone:gap-1 phone:overflow-y-auto phone:p-1 short:gap-[3px] short:overflow-y-auto short:p-[3px]",
    (!live.connected || live.needsPairing) && "items-center justify-center p-6",
  ]}
>
  {#if live.needsPairing}
    <Pair />
  {:else if !live.connected}
    <section class="grid w-[min(440px,100%)] justify-items-center gap-2 rounded-[14px] border border-line bg-panel p-6 text-center" role="status" aria-live="polite">
      <span class="grid size-[42px] place-items-center rounded-full bg-banner-bg text-[22px] font-extrabold text-banner-fg" aria-hidden="true">!</span>
      <h1 class="text-xl font-semibold">{live.status === "Connecting…" ? live.status : "Disconnected"}</h1>
      <p class="text-sm [overflow-wrap:anywhere] text-dim">{live.message || "Waiting for the MPC relay."}</p>
    </section>
  {:else if settings.tab === "controls"}
    <ControlsTab />
  {:else}
    <QLinksTab />
  {/if}
</main>

<SettingsDialog bind:this={settingsDialog} />
