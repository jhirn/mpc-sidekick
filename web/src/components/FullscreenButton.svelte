<script lang="ts">
  // Full screen through the Fullscreen API: hides the browser's bars and, on iPad, the status
  // bar. Shown only where the browser supports it (not iPhone Safari).
  type Doc = Document & { webkitFullscreenEnabled?: boolean; webkitFullscreenElement?: Element | null; webkitExitFullscreen?: () => void };
  type El = HTMLElement & { webkitRequestFullscreen?: () => void };
  const doc = document as Doc;
  const supported = !!(doc.fullscreenEnabled || doc.webkitFullscreenEnabled);
  let active = $state(false);
  const sync = () => (active = !!(doc.fullscreenElement || doc.webkitFullscreenElement));
  $effect(() => {
    document.addEventListener("fullscreenchange", sync);
    document.addEventListener("webkitfullscreenchange", sync);
    return () => {
      document.removeEventListener("fullscreenchange", sync);
      document.removeEventListener("webkitfullscreenchange", sync);
    };
  });
  function toggle() {
    const el = document.documentElement as El;
    if (active) (doc.exitFullscreen ?? doc.webkitExitFullscreen)?.call(doc);
    else if (el.requestFullscreen) el.requestFullscreen().catch(() => {});
    else el.webkitRequestFullscreen?.();
  }
</script>

{#if supported}
  <button
    type="button"
    class="grid size-[30px] flex-none place-items-center rounded-lg border border-line text-dim phone:hidden short:size-6"
    title={active ? "Exit full screen" : "Full screen"}
    aria-label={active ? "Exit full screen" : "Full screen"}
    aria-pressed={active}
    onclick={toggle}
  >
    <svg width="15" height="15" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.6" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">
      {#if active}
        <path d="M1.5 14.5l5-5M6.5 13V9.5H3M14.5 1.5l-5 5M9.5 3v3.5H13" />
      {:else}
        <path d="M9.5 6.5l5-5M10.5 1.5h4v4M6.5 9.5l-5 5M5.5 14.5h-4v-4" />
      {/if}
    </svg>
  </button>
{/if}
