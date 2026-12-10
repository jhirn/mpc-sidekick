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
    <svg width="14" height="14" viewBox="0 0 14 14" fill="none" stroke="currentColor" stroke-width="1.6" aria-hidden="true">
      {#if active}<path d="M5 1v4H1M9 1v4h4M5 13V9H1M9 13V9h4" />{:else}<path d="M1 5V1h4M13 5V1H9M1 9v4h4M13 9v4H9" />{/if}
    </svg>
  </button>
{/if}
