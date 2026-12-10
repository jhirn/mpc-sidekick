<script lang="ts">
  // The cup: keep this device's screen on while the page is open (needs HTTPS).
  import { keepAwake } from "../lib/keepAwake.svelte";
  let label = $derived(keepAwake.on ? "Let the screen sleep" : "Keep the screen awake");
</script>

{#if keepAwake.supported}
  <button
    type="button"
    class={["grid size-[30px] flex-none place-items-center rounded-lg border short:size-6", keepAwake.held ? "border-accent text-accent" : "border-line text-dim"]}
    title={label}
    aria-label={label}
    aria-pressed={keepAwake.on}
    onclick={() => keepAwake.toggle()}
  >
    <svg width="16" height="16" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      <path d="M17 8h1a4 4 0 0 1 0 8h-1" />
      <path d="M3 8h14v9a4 4 0 0 1-4 4H7a4 4 0 0 1-4-4Z" />
      {#if keepAwake.on}<path d="M7 2v2M11 2v2M15 2v2" />{/if}
    </svg>
  </button>
{/if}
