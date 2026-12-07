<script lang="ts">
  import type { CellView } from "../../lib/qlink";
  let { view }: { view: CellView } = $props();
  // dB meters: green to red, with a 0 dB mark at (0 + 60) / 66 of the -60..+6 scale.
  const LEVEL = "linear-gradient(90deg, var(--sk-ok) 0%, var(--sk-ok) 70%, var(--sk-warn) 80%, var(--sk-bad) 90.91%, var(--sk-bad) 100%)";
  let zero = $derived(view.kind === "level" ? "90.91%" : view.kind === "transpose" ? "50%" : null);
</script>

<div class="absolute inset-x-0 top-1/2 z-10 flex -translate-y-1/2 items-center justify-center">
  <span class="qlink-value">{view.value}</span>
</div>
<div class="absolute inset-x-[7.5%] bottom-[14%] h-[5px] rounded-[3px] bg-line phone:inset-x-[5%] phone:bottom-[15%] phone:h-1 short:inset-x-[5%] short:bottom-[17%] short:h-[3px]" aria-hidden="true">
  <span
    class="absolute top-0 block h-full rounded-[inherit] bg-accent transition-[width,left] duration-[120ms]"
    style:left="{(view.left * 100).toFixed(1)}%"
    style:width="{(view.width * 100).toFixed(1)}%"
    style:background={view.kind === "level" ? LEVEL : undefined}
  ></span>
  {#if zero}
    <span class="absolute -top-0.5 h-[9px] w-px bg-fg opacity-80" style:left={zero}></span>
  {/if}
</div>
<div class="absolute inset-x-[7.5%] bottom-0 flex justify-between text-[8px] leading-none text-dim phone:inset-x-[5%] phone:text-[7px] short:inset-x-[5%] short:text-[7px]">
  <span>{view.min}</span><span>{view.max}</span>
</div>
