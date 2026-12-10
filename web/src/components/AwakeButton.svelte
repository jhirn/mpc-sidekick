<script lang="ts">
  // The cup: keep this device's screen on while the page is open. Browsers allow that only on
  // secure pages (iOS among them), so where it isn't available a tap explains why and offers
  // the https:// page.
  import { keepAwake } from "../lib/keepAwake.svelte";
  const secure = location.protocol === "https:";
  let note = $state(false);
  let label = $derived(keepAwake.on ? "Let the screen sleep" : "Keep the screen awake");

  function tap() {
    if (keepAwake.supported) keepAwake.toggle();
    else note = !note;
  }
</script>

<div class="relative flex-none">
  <button
    type="button"
    class={[
      "grid size-[30px] place-items-center rounded-lg border short:size-6",
      keepAwake.held ? "border-accent text-accent" : "border-line text-dim",
    ]}
    title={label}
    aria-label={label}
    aria-pressed={keepAwake.on}
    aria-expanded={keepAwake.supported ? undefined : note}
    onclick={tap}
  >
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path d="M17 8h1a4 4 0 0 1 0 8h-1" />
      <path d="M3 8h14v9a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4Z" />
      {#if keepAwake.on}<path d="M7 2v2M11 2v2M15 2v2" />{/if}
    </svg>
  </button>
  {#if note}
    <div
      class="absolute top-[calc(100%+6px)] right-0 z-30 w-64 rounded-[10px] border border-line bg-panel p-3 text-left text-xs text-dim shadow-[0_6px_24px_rgb(0_0_0/.35)]"
      role="status"
    >
      {#if secure}
        This browser can't keep the screen awake.
      {:else}
        Keeping the screen awake may not work over plain HTTP: browsers allow it only on secure pages (iOS
        among them).
      {/if}
      <div class="mt-2.5 flex justify-end gap-2">
        <button type="button" class="rounded-lg border border-line px-2.5 py-1 text-fg" onclick={() => (note = false)}>Close</button>
        {#if !secure}
          <a class="rounded-lg bg-accent px-2.5 py-1 font-semibold text-black" href={`https://${location.host}${location.pathname}`}>Open over HTTPS</a>
        {/if}
      </div>
    </div>
  {/if}
</div>
