<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { modeName } from "../lib/modes";
  import { settings } from "../lib/settings.svelte";
  import LearnButton from "./LearnButton.svelte";
  import MomentaryButton from "./MomentaryButton.svelte";
  import ConfigFlyout from "./ConfigFlyout.svelte";
  import PressButton from "./PressButton.svelte";

  // The bar under the Q-Links: actions for the current Q-Link mode. Empty, it still keeps its
  // place, so the grid doesn't jump when the mode changes.
  let stepSeq = $derived(modeName(live.mode ?? 0) === "Step Seq");
  let step = $derived(live.panel?.step_seq);
  let showAssign = $state(false);
  $effect(() => live.syncSelected());
</script>

<!-- Buttons take their own width; the space between them stays empty. -->
{#if showAssign && live.learnModes && live.learnTarget !== null && (live.learning || settings.momentary === "always")}
  <ConfigFlyout onclose={() => (showAssign = false)} />
{/if}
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
    <!-- The Q-Link editors: Momentary and Config, always or only while learning (Settings). -->
    {#if live.canClear && (live.learning || settings.momentary === "always")}
      <MomentaryButton />
      <span class="contents"><PressButton
        title={live.learnTarget === null ? "Tap a Q-Link first" : `What Q-Link ${live.learnTarget + 1} is assigned to, and how`}
        disabled={live.learnTarget === null}
        pressed={showAssign}
        onclick={() => (showAssign = !showAssign)}>Config</PressButton
      ></span>
    {/if}
  {/if}
  <div class="flex-1"></div>
  {#if live.learnModes && live.learning && live.canClear}
    <PressButton
      title={live.learnTarget === null ? "Tap a Q-Link first" : `Remove every assignment from Q-Link ${live.learnTarget + 1}`}
      disabled={live.learnTarget === null}
      onclick={() => live.clearLearnTarget()}>Clear</PressButton
    >
  {/if}
  <!-- In every mode: the MPC's Q-Link Edit screen. -->
  <PressButton title="Open the MPC's Q-Link Edit screen" onclick={() => live.openQlinkEdit()}>Q-Edit ↗</PressButton>
</div>
