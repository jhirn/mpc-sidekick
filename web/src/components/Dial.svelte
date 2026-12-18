<script lang="ts">
  // A dial like the MPC's knobs in Q-Link Edit: drag up or down to turn it (the arc follows), let go
  // to send. The value shows underneath. It stops at `lo` / `hi` (the other end of its range); pushing
  // past shows `blocked` (a ? with why).
  let {
    value,
    lo = 0,
    hi = 1,
    label,
    text,
    blocked,
    onset,
  }: {
    value: number;
    lo?: number;
    hi?: number;
    label: string;
    text: (v: number) => string;
    blocked?: string;
    onset: (v: number) => void;
  } = $props();

  let drag = $state<{ y: number; v0: number; v: number; hit: boolean } | null>(null);
  let shown = $derived(drag ? drag.v : value);
  const A0 = -135,
    A1 = 135; // the arc, in degrees from straight up
  function arc(v: number) {
    const a = ((A0 + (A1 - A0) * v - 90) * Math.PI) / 180;
    const s = ((A0 - 90) * Math.PI) / 180;
    const r = 15;
    const [x0, y0, x1, y1] = [20 + r * Math.cos(s), 20 + r * Math.sin(s), 20 + r * Math.cos(a), 20 + r * Math.sin(a)];
    return `M ${x0} ${y0} A ${r} ${r} 0 ${(A1 - A0) * v > 180 ? 1 : 0} 1 ${x1} ${y1}`;
  }
  function down(e: PointerEvent) {
    (e.currentTarget as Element).setPointerCapture(e.pointerId);
    drag = { y: e.clientY, v0: value, v: value, hit: false };
  }
  function move(e: PointerEvent) {
    if (!drag) return;
    const raw = drag.v0 + (drag.y - e.clientY) / 160; // 160px from bottom to top
    const v = Math.max(lo, Math.min(hi, raw));
    drag = { ...drag, v, hit: drag.hit || raw < lo - 0.002 || raw > hi + 0.002 };
  }
  function up() {
    if (!drag) return;
    const { v, v0, hit } = drag;
    drag = null;
    hitShown = hit;
    if (Math.abs(v - v0) > 0.001) onset(v);
  }
  let hitShown = $state(false);
</script>

<div class="flex w-16 flex-col items-center gap-0.5">
  <div
    role="slider"
    tabindex="0"
    aria-label={label}
    aria-valuemin={0}
    aria-valuemax={100}
    aria-valuenow={Math.round(shown * 100)}
    aria-valuetext={text(shown)}
    class="size-10 cursor-ns-resize touch-none"
    onpointerdown={down}
    onpointermove={move}
    onpointerup={up}
    onpointercancel={up}
    onkeydown={(e) => {
      const d = e.key === "ArrowUp" || e.key === "ArrowRight" ? 0.01 : e.key === "ArrowDown" || e.key === "ArrowLeft" ? -0.01 : 0;
      if (d) {
        e.preventDefault();
        onset(Math.max(lo, Math.min(hi, value + d)));
      }
    }}
  >
    <svg viewBox="0 0 40 40" class="size-10" aria-hidden="true">
      <circle cx="20" cy="20" r="15" fill="var(--sk-bg)" stroke="var(--sk-line)" stroke-width="4" />
      {#if shown > 0.005}<path d={arc(shown)} fill="none" stroke="var(--sk-accent)" stroke-width="4" stroke-linecap="round" />{/if}
    </svg>
  </div>
  <span class="flex items-center gap-1 text-[11px] whitespace-nowrap tabular-nums">
    {#if hitShown && blocked}
      <span class="grid size-3.5 place-items-center rounded-full border border-fg text-[9px] font-bold" title={blocked} role="img" aria-label={blocked}>?</span>
    {/if}{text(shown)}
  </span>
</div>
