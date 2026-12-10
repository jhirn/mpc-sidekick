<script lang="ts">
  // A box per named value along the bottom of a tile, the current one lit.
  import type { Tone } from "../../lib/qlink";
  let { count, current, tone }: { count: number; current: number; tone: Tone } = $props();
  const LIT = { accent: "bg-accent", ok: "bg-ok", bad: "bg-bad" } as const;
</script>

<div class="absolute inset-x-[7.5%] bottom-[14%] flex gap-1 phone:inset-x-[5%] phone:bottom-[15%] short:inset-x-[5%] short:bottom-[17%]" aria-hidden="true">
  {#each { length: count }, i (i)}
    <span class={["h-[5px] flex-1 rounded-[3px] transition-[background] duration-[120ms] phone:h-1 short:h-[3px]", i === current ? LIT[tone] : "bg-line"]}></span>
  {/each}
</div>
