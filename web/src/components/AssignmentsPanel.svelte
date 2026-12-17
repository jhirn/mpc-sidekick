<script lang="ts">
  import { live } from "../lib/live.svelte";
  import type { Assignment } from "../lib/types";

  // The picked Q-Link's assignments, as Q-Link Edit shows them: a list of what it controls (track and
  // parameter), one of them highlighted, and below it that one's own settings: Parameter Range and
  // Flip, Control Input and its scale, Toggle. Toggle can be changed; the rest is shown, and becomes
  // adjustable as each of MPC's commands for it is verified.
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
  const SOON = "Adjusting this from Sidekick is next";
</script>

<div
  role="dialog"
  aria-label="Q-Link assignments"
  class="absolute right-0 bottom-full left-0 z-30 mb-2 flex max-h-[70vh] flex-col overflow-hidden rounded-[10px] border border-line bg-panel shadow-2xl"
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
    <ul class="grid gap-1.5 overflow-auto p-2" role="listbox" aria-label="Assignments">
      {#each list as x, i (x.index)}
        <li>
          <button
            type="button"
            role="option"
            aria-selected={a?.index === x.index}
            class={[
              "grid w-full grid-cols-[minmax(0,2fr)_minmax(0,3fr)] items-center gap-3 rounded-md px-4 py-2.5 text-left",
              a?.index === x.index ? "bg-cell-hi" : "bg-cell",
            ]}
            onclick={() => (picked = i)}
          >
            <span class={["truncate", a?.index === x.index ? "font-semibold text-fg" : "text-dim"]}>{x.track || "—"}</span>
            <span class="truncate text-fg">{param(x)}</span>
          </button>
        </li>
      {/each}
    </ul>

    {#if a}
      <!-- Its settings, as Q-Link Edit's panel lays them out. -->
      <div class="grid grid-cols-[auto_auto_1fr] items-center gap-x-4 gap-y-3 border-t border-line bg-cell/60 px-4 py-3 text-sm">
        <span class="text-xs font-semibold tracking-wide text-dim uppercase">Parameter range</span>
        <button
          type="button"
          class={[
            "rounded-md border px-4 py-1 text-xs font-semibold uppercase disabled:cursor-default",
            a.flip ? "border-fg bg-fg text-panel" : "border-line text-fg",
          ]}
          aria-pressed={a.flip === 1}
          disabled
          title={SOON}>Flip</button
        >
        <span class="tabular-nums">{a.flip ? `${pct(a.range[1])} → ${pct(a.range[0])}` : `${pct(a.range[0])} → ${pct(a.range[1])}`}</span>

        <span class="text-xs font-semibold tracking-wide text-dim uppercase">Control input</span>
        <select class="rounded-md border border-line bg-cell px-2 py-1 text-sm text-fg disabled:opacity-80" value={scale(a.curve)} disabled title={SOON}>
          {#each SCALES as s (s.v)}
            <option value={s.v}>{s.label}</option>
          {/each}
        </select>
        <span class="tabular-nums">{pct(a.in[0])} → {pct(a.in[1])}</span>

        <span class="text-xs font-semibold tracking-wide text-dim uppercase">Toggle</span>
        <div class="col-span-2 inline-flex w-max overflow-hidden rounded-md border border-line" role="radiogroup" aria-label="Toggle">
          {#each TOGGLE as label, v (v)}
            <button
              type="button"
              role="radio"
              aria-checked={a.toggle === v}
              class={["px-3 py-1 text-xs font-semibold uppercase", a.toggle === v ? "bg-fg text-panel" : "text-dim"]}
              onclick={() => a && live.setToggle(a.index, v as 0 | 1 | 2)}>{label}</button
            >
          {/each}
        </div>
      </div>
    {/if}
  {/if}
</div>
