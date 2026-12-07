<script lang="ts">
  import { CONTROLS } from "../lib/controls";
  import { live } from "../lib/live.svelte";
  import PressButton from "./PressButton.svelte";
</script>

<section class="grid min-h-0 flex-1 auto-rows-[72px] grid-cols-[repeat(auto-fill,minmax(150px,1fr))] content-start gap-2 overflow-y-auto" aria-label="Controls">
  {#each CONTROLS as c (c.action)}
    <PressButton onclick={() => live.send(c.action)}>{c.label}</PressButton>
  {/each}
</section>
