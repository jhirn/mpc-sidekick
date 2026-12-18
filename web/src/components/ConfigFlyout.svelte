<script lang="ts">
  import { live } from "../lib/live.svelte";
  import type { Assignment } from "../lib/types";

  // The picked Q-Link's assignments, as Q-Link Edit shows them: a list of what it controls (track and
  // parameter), one of them highlighted, and below it that one's own settings: Parameter Range and
  // Flip, Control Input and its scale, Toggle. Every change goes through MPC's own (undoable) commands.
  let { onclose }: { onclose: () => void } = $props();

  let picked = $state(0);
  let list = $derived(live.assignments ?? []);
  let a = $derived(list[Math.min(picked, list.length - 1)] as (Assignment & { index: number }) | undefined);
  // A different Q-Link: start from its first assignment.
  $effect(() => {
    void live.learnTarget;
    picked = 0;
  });

  const pct = (v: number) => Math.round(v * 100) + "%";
  const SCALES = [
    { v: 1, label: "Linear" },
    { v: 1.8, label: "Logarithmic" },
    { v: 0.5, label: "Exponential" },
  ];
  const scale = (c: number) => SCALES.find((s) => Math.abs(s.v - c) < 0.01)?.v ?? c;
  const TOGGLE = ["Off", "Toggle", "Trigger Max"];
  const param = (x: Assignment) => x.name || `Parameter ${x.param}`;

  // Next to the picked Q-Link, so its tile stays in view: above it when it's in the lower half of the
  // screen, below it otherwise; centred on it, kept inside the window.
  const WIDTH = 440;
  let root: HTMLDivElement | undefined = $state();
  let sent = $state(0); // changes sent: each redraws the sliders from the MPC's values
  let crossed = $state<[number, number] | null>(null); // the range whose sliders were pushed past each other
  let drag = $state<{ r: [number, number]; end: number; v: number } | null>(null); // a slider being dragged
  let place = $state<{ left: number; top?: number; bottom?: number; maxH: number } | null>(null);
  function reposition() {
    const el = document.querySelector(`[data-qlink="${live.learnTarget}"]`);
    if (!el) return void (place = null);
    const r = el.getBoundingClientRect();
    const w = Math.min(WIDTH, innerWidth - 16);
    const left = Math.max(8, Math.min(r.left + r.width / 2 - w / 2, innerWidth - w - 8));
    place = r.top + r.height / 2 > innerHeight / 2 ? { left, bottom: innerHeight - r.top + 6, maxH: r.top - 14 } : { left, top: r.bottom + 6, maxH: innerHeight - r.bottom - 14 };
  }
  $effect(() => {
    void live.learnTarget;
    void live.layout;
    requestAnimationFrame(reposition);
  });
</script>

