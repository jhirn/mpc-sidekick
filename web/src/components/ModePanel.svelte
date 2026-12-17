<script lang="ts">
  import { live } from "../lib/live.svelte";
  import { modeName } from "../lib/modes";
  import ModeIcon from "./ModeIcon.svelte";

  // The MPC's overlay reads in rows of two: Volume | Pan, Send 1 | Send 2, ...
  const ORDER = [1, 9, 2, 10, 3, 11, 4, 12, 5, 13, 6, 14, 7, 15, 8];
  const LONG: Record<number, string> = { 13: "Track FX Rack", 14: "Pad Parameter", 8: "Step Sequencer" };
</script>

<aside
  class="flex min-h-0 w-[clamp(230px,28vw,340px)] flex-none flex-col gap-1.5 rounded-[10px] border border-line bg-panel p-1.5 portrait:w-auto short:w-[96px] short:p-[3px]"
  aria-label="Q-Link mode"
>
  <div class="lane-label short:hidden">Q-Link Mode</div>
  <div class="grid min-h-0 flex-1 grid-cols-2 auto-rows-fr gap-x-2 gap-y-1 portrait:flex-none portrait:grid-cols-4 portrait:auto-rows-[60px] phone:auto-rows-[52px] phone:gap-1">
    {#each ORDER as m (m)}
      {@const active = live.mode === m}
      <button
        type="button"
        class={[
          // The icon sits dead center of the tile; the name hangs below it and never moves it.
          "relative min-h-0 min-w-0 rounded-md text-[clamp(11px,1.1vw,14px)] text-fg disabled:cursor-default phone:text-[10px]",
          active ? "bg-mode-active" : "enabled:active:bg-cell-hi",
        ]}
        disabled={!live.canSelectMode}
        aria-pressed={active}
        title={live.canSelectMode ? `Switch the MPC's Q-Link mode to ${LONG[m] ?? modeName(m)}` : "Mode switching needs the panel add-in"}
        onclick={() => live.selectMode(m)}
      >
        <span
          class={[
            "absolute top-1/2 left-1/2 aspect-square h-[min(46%,36px)] -translate-1/2 short:h-[min(70%,24px)]",
            !live.canSelectMode && !active && "opacity-60",
          ]}
        >
          <ModeIcon mode={m} />
        </span>
        <!-- Below the icon: half the icon's height (23% of the tile, at most 18px) and a 3px gap under the center. -->
        <span class="absolute inset-x-0.5 top-[calc(50%+min(23%,18px)+3px)] truncate text-center leading-tight short:sr-only">
          <span class="portrait:hidden">{modeName(m)}</span><span class="hidden portrait:inline phone:hidden">{LONG[m] ?? modeName(m)}</span
          ><span class="hidden phone:inline">{modeName(m)}</span>
        </span>
      </button>
    {/each}
  </div>
</aside>
