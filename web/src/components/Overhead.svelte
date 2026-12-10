<script lang="ts">
  // Sidekick's overhead on the MPC: the relay's CPU use now, and the last minute as a sparkline
  // (scaled to at least 1% of one core, so idle noise stays flat and spikes stand out).
  import { live } from "../lib/live.svelte";

  const W = 48;
  const H = 10;
  const N = 60;
  let hist = $derived(live.cpuHistory);
  let peak = $derived(Math.max(0, ...hist));
  let points = $derived.by(() => {
    const top = Math.max(1, peak);
    const x0 = W - (hist.length - 1) * (W / (N - 1));
    return hist.map((v, i) => `${(x0 + (i * W) / (N - 1)).toFixed(1)},${(H - 1 - (v / top) * (H - 2)).toFixed(1)}`).join(" ");
  });
</script>

<span
  class="flex flex-col items-center text-[9px] leading-[10px] text-faint tabular-nums phone:hidden short:hidden"
  title={`Sidekick's overhead: the relay's CPU use, in % of one core. Graph: the last minute, peak ${peak.toFixed(1)}%.`}
>
  <span class="tracking-[.08em] uppercase">overhead</span>
  <svg width={W} height={H} viewBox={`0 0 ${W} ${H}`} class="text-dim" aria-hidden="true">
    {#if hist.length > 1}<polyline {points} fill="none" stroke="currentColor" stroke-width="1" stroke-linejoin="round" />{/if}
  </svg>
  <span>{live.relayCpu?.toFixed(1)}%</span>
</span>
