<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { viewQLink } from "../lib/qlink";
  import type { QLink } from "../lib/types";
  import { TILES } from "./tiles/registry";

  let { q, index, onselect }: { q: QLink | undefined; index: number; onselect: () => void } = $props();

  let view = $derived(viewQLink(q?.n ?? "", q?.v ?? "", q?.p));
  let Tile = $derived(TILES[view.kind]);

  // Flash briefly when the name or value changes, unless it's this page changing it.
  let flash = $state(false);
  let lastKey: string | null = null;
  $effect(() => {
    const key = view.name + "\u0000" + view.value;
    if (lastKey !== null && key !== lastKey && preview === null) {
      flash = true;
      setTimeout(() => (flash = false), 60);
    }
    lastKey = key;
  });

  // Tap: select the bank. Drag up/down: set the value (a full sweep is SWEEP_PX, four times
  // that with Shift for fine control). Mouse wheel: turn it a step at a time, like the knob.
  const SWEEP_PX = 240;
  const START_PX = 6; // movement before a press becomes a drag
  const WHEEL_STEP = 40; // wheel delta per knob step
  let drag: { id: number; y: number; p0: number; moved: boolean } | null = null;
  // The value being dragged to. Kept after the drag until the MPC reports it (or PREVIEW_MS),
  // so the tile doesn't snap back to a value that is still on its way.
  let preview = $state<number | null>(null);
  let released = false;
  let previewTimer: ReturnType<typeof setTimeout> | undefined;
  const PREVIEW_MS = 1500;
  $effect(() => {
    if (released && preview !== null && typeof q?.p === "number" && Math.abs(q.p - preview) < 0.01) {
      clearTimeout(previewTimer);
      preview = null;
      released = false;
    }
  });
  let wheelAcc = 0;

  const adjustable = $derived(!view.empty && typeof q?.p === "number");

  function down(e: PointerEvent) {
    if (e.button !== 0) return;
    // Continue from the value still on its way, if there is one.
    drag = { id: e.pointerId, y: e.clientY, p0: preview ?? q?.p ?? 0, moved: false };
    (e.currentTarget as Element).setPointerCapture(e.pointerId);
  }
  function move(e: PointerEvent) {
    if (!drag || e.pointerId !== drag.id || !adjustable) return;
    const dy = drag.y - e.clientY;
    if (!drag.moved && Math.abs(dy) < START_PX) return;
    if (!drag.moved) {
      // Measure from here, so crossing START_PX doesn't jump the value.
      drag.moved = true;
      drag.y = e.clientY;
      return;
    }
    const v = Math.min(1, Math.max(0, drag.p0 + dy / (e.shiftKey ? SWEEP_PX * 4 : SWEEP_PX)));
    clearTimeout(previewTimer);
    released = false;
    preview = v;
    live.setQlink(index, v);
  }
  function up(e: PointerEvent) {
    if (!drag || e.pointerId !== drag.id) return;
    const moved = drag.moved;
    drag = null;
    if (!moved) return onselect();
    released = true;
    previewTimer = setTimeout(() => {
      preview = null;
      released = false;
    }, PREVIEW_MS);
  }
  function cancel(e: PointerEvent) {
    if (drag && e.pointerId === drag.id) drag = null;
  }

  // Not passive: the wheel turns the Q-Link instead of scrolling the page.
  function wheel(node: HTMLElement) {
    const on = (e: WheelEvent) => {
      if (!adjustable) return;
      e.preventDefault();
      wheelAcc -= e.deltaY;
      const steps = Math.trunc(wheelAcc / WHEEL_STEP);
      if (steps) {
        wheelAcc -= steps * WHEEL_STEP;
        live.twistQlink(index, steps);
      }
    };
    node.addEventListener("wheel", on, { passive: false });
    return { destroy: () => node.removeEventListener("wheel", on) };
  }
</script>

<button
  type="button"
  class={[
    "relative flex min-h-0 min-w-0 cursor-pointer touch-none items-center justify-center overflow-hidden rounded-lg border p-0 text-fg select-none [container-type:size] [-webkit-touch-callout:none] phone:rounded-md short:rounded-md",
    flash ? "bg-cell-hi" : "bg-cell transition-[background] duration-[350ms]",
    preview !== null ? "border-accent" : "border-transparent",
    adjustable && "cursor-ns-resize",
  ]}
  onpointerdown={down}
  onpointermove={move}
  onpointerup={up}
  onpointercancel={cancel}
  oncontextmenu={(e) => e.preventDefault()}
  onclick={(e) => e.detail === 0 && onselect()}
  use:wheel
>
  <div class="relative h-[85%] w-[85%] min-w-0">
    <div class={["qlink-name absolute top-0 left-0 w-full truncate text-center", view.empty ? "text-faint" : "text-dim"]}>
      <span class="compact:hidden">{view.name}</span>
      <span class="hidden compact:inline">{view.short}</span>
    </div>
    <Tile {view} />
  </div>
  {#if preview !== null}
    <div class="pointer-events-none absolute inset-y-1 right-1 w-1 rounded-full bg-line">
      <div class="absolute inset-x-0 bottom-0 rounded-full bg-accent" style="height: {preview * 100}%"></div>
    </div>
  {/if}
</button>
