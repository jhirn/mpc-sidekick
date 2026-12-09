<script lang="ts">
  import { CONTROLS } from "../lib/controls";
  import { live } from "../lib/live.svelte";
  import PressButton from "./PressButton.svelte";
</script>

<section class="grid min-h-0 flex-1 auto-rows-[72px] grid-cols-[repeat(auto-fill,minmax(150px,1fr))] content-start gap-2 overflow-y-auto" aria-label="Controls">
  {#each CONTROLS as c (c.action)}
    <PressButton onclick={() => live.send(c.action)}>{c.label}</PressButton>
  {/each}
  {#if CONTROLS.length === 0}
    <div class="col-span-full rounded-[10px] border border-dashed border-line p-6 text-center text-dim">
      <div class="font-semibold text-fg">More controls coming soon</div>
      <p class="mt-1 text-sm">Buttons from the MPC XL that the Live III doesn't have: screens, transport, and the current track's channel strip.</p>
    </div>
  {/if}
</section>
