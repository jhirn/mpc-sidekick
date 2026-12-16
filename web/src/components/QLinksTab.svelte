<script lang="ts">
  import { live } from "../lib/live.svelte";
  import ActionBar from "./ActionBar.svelte";
  import ModePanel from "./ModePanel.svelte";
  import QLinkGrid from "./QLinkGrid.svelte";
</script>

<div class="flex min-h-0 flex-1 gap-2 portrait:flex-col phone:gap-1 short:gap-[3px]">
  <section class="flex min-h-0 min-w-0 flex-1 flex-col gap-1.5" aria-label="Q-Links">
    <QLinkGrid />
    <ActionBar />
  </section>
  {#if live.showModes}
    <ModePanel />
  {/if}
</div>
