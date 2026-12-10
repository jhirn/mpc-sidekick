<script lang="ts">
  // Sidekick's overhead on the MPC: the last minute of the relay's CPU use in a small box, the
  // current figure under it. The box's top is 1%, 10% or 100% of one core, the smallest that
  // holds the minute's peak; the corner shows which.
  import { live } from "../lib/live.svelte";

  const W = 48;
  const H = 16;
  const N = 60;
  let hist = $derived(live.cpuHistory);
  let peak = $derived(Math.max(0, ...hist));
  let scale = $derived(peak <= 1 ? 1 : peak <= 10 ? 10 : 100);
  let points = $derived(
    hist
      .map((v, i) => {
        const x = W - 1 - (hist.length - 1 - i) * ((W - 2) / (N - 1));
        const y = H - 1 - (Math.min(v, scale) / scale) * (H - 2);
        return `${x.toFixed(1)},${y.toFixed(1)}`;
      })
      .join(" "),
  );
</script>

<span
  class="flex flex-col items-center gap-px text-[10px] leading-none text-dim tabular-nums phone:hidden short:hidden"
  title={`Sidekick's overhead: the relay's CPU use, in % of one core. Graph: the last minute on a 0-${scale}% scale, peak ${peak.toFixed(1)}%.`}
>
  <svg width={W} height={H} viewBox={`0 0 ${W} ${H}`} aria-hidden="true">
    <rect x="0.5" y="0.5" width={W - 1} height={H - 1} rx="2" fill="none" stroke="currentColor" stroke-opacity="0.35" />
    <text x="2.5" y="6.5" font-size="6" fill="currentColor" fill-opacity="0.6">{scale}</text>
    {#if hist.length > 1}<polyline {points} fill="none" stroke="currentColor" stroke-width="1" stroke-linejoin="round" />{/if}
  </svg>
  <span>{live.relayCpu?.toFixed(1)}%</span>
</span>
