<script lang="ts">
  import { live } from "../lib/live.svelte";
  import ModePanel from "./ModePanel.svelte";
  import PressButton from "./PressButton.svelte";
  import QLinkGrid from "./QLinkGrid.svelte";

  let bankHint = $derived(live.canSelectBank ? "Switches the MPC's Q-Link bank" : "Changes the bank highlight in this browser only");
</script>

<div class="flex min-h-0 flex-1 gap-2 portrait:flex-col phone:gap-1 short:gap-[3px]">
  <section class="flex min-h-0 min-w-0 flex-1 flex-col gap-1.5" aria-label="Q-Links">
    <QLinkGrid />
    <div class="grid grid-cols-2 gap-1.5 phone:hidden short:hidden">
      <PressButton title={bankHint} disabled={!live.multiBank} onclick={() => live.stepBank("prev")}>
        ◀ {live.canSelectBank ? "Bank" : "Highlight Bank"}
      </PressButton>
      <PressButton title={bankHint} disabled={!live.multiBank} onclick={() => live.stepBank("next")}>
        {live.canSelectBank ? "Bank" : "Highlight Bank"} ▶
      </PressButton>
    </div>
  </section>
  {#if live.showModes}
    <ModePanel />
  {/if}
</div>
