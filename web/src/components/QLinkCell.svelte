<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { viewQLink } from "../lib/qlink";
  import type { QLink } from "../lib/types";
  import { TILES } from "./tiles/registry";

  let {
    q,
    index,
    focused = false,
    onselect,
  }: { q: QLink | undefined; index: number; focused?: boolean; onselect: () => void } = $props();

  let view = $derived(viewQLink(q?.n ?? "", q?.v ?? "", q?.p));
  let Tile = $derived(TILES[view.kind]);

  // Flash briefly when the name or value changes, unless it's this page changing it.
  let flash = $state(false);
  let lastKey: string | null = null;
  $effect(() => {
    const key = view.name + "\u0000" + view.value;
    if (lastKey !== null && key !== lastKey && !dragging) {
      flash = true;
      setTimeout(() => (flash = false), 60);
    }
    lastKey = key;
  });

  // Tap: select the bank. Drag to turn the Q-Link like its knob, on whichever axis the
  // finger is mostly moving along now (so up for a big move, then sideways to fine-tune,
  // in one drag):
  //   up/down:    coarse. STEP_PX per step, more per pixel the faster you drag (the knob
  //               accelerates too). Shift: slow and exact.
  //   right/left: fine. FINE_STEP_PX per step, no acceleration. Right turns up.
  // Mouse wheel: WHEEL_STEP of wheel delta per step.
  const STEP_PX = 4;
  const FINE_STEP_PX = 12;
  const START_PX = 6; // movement before a press becomes a drag
  const WHEEL_STEP = 40;
  // The axis follows the recent movement (an average of each axis's distance per event) and
  // switches only when the other one clearly leads, so a wobbly swipe doesn't flip it.
  const SMOOTH = 0.3;
  const SWITCH = 1.5;
  type Drag = { id: number; x: number; y: number; t: number; acc: number; axis: "x" | "y" | null; mx: number; my: number };
  let drag: Drag | null = null;
  let dragging = $state(false);
  let wheelAcc = 0;

  const adjustable = $derived(!view.empty);

  function down(e: PointerEvent) {
    if (e.button !== 0) return;
    drag = { id: e.pointerId, x: e.clientX, y: e.clientY, t: e.timeStamp, acc: 0, axis: null, mx: 0, my: 0 };
    try {
      (e.currentTarget as Element).setPointerCapture(e.pointerId);
    } catch {}
  }
  function move(e: PointerEvent) {
    if (!drag || e.pointerId !== drag.id || !adjustable) return;
    const dx = e.clientX - drag.x;
    const dy = drag.y - e.clientY;
    if (!drag.axis) {
      if (Math.max(Math.abs(dx), Math.abs(dy)) < START_PX) return;
      // Count from here, so crossing START_PX doesn't jump the value.
      drag.axis = Math.abs(dx) > Math.abs(dy) ? "x" : "y";
      drag.mx = Math.abs(dx);
      drag.my = Math.abs(dy);
      dragging = true;
      drag.x = e.clientX;
      drag.y = e.clientY;
      drag.t = e.timeStamp;
      return;
    }
    drag.mx += (Math.abs(dx) - drag.mx) * SMOOTH;
    drag.my += (Math.abs(dy) - drag.my) * SMOOTH;
    if (drag.axis === "y" && drag.mx > drag.my * SWITCH) drag.axis = "x";
    else if (drag.axis === "x" && drag.my > drag.mx * SWITCH) drag.axis = "y";
    if (drag.axis === "x") {
      drag.acc += dx / FINE_STEP_PX;
    } else {
      const speed = Math.abs(dy) / Math.max(1, e.timeStamp - drag.t); // px per ms
      const accel = e.shiftKey ? 1 : Math.min(8, 1 + Math.max(0, speed - 0.3) * 4);
      drag.acc += (dy / (e.shiftKey ? FINE_STEP_PX : STEP_PX)) * accel;
    }
    drag.x = e.clientX;
    drag.y = e.clientY;
    drag.t = e.timeStamp;
    const steps = Math.trunc(drag.acc);
    if (steps) {
      drag.acc -= steps;
      live.turnQlink(index, steps);
    }
  }
  function up(e: PointerEvent) {
    if (!drag || e.pointerId !== drag.id) return;
    const moved = drag.axis !== null;
    drag = null;
    dragging = false;
    if (!moved) onselect();
  }
  function cancel(e: PointerEvent) {
    if (drag && e.pointerId === drag.id) {
      drag = null;
      dragging = false;
    }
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
        live.turnQlink(index, steps);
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
    // Picked: a 2px outline; LEARN yellow with a soft glow while learning.
    dragging ? "border-accent" : !focused ? "border-transparent" : live.learning ? "border-learn learn-glow" : "border-fg shadow-[inset_0_0_0_2px_var(--sk-fg)]",
    adjustable && "cursor-move",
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
</button>