{#snippet ends(r: [number, number], set: (lo: number, hi: number) => void, flipped: boolean)}
  <!-- Min and max, each on a full-width slider (0-100%): the value shows while dragging, and is sent
       when let go. Flipped, the two swap places, as the MPC's knobs do. Max can't pass below Min (or
       Min above Max): the slider stops there and a ? says why. Flip is what reverses a range. -->
  <div class="col-span-3 grid grid-cols-[auto_1fr_3.5rem] items-center gap-x-3 gap-y-1 pl-2 tabular-nums">
    {#each flipped ? [1, 0] : [0, 1] as end (end)}
      {@const v = drag?.r === r && drag.end === end ? drag.v : Math.round(r[end] * 100)}
      <span class="text-xs text-dim">{end ? "Max" : "Min"}</span>
      {#key `${sent}:${r[end]}`}<input
        type="range"
        min="0"
        max="100"
        value={Math.round(r[end] * 100)}
        class="w-full accent-fg"
        aria-label={end ? "Maximum" : "Minimum"}
        oninput={(e) => {
          const raw = Number(e.currentTarget.value);
          // At least 1% apart: the MPC ignores an empty range.
          const lim = Math.round(r[end ? 0 : 1] * 100) + (end ? 1 : -1);
          const x = end ? Math.max(raw, lim) : Math.min(raw, lim);
          if (x !== raw) {
            e.currentTarget.value = String(x);
            crossed = r;
          }
          drag = { r, end, v: x };
        }}
        onchange={(e) => {
          const x = Number(e.currentTarget.value) / 100;
          drag = null;
          set(end ? r[0] : x, end ? x : r[1]);
          sent++; // redrawn from the MPC's value: back where it was if the MPC didn't take it
        }}
      />{/key}
      <span class="flex items-center justify-end gap-1 text-right text-xs">
        {#if crossed === r && end === 1}
          <span
            class="grid size-4 place-items-center rounded-full border border-fg text-[10px] font-bold"
            title="Max can't go below Min (or Min above Max). To make turning up turn it down, use Flip."
            role="img"
            aria-label="Max can't go below Min: use Flip to reverse the range">?</span
          >
        {/if}{v}%
      </span>
    {/each}
  </div>
{/snippet}

<!-- Sticky: it stays open while other Q-Links are picked, and moves to the picked one. Closes with
     its Config button or × (or Escape). -->
<svelte:window onresize={reposition} onkeydown={(e) => e.key === "Escape" && onclose()} />

<div
  bind:this={root}
  role="dialog"
  aria-label="Q-Link assignments"
  class="fixed z-40 flex flex-col overflow-hidden rounded-[10px] border border-line bg-panel shadow-2xl"
  style:left="{place?.left ?? 8}px"
  style:top={place?.top !== undefined ? `${place.top}px` : null}
  style:bottom={place?.bottom !== undefined ? `${place.bottom}px` : null}
  style:width="{Math.min(WIDTH, innerWidth - 16)}px"
  style:max-height="{Math.max(160, place?.maxH ?? 400)}px"
>
  <div class="flex items-center justify-between px-3 pt-2">
    <div class="lane-label">Q-Link {(live.learnTarget ?? 0) + 1}{list.length > 1 ? " · Macro" : ""}</div>
    <button type="button" class="px-2 text-lg leading-none text-dim" aria-label="Close" onclick={onclose}>&times;</button>
  </div>

  {#if live.assignments === null}
    <p class="p-3 text-sm text-dim">Reading…</p>
  {:else if list.length === 0}
    <p class="p-3 text-sm text-dim">Nothing assigned. Turn on LEARN, touch a control on the MPC, then tap this Q-Link.</p>
  {:else}
    <!-- What it controls: one row each; the highlighted one is the one whose settings are below. -->
    <section class="mx-2 mt-1 mb-2 flex min-h-0 flex-col rounded-lg border border-line bg-bg/40" aria-label="Assignments">
    <div class="px-2.5 pt-1.5 text-[10px] font-semibold tracking-widest text-dim uppercase">Assignments</div>
    <ul class="grid gap-1 overflow-auto p-1.5" role="listbox" aria-label="Assignments">
      {#each list as x, i (x.index)}
        <li class={["flex items-stretch rounded-md", a?.index === x.index ? "bg-cell-hi" : "bg-cell"]}>
          <button
            type="button"
            role="option"
            aria-selected={a?.index === x.index}
            class="grid min-w-0 flex-1 grid-cols-[minmax(0,2fr)_minmax(0,3fr)] items-center gap-3 px-4 py-2.5 text-left"
            onclick={() => (picked = i)}
          >
            <span class={["truncate", a?.index === x.index ? "font-semibold text-fg" : "text-dim"]}>{x.track || "—"}</span>
            <span class="truncate text-fg">{param(x)}</span>
          </button>
          <!-- Q-Link Edit's trash can: removes this assignment (undoable on the MPC). -->
          <button
            type="button"
            class="grid w-10 flex-none place-items-center text-dim hover:text-fg"
            title={`Remove ${x.track ? x.track + " " : ""}${param(x)} from this Q-Link`}
            aria-label={`Remove ${param(x)}`}
            onclick={() => {
              live.removeAssignment(x.index);
              picked = 0;
            }}
          >
            <svg width="14" height="16" viewBox="0 0 14 16" aria-hidden="true"
              ><path d="M5 0h4l1 1h4v2H0V1h4zM1 4h12l-1 12H2z" fill="currentColor" /></svg
            >
          </button>
        </li>
      {/each}
    </ul>
    </section>

    {#if a}
      <!-- Its settings, as Q-Link Edit's panel lays them out. -->
      <div class="grid grid-cols-[auto_auto_1fr] items-center gap-x-4 gap-y-3 border-t border-line bg-cell/60 px-4 py-3 text-sm">
        <span class="text-xs font-semibold tracking-wide text-dim uppercase">Parameter range</span>
        <button
          type="button"
          class={["ctl px-4", a.flip && "on"]}
          aria-pressed={a.flip === 1}
          title="Swap the range's ends: turning up turns the parameter down"
          onclick={() => a && live.setRange(a.index, "p", { flip: a.flip ? 0 : 1 })}>Flip</button
        >
        <span></span>
        {@render ends(a.range, (lo, hi) => a && live.setRange(a.index, "p", { lo, hi }), a.flip === 1)}

        <span class="text-xs font-semibold tracking-wide text-dim uppercase">Control input</span>
        <select
          class="ctl text-sm normal-case"
          value={scale(a.curve)}
          onchange={(e) => a && live.setRange(a.index, "p", { curve: SCALES.findIndex((s) => s.v === Number(e.currentTarget.value)) as 0 | 1 | 2 })}
        >
          {#each SCALES as s (s.v)}
            <option value={s.v}>{s.label}</option>
          {/each}
        </select>
        <span></span>
        {@render ends(a.in, (lo, hi) => a && live.setRange(a.index, "i", { lo, hi }), false)}

        <span class="text-xs font-semibold tracking-wide text-dim uppercase">Toggle</span>
        <div class="col-span-2 ctl-seg" role="radiogroup" aria-label="Toggle">
          {#each TOGGLE as label, v (v)}
            <button
              type="button"
              role="radio"
              aria-checked={a.toggle === v}
              class={["ctl-opt", a.toggle === v && "on"]}
              onclick={() => a && live.setToggle(a.index, v as 0 | 1 | 2)}>{label}</button
            >
          {/each}
        </div>
      </div>
    {/if}
  {/if}
</div>
