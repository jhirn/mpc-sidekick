<script lang="ts">
  // Q-Link mode icons, drawn after the MPC's mode overlay: a colored square with a dark glyph.
  let { mode }: { mode: number } = $props();

  const COLORS: Record<number, string> = {
    1: "#1fe0b0", 9: "#ff2d80", 2: "#ffc21a", 10: "#ffc21a", 3: "#ffc21a", 11: "#ffc21a",
    4: "#ff5a38", 12: "#ff5a38", 5: "#ffffff", 13: "#8ef01f", 6: "#7d6bff", 14: "#ff8a1a",
    7: "#ffd80f", 15: "#38a9f2", 8: "#ff1fe0",
  };
  const NUMBER: Record<number, string> = { 2: "1", 10: "2", 3: "3", 11: "4", 4: "1", 12: "2" };
  const DOTS = [[6, 6], [12, 6], [18, 6], [6, 12], [18, 12], [6, 18], [12, 18], [18, 18]];
</script>

<svg viewBox="0 0 24 24" class="size-full" aria-hidden="true">
  <rect width="24" height="24" rx="3" fill={COLORS[mode]} />
  <g fill="#111" stroke="#111" stroke-width="0" stroke-linecap="round" stroke-linejoin="round">
    {#if mode === 1}
      <path d="M6 9.5h3.5L14 6v12l-4.5-3.5H6z" />
    {:else if mode === 9}
      <path d="M12 5v14M5 12h14" fill="none" stroke-width="1.6" />
      <circle cx="12" cy="12" r="2.2" />
    {:else if mode === 2 || mode === 10 || mode === 3 || mode === 11}
      <path d="M5 6.5 17 11 5 15.5l2.6-4.5z" />
    {:else if mode === 4 || mode === 12}
      <path d="M5 5h10a4 4 0 0 1 0 8H9v6H5zm4 3.5v1.5h5.5a.75.75 0 0 0 0-1.5z" fill-rule="evenodd" />
    {:else if mode === 5}
      <path d="M10 6.5 18 5v9.5a2.5 2.2 0 1 1-1.6-2V8.2l-4.8.9v7.4a2.5 2.2 0 1 1-1.6-2z" />
    {:else if mode === 13}
      <text x="12" y="17" text-anchor="middle" font-size="12" font-weight="900" font-family="Arial, sans-serif">FX</text>
    {:else if mode === 6}
      {#each DOTS as [x, y] (x * 100 + y)}<circle cx={x} cy={y} r="1.1" />{/each}
      <rect x="9" y="9" width="6" height="6" rx="0.5" />
    {:else if mode === 14}
      <rect x="5" y="5" width="14" height="14" rx="2" fill="none" stroke-width="1.6" />
      <circle cx="12" cy="12" r="3" />
    {:else if mode === 7}
      <circle cx="12" cy="12" r="7.5" />
      {#each [[8.5, 12], [15.5, 12], [9.5, 9], [14.5, 9], [12, 8]] as [x, y] (x * 100 + y)}<circle cx={x} cy={y} r="1.1" fill={COLORS[7]} />{/each}
    {:else if mode === 15}
      <rect x="4.5" y="6" width="15" height="12" rx="1" fill="none" stroke-width="1.6" />
      <path d="M6 16.5 18 7.5V16.5z" />
    {:else if mode === 8}
      {#each [4.5, 9, 13.5, 18] as x (x)}<rect {x} y="6" width="3" height="12" rx="0.6" />{/each}
    {/if}
  </g>
  {#if NUMBER[mode]}
    <text x="21" y="22" text-anchor="end" font-size="7" font-weight="800" font-family="Arial, sans-serif" fill="#111">{NUMBER[mode]}</text>
  {/if}
</svg>
