<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { modeName } from "../lib/modes";
  import PressButton from "./PressButton.svelte";

  // The bar under the Q-Links: actions for the current Q-Link mode. Empty, it still keeps its
  // place, so the grid doesn't jump when the mode changes.
  let stepSeq = $derived(modeName(live.mode ?? 0) === "Step Seq");
  let step = $derived(live.panel?.step_seq);
</script>

<div class="grid min-h-[42px] grid-cols-[1fr_auto_1fr] gap-1.5 rounded-xl bg-cell/50 phone:hidden short:hidden">
  {#if stepSeq}
    <PressButton title="The MPC's Previous button: the bar before" disabled={!live.canSelectBank} onclick={() => live.stepPage("prev")}>◀ Bar</PressButton>
    <div class="flex items-center gap-3 px-3 text-sm font-semibold tabular-nums text-fg" aria-live="polite">
      {#if step}
        <span>Bar {step.bar}{step.bars ? "/" + step.bars : ""}</span>
        {#if step.pages && step.pages > 1}<span class="text-dim">Page {step.page}/{step.pages}</span>{/if}
      {/if}
    </div>
    <PressButton title="The MPC's Next button: the bar after" disabled={!live.canSelectBank} onclick={() => live.stepPage("next")}>Bar ▶</PressButton>
  {/if}
</div>
