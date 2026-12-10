<script lang="ts">
  import type { CellView } from "../../lib/qlink";
  import Steps from "./Steps.svelte";
  let { view }: { view: CellView } = $props();
</script>

<div class="absolute inset-x-0 top-1/2 z-10 flex -translate-y-1/2 items-center justify-center gap-1.5">
  <span class="qlink-value">{view.value}</span>
  <span
    class={["size-2.5 flex-none rounded-full border", view.on ? (view.light === "bad" ? "border-bad bg-bad" : "border-ok bg-ok") : "border-line bg-faint"]}
    style:box-shadow={view.on ? `0 0 6px var(--sk-${view.light})` : undefined}
    aria-hidden="true"
  ></span>
</div>
{#if view.steps}<Steps count={view.steps} current={view.step} />{/if}
