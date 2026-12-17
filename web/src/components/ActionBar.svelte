<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { modeName } from "../lib/modes";
  import LearnButton from "./LearnButton.svelte";
  import MomentaryButton from "./MomentaryButton.svelte";
  import PressButton from "./PressButton.svelte";

  // The bar under the Q-Links: actions for the current Q-Link mode. Empty, it still keeps its
  // place, so the grid doesn't jump when the mode changes.
  let stepSeq = $derived(modeName(live.mode ?? 0) === "Step Seq");
  let step = $derived(live.panel?.step_seq);
</script>

<!-- Buttons take their own width; the space between them stays empty. -->
<div class="flex min-h-[42px] items-stretch justify-between gap-1.5 rounded-xl bg-cell/50 phone:hidden short:hidden [&>button]:px-4">
  {#if stepSeq}
    <PressButton title="The MPC's Previous button: the bar before" disabled={!live.canSelectBank} onclick={() => live.stepPage("prev")}>◀ Bar</PressButton>
    <div class="flex items-center gap-3 px-3 text-sm font-semibold tabular-nums text-fg" aria-live="polite">
      {#if step}
        <span>Bar {step.bar}{step.bars ? "/" + step.bars : ""}</span>
        {#if step.pages && step.pages > 1}<span class="text-dim">Page {step.page}/{step.pages}</span>{/if}
      {/if}
    </div>
    <PressButton title="The MPC's Next button: the bar after" disabled={!live.canSelectBank} onclick={() => live.stepPage("next")}>Bar ▶</PressButton>
  {:else if live.learnModes}
    <LearnButton />
    <div class="flex min-w-0 flex-1 items-center truncate px-3 text-sm text-dim">
      {#if live.learning}Touch a control on the MPC, then tap a Q-Link{/if}
    </div>
    {#if live.learning && live.canClear}
      <MomentaryButton />
      <PressButton
        title={live.learnTarget === null ? "Tap a Q-Link first" : `Remove every assignment from Q-Link ${live.learnTarget + 1}`}
        disabled={live.learnTarget === null}
        onclick={() => live.clearLearnTarget()}>Clear{live.learnTarget === null ? "" : " " + (live.learnTarget + 1)}</PressButton
      >
    {/if}
    <PressButton title="Open the MPC's Q-Link Edit screen" onclick={() => live.openQlinkEdit()}>Edit ↗</PressButton>
  {/if}
</div>
