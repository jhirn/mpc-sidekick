<script lang="ts">
  import type { CellView } from "../../lib/qlink";
  import Steps from "./Steps.svelte";
  let { view }: { view: CellView } = $props();
</script>

<div class="absolute inset-x-0 top-1/2 z-10 flex -translate-y-1/2 items-center justify-center gap-1.5">
  <span class="qlink-value">{view.value}</span>
  {#if !view.steps}
    <span
      class={["size-2.5 flex-none rounded-full border", view.on ? "border-ok bg-ok" : "border-line bg-faint"]}
      style:box-shadow={view.on ? "0 0 6px var(--sk-ok)" : undefined}
      aria-hidden="true"
    ></span>
  {/if}
</div>
{#if view.steps}<Steps count={view.steps} current={view.step} tone={view.tone} />{/if}
