<script lang="ts">
  import { LEVEL_ZERO, type CellView } from "../../lib/qlink";
  let { view }: { view: CellView } = $props();
  // dB meters: green to red, with a 0 dB mark where 0 dB sits on the level curve (qlink.ts).
  const ZERO = `${(LEVEL_ZERO * 100).toFixed(2)}%`;
  const LEVEL = `linear-gradient(90deg, var(--sk-ok) 0%, var(--sk-ok) 55%, var(--sk-warn) 64%, var(--sk-bad) ${ZERO}, var(--sk-bad) 100%)`;
  // Sends can't clip: one color, the Send icons' yellow, dim to bright toward 0 dB.
  const SEND = "linear-gradient(90deg, color-mix(in srgb, var(--sk-warn) 30%, transparent) 0%, var(--sk-warn) 100%)";
  const GRADIENT: Record<string, string> = { level: LEVEL, send: SEND };
  let zero = $derived(view.kind === "level" ? ZERO : view.kind === "transpose" || view.kind === "pan" ? "50%" : null);
</script>

<div class="absolute inset-x-0 top-1/2 z-10 flex -translate-y-1/2 items-center justify-center">
  <span class="qlink-value">{view.value}</span>
</div>
<div class="absolute inset-x-[7.5%] bottom-[14%] h-[5px] rounded-[3px] bg-line phone:inset-x-[5%] phone:bottom-[15%] phone:h-1 short:inset-x-[5%] short:bottom-[17%] short:h-[3px]" aria-hidden="true">
  <span
    class="absolute top-0 block h-full rounded-[inherit] bg-accent transition-[width,left] duration-[120ms]"
    style:left="{(view.left * 100).toFixed(1)}%"
    style:width="{(view.width * 100).toFixed(1)}%"
    style:background={GRADIENT[view.kind] ?? view.fill ?? undefined}
    style:background-size={GRADIENT[view.kind] && view.width > 0 ? `${100 / view.width}% 100%` : undefined}
  ></span>
  {#if zero}
    <span class="absolute -top-0.5 h-[9px] w-px bg-fg opacity-80" style:left={zero}></span>
  {/if}
</div>
<div class="absolute inset-x-[7.5%] bottom-0 flex justify-between text-[8px] leading-none text-dim phone:inset-x-[5%] phone:text-[7px] short:inset-x-[5%] short:text-[7px]">
  <span>{view.min}</span><span>{view.max}</span>
</div>
