<script lang="ts">
  import { live } from "../lib/live.svelte";
  import type { Assignment } from "../lib/types";

  // The picked Q-Link's assignments, as Q-Link Edit lists them: each one's track and parameter,
  // and its own settings (Parameter Range and Flip, Control Input, Toggle). Read-only for now.
  let { onclose }: { onclose: () => void } = $props();

  const pct = (v: number) => Math.round(v * 100) + "%";
  const CURVES: [number, string][] = [
    [1, "Linear"],
    [1.8, "Logarithmic"],
    [0.5, "Exponential"],
  ];
  const curve = (c: number) => CURVES.find(([v]) => Math.abs(v - c) < 0.01)?.[1] ?? c.toFixed(2);
  const TOGGLE = ["Off", "Toggle", "Trigger Max"];
  // MPC's own name for the Q-Link when it has one assignment; the parameter number otherwise (names: to come).
  function param(a: Assignment, all: Assignment[]) {
    const q = live.learnTarget;
    const n = q === null ? "" : (live.mpc?.qlinks?.[q]?.n ?? "");
    return all.length === 1 && n && n !== "Macro" ? n : `Parameter ${a.param}`;
  }
</script>

<div
  role="dialog"
  aria-label="Q-Link assignments"
  class="absolute right-0 bottom-full left-0 z-30 mb-2 max-h-[60vh] overflow-auto rounded-[10px] border border-line bg-panel p-3 shadow-2xl"
>
  <div class="mb-2 flex items-center justify-between">
    <div class="lane-label">Q-Link {(live.learnTarget ?? 0) + 1}: assignments</div>
    <button type="button" class="px-2 text-lg leading-none text-dim" aria-label="Close" onclick={onclose}>&times;</button>
  </div>
  {#if live.assignments === null}
    <p class="text-sm text-dim">Reading…</p>
  {:else if live.assignments.length === 0}
    <p class="text-sm text-dim">Nothing assigned. Turn on LEARN, touch a control on the MPC, then tap this Q-Link.</p>
  {:else}
    <ul class="grid gap-2">
      {#each live.assignments as a, i (i)}
        <li class="rounded-lg bg-cell p-3">
          <div class="mb-2 flex items-baseline gap-3">
            <span class="font-semibold">{a.track || "—"}</span>
            <span class="text-fg">{param(a, live.assignments)}</span>
          </div>
          <dl class="grid grid-cols-[auto_1fr] gap-x-4 gap-y-1 text-sm">
            <dt class="text-dim">Parameter range</dt>
            <dd>{pct(a.range[0])} – {pct(a.range[1])}{a.flip ? " · flipped" : ""}</dd>
            <dt class="text-dim">Control input</dt>
            <dd>{curve(a.curve)} · {pct(a.in[0])} – {pct(a.in[1])}</dd>
            <dt class="self-center text-dim">Toggle</dt>
            <dd>
              <div class="inline-flex overflow-hidden rounded-md border border-line" role="radiogroup" aria-label="Toggle">
                {#each TOGGLE as label, v (v)}
                  <button
                    type="button"
                    role="radio"
                    aria-checked={a.toggle === v}
                    class={["px-3 py-1 text-xs font-semibold uppercase", a.toggle === v ? "bg-fg text-panel" : "text-dim"]}
                    onclick={() => live.setToggle(a.index, v as 0 | 1 | 2)}>{label}</button
                  >
                {/each}
              </div>
            </dd>
          </dl>
        </li>
      {/each}
    </ul>
  {/if}
</div>
